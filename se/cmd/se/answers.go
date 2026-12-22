package main

import (
	"se/internal/app"
	"se/internal/help"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/logfile"
	"se/internal/io/statedir"
	"se/internal/io/vcs"
	"se/internal/learn"
	"se/internal/learn/notes"
	"se/internal/log"
	"se/internal/msg"
	"se/internal/pages"
	"se/internal/resolve"
)

// answersPart is the part of the daemon that answers help/ask, pages/open, the log and the notes in each workspace it opens.
func answersPart(env map[string]string) hub.Part {
	return func(h hub.Host) (func(), error) {
		h.Each(func(top string, hb sio.Hub) func() { return startAnswers(env, top, hb) })
		return func() {}, nil
	}
}

// startAnswers starts the help, the cockpit's link, the log and the notes on the bus h of the workspace at top, and
// gives their stop. The log lines and the notes are in the person's state folder. A folder that does not open gives no
// log, and a refusal with the cause to each note.
func startAnswers(env map[string]string, top string, h sio.Hub) func() {
	var stops []func()
	stop := func() {
		for _, s := range stops {
			s()
		}
	}
	start := func(name string, serve func(sio.HubPort) (func(), error)) {
		if p, err := h.Port(name); err == nil {
			if s, err := serve(p); err == nil {
				stops = append(stops, s)
			}
		}
	}
	start(help.ModuleName, help.Serve)
	git := &vcs.Real{Dir: top, Local: resolve.BuiltinTable().Local}
	stops = append(stops, func() { _ = git.Close() })
	start(pages.ModuleName, func(p sio.HubPort) (func(), error) { return app.ServeCockpit(p, git) })
	o, ws := envOS{env: env}, hub.Workspace(top)
	if dir, err := logfile.StateDir(o, ws); err == nil {
		if files, err := logfile.Open(dir, top, log.Head); err == nil {
			start(log.ModuleName, log.New(files, clock.Real{}).Serve)
		}
	}
	local, kept, err := openNotes(o, ws, top)
	if err != nil {
		start(learn.ModuleName, func(p sio.HubPort) (func(), error) {
			return p.Answer(notes.AddName, func(msg.Message) ([]msg.Message, error) {
				return nil, &msg.Refusal{Cause: "the note is not kept, because its folder does not open: " + err.Error(),
					Expectation: "a state folder that SE can write",
					Remedy:      "repair the folder and stop the program se hub; the next command starts it again"}
			})
		})
		return stop
	}
	start(log.ModuleName, local.Serve)
	start(learn.ModuleName, func(p sio.HubPort) (func(), error) {
		return notes.NewWith(p, notes.Local{Port: p}, kept).Serve()
	})
	return stop
}

// openNotes opens the local notes of the workspace ws at top, and gives the notes of an earlier run without their text.
func openNotes(o sio.OS, ws, top string) (*log.Notes, []msg.Message, error) {
	dir, err := logfile.NotesDir(o, ws)
	if err != nil {
		return nil, nil, err
	}
	store, err := statedir.Open(dir, top)
	if err != nil {
		return nil, nil, err
	}
	local := log.NewNotes(store)
	kept, err := local.Kept()
	return local, kept, err
}
