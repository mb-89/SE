package items

// This file runs the element for one workspace: the index, its watcher and the answers. The daemon starts it at once
// for an SE project, so that the first ask finds the index warm; a process with no daemon starts it at the first ask.

import (
	"errors"
	"sync"
	"time"

	sio "se/internal/io"
	"se/internal/msg"
)

// KeepOptions are what the element of one workspace needs.
type KeepOptions struct {
	Options
	Clock sio.Clock
	// Source opens the file watcher door. nil, or an error of it: no watcher, and each ask reads what Git says changed.
	Source func() (sio.Watcher, error)
	// Also says of a file that is no Markdown, or is gone, whether items/changed names it too (WatchOptions.Also).
	Also func(p string) bool
	// Local says of a path that SE keeps it on this machine only (WatchOptions.Local).
	Local func(p string) bool
	// Now starts the index at once, not at the first ask.
	Now bool
}

// readyWait is how long an ask waits for the start of the index: under the hub's wait for an answer.
const readyWait = 4 * time.Second

// keeper is the element of one workspace.
type keeper struct {
	o      KeepOptions
	mu     sync.Mutex
	last   *run // the last start; nil before the first
	closed bool
}

// run is one start of the index and what it gave.
type run struct {
	ready chan struct{} // closed once the start ended; the other fields are set then
	s     *Server       // nil when err says why the start failed
	err   error
	stop  func() // nil when err says why the start failed
}

// Keep answers the requests of items on o.Port with an index of the workspace, until stop.
func Keep(o KeepOptions) (stop func(), err error) {
	if o.Port == nil || o.Tree == nil || o.Store == nil || o.Clock == nil {
		return nil, errors.New("items: Keep needs a port, the working tree, a store and a clock")
	}
	k := &keeper{o: o}
	stopAnswers, err := answerAll(o.Port, k.ask)
	if err != nil {
		return nil, err
	}
	if o.Now {
		k.start()
	}
	return func() { stopAnswers(); k.close() }, nil
}

// start gives the running index, or starts it in the background: the first time, and again after a start that failed.
func (k *keeper) start() *run {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.last != nil {
		select {
		case <-k.last.ready:
			if k.last.err == nil {
				return k.last
			}
		default:
			return k.last
		}
	}
	r := &run{ready: make(chan struct{})}
	k.last = r
	if k.closed {
		r.err = errors.New("the element is closed")
		close(r.ready)
		return r
	}
	go func() {
		defer close(r.ready)
		r.err = k.open(r)
	}()
	return r
}

// open builds or loads the index and starts its watcher. The watcher is open before the index reads a file, so that
// no change falls between the two.
func (k *keeper) open(r *run) error {
	var src sio.Watcher
	if k.o.Source != nil {
		src = opened(k.o.Source) // when it does not open, the watcher tries again
	}
	fail := func(err error) error {
		if src != nil {
			_ = src.Close()
		}
		return err
	}
	x, _, err := Start(k.o.Options)
	if err != nil {
		return fail(err)
	}
	w, err := Watch(x, WatchOptions{Port: k.o.Port, Tree: k.o.Tree, Session: k.o.Session, Source: src, Open: k.o.Source, Clock: k.o.Clock,
		Also: k.o.Also, Local: k.o.Local})
	if err != nil {
		return fail(err)
	}
	r.stop = w.Close
	r.s = NewServer(x, k.o.Tree)
	r.s.Fresh = w.Fresh
	r.s.on(k.o.Port)
	return nil
}

// close stops the index: it waits for a start that runs.
func (k *keeper) close() {
	k.mu.Lock()
	k.closed = true
	r := k.last
	k.mu.Unlock()
	if r != nil {
		<-r.ready
		if r.err == nil {
			r.stop()
		}
	}
}

// ask answers one ask once the index is there.
func (k *keeper) ask(ask msg.Message) ([]msg.Message, error) {
	r := k.start()
	select {
	case <-r.ready:
	case <-k.o.Clock.After(readyWait):
		select {
		case <-r.ready: // a clock that a test moved
		default:
			return nil, refuse("SE still reads the project's items for the first time",
				"the item index is there before it is asked", "wait some seconds, then run the command again")
		}
	}
	if r.err != nil {
		return nil, refuse("the item index did not start: "+r.err.Error(), "SE reads the project's items at its start",
			"check the files and Git as the cause says, then run the command again")
	}
	return r.s.Ask(ask)
}
