package learn

import (
	"sync"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/learn/notes"
	"se/internal/module"
	"se/internal/msg"
)

// How long the part waits for the Log element's store: restoreTries asks, restoreEvery apart.
const (
	restoreTries = 100
	restoreEvery = 100 * time.Millisecond
)

// Run is the part of the Learn module (MOD1.9.2 H2, LN1.6): in each SE workspace the hub opens, it starts the note
// capture, so that notes/add is answered and notes/open is rebuilt from the local store and the notes artifact
// after an idle stop.
func Run(h module.Host) (func(), error) {
	h.Each(Starter(isProject))
	return func() {}, nil
}

// Starter gives the starter of the note capture: in the workspace at top, where project says it is an SE
// workspace, it serves Learn's notes/add and restores notes/open until its stop. In a foreign workspace it refuses each
// note, until se new makes the workspace a project while its sessions stay open: the next note starts the capture.
func Starter(project func(top string) bool) func(string, sio.Hub) func() {
	return func(top string, h sio.Hub) func() {
		p, err := h.Port(ModuleName)
		if err != nil {
			return func() {}
		}
		if project(top) {
			_, stop := capture(p)
			return stop
		}
		var mu sync.Mutex
		var l *notes.Learn
		wait, stop := func() {}, func() {}
		begin := func() {
			mu.Lock()
			defer mu.Unlock()
			if l == nil && project(top) {
				wait()
				l, stop = capture(p)
			}
		}
		mu.Lock() // no note and no change comes in before both are in place
		defer mu.Unlock()
		// The owner of the settings writes when se.yaml comes: the counts of the status bar then know the notes.
		unwatch, err := p.Watch(notes.SettingsName, func(sio.Value) { begin() })
		if err != nil {
			unwatch = func() {}
		}
		wait, err = p.Answer(notes.AddName, func(ask msg.Message) ([]msg.Message, error) {
			if !project(top) {
				return nil, &msg.Refusal{Cause: "this folder is no SE project, so SE keeps no note here",
					Expectation: "a note in an SE project", Remedy: "se new makes the folder an SE project; then send the note again"}
			}
			begin()
			mu.Lock()
			defer mu.Unlock()
			if l == nil {
				return nil, &msg.Refusal{Cause: "the note capture does not start", Expectation: "a place for the note",
					Remedy: "send the note again; if it fails again, run RUNME setup install"}
			}
			return l.Add(ask)
		})
		if err != nil {
			return func() {}
		}
		return func() {
			unwatch()
			mu.Lock()
			defer mu.Unlock()
			wait()
			stop()
		}
	}
}

// capture starts the note capture on p; nil when it cannot.
func capture(p sio.HubPort) (*notes.Learn, func()) {
	// A value the hub still holds (the part restarted while the hub ran) is the saved notes/open.
	var saved []msg.Message
	if v, err := p.Read(notes.OpenName); err == nil && v.Provided {
		saved = v.Messages
	}
	l := notes.New(p, saved)
	stopServe, err := l.Serve()
	if err != nil {
		return nil, func() {}
	}
	// The Log element's store may start after this part: a refused list is asked again for a while.
	stopRestore := l.RestoreWhenReady(restoreTries, restoreEvery, clock.Real{}.Sleep)
	return l, func() { stopRestore(); stopServe() }
}

// isProject says whether top holds an SE project: se.yaml at its top (C13).
func isProject(top string) bool {
	_, err := files.Real{Root: top, Clock: clock.Real{}}.Read("se.yaml")
	return err == nil
}
