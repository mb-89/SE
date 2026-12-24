// Package atwork is the sign of life of a process: whether it works in a project now. The doors give it, for all work of SE that takes
// long goes through one: a program that runs, a file that is read. The hub asks for it before it ends a part that is late, for
// slow is not dead: who ends work that goes on begins it again from nothing, and it is as slow the next time.
package atwork

import (
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
)

// Work is what a process does in each project now; files.Memory holds the one of its process. It is safe at the same time. nil: nobody notes it.
type Work struct{ places sync.Map } // *place by the folder

// place is the work in one folder.
type place struct {
	programs atomic.Int64              // that run now
	last     atomic.Pointer[time.Time] // when a file was read or a program ended
}

func (w *Work) at(folder string) *place {
	key := filepath.ToSlash(folder)
	if p, ok := w.places.Load(key); ok {
		return p.(*place)
	}
	p, _ := w.places.LoadOrStore(key, &place{})
	return p.(*place)
}

func (p *place) mark() { now := time.Now(); p.last.Store(&now) }

// Program notes a program that works in the folder, until ended. One that never ends holds its part for as long as the hub lets a slow
// part work.
func (w *Work) Program(folder string) (ended func()) {
	if w == nil {
		return func() {}
	}
	p := w.at(folder)
	p.programs.Add(1)
	return sync.OnceFunc(func() { p.mark(); p.programs.Add(-1) })
}

// Mark notes that a file of the project in the folder was read.
func (w *Work) Mark(folder string) {
	if w != nil {
		w.at(folder).mark()
	}
}

// In says whether the process works in the folder: a program of it runs there, or it read a file there within the time.
func (w *Work) In(folder string, within time.Duration) bool {
	if w == nil {
		return false
	}
	p, ok := w.places.Load(filepath.ToSlash(folder))
	if !ok {
		return false
	}
	last := p.(*place).last.Load()
	return p.(*place).programs.Load() > 0 || last != nil && time.Since(*last) < within
}
