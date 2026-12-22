package log

import (
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/logfile"
	"se/internal/io/osdoor"
	"se/internal/io/statedir"
	"se/internal/module"
)

// Run is the part of the Log module (MOD1.9.2 H2, LN1.6): in each SE workspace the hub opens, it answers notes/local
// on the notes folder of the workspace's state folder, so Learn can keep, list and return the local notes live.
func Run(h module.Host) (func(), error) {
	h.Each(Starter(func(top string) (NoteStore, bool) {
		if !isProject(top) {
			return nil, false
		}
		dir, err := logfile.NotesDir(osdoor.Real{}, hub.Workspace(top))
		if err != nil {
			return nil, false
		}
		s, err := statedir.Open(dir, top)
		if err != nil {
			return nil, false
		}
		return s, true
	}))
	return func() {}, nil
}

// Starter gives the starter of the notes store: in the workspace at top, where open gives a store, it answers
// notes/local on the store until its stop. Where open gives none (a foreign workspace), it starts nothing.
func Starter(open func(top string) (NoteStore, bool)) func(string, sio.Hub) func() {
	return func(top string, h sio.Hub) func() {
		store, ok := open(top)
		if !ok {
			return func() {}
		}
		p, err := h.Port(ModuleName)
		if err != nil {
			return func() {}
		}
		stop, err := NewNotes(store).Serve(p)
		if err != nil {
			return func() {}
		}
		return stop
	}
}

// isProject says whether top holds an SE project: se.yaml at its top (C13).
func isProject(top string) bool {
	_, err := files.Real{Root: top, Clock: clock.Real{}}.Read("se.yaml")
	return err == nil
}
