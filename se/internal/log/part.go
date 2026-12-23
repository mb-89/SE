package log

import (
	"sync"

	"se/internal/errid"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/module"
	"se/internal/msg"
)

// Part is the part of the Log module (MOD1.9.2 H2, LN1.6): in each SE workspace the hub opens, it answers notes/local
// on the notes bucket of the workspace, so Learn can keep, list and return the local notes live. It runs in the hub's
// daemon, not in the module host: the bucket is JetStream's (LOG1.4), and only a daemon's bus gives its connection.
//
// open learns how many notes of the workspace at top are kept, at the start and after each change; nil: nobody asks.
// elsewhere is the program that keeps the notes of the person when the records of this one do not last: this one then takes
// no new note. It is the one place for that, for the notes are the only words of a person in the store. "": it takes them.
func Part(open func(top string, n int), elsewhere string) module.Part {
	return func(h module.Host) (func(), error) { return run(h, open, elsewhere) }
}

func run(host module.Host, told func(top string, n int), elsewhere string) (func(), error) {
	host.Each(Starter(told, elsewhere, func(top string, h sio.Hub) (hub.Bucket, bool) {
		c, ok := h.(interface{ Conn() hub.Conn })
		if !ok || !host.IsProject(top) {
			return nil, false
		}
		b, err := OpenNotes(c.Conn(), hub.Workspace(top))
		return b, err == nil
	}))
	host.Each(func(top string, h sio.Hub) func() {
		c, ok := h.(interface{ Conn() hub.Conn })
		if !ok || !host.IsProject(top) {
			return func() {}
		}
		return serveLog(h, c.Conn(), hub.Workspace(top))
	})
	return func() {}, nil
}

// serveLog answers log/append and log/read on h, over the log stream of the workspace (LOG1.4), and gives the stop. A
// stream that does not open leaves them unanswered: the caller of a line is told so.
func serveLog(h sio.Hub, conn hub.Conn, workspace string) func() {
	p, err := h.Port(ModuleName)
	if err != nil {
		return func() {}
	}
	s, err := OpenStream(conn, workspace)
	if err != nil {
		return func() {}
	}
	stop, err := New(s, clock.Real{}).Serve(p)
	if err != nil {
		return func() {}
	}
	return stop
}

// Starter gives the starter of the notes store: in the workspace at top, where open gives a bucket, it answers
// notes/local on the bucket until its stop. Where open gives none (a foreign workspace), it refuses, and asks open again at
// the next ask: se new makes a workspace a project while its sessions stay open.
func Starter(told func(top string, n int), elsewhere string, open func(top string, h sio.Hub) (hub.Bucket, bool)) func(string, sio.Hub) func() {
	return func(top string, h sio.Hub) func() {
		p, err := h.Port(ModuleName)
		if err != nil {
			return func() {}
		}
		var mu sync.Mutex
		var kept *Notes
		store := func() *Notes {
			mu.Lock()
			defer mu.Unlock()
			if kept == nil {
				if b, ok := open(top, h); ok {
					kept = NewNotes(b)
					if told != nil {
						kept.told = func(n int) { told(top, n) }
						kept.count()
					}
				}
			}
			return kept
		}
		store()
		stop, err := p.Answer(NotesName, func(ask msg.Message) ([]msg.Message, error) {
			n := store()
			if n == nil {
				return nil, msg.Refuse(errid.NotesNoProject, "this folder is no SE project, so SE keeps no note here",
					"a note in an SE project", "se new makes the folder an SE project")
			}
			if a, ok := ask.(*msg.Note); ok && a.Op == "keep" && elsewhere != "" {
				return nil, msg.Refuse(errid.NotesElsewhere, "this SE is a build beside the installed one, and its records go with its file",
					"a note is kept by the installed SE", "write the note with "+elsewhere)
			}
			return n.Local(ask)
		})
		if err != nil {
			return func() {}
		}
		return stop
	}
}
