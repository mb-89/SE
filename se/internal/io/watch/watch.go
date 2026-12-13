// Package watch is the file watcher door (IT1.2, IT1 D4). Real watches a folder tree with fsnotify and reports each
// path that changes in it, except under .git. Fake is driven by the test. Both pass the same door suite.
package watch

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/fsnotify/fsnotify"

	sio "se/internal/io"
)

// buffer is the room of the channel of changes. A full channel blocks the watcher; fsnotify then reports an
// overflow, which reaches the reader as Lost.
const buffer = 4096

// skip tells whether a path relative to the root is not watched: .git and everything in it.
func skip(rel string) bool {
	return rel == ".git" || strings.HasPrefix(rel, ".git/")
}

// Real is the watcher on the real file system.
type Real struct {
	root string
	w    *fsnotify.Watcher
	out  chan sio.Change
	done chan struct{}
	once sync.Once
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
	w, err := fsnotify.NewBufferedWatcher(buffer)
	if err != nil {
		return nil, fmt.Errorf("watch: %w", err)
	}
	r := &Real{root: abs, w: w, out: make(chan sio.Change, buffer), done: make(chan struct{})}
	if err := r.add(abs, nil); err != nil {
		_ = w.Close()
		return nil, err
	}
	go r.run()
	return r, nil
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
			return filepath.SkipDir
		}
		if d.IsDir() {
			if err := r.w.Add(p); err != nil && p == dir {
				return fmt.Errorf("watch: %w", err)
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
			rel, ok := r.rel(e.Name)
			if !ok || skip(rel) || e.Op == fsnotify.Chmod {
				continue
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

// Changes gives the changes; the channel closes at Close.
func (r *Real) Changes() <-chan sio.Change { return r.out }

// Close stops the watcher.
func (r *Real) Close() error {
	var err error
	r.once.Do(func() {
		close(r.done)
		err = r.w.Close()
	})
	return err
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
