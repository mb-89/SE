package real

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Acts counts what an act costs on a machine whose virus scanner looks at each start of a program and at each open of a
// file. It follows each program that it starts and all that they start, also the daemon that stays (strace).
type Acts struct {
	t    *testing.T
	dir  string   // of the logs of strace
	ends []string // the paths before which a file counts: the project, the home and SE's folders
	logs []*actLog
	Slow Slow // what each start and each open takes longer
}

// Slow makes this machine as slow as one whose virus scanner looks at each start of a program and at each open of a file.
type Slow struct {
	Start, Open time.Duration
	// Plain runs the programs without strace: nothing is slower, and nothing is counted. A run with strace and no delay tells
	// what strace itself costs.
	Plain bool
}

// flags are the flags of strace that make the starts and the opens slower. Each open waits, also one that finds no file, and
// those of the system's own libraries: a start of git has some.
func (s Slow) flags() (out []string) {
	for calls, d := range map[string]time.Duration{"execve": s.Start, "open,openat,openat2,creat": s.Open} {
		if d > 0 {
			out = append(out, "-e", fmt.Sprintf("inject=%s:delay_enter=%d", calls, d.Microseconds()))
		}
	}
	return out
}

// actLog is the log of one program that Acts started, and of its children.
type actLog struct {
	file string
	read int               // the bytes that are counted already
	half map[string]string // by the process: the first part of a call that another one came into
	cwd  map[string]string // by the process
}

// Cost is what an act did.
type Cost struct {
	Starts []string       // the lines of the programs that started
	Opens  map[string]int // by path: a file was opened to read it
	Writes map[string]int // by path: a file was opened to write it
	Stats  map[string]int // by path: the system was asked for a file by its name, and opened nothing
	Lists  map[string]int // by path: a folder was opened
	Others int            // opens of files outside: the libraries of a program, and the system's own files
	Missed int            // opens that found no file, or opened a folder: a scanner has nothing to look at there
}

func newCost() Cost {
	return Cost{Opens: map[string]int{}, Writes: map[string]int{}, Stats: map[string]int{}, Lists: map[string]int{}}
}

func sum(m map[string]int) (n int) {
	for _, k := range m {
		n += k
	}
	return n
}

// Row gives the numbers of the act: the starts, the reads, the writes, and how often the system was asked for a name.
func (c Cost) Row() [4]int {
	return [4]int{len(c.Starts), sum(c.Opens), sum(c.Writes), sum(c.Stats) + sum(c.Lists)}
}

// String names what the act started and touched, the most first.
func (c Cost) String() string {
	return strings.Join(c.Starts, "\n") + "\nreads\n" + most(c.Opens, 25) + "writes\n" + most(c.Writes, 10) + "asks\n" + most(c.Stats, 25) +
		"folders\n" + most(c.Lists, 6) + "\n"
}

// most gives the paths of m with the most counts first, n at most.
func most(m map[string]int, n int) string {
	ps := slices.SortedFunc(maps.Keys(m), func(a, b string) int {
		if m[a] != m[b] {
			return m[b] - m[a]
		}
		return strings.Compare(a, b)
	})
	var b strings.Builder
	for _, p := range ps[:min(n, len(ps))] {
		fmt.Fprintf(&b, "  %5d %s\n", m[p], p)
	}
	if len(ps) > n {
		fmt.Fprintf(&b, "  and %d more paths\n", len(ps)-n)
	}
	return b.String()
}

func (c *Cost) add(o Cost) {
	c.Starts, c.Others, c.Missed = append(c.Starts, o.Starts...), c.Others+o.Others, c.Missed+o.Missed
	for _, p := range [][2]map[string]int{{c.Opens, o.Opens}, {c.Writes, o.Writes}, {c.Stats, o.Stats}, {c.Lists, o.Lists}} {
		for k, n := range p[1] {
			p[0][k] += n
		}
	}
}

// NewActs counts the files below the folders of below. It skips the test where strace is not installed.
func NewActs(t *testing.T, below ...string) *Acts {
	t.Helper()
	if _, err := exec.LookPath("strace"); err != nil {
		t.Skip("strace is not installed; remedy: apt install strace")
	}
	return &Acts{t: t, dir: t.TempDir(), ends: below}
}

