package tools

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/msg"
	"se/internal/testkit/cost"
)

// copyDir is the folder of the copy, with the drive that a path needs on Windows: with none it names no fixed place, and the
// programs door refuses it.
func copyDir() string { return filepath.VolumeName(os.TempDir()) + "/opt/se" }

// rig is SE's copy in memory: the source of the tools demo and call-listener, a fake go and the fake Programs door.
type rig struct {
	l        Launcher
	files    *files.Fake
	programs *programs.Fake
	mu       sync.Mutex
	builds   []string // the output of each go build
	version  string   // what go env gives as GOVERSION
	broken   string   // a go build fails with this output
	exit     int      // the exit code of every tool
}

func newRig(t *testing.T) *rig {
	t.Helper()
	r := &rig{version: "go1.24.7"}
	r.files = files.NewFake(files.Rules{Owners: files.Owners{Cache: Owner}})
	for _, name := range []string{"demo", "call-listener"} {
		for p, b := range map[string]string{"go.mod": "module " + name + "\n\ngo 1.24\n",
			"main.go": "package main\n\nfunc main() {}\n", "sub/x.go": "package sub\n"} {
			if err := r.files.Seed("tools/"+name+"/"+p, []byte(b)); err != nil {
				t.Fatal(err)
			}
		}
	}
	r.programs = programs.NewFake()
	r.programs.Tools = copyDir() + "/.build/tools"
	r.programs.TeachProgram("go", r.goProgram)
	for _, name := range []string{"demo", "call-listener"} {
		r.programs.TeachTool(name, func(args []string, _ string) sio.Result {
			return sio.Result{Exit: r.exit, Stdout: name + ":" + strings.Join(args, "|")}
		})
	}
	r.l = Launcher{Copy: copyDir(), Files: r.files, Programs: r.programs}
	return r
}

// goProgram is the fake go: go -C <dir> env GOVERSION GOOS GOARCH, and go -C <dir> build ... -o <out> .
func (r *rig) goProgram(args []string, _ string) sio.Result {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(args) < 3 || args[0] != "-C" || !strings.HasPrefix(args[1], copyDir()+"/tools/") {
		return sio.Result{Exit: 2, Stderr: "fake go: unexpected " + strings.Join(args, " ")}
	}
	switch args[2] {
	case "env":
		return sio.Result{Stdout: r.version + "\nlinux\namd64\n"}
	case "build":
		if r.broken != "" {
			return sio.Result{Exit: 1, Stderr: r.broken}
		}
		if i := slices.Index(args, "-o"); i > 0 && i+1 < len(args) {
			r.builds = append(r.builds, args[i+1])
			return sio.Result{}
		}
	}
	return sio.Result{Exit: 2, Stderr: "fake go: unexpected " + strings.Join(args, " ")}
}

func (r *rig) launch(t *testing.T, name string, args ...string) (int, string, string, error) {
	t.Helper()
	var out, errs strings.Builder
	code, err := r.l.Launch(name, args, nil, &out, &errs)
	return code, out.String(), errs.String(), err
}

func (r *rig) counts() (builds, runs int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.builds), len(r.programs.ToolLines)
}

// cached gives the files under the tool cache.
func (r *rig) cached() []string {
	var out []string
	for p := range r.files.Snapshot() {
		if strings.HasPrefix(p, Cache) {
			out = append(out, p)
		}
	}
	return out
}

const buildLine = "se tool: building demo (first call after a change)\n"

// T1 (F62.c, the card's test): the first call builds the tool and runs it; the second runs it with no build.
// serves: F62.c
func TestFirstCallBuildsSecondDoesNot(t *testing.T) {
	r := newRig(t)
	code, out, errs, err := r.launch(t, "demo")
	if b, n := r.counts(); err != nil || code != 0 || out != "demo:" || errs != buildLine || b != 1 || n != 1 {
		t.Fatalf("first call: %d %q %q %v; %d builds, %d runs; want the build line, 1 build, 1 run", code, out, errs, err, b, n)
	}
	code, out, errs, err = r.launch(t, "demo")
	if b, n := r.counts(); err != nil || code != 0 || out != "demo:" || errs != "" || b != 1 || n != 2 {
		t.Fatalf("second call: %d %q %q %v; %d builds, %d runs; want no build line, no build, 1 more run", code, out, errs, err, b, n)
	}
	if r.programs.ToolLines[0] != r.programs.ToolLines[1] || r.builds[0] != strings.Fields(r.programs.ToolLines[0])[0] {
		t.Errorf("runs %q of build %q; want the built program both times", r.programs.ToolLines, r.builds)
	}
}

