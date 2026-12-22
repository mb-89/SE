package log

import (
	sio "se/internal/io"
	"se/internal/io/logfile"
	"se/internal/io/osdoor"
	"se/internal/io/statedir"
	"se/internal/module"
)

// Part gives the part of the Log module (LN1.6): the notes store of each workspace, whose name workspace gives by its
// top folder. log/append and log/read wait: the operation log (.se/op.log) does their job today, and SE keeps no
// second log.
func Part(workspace func(top string) string) module.Part {
	return func(h module.Host) (func(), error) {
		h.Each(func(top string, hb sio.Hub) func() { return Start(top, workspace(top), hb) })
		return func() {}, nil
	}
}

// Start answers notes/local on h with the notes of workspace, whose folder is top, in the user's state folder. It gives the
// stop. Where the folder does not open, each ask is refused with the cause.
func Start(top, workspace string, h sio.Hub) func() {
	p, err := h.Port(ModuleName)
	if err != nil {
		return func() {}
	}
	stop, err := NewNotes(open(top, workspace)).Serve(p)
	if err != nil {
		return func() {}
	}
	return stop
}

// open gives the door of the notes of the workspace at top: <state>/se/<workspace>/notes, outside the repository.
func open(top, workspace string) NoteStore {
	dir, err := logfile.NotesDir(osdoor.Real{}, workspace)
	if err == nil {
		var s *statedir.Real
		if s, err = statedir.Open(dir, top); err == nil {
			return s
		}
	}
	return shut{err}
}

// shut is a store whose folder does not open: each call gives why.
type shut struct{ err error }

func (s shut) Read(string) ([]byte, error) { return nil, s.err }
func (s shut) Write(string, []byte) error  { return s.err }
func (s shut) Delete(string) error         { return s.err }
func (s shut) List() ([]string, error)     { return nil, s.err }
