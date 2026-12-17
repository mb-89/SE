package main

import (
	"os"

	"se/internal/agent/bridgehead"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/resolve"
	"se/internal/sedoc"
	"se/std"
)

// documents is the part of the daemon that makes sedoc, the write gate of SE documents, the responder of
// doc/create, doc/patch, doc/get and doc/render in each workspace the daemon opens (SET1.1, D1). The program hands
// it to hub.Serve; the hub names neither (DEC-U88). When MOD1.12 makes sedoc a module program, this part goes.
func documents(env map[string]string) hub.Part {
	return func(h hub.Host) (func(), error) {
		h.Each(func(top string, hb sio.Hub) func() { return startDocuments(env, top, hb) })
		return func() {}, nil
	}
}

// startDocuments starts sedoc on the bus h of the workspace at top and gives its stop.
func startDocuments(env map[string]string, top string, h sio.Hub) func() {
	p, err := h.Port(sedoc.ModuleName)
	if err != nil {
		return func() {}
	}
	home := bridgehead.Home(env)
	owned := resolve.BuiltinTable() // the owned and local paths of the modules (MOD1.5)
	fs := files.Real{Root: top, Rules: files.Rules{Owners: sedoc.Owners(files.Owners(owned.Owners)), Local: owned.Local,
		Temp: os.TempDir(), Install: home + "/.se", Home: home}, Clock: clock.Real{}}
	stop, err := (&sedoc.Service{Files: fs, Clock: clock.Real{}, Std: std.FS}).Serve(p)
	if err != nil {
		return func() {}
	}
	return stop
}