// T2: a changed file of the tool's source builds once more; the call after that builds nothing.
func TestChangedSourceRebuildsOnce(t *testing.T) {
	r := newRig(t)
	if _, _, _, err := r.launch(t, "demo"); err != nil {
		t.Fatal(err)
	}
	_ = r.files.Seed("tools/demo/sub/x.go", []byte("package sub\n\nconst X = 1\n"))
	for i, want := range []int{2, 2} {
		_, _, errs, err := r.launch(t, "demo")
		if b, _ := r.counts(); err != nil || b != want || (i == 0) != (errs == buildLine) {
			t.Fatalf("call %d after the change: %q %v, %d builds; want %d", i+1, errs, err, b, want)
		}
	}
	if r.builds[0] == r.builds[1] {
		t.Errorf("the changed source built to the same place %q", r.builds[0])
	}
	_ = r.files.Seed("tools/call-listener/main.go", []byte("package main\n\nfunc main() { println() }\n"))
	if _, _, _, err := r.launch(t, "demo"); err != nil || len(r.builds) != 2 {
		t.Errorf("a change of another tool rebuilt demo: %v, %d builds", err, len(r.builds))
	}
}

// The key of a build holds each file's name and content, not only its size: else se tool would go on with the old
// program after an edit that keeps the length, or after a file got another name.
func TestSameSizeChangeRebuilds(t *testing.T) {
	r := newRig(t)
	call := func(what string, builds int) {
		t.Helper()
		if _, _, _, err := r.launch(t, "demo"); err != nil || len(r.builds) != builds {
			t.Errorf("%s: %v, %d builds; want %d", what, err, len(r.builds), builds)
		}
	}
	call("first", 1)
	_ = r.files.Seed("tools/demo/sub/x.go", []byte("package bus\n"))
	call("the same length, another text", 2)
	r.files.Delete("tools/demo/sub/x.go")
	_ = r.files.Seed("tools/demo/sub/y.go", []byte("package bus\n"))
	call("the same text, another name", 3)
}

// T4: arguments with blanks reach the tool unchanged, and its exit code is the launcher's.
func TestArgsAndExitPass(t *testing.T) {
	r := newRig(t)
	r.exit = 4
	code, out, _, err := r.launch(t, "call-listener", "start", "a b", "", "--x=1")
	if err != nil || code != 4 || out != "call-listener:start|a b||--x=1" {
		t.Fatalf("%d %q %v; want the arguments unchanged and exit 4", code, out, err)
	}
}

// refusal gives err as a refusal, or fails t.
func refusal(t *testing.T, err error) *msg.Refusal {
	t.Helper()
	var r *msg.Refusal
	if !errors.As(err, &r) {
		t.Fatalf("%v (%T); want a refusal", err, err)
	}
	if r.Cause == "" || r.Expectation == "" || r.Remedy == "" {
		t.Fatalf("refusal %+v; want cause, expectation and remedy (Q5)", r)
	}
	return r
}

// T5: with no Go, the call is refused with the RUNME remedy, runs nothing and caches nothing.
func TestNoGoRefused(t *testing.T) {
	r := newRig(t)
	r.programs.Missing("go")
	code, _, _, err := r.launch(t, "demo")
	if f := refusal(t, err); !strings.Contains(f.Remedy, "RUNME setup install") || !strings.Contains(f.Cause, "Go") {
		t.Errorf("refusal %+v; want Go named and the remedy RUNME setup install", f)
	}
	if b, n := r.counts(); code != 0 || b != 0 || n != 0 || len(r.cached()) != 0 {
		t.Errorf("%d; %d builds, %d runs, cache %q; want nothing", code, b, n, r.cached())
	}
}

