package vcs

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
	"se/internal/io/files/owns"
)

// kept is the one `git cat-file --batch-command` process of a Real module (SP10, VC1.1 B7). It answers the object
// reads: a ref to an id, a file at a ref (Show) and the files at a ref (Files). It starts on the first read and is
// restarted once when its pipe breaks. Git has no kept process for the working tree, the refs list or writes: those
// calls start a process each. Ported from the SP10 bench (ch5/i2/spikes/git-in-process/bench/kept.go).
type kept struct {
	mu   sync.Mutex
	cmd  *exec.Cmd
	in   io.WriteCloser
	out  *bufio.Reader
	errs *bytes.Buffer // the process's stderr: "not a git repository" ends it at once
	last time.Time     // the last ask
	idle time.Duration // how long the process stands with no ask; 0: keptIdle
	rest *time.Timer   // ends a process that is idle; nil before the first ask
	at   place         // the repository that the process reads
	seen string        // the history that it shows (Real.seen): the process reads that once
}

// place is what tells a repository from another one made later at the same path: its folder, and its config file as it is
// written; in a linked worktree, its .git file; and the user it belongs to. A person removes a project and starts it again while the daemon runs: the old process would read the old one.
type place struct {
	dir    os.FileInfo
	owner  uint64
	config string
}

func placeOf(dir string) place {
	p := place{}
	p.dir, _ = os.Stat(dir)
	if p.dir != nil {
		p.owner = owner(p.dir)
	}
	fi, err := os.Stat(filepath.Join(dir, ".git", "config"))
	if err != nil { // a linked worktree: .git is a file that names its repository
		fi, err = os.Stat(filepath.Join(dir, ".git"))
	}
	if err == nil {
		p.config = fmt.Sprint(fi.Size(), " ", fi.ModTime().UnixNano())
	}
	return p
}

func (p place) same(q place) bool {
	return p.config == q.config && p.owner == q.owner && (p.dir == nil) == (q.dir == nil) && (p.dir == nil || os.SameFile(p.dir, q.dir))
}

// keptIdle is how long the kept process stands with no ask. It may hold a pack of the repository, and Windows then
// moves or removes no folder above it: a person could not rename the project while SE's daemon runs. A session asks more
// often than this, so it keeps one process.
const keptIdle = time.Minute

// used notes an ask, and lets the process end once no other came for the idle time. The caller holds k.mu.
func (k *kept) used() {
	idle := cmp.Or(k.idle, keptIdle)
	k.last = time.Now()
	if k.rest != nil {
		return // the timer looks at last
	}
	var end func()
	end = func() {
		k.mu.Lock()
		defer k.mu.Unlock()
		if left := idle - time.Since(k.last); left > 0 && k.cmd != nil {
			k.rest = time.AfterFunc(left, end)
			return
		}
		k.rest = nil
		_ = k.stop()
	}
	k.rest = time.AfterFunc(idle, end)
}

// stopWait is how long the kept process may take to end once its input is closed.
const stopWait = 5 * time.Second

// errMissing: the kept process does not have the object asked for.
var errMissing = errors.New("missing")

// start starts the process of r's repository. Git names the repository first: it refuses one of another user, whose
// settings may name programs, and a process that gets its repository by --git-dir does not ask. The process works at the
// root of the volume, which is always there: Windows removes no folder in which a program works.
func (k *kept) start(r *Real) error {
	h, err := r.where()
	if err != nil {
		return err
	}
	c := r.command(nil, []string{"--git-dir=" + h.dir}, "cat-file", "--batch-command")
	c.Dir = filepath.VolumeName(os.TempDir()) + string(filepath.Separator)
	in, err := c.StdinPipe()
	if err != nil {
		return err
	}
	o, err := c.StdoutPipe()
	if err != nil {
		return err
	}
	k.errs = &bytes.Buffer{}
	c.Stderr, c.WaitDelay = k.errs, time.Second
	if err := started(c); err != nil {
		return err
	}
	k.cmd, k.in, k.out = c, in, bufio.NewReaderSize(o, 1<<16)
	return nil
}