const actCalls = "execve,open,openat,openat2,creat,stat,lstat,newfstatat,statx,access,faccessat,faccessat2,readlink,readlinkat,chdir,fchdir"

// Run runs the program name in the folder dir until it ends. What it starts and leaves is followed on. The output is both streams.
func (a *Acts) Run(dir string, env []string, in, name string, args ...string) (out string, ok bool) {
	a.t.Helper()
	l := &actLog{file: filepath.Join(a.dir, fmt.Sprintf("%04d.log", len(a.logs))), half: map[string]string{}, cwd: map[string]string{}}
	said, err := os.Create(l.file + ".out")
	if err != nil {
		a.t.Fatal(err)
	}
	defer said.Close()
	if a.Slow.Plain {
		c := exec.Command(name, args...)
		c.Dir, c.Env, c.Stdin, c.Stdout, c.Stderr = dir, env, strings.NewReader(in), said, said
		err := c.Run()
		text, _ := os.ReadFile(said.Name())
		return string(text), err == nil
	}
	flags := append([]string{"-f", "--seccomp-bpf", "-q", "-y", "-s", "60", "-e", "trace=" + actCalls, "-e", "signal=none", "-o", l.file}, a.Slow.flags()...)
	if a.Slow != (Slow{}) {
		flags = append(flags, "-ttt")
	}
	c := exec.Command("strace", append(append(flags, name), args...)...)
	c.Dir, c.Env, c.Stdin, c.Stdout, c.Stderr = dir, env, strings.NewReader(in), said, said
	if err := c.Start(); err != nil {
		a.t.Fatal(err)
	}
	over := make(chan struct{}) // strace ends when the program and all that it left have ended
	go func() { _ = c.Wait(); close(over) }()
	a.logs = append(a.logs, l)
	limit := 2 * time.Minute
	if a.Slow != (Slow{}) {
		limit = 20 * time.Minute
	}
	for end := time.Now().Add(limit); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		b, _ := os.ReadFile(l.file)
		first, _, _ := bytes.Cut(b, []byte(" "))
		// the process number stands in a column of a fixed width
		if m := regexp.MustCompile(`(?m)^` + string(first) + ` +(?:\d+\.\d+ )?\+\+\+ (exited with 0 )?`).FindSubmatch(b); len(first) > 0 && m != nil {
			text, _ := os.ReadFile(l.file + ".out")
			return string(text), len(m[1]) > 0
		}
	}
	b, _ := os.ReadFile(l.file)
	first, _, _ := bytes.Cut(b, []byte(" "))
	if pid, err := strconv.Atoi(string(first)); err == nil {
		_ = syscall.Kill(pid, syscall.SIGQUIT) // a program of Go says where it waits
		time.Sleep(time.Second)
	}
	text, _ := os.ReadFile(l.file + ".out")
	ended := false
	select {
	case <-over:
		ended = true
	default:
	}
	a.t.Fatalf("%s %v did not end in its time; strace ended: %v; its last calls:\n%s\nit says:\n%s", name, args, ended, b[max(0, len(b)-1500):], text)
	return "", false
}

// Keep copies the logs into the folder dir: each call with its time, when Slow is set.
func (a *Acts) Keep(dir string) {
	for _, l := range a.logs {
		b, _ := os.ReadFile(l.file)
		_ = os.WriteFile(filepath.Join(dir, filepath.Base(l.file)), b, 0o600)
	}
}

// Quiet waits until no program started and no file was opened for rest, 10 s at most.
func (a *Acts) Quiet(rest time.Duration) {
	at := map[*actLog]int64{}
	still, end := time.Now(), time.Now().Add(10*time.Second)
	if a.Slow != (Slow{}) {
		end = end.Add(2 * time.Minute)
	}
	for first := true; time.Since(still) < rest && time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		for _, l := range a.logs {
			f, err := os.Open(l.file)
			if err != nil {
				continue
			}
			b, _ := io.ReadAll(io.NewSectionReader(f, at[l], 1<<30))
			_ = f.Close()
			at[l] += int64(len(b))
			if !first && busy.Match(b) {
				still = time.Now()
			}
		}
		first = false
	}
}

