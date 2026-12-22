// Package watch is the file watcher door (IT1.2, IT1 D4). Real watches a folder tree with fsnotify and reports each
// path that changes in it, except under .git. Fake is driven by the test. Both pass the same door suite.
package watch

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/fsnotify/fsnotify"

	sio "se/internal/io"
)

// buffer is the room of the channel of changes. A full channel blocks the watcher; fsnotify then reports an
// overflow, which reaches the reader as Lost.
const buffer = 4096

// skip tells whether a path relative to the root is not watched: .git, a folder or a file, and everything in it.
func skip(rel string) bool {
	return rel == ".git" || strings.HasPrefix(rel, ".git/")
}

// Real is the watcher on the real file system.
type Real struct {
	root string
	// marks is a folder of its own in the temp folder. Mark makes a file in it, which the system reports in the one
	// queue with the changes under the root, after those that were made before it (inotify).
	marks string
	// dirs are the watched folders under the root, by their path. Only run reads and changes them after Open.
	dirs map[string]bool
	// blind is set when a folder under the root could not be watched, such as at the system's limit of watches: each
	// mark then comes after a Lost.
	blind error
	out   chan sio.Change
	done  chan struct{}

	mu     sync.Mutex // guards w and closed
	w      *fsnotify.Watcher
	closed bool
}

// Open starts a watcher on every folder under root, except .git. A folder made later is watched at once.
func Open(root string) (*Real, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if fi, err := os.Stat(abs); err != nil || !fi.IsDir() {
		return nil, fmt.Errorf("watch: %s is not a folder", root)
	}
	r := &Real{root: abs, out: make(chan sio.Change, buffer), done: make(chan struct{})}
	if r.marks, err = os.MkdirTemp("", "se-watch-"); err != nil {
		return nil, fmt.Errorf("watch: %w", err)
	}
	if err := r.watch(); err != nil {
		_ = os.RemoveAll(r.marks)
		return nil, err
	}
	go r.run()
	return r, nil
}

// watch starts the system's watch of the marks and of every folder under the root, in place of an earlier one.
func (r *Real) watch() error {
	w, err := fsnotify.NewBufferedWatcher(buffer)
	if err != nil {
		return fmt.Errorf("watch: %w", err)
	}
	r.mu.Lock()
	old := r.w
	if r.closed {
		r.mu.Unlock()
		return errors.Join(os.ErrClosed, w.Close())
	}
	r.w, r.dirs, r.blind = w, map[string]bool{}, nil
	r.mu.Unlock()
	if old != nil {
		_ = old.Close()
	}
	if err := w.Add(r.marks); err != nil {
		return errors.Join(fmt.Errorf("watch: %w", err), w.Close())
	}
	if err := r.add(r.root, nil); err != nil {
		return errors.Join(err, w.Close())
	}
	return nil
}

// rel gives the path of abs relative to the root, with /.
func (r *Real) rel(abs string) (string, bool) {
	p, err := filepath.Rel(r.root, abs)
	if err != nil || p == "." || strings.HasPrefix(p, "..") {
		return "", false
	}
	return filepath.ToSlash(p), true
}

// add watches dir and every folder under it. With found, it reports each file under dir: a file written before its
// new folder was watched.
func (r *Real) add(dir string, found func(string)) error {
	return filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == dir {
				return err
			}
			return nil // a folder that went away while the walk ran
		}
		rel, ok := r.rel(p)
		if ok && skip(rel) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil // the .git of a linked worktree is a file: SkipDir would skip the rest of its folder
		}
		if d.IsDir() {
			err := r.w.Add(p)
			switch {
			case err == nil:
				r.dirs[rel] = true
			case !errors.Is(err, fs.ErrNotExist):
				r.blind = fmt.Errorf("watch: %s: %w", p, err)
			}
			return nil
		}
		if found != nil && ok {
			found(rel)
		}
		return nil
	})
}

func (r *Real) send(c sio.Change) {
	select {
	case r.out <- c:
	case <-r.done:
	}
}

