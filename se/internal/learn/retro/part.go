package retro

import (
	"errors"
	"sync"
	"time"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/learn"
	"se/internal/learn/notes"
	"se/internal/module"
	"se/internal/msg"
)

// How the part waits for the Log element's store, which may start later: countTries asks, countEvery apart, and then one
// each countLate, for without the count the status bar has no N.
const (
	countTries = 100
	countEvery = 100 * time.Millisecond
	countLate  = 10 * time.Second
	noteWait   = time.Second // how long a note waits for it: under the wait of a hook
)

// Run is the part of the Learn module (MOD1.9.2 H2, LN1.6): in each SE workspace the hub opens, it starts the note
// capture, so that notes/add is answered and notes/open holds what the local store keeps.
func Run(h module.Host) (func(), error) {
	h.Each(Starter(h.IsProject))
	return func() {}, nil
}

// Starter gives the starter of the note capture: in the workspace at top, where project says it is an SE
// workspace, it answers Learn's notes/add and writes notes/open until its stop. In a foreign workspace it refuses each
// note, until se new makes the workspace a project while its sessions stay open.
func Starter(project func(top string) bool) func(string, sio.Hub) func() {
	return func(top string, h sio.Hub) func() {
		p, err := h.Port(learn.ModuleName)
		if err != nil {
			return func() {}
		}
		l := notes.New(p, notes.Listed{Local: notes.Local{Port: p}}, nil)
		done, counts := make(chan struct{}), make(chan struct{}, 1)
		var wg sync.WaitGroup
		wg.Go(func() {
			for {
				select {
				case <-done:
					return
				case <-counts:
					if project(top) {
						countOpen(p, done)
					}
				}
			}
		})
		again := func() {
			select {
			case counts <- struct{}{}:
			default: // a count waits already
			}
		}
		again()
		// The learn.ModuleName of the settings writes when se.yaml comes: the counts of the status bar then know the notes.
		unwatch, err := p.Watch(notes.SettingsName, func(sio.Value) { again() })
		if err != nil {
			unwatch = func() {}
		}
		stop, err := p.Answer(notes.AddName, func(ask msg.Message) ([]msg.Message, error) {
			if !project(top) {
				return nil, msg.Refuse(errid.NotesNoProject, "this folder is no SE project, so SE keeps no note here",
					"a note in an SE project", "se new makes the folder an SE project; then send the note again")
			}
			return add(l, ask)
		})
		if err != nil {
			stop = func() {}
		}
		stopList, err := p.Answer(notes.ListName, func(ask msg.Message) ([]msg.Message, error) { return notes.ListLocal(p, ask) })
		if err != nil {
			stopList = func() {}
		}
		stopDone, err := p.Answer(notes.DoneName, func(ask msg.Message) ([]msg.Message, error) { return notes.Done(p, ask) })
		if err != nil {
			stopDone = func() {}
		}
		return func() {
			unwatch()
			stop()
			stopList()
			stopDone()
			close(done)
			wg.Wait()
		}
	}
}

// add gives the note to l. While the store of this machine starts anew, it asks again for up to noteWait: the same note
// twice is one note.
func add(l *notes.Learn, ask msg.Message) ([]msg.Message, error) {
	c := clock.Real{}
	for end := c.Now().Add(noteWait); ; <-c.After(countEvery) {
		ms, err := l.Add(ask)
		var r *msg.Refusal
		if err == nil || errors.As(err, &r) && r.ID != errid.HubUnanswered || !c.Now().Before(end) {
			return ms, err
		}
	}
}

// countOpen writes notes/open from the store of this machine: what it holds is what is open. It asks until the store
// answers.
func countOpen(p sio.HubPort, done <-chan struct{}) {
	for tries, wait := 1, countEvery; notes.Taken(p, nil) != nil; tries++ {
		if tries > countTries {
			wait = countLate
		}
		select {
		case <-done:
			return
		case <-clock.Real{}.After(wait):
		}
	}
}