// busy finds a start and an open of a file that is there. The questions of an idle daemon are none.
var busy = regexp.MustCompile(`execve\(|open(?:at)?\([^"]*"/(?:[^p]|p[^r])[^\n]*\) = \d`)

// Take gives the cost since the last Take.
func (a *Acts) Take() Cost {
	all := newCost()
	for _, l := range a.logs {
		b, _ := os.ReadFile(l.file)
		end := bytes.LastIndexByte(b, '\n') + 1
		if end > l.read {
			all.add(a.parse(l, string(b[l.read:end])))
			l.read = end
		}
	}
	return all
}

var (
	actLine = regexp.MustCompile(`^(\d+) +(?:\d+\.\d+ )?(.*)$`)
	actPath = regexp.MustCompile(`"((?:[^"\\]|\\.)*)"`)
	actAt   = regexp.MustCompile(`^(?:AT_FDCWD|\d+)(?:<([^>]*)>)?, `)
)

func (a *Acts) parse(l *actLog, text string) Cost {
	c := newCost()
	for line := range strings.Lines(text) {
		m := actLine.FindStringSubmatch(strings.TrimRight(line, "\n"))
		if m == nil {
			continue
		}
		pid, call := m[1], m[2]
		if s, cut := strings.CutSuffix(call, " <unfinished ...>"); cut {
			l.half[pid] = s
			continue
		}
		if s, resumed := strings.CutPrefix(call, "<... "); resumed {
			_, rest, _ := strings.Cut(s, "resumed>")
			call = l.half[pid] + rest
			delete(l.half, pid)
		}
		name, rest, ok := strings.Cut(call, "(")
		if !ok {
			continue
		}
		at := strings.LastIndex(rest, " = ")
		if at < 0 {
			continue
		}
		failed := strings.HasPrefix(rest[at+3:], "-1") || strings.HasPrefix(rest[at+3:], "?")
		p := actPath.FindStringSubmatch(rest)
		if p == nil {
			continue
		}
		file := p[1]
		if d := actAt.FindStringSubmatch(rest); d != nil {
			if strings.HasPrefix(rest, "AT_FDCWD") && d[1] != "" {
				l.cwd[pid] = d[1]
			}
			if file == "" { // the open file itself
				continue
			}
			if !filepath.IsAbs(file) && d[1] != "" {
				file = filepath.Join(d[1], file)
			}
		}
		if !filepath.IsAbs(file) {
			file = filepath.Join(l.cwd[pid], file)
		}
		switch {
		case name == "execve":
			if !failed {
				args, _, _ := strings.Cut(rest, ", 0x")
				c.Starts = append(c.Starts, args)
			}
		case name == "chdir" || name == "fchdir":
		case strings.HasPrefix(name, "open") || name == "creat":
			switch {
			case failed || strings.Contains(rest, "O_DIRECTORY") || strings.Contains(rest, "O_PATH") || folder(file):
				c.Missed++
			case !a.inside(file):
				c.Others++
			}
			switch {
			case failed:
				a.count(c.Stats, file)
			case strings.Contains(rest, "O_DIRECTORY") || strings.Contains(rest, "O_PATH") || folder(file):
				a.count(c.Lists, file)
			case guards(file):
				a.count(c.Stats, file)
			case strings.Contains(rest, "O_WRONLY") || strings.Contains(rest, "O_RDWR"):
				a.count(c.Writes, file)
			default:
				a.count(c.Opens, file)
			}
		default:
			a.count(c.Stats, file)
		}
	}
	return c
}

// folder says whether p is a folder: Go opens one with no word that it is one, and a virus scanner looks at files only.
func folder(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

// inside says whether the file at p is below one of the folders of Acts.
func (a *Acts) inside(p string) bool {
	return slices.ContainsFunc(a.ends, func(e string) bool { return p == e || strings.HasPrefix(p, e+string(filepath.Separator)) })
}

// count counts the file at p when it is below one of the folders of Acts.
func (a *Acts) count(m map[string]int, p string) {
	p = filepath.Clean(p)
	for _, e := range a.ends {
		if rel, in := strings.CutPrefix(p, e); in && (rel == "" || rel[0] == filepath.Separator) {
			m[filepath.Base(e)+rel]++
			return
		}
	}
}
