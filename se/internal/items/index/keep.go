package index

// This file runs the element for one workspace: the index, its watcher and the answers. The daemon starts it at once
// for an SE project, so that the first ask finds the index warm; a process with no daemon starts it at the first ask.

import (
	"errors"
	"sync"
	"time"

	"se/internal/errid"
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
	end    chan struct{} // closed with the element
}

// run is one start of the index and what it gave.
type run struct {
	ready chan struct{} // closed once the start ended; the other fields are set then
	s     *Server       // nil when err says why the start failed
	err   error
	w     *Watcher // nil when err says why the start failed
}

// Keep answers the requests of items on o.Port with an index of the workspace, until stop.
func Keep(o KeepOptions) (stop func(), err error) {
	if o.Port == nil || o.Tree == nil || o.Store == nil || o.Clock == nil {
		return nil, errors.New("items: Keep needs a port, the working tree, a store and a clock")
	}
	k := &keeper{o: o, end: make(chan struct{})}
	stopAnswers, err := answerAll(o.Port, k.ask)
	if err != nil {
		return nil, err
	}
	if o.Now {
		go k.first()
	}
	return func() { stopAnswers(); k.close() }, nil
}

// start gives the running index, or starts it in the background: the first time, and again after a start that failed or
// when another folder is at the path of the project.
func (k *keeper) start() *run {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.last != nil {
		select {
		case <-k.last.ready:
			if k.last.err == nil && !k.last.w.moved.Load() {
				return k.last
			}
			if k.last.err == nil {
				go k.last.w.Close()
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
	srv := NewServer(x, k.o.Tree)
	srv.on(k.o.Port)
	w, err := Watch(x, WatchOptions{Port: k.o.Port, Tree: k.o.Tree, Session: k.o.Session, Source: src, Open: k.o.Source, Clock: k.o.Clock,
		Reporter: srv.rep, Also: k.o.Also, Local: k.o.Local, Moved: k.again})
	if err != nil {
		return fail(err)
	}
	srv.Fresh = w.Fresh
	r.w, r.s = w, srv
	return nil
}

// first starts the index with no ask. The part that asks Git can come after this one, so a start that fails is tried again, each time
// after twice the wait. After a minute nobody comes: the next ask starts it.
func (k *keeper) first() {
	for wait := 50 * time.Millisecond; wait < openWait; wait *= 2 {
		r := k.start()
		<-r.ready
		if r.err == nil {
			return
		}
		select {
		case <-k.end:
			return
		case <-k.o.Clock.After(wait):
		}
	}
}

// again starts the index for the folder that is at the path now. It tries until one starts: the folder can be missing yet.
func (k *keeper) again() {
	for {
		r := k.start()
		<-r.ready
		if r.err == nil {
			return
		}
		select {
		case <-k.end:
			return
		case <-k.o.Clock.After(openWait):
		}
	}
}

// close stops the index: it waits for a start that runs.
func (k *keeper) close() {
	k.mu.Lock()
	k.closed = true
	close(k.end)
	r := k.last
	k.mu.Unlock()
	if r != nil {
		<-r.ready
		if r.err == nil {
			r.w.Close()
		}
	}
}

// ask answers one ask once the index is there. An answer from the index of a folder that is gone is none: the next start
// gives it.
func (k *keeper) ask(ask msg.Message) ([]msg.Message, error) {
	out, r, err := k.once(ask)
	if r.w != nil && r.w.moved.Load() {
		out, _, err = k.once(ask)
	}
	return out, err
}

// once answers one ask from the index that runs now, and gives the run. An ask that comes before the part that asks Git waits for it.
func (k *keeper) once(ask msg.Message) ([]msg.Message, *run, error) {
	for end := k.o.Clock.Now().Add(readyWait); ; k.o.Clock.Sleep(50 * time.Millisecond) {
		r := k.start()
		select {
		case <-r.ready:
		case <-k.o.Clock.After(readyWait):
			select {
			case <-r.ready: // a clock that a test moved
			default:
				return nil, &run{}, msg.Refuse(errid.ItemsStarting, "SE still reads the project's items for the first time",
					"the item index is there before it is asked", "wait some seconds, then run the command again")
			}
		}
		if refusedWith(r.err, errid.HubUnanswered) && k.o.Clock.Now().Before(end) {
			continue
		}
		if r.err != nil {
			return nil, &run{}, msg.Refuse(errid.ItemsIndex, "the item index did not start: "+r.err.Error(), "SE reads the project's items at its start",
				"check the files and Git as the cause says, then run the command again")
		}
		out, err := r.s.Ask(ask)
		return out, r, err
	}
}
