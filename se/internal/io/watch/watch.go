// Package watch is the file watcher door (IT1.2, IT1 D4). Real watches a folder tree and reports each path that changes
// in it, except under .git: with fsnotify, and on Windows with the one watch of a whole tree that the system has. Fake
// is driven by the test. Both pass the same door suite.
package watch

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"

	sio "se/internal/io/port"
)

// buffer is the room of the channel of changes. A full channel blocks the watcher; the system then reports an
// overflow, which reaches the reader as Lost.
const buffer = 4096

// here says whether root still leads to the folder that was was read from.
func here(root string, was os.FileInfo) bool {
	fi, err := os.Stat(root)
	return err == nil && os.SameFile(fi, was)
}

// tree is what the watchers of the systems share: the folder that is watched, and the way to the reader.
type tree struct {
	root string
	was  os.FileInfo // the folder at root when the watch began
	gone atomic.Bool // it went: the system can give its number to the next folder there
	out  chan sio.Change
	done chan struct{}
}

// open sets the tree at root.
func (t *tree) open(root string) error {
	abs, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	fi, err := os.Stat(abs)
	if err != nil || !fi.IsDir() {
		return fmt.Errorf("watch: %s is not a folder", root)
	}
	t.root, t.was, t.out, t.done = abs, fi, make(chan sio.Change, buffer), make(chan struct{})
	return nil
}

func (t *tree) send(c sio.Change) {
	select {
	case t.out <- c:
	case <-t.done:
	}
}

// Changes gives the changes; the channel closes at Close.
func (t *tree) Changes() <-chan sio.Change { return t.out }

// Here says whether the folder is still the one that is watched.
func (t *tree) Here() bool { return !t.gone.Load() && here(t.root, t.was) }

// closed says whether Close was called.
func (t *tree) closed() bool {
	select {
	case <-t.done:
		return true
	default:
		return false
	}
}

// walk calls dir for each folder at and under top, and found, if given, for each file, but for what is not watched. rel is the path from
// the root, "" for the root itself.
func (t *tree) walk(top string, dir func(full, rel string), found func(rel string)) error {
	return filepath.WalkDir(top, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == top {
				return err
			}
			return nil // a folder that went away while the walk ran
		}
		rel, err := filepath.Rel(t.root, p)
		if rel = filepath.ToSlash(rel); err != nil || rel == "." {
			rel = ""
		}
		switch {
		case skip(rel) && d.IsDir():
			return filepath.SkipDir
		case skip(rel): // the .git of a linked worktree is a file: SkipDir would skip the rest of its folder
		case d.IsDir():
			dir(p, rel)
		case found != nil && rel != "":
			found(rel)
		}
		return nil
	})
}

// skip tells whether a path relative to the root is not watched: .git, a folder or a file, and everything in it.
func skip(rel string) bool {
	return rel == ".git" || strings.HasPrefix(rel, ".git/")
}

// Fake is a watcher that reports what the test does. Its Write, Remove and Rename report the paths as Real would.
type Fake struct {
	mu     sync.Mutex
	out    chan sio.Change
	closed bool
	gone   atomic.Bool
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
	if f.closed || f.gone.Load() {
		return os.ErrClosed
	}
	f.out <- sio.Change{Mark: n}
	return nil
}

// Here says whether the folder is still the one that is watched.
func (f *Fake) Here() bool { return !f.gone.Load() }

// Replace puts another folder at the path of the watched one: no change of it comes. The channel closes, unless the system
// told nothing, as for a move of a folder above.
func (f *Fake) Replace(told bool) {
	f.gone.Store(true)
	if told {
		_ = f.Close()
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
