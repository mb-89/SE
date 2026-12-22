package log

import (
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/module"
)

// Run is the part of the Log module (MOD1.9.2 H2, LN1.6): in each SE workspace the hub opens, it answers notes/local
// on the notes bucket of the workspace, so Learn can keep, list and return the local notes live. It runs in the hub's
// daemon, not in the module host: the bucket is JetStream's (LOG1.4), and only a daemon's bus gives its connection.
func Run(h module.Host) (func(), error) {
	h.Each(Starter(func(top string, h sio.Hub) (hub.Bucket, bool) {
		c, ok := h.(interface{ Conn() hub.Conn })
		if !ok || !isProject(top) {
			return nil, false
		}
		b, err := OpenNotes(c.Conn(), hub.Workspace(top))
		return b, err == nil
	}))
	return func() {}, nil
}

// Starter gives the starter of the notes store: in the workspace at top, where open gives a bucket, it answers
// notes/local on the bucket until its stop. Where open gives none (a foreign workspace), it starts nothing.
func Starter(open func(top string, h sio.Hub) (hub.Bucket, bool)) func(string, sio.Hub) func() {
	return func(top string, h sio.Hub) func() {
		bucket, ok := open(top, h)
		if !ok {
			return func() {}
		}
		p, err := h.Port(ModuleName)
		if err != nil {
			return func() {}
		}
		stop, err := NewNotes(bucket).Serve(p)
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