// The refusal says why Go cannot run, in the words of the machine: that it is missing, or what it printed. A person
// repairs the two in different ways.
func TestNoGoSaysWhy(t *testing.T) {
	r := newRig(t)
	r.programs.Missing("go")
	_, _, _, err := r.launch(t, "demo")
	if f := refusal(t, err); !strings.Contains(f.Cause, "side tool demo") || !strings.Contains(f.Cause, "go is not installed") {
		t.Errorf("no go: %q", f.Cause)
	}
	r = newRig(t)
	r.programs.TeachProgram("go", func([]string, string) sio.Result {
		return sio.Result{Exit: 1, Stderr: "\ngo: cannot find GOROOT directory\nmore\n"}
	})
	_, _, _, err = r.launch(t, "demo")
	if f := refusal(t, err); !strings.HasSuffix(f.Cause, "cannot run: go: cannot find GOROOT directory") {
		t.Errorf("a broken go: %q", f.Cause)
	}
	r = newRig(t)
	r.version = "" // go env gives two words, not three
	_, _, _, err = r.launch(t, "demo")
	if f := refusal(t, err); !strings.Contains(f.Cause, "go env gave") || len(r.builds) != 0 {
		t.Errorf("a go env that cannot be read: %q, %d builds", f.Cause, len(r.builds))
	}
}

// T6: a failing build is refused with the first five lines of Go's output; nothing is cached, so the next call
// builds again.
func TestBuildErrorRefused(t *testing.T) {
	r := newRig(t)
	var lines []string
	for i := 1; i <= 8; i++ {
		lines = append(lines, fmt.Sprintf("./main.go:%d:1: error %d", i, i))
	}
	r.broken = strings.Join(lines, "\n") + "\n"
	for call := 1; call <= 2; call++ {
		_, _, errs, err := r.launch(t, "demo")
		f := refusal(t, err)
		text := f.Cause + "\n" + f.Expectation + "\n" + f.Remedy
		if !strings.Contains(text, "error 1") || !strings.Contains(text, "error 5") || strings.Contains(text, "error 6") {
			t.Errorf("call %d: refusal %+v; want lines 1 to 5 of Go's output, not 6", call, f)
		}
		if errs != buildLine || len(r.cached()) != 0 || len(r.programs.ToolLines) != 0 {
			t.Errorf("call %d: %q, cache %q, runs %q; want the build line, nothing cached, nothing run", call, errs,
				r.cached(), r.programs.ToolLines)
		}
	}
	r.broken = ""
	if code, _, _, err := r.launch(t, "demo"); err != nil || code != 0 || len(r.programs.ToolLines) != 1 {
		t.Errorf("after the fix: %d %v; want the tool built and run", code, err)
	}
}

// T7: a tool with no source folder, or a folder with no go.mod (L10), is "not built yet": sio.ErrNotImplemented,
// which the command line gives as exit 3.
func TestNoSourceNotBuiltYet(t *testing.T) {
	r := newRig(t)
	_ = r.files.Seed("tools/board/board.py", []byte("print()\n"))
	for _, name := range []string{"nope", "board"} {
		_, _, _, err := r.launch(t, name)
		if f := refusal(t, err); !errors.Is(err, sio.ErrNotImplemented) || !strings.Contains(f.Cause, "not built yet") ||
			!strings.Contains(f.Expectation, "tools/"+name+"/") {
			t.Errorf("%s: %v; want not built yet, naming tools/%s/", name, err, name)
		}
	}
	if b, n := r.counts(); b != 0 || n != 0 {
		t.Errorf("%d builds, %d runs; want none", b, n)
	}
}

// shared is the fake files module safe for calls at the same time, as the real one is: the fake's Update holds a
// lock, its Read and List do not.
type shared struct {
	sio.Files
	mu sync.RWMutex
}

func (s *shared) Read(p string) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Files.Read(p)
}

func (s *shared) List(dir string) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Files.List(dir)
}

func (s *shared) Update(p, by string, change func([]byte) ([]byte, error)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.Files.Update(p, by, change)
}

// T8: two calls at the same time build once, and both run the program.
func TestTwoCallsBuildOnce(t *testing.T) {
	r := newRig(t)
	r.l.Files = &shared{Files: r.files}
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = r.l.Launch("demo", nil, nil, nil, nil)
		}()
	}
	wg.Wait()
	if b, n := r.counts(); errors.Join(errs...) != nil || b != 1 || n != 2 {
		t.Fatalf("%v; %d builds, %d runs; want 1 build, 2 runs", errs, b, n)
	}
}

