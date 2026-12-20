package notes

// This file is the start of Learn after an idle stop (LN1.6, DEC-U73). The hub keeps no value over an idle stop, so
// nothing holds notes/open when Learn starts again. Restore rebuilds it from the two places that keep the notes: the
// local store (notes/local, op list) and the notes artifact's mirror (notes/artifact, op refresh; the binding writes
// notes/mirror as it reads). It merges both by note ID.

import (
	"sync"
	"time"

	sio "se/internal/io"
	"se/internal/msg"
)

// Adopter is a store that takes over notes it finds kept locally, so that it moves them to the artifact later.
type Adopter interface {
	Adopt(id, session string)
}

// Restore rebuilds notes/open and goes on following notes/mirror until stop. It lists the local store, watches the
// mirror, asks for a refresh of the mirror, and writes notes/open from what it has. Local notes show at once; the
// artifact's come when the agent's next tool call fills the mirror. A refusal of the list or the refresh leaves
// that source empty: the notes Learn can reach are open, and N shows them as they are.
func (l *Learn) Restore() (stop func(), err error) {
	found, _ := l.listLocal()
	return l.finish(found)
}

// RestoreWhenReady is Restore for a daemon part: the Log element's store may start after Learn, so a refused list
// is asked again every `every`, up to `tries` times, until done is closed. It gives at once; stop ends it.
func (l *Learn) RestoreWhenReady(tries int, every time.Duration, sleep func(time.Duration)) (stop func()) {
	done := make(chan struct{})
	var once sync.Once
	var stopWatch func()
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; ; i++ {
			found, err := l.listLocal()
			if err == nil || i+1 >= tries {
				select {
				case <-done:
					return
				default:
				}
				if st, err := l.finish(found); err == nil {
					stopWatch = st
				}
				return
			}
			sleep(every)
			select {
			case <-done:
				return
			default:
			}
		}
	}()
	return func() {
		once.Do(func() { close(done) })
		wg.Wait()
		if stopWatch != nil {
			stopWatch()
		}
	}
}

// listLocal asks notes/local for the kept notes: their ids and sessions.
func (l *Learn) listLocal() ([]*msg.Note, error) {
	a, err := l.port.Call(LocalName, &msg.Note{Op: "list"})
	if err != nil {
		return nil, err
	}
	var found []*msg.Note
	for _, m := range a {
		if n, ok := m.(*msg.Note); ok && n.ID != "" {
			found = append(found, n)
		}
	}
	return found, nil
}

// finish merges the local notes found into notes/open, follows the mirror and asks for its refresh.
func (l *Learn) finish(found []*msg.Note) (stop func(), err error) {
	l.mu.Lock()
	for _, n := range found {
		if _, ok := l.open[n.ID]; !ok {
			l.open[n.ID] = &msg.Note{ID: n.ID, Session: n.Session}
		}
		if ad, ok := l.store.(Adopter); ok {
			ad.Adopt(n.ID, n.Session)
		}
	}
	err = l.write()
	l.mu.Unlock()
	if err != nil {
		return nil, err
	}
	stop, err = l.port.Watch(MirrorName, l.onMirror)
	if err != nil {
		return nil, err
	}
	// The binding may refuse (no artifact tools here): the local notes stay open, and that is all there is to see.
	_, _ = l.port.Call(ArtifactName, &msg.Note{Op: "refresh"})
	return stop, nil
}

// onMirror takes the mirror's notes as the artifact's side of notes/open: a note that left the mirror leaves
// notes/open, unless it is kept here.
func (l *Learn) onMirror(v sio.Value) {
	if !v.Provided {
		return
	}
	mirror := map[string]*msg.Note{}
	for _, m := range v.Messages {
		if n, ok := m.(*msg.Note); ok && n.ID != "" {
			mirror[n.ID] = &msg.Note{ID: n.ID, Session: n.Session, Step: n.Step, Path: n.Path}
		}
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.mirror = mirror
	_ = l.write()
}