// stop closes the process's input and waits for it to end, or ends it. A crash leaves no lock: cat-file takes none (SP10).
func (k *kept) stop() error {
	if k.cmd == nil {
		return nil
	}
	defer within(stopWait, k.cmd)()
	_ = k.in.Close()
	err := k.cmd.Wait()
	k.cmd, k.in, k.out = nil, nil, nil
	var exit *exec.ExitError
	if errors.As(err, &exit) { // a process that was killed or broke: it is gone, which is what stop wants
		err = nil
	}
	return err
}

// ask sends one command and reads its answer: the header, and with "contents" the object. A broken pipe restarts
// the process once and asks again. Where git names no repository, the error is git's. A process that does not answer in
// time is ended, so that the next ask gets a new one.
func (k *kept) ask(r *Real, verb, obj string) (id, typ string, body []byte, err error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	defer k.used()
	if k.cmd != nil && (r.Memory == nil || time.Since(k.last) >= glance) {
		if now, _ := r.seen(); !k.at.same(placeOf(r.Dir)) || now != k.seen {
			_ = k.stop()
		}
	}
	for try := 0; try < 2; try++ {
		if k.cmd == nil {
			k.at = placeOf(r.Dir)
			k.seen, _ = r.seen() // where Git names no repository, the start says so
			if err = k.start(r); err != nil {
				return
			}
		}
		late := within(r.limitOf("cat-file"), k.cmd)
		id, typ, body, err = k.once(verb, obj)
		if late() {
			_ = k.stop()
			return "", "", nil, fmt.Errorf("git cat-file: %w", ErrLate)
		}
		if err == nil || errors.Is(err, errMissing) || errors.Is(err, errAnswer) {
			return
		}
		errs := k.errs
		_ = k.stop() // it waits for the process, so errs holds all it wrote
		if said := strings.TrimSpace(errs.String()); said != "" {
			err = errors.New(said)
		}
	}
	return
}

// errAnswer: the process answered with a line that is not an object header (an ambiguous name, for one).
var errAnswer = errors.New("cat-file answer")

// once is one round trip on the pipe. For info the body is the size.
func (k *kept) once(verb, obj string) (id, typ string, body []byte, err error) {
	if strings.ContainsAny(obj, "\n") {
		return "", "", nil, fmt.Errorf("%w: a name with a line break", errMissing)
	}
	if _, err = fmt.Fprintf(k.in, "%s %s\n", verb, obj); err != nil {
		return
	}
	h, err := k.out.ReadString('\n')
	if err != nil {
		return
	}
	f := strings.Fields(h)
	if len(f) == 2 && f[1] == "missing" || strings.HasSuffix(strings.TrimSpace(h), " missing") {
		return "", "", nil, fmt.Errorf("%w: %s", errMissing, obj)
	}
	if len(f) != 3 {
		return "", "", nil, fmt.Errorf("%w: %s: %s", errAnswer, obj, strings.TrimSpace(h))
	}
	id, typ = f[0], f[1]
	if verb == "info" {
		body = []byte(f[2]) // the size
	}
	if verb == "contents" {
		n, cerr := strconv.Atoi(f[2])
		if cerr != nil {
			return "", "", nil, fmt.Errorf("%w: %s: %s", errAnswer, obj, strings.TrimSpace(h))
		}
		body = make([]byte, n+1) // the object and its line break
		if _, err = io.ReadFull(k.out, body); err != nil {
			return
		}
		body = body[:n]
	}
	return
}

func (r *Real) ask(verb, obj string) (string, string, []byte, error) {
	return r.kept.ask(r, verb, obj)
}

// Close ends the kept process; a later read starts a new one. `se` main closes its module when it stops.
func (r *Real) Close() error {
	r.kept.mu.Lock()
	defer r.kept.mu.Unlock()
	return r.kept.stop()
}

// keptPid is the kept process, 0 when none runs (for the tests).
func (r *Real) keptPid() int {
	r.kept.mu.Lock()
	defer r.kept.mu.Unlock()
	if r.kept.cmd == nil {
		return 0
	}
	return r.kept.cmd.Process.Pid
}

// id gives the commit id that ref names, from Git's own files or else through the kept process.
func (r *Real) id(ref string) (string, error) {
	id, err := r.tip(ref)
	if errors.Is(err, errAsk) {
		id, _, _, err = r.ask("info", ref+"^{commit}")
	}
	return id, err
}