func (r *Real) run() {
	defer close(r.out)
	for {
		select {
		case <-r.done:
			return
		case e, ok := <-r.w.Events:
			if !ok {
				return
			}
			if filepath.Dir(e.Name) == r.marks {
				if e.Has(fsnotify.Create) {
					r.marked(filepath.Base(e.Name))
				}
				continue
			}
			rel, ok := r.rel(e.Name)
			if !ok || skip(rel) || e.Op == fsnotify.Chmod {
				continue
			}
			if r.dirs[rel] && e.Has(fsnotify.Rename) {
				// The system still reports the folders in a moved folder under their old paths: watch again.
				if err := r.watch(); err != nil {
					r.send(sio.Change{Lost: true, Err: err})
					return
				}
				r.send(sio.Change{Lost: true, Err: errors.New("watch: the folder " + rel + " moved")})
				ms, _ := os.ReadDir(r.marks) // the marks whose event went to the old watch
				for _, m := range ms {
					r.marked(m.Name())
				}
				continue
			}
			if e.Has(fsnotify.Remove) {
				delete(r.dirs, rel)
			}
			if e.Has(fsnotify.Create) {
				if fi, err := os.Stat(e.Name); err == nil && fi.IsDir() {
					_ = r.add(e.Name, func(p string) { r.send(sio.Change{Path: p}) })
					continue
				}
			}
			r.send(sio.Change{Path: rel})
		case err, ok := <-r.w.Errors:
			if !ok {
				return
			}
			r.send(sio.Change{Lost: true, Err: err})
		}
	}
}

// marked reports the mark of the file name, and takes the file away.
func (r *Real) marked(name string) {
	n, err := strconv.ParseUint(name, 10, 64)
	if err != nil {
		return
	}
	_ = os.Remove(filepath.Join(r.marks, name))
	if r.blind != nil {
		r.send(sio.Change{Lost: true, Err: r.blind})
	}
	r.send(sio.Change{Mark: n})
}

// Mark makes the file of the mark n; its event becomes the mark.
func (r *Real) Mark(n uint64) error {
	select {
	case <-r.done:
		return os.ErrClosed
	default:
	}
	return os.WriteFile(filepath.Join(r.marks, strconv.FormatUint(n, 10)), nil, 0o600)
}

// Changes gives the changes; the channel closes at Close.
func (r *Real) Changes() <-chan sio.Change { return r.out }

// Close stops the watcher.
func (r *Real) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil
	}
	r.closed = true
	close(r.done)
	return errors.Join(r.w.Close(), os.RemoveAll(r.marks))
}

// Fake is a watcher that reports what the test does. Its Write, Remove and Rename report the paths as Real would.
type Fake struct {
	mu     sync.Mutex
	out    chan sio.Change
	closed bool
}

// NewFake gives a fake watcher.
func NewFake() *Fake { return &Fake{out: make(chan sio.Change, buffer)} }

// Changes gives the changes; the channel closes at Close.
func (f *Fake) Changes() <-chan sio.Change { return f.out }

// Close closes the channel.
func (f *Fake) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.closed {
		f.closed = true
		close(f.out)
	}
	return nil
}

func (f *Fake) send(c sio.Change) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.closed {
		f.out <- c
	}
}

// Mark reports the mark n after the changes so far.
func (f *Fake) Mark(n uint64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return os.ErrClosed
	}
	f.out <- sio.Change{Mark: n}
	return nil
}

// Emit reports the paths as changed, as they are.
func (f *Fake) Emit(paths ...string) {
	for _, p := range paths {
		f.send(sio.Change{Path: p})
	}
}

// Lose reports that events were lost.
func (f *Fake) Lose(err error) {
	if err == nil {
		err = errors.New("events lost")
	}
	f.send(sio.Change{Lost: true, Err: err})
}

// report reports p unless the real watcher would skip it.
func (f *Fake) report(p string) {
	if !skip(p) {
		f.Emit(p)
	}
}

// Write reports a write of p.
func (f *Fake) Write(p string) { f.report(p) }

// Remove reports a remove of p.
func (f *Fake) Remove(p string) { f.report(p) }

// Rename reports both paths of a rename.
func (f *Fake) Rename(from, to string) {
	f.report(from)
	f.report(to)
}
