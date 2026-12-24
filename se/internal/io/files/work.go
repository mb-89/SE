package files

import (
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
)

// Work is the sign of life of a process: what it does in each project now. Memory holds the one of its process. The doors note it, for all
// work of SE that takes long goes through one: a program that runs, a file that is read. The hub asks for it before it ends a part that is late, for
// slow is not dead: who ends work that goes on begins it again from nothing, and it is as slow the next time. It is safe at the same time.
// nil: nobody notes it.
type Work struct{ places sync.Map } // *workplace by the folder

// workplace is the work in one folder.
type workplace struct {
	programs atomic.Int64              // that run now
	last     atomic.Pointer[time.Time] // when a file was read or a program ended
}

func (w *Work) at(folder string) *workplace {
	key := filepath.ToSlash(folder)
	if p, ok := w.places.Load(key); ok {
		return p.(*workplace)
	}
	p, _ := w.places.LoadOrStore(key, &workplace{})
	return p.(*workplace)
}

func (p *workplace) mark() { now := time.Now(); p.last.Store(&now) }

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
	last := p.(*workplace).last.Load()
	return p.(*workplace).programs.Load() > 0 || last != nil && time.Since(*last) < within
}