// Show: see sio.VersionControl. A missing ref or path is ErrNotFound. Each command asks what the project file was at the last push,
// so that answer is kept for the next program too: a file of a commit that is named by its ID never changes.
func (r *Real) Show(ref, p string) ([]byte, error) {
	if !isID(ref) || path.Clean(p) != sio.ProjectFile {
		return r.show(ref, p)
	}
	seen, err := r.seen()
	if err != nil {
		return r.show(ref, p)
	}
	said, err := r.remembered(asking([]string{"show", sio.ProjectFile}, ref, seen, nil), func() (string, error) {
		b, err := r.show(ref, p)
		return string(b), err
	})
	if err != nil {
		return nil, err
	}
	return []byte(said), nil
}

func (r *Real) show(ref, p string) ([]byte, error) {
	_, typ, b, err := r.ask("contents", ref+":"+path.Clean(p)) // ./p would be a path from the folder of the process
	switch {
	case errors.Is(err, errMissing):
		return nil, sio.ErrNotFound
	case err != nil:
		return nil, err
	case typ != "blob":
		return nil, fmt.Errorf("%s at %s is a %s, not a file: %w", p, ref, typ, sio.ErrNotFound)
	}
	return b, nil
}

// Files: see sio.VersionControl. It walks the tree of ref, or of a part of it, through the kept process; a submodule is listed as a
// path, as `git ls-tree -r` lists it. The list of the last commit is kept, and for a part of a tree the last list of each
// ref: no process starts for it again.
func (r *Real) Files(ref string) ([]string, error) {
	out, err := r.filesAt(ref)
	return slices.DeleteFunc(out, func(p string) bool {
		return owns.IsLocal(r.Local, p) && !strings.HasSuffix(ref, ":"+p) // a file that the caller names is no secret
	}), err
}

// filesAt is Files with the local paths.
func (r *Real) filesAt(ref string) (out []string, err error) {
	name, below, part := strings.Cut(ref, ":")
	below = path.Clean(below)
	part = part && below != "."
	asked := ""
	if part {
		asked = ref
	}
	if id, no := r.tip(name); no == nil {
		k := r.facts()
		if fs, err, ok := k.filesOf(id, asked, below); ok {
			return fs, err
		}
		defer func() {
			if err == nil || errors.Is(err, sio.ErrNotFound) {
				k.mu.Lock()
				defer k.mu.Unlock()
				k.files[asked] = listed{id, slices.Clone(out), err}
			}
		}()
		name = id
	}
	var walk func(tree, prefix string) error
	walk = func(tree, prefix string) error {
		oid, typ, b, err := r.ask("contents", tree)
		if errors.Is(err, errMissing) {
			return fmt.Errorf("fatal: not a tree object: %s", ref)
		}
		if err != nil {
			return err
		}
		if typ != "tree" {
			return fmt.Errorf("fatal: not a tree object: %s", ref)
		}
		size := len(oid) / 2 // the bytes of an ID in a tree: 20, or 32 in a SHA-256 repository
		for len(b) > 0 {
			sp := bytes.IndexByte(b, ' ')
			nul := bytes.IndexByte(b, 0)
			if sp < 0 || nul < sp || len(b) < nul+1+size {
				return fmt.Errorf("cat-file: a tree entry of %s cannot be read", ref)
			}
			mode, name := string(b[:sp]), string(b[sp+1:nul])
			id := hex.EncodeToString(b[nul+1 : nul+1+size])
			b = b[nul+1+size:]
			if mode == "40000" {
				if err := walk(id, prefix+name+"/"); err != nil {
					return err
				}
				continue
			}
			out = append(out, prefix+name)
		}
		return nil
	}
	tree, prefix := name+"^{tree}", ""
	if part {
		tree, prefix = name+":"+below, below+"/"
		_, typ, _, err := r.ask("info", tree)
		switch {
		case errors.Is(err, errMissing):
			return nil, fmt.Errorf("%s: %w", ref, sio.ErrNotFound)
		case err != nil:
			return nil, err
		case typ == "blob":
			return []string{below}, nil
		}
	}
	err = walk(tree, prefix)
	sort.Strings(out)
	return out, err
}
