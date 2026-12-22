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

// startAnswers starts the help, the cockpit's link, the log and the notes on the bus h of the workspace at top, and gives their stop. The
// log lines and the notes are in the person's state folder; without that folder a caller of the log or the notes
// hears that nobody does.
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
	dir, err := logfile.NotesDir(o, ws)
	if err != nil {
		return stop
	}
	store, err := statedir.Open(dir, top)
	if err != nil {
		return stop
	}
	local := log.NewNotes(store)
	kept, err := local.Kept()
	if err != nil {
		return stop
	}
	start(log.ModuleName, local.Serve)
	start(learn.ModuleName, func(p sio.HubPort) (func(), error) {
		return notes.NewWith(p, notes.Local{Port: p}, kept).Serve()
	})
	return stop
}
