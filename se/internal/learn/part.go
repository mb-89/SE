package learn

import (
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/learn/notes"
	"se/internal/module"
	"se/internal/msg"
	"se/internal/settings"
)

// Run is the part of the Learn module (LN1.6): it takes the notes of each workspace and counts the open ones. It keeps
// them in the local store alone (se/internal/learn/notes says what waits).
func Run(h module.Host) (func(), error) {
	h.Each(func(top string, hb sio.Hub) func() { return Start(files.Real{Root: top, Clock: clock.Real{}}, hb) })
	return func() {}, nil
}

// Start answers notes/add on h for the project whose files f reaches, and writes notes/open. It gives the stop. In a
// foreign project it refuses each note, for no retro reads it there (C13), and N stays not known.
func Start(f sio.Files, h sio.Hub) func() {
	p, err := h.Port(ModuleName)
	if err != nil {
		return func() {}
	}
	if _, err := f.Read(settings.ProjectFile); err != nil {
		stop, err := p.Answer(notes.AddName, func(msg.Message) ([]msg.Message, error) {
			return nil, &msg.Refusal{Cause: "foreign project: SE keeps no notes here", Expectation: "an SE project, whose retro reads the notes",
				Remedy: "se new makes it an SE project"}
		})
		if err != nil {
			return func() {}
		}
		return stop
	}
	stop, err := notes.NewWith(p, notes.Local{Port: p}, nil).Start(clock.Real{})
	if err != nil {
		return func() {}
	}
	return stop
}
