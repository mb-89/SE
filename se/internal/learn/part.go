package learn

import (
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
// workspace, it serves Learn's notes/add and restores notes/open until its stop. A foreign workspace gets nothing.
func Starter(project func(top string) bool) func(string, sio.Hub) func() {
	return func(top string, h sio.Hub) func() {
		if !project(top) {
			return func() {}
		}
		p, err := h.Port(ModuleName)
		if err != nil {
			return func() {}
		}
		// A value the hub still holds (the part restarted while the hub ran) is the saved notes/open.
		var saved []msg.Message
		if v, err := p.Read(notes.OpenName); err == nil && v.Provided {
			saved = v.Messages
		}
		l := notes.New(p, saved)
		stopServe, err := l.Serve()
		if err != nil {
			return func() {}
		}
		// The Log element's store may start after this part: a refused list is asked again for a while.
		stopRestore := l.RestoreWhenReady(restoreTries, restoreEvery, clock.Real{}.Sleep)
		return func() { stopRestore(); stopServe() }
	}
}

// isProject says whether top holds an SE project: se.yaml at its top (C13).
func isProject(top string) bool {
	_, err := files.Real{Root: top, Clock: clock.Real{}}.Read("se.yaml")
	return err == nil
}
