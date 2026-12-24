// Package watch is the file watcher door (IT1.2, IT1 D4). Real watches a folder tree and reports each path that changes
// in it, except under .git: with fsnotify, and on Windows with the one watch of a whole tree that the system has. Fake
// is driven by the test. Both pass the same door suite.
package watch

import (
	"errors"
	"os"
	"strings"
	"sync"
	"sync/atomic"

	sio "se/internal/io"
)

// buffer is the room of the channel of changes. A full channel blocks the watcher; the system then reports an
// overflow, which reaches the reader as Lost.
const buffer = 4096

// here says whether root still leads to the folder that was was read from.
func here(root string, was os.FileInfo) bool {
	fi, err := os.Stat(root)
	return err == nil && os.SameFile(fi, was)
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
	blind  error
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
	if f.blind != nil {
		f.out <- sio.Change{Lost: true, Err: f.blind}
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

// Blind makes the watcher follow a part of the tree only because of err, as at the system's limit of watches: each mark then
// comes after a Lost. nil: it follows all again.
func (f *Fake) Blind(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.blind = err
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