// T9 (L4): the program is under <copy>/.build/tools/<name>/<key>/, and the key changes with the Go version.
func TestCacheInsideInstallation(t *testing.T) {
	r := newRig(t)
	if _, _, _, err := r.launch(t, "demo"); err != nil {
		t.Fatal(err)
	}
	r.version = "go1.25.1"
	if _, _, _, err := r.launch(t, "demo"); err != nil {
		t.Fatal(err)
	}
	if len(r.builds) != 2 || r.builds[0] == r.builds[1] {
		t.Fatalf("builds %q; want two builds to two places", r.builds)
	}
	for _, b := range r.builds {
		dir, file := path.Split(b)
		if !strings.HasPrefix(dir, copyDir()+"/.build/tools/demo/") || file != "demo" || strings.Count(dir, "/") != 7 {
			t.Errorf("built to %q; want %s/.build/tools/demo/<key>/demo", b, copyDir())
		}
	}
}

// L3: the copy is the folder above the folder of the se program (bin/ or .build/).
func TestCopyOfProgram(t *testing.T) {
	for exe, want := range map[string]string{"/opt/se/bin/se": "/opt/se", "/home/a/SE/.build/se": "/home/a/SE"} {
		if got := CopyOf(exe); got != want {
			t.Errorf("CopyOf(%q) = %q; want %q", exe, got, want)
		}
	}
}

// T11 (DEC-U38): the launcher's work on a call that builds nothing, without the tool's run, stays within 5 ms on
// the reference machine.
func TestLaunchCost(t *testing.T) {
	r := newRig(t)
	if _, _, _, err := r.launch(t, "demo"); err != nil {
		t.Fatal(err)
	}
	cost.AtMost(t, "second call", 5*time.Millisecond, func() {
		if _, err := r.l.Launch("demo", nil, nil, nil, nil); err != nil {
			panic(err)
		}
	})
}

// linked is a folder of a tool with a link to nothing in it, as Emacs leaves beside a file that it has open: the folder lists the name, and
// it is neither a file nor a folder.
type linked struct{ sio.Files }

func (l linked) List(dir string) ([]string, error) {
	names, err := l.Files.List(dir)
	if strings.TrimSuffix(dir, "/") == "tools/demo/sub" || strings.TrimSuffix(dir, "/") == "tools/demo" {
		names = append([]string{".#main.go"}, names...)
	}
	return names, err
}

// closed is a file of a tool that this user may not read.
type closed struct{ linked }

func (c closed) Read(p string) ([]byte, error) {
	if strings.HasSuffix(p, ".#main.go") {
		return nil, os.ErrPermission
	}
	return c.linked.Read(p)
}

// serves: F62
func TestANameThatIsNoFileStopsNoTool(t *testing.T) {
	for what, over := range map[string]func(sio.Files) sio.Files{
		"a link to nothing":          func(f sio.Files) sio.Files { return linked{f} },
		"a file that cannot be read": func(f sio.Files) sio.Files { return closed{linked{f}} },
	} {
		r := newRig(t)
		r.l.Files = over(r.files)
		if code, out, _, err := r.launch(t, "demo", "a"); code != 0 || out != "demo:a" || err != nil {
			t.Errorf("%s: %d %q %v; want the tool to run", what, code, out, err)
		}
	}
}

// deaf is a folder that does not list, for a cause of its own.
type deaf struct{ sio.Files }

var errDisk = errors.New("the disk does not answer")

func (d deaf) List(dir string) ([]string, error) {
	if strings.TrimSuffix(dir, "/") == "tools/demo/sub" {
		return nil, errDisk
	}
	return d.Files.List(dir)
}

// serves: F62
func TestAFolderThatDoesNotListKeepsItsCause(t *testing.T) {
	r := newRig(t)
	r.l.Files = deaf{r.files}
	if _, _, _, err := r.launch(t, "demo"); !errors.Is(err, errDisk) {
		t.Errorf("%v; want the cause %v", err, errDisk)
	}
}
