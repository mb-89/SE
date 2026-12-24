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

	sio "se/internal/io"
)

// buffer is the room of the channel of changes. A full channel blocks the watcher; the system then reports an
// overflow, which reaches the reader as Lost.
const buffer = 4096

// tree is what the real watcher of each system has: the folder that it follows, and the channel of its changes.
type tree struct {
	root string
	was  os.FileInfo // the folder at root when the watch began
	gone atomic.Bool // it went: the system can give its number to the next folder there
	// dirs are the folders under the root, by their path. Only run reads and changes them after Open.
	dirs map[string]bool
	out  chan sio.Change
	done chan struct{}
}

// treeOf gives the tree of the folder root.
func treeOf(root string) (*tree, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	fi, err := os.Stat(abs)
	if err != nil || !fi.IsDir() {
		return nil, fmt.Errorf("watch: %s is not a folder", root)
	}
	return &tree{root: abs, was: fi, dirs: map[string]bool{}, out: make(chan sio.Change, buffer), done: make(chan struct{})}, nil
}

// Here says whether the folder is still the one that is watched.
func (t *tree) Here() bool {
	fi, err := os.Stat(t.root)
	return err == nil && !t.gone.Load() && os.SameFile(fi, t.was)
}

// Changes gives the changes; the channel closes at Close.
func (t *tree) Changes() <-chan sio.Change { return t.out }

func (t *tree) send(c sio.Change) {
	select {
	case t.out <- c:
	case <-t.done:
	}
}

// walk gives folder dir and each folder in it, by its path on the disk and the one relative to the root, "" for the root itself. With
// found, it reports each file in them: one written before its new folder was watched.
func (t *tree) walk(dir string, folder func(abs, rel string), found bool) error {
	return filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == dir {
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
			folder(p, rel)
		case found && rel != "":
			t.send(sio.Change{Path: rel})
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

// Write reports a write of p, unless the real watcher would skip it.
func (f *Fake) Write(p string) {
	if !skip(p) {
		f.Emit(p)
	}
}

// Remove reports a remove of p.
func (f *Fake) Remove(p string) { f.Write(p) }

// Rename reports both paths of a rename.
func (f *Fake) Rename(from, to string) { f.Write(from); f.Write(to) }
