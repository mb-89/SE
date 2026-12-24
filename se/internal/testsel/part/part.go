// Package part is the part of the Checks module (MOD1.9.2 H2). It is a package of its own: the programs door's tests
// use testsel.
package part

import (
	"se/internal/checks"
	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/doorset"
	"se/internal/io/files/filerules"
	"se/internal/io/programs"
	"se/internal/module"
	"se/internal/module/world"
	"se/internal/sentinel/sentinelname"
	"se/internal/testsel"
)

// Run is the part of the Checks module (MOD1.9.2 H2): its background work in each workspace (CK3.3 L1, L2). In
// an SE project it starts the element, which checks each file when it changes and tests the files once they are quiet.
func Run(h module.Host) (func(), error) {
	env := h.Env
	h.Each(Checker(func(top string) (doorset.IO, bool) { return workspaceIO(h.Memory, env, top, h.Refused) }, startChecks))
	return func() {}, nil
}

// Checker gives the starter of the checks part: for the workspace at top, the I/O of io(top), and only where io
// says it is an SE project (C13: SE keeps nothing in a foreign project), it runs start.
func Checker(io func(top string) (doorset.IO, bool), start func(top string, x doorset.IO, h sio.Hub) func()) func(string, sio.Hub) func() {
	return func(top string, h sio.Hub) func() {
		x, ok := io(top)
		if !ok {
			return func() {}
		}
		return start(top, x, h)
	}
}

// workspaceIO gives the I/O modules of the workspace at top that the element needs, and whether it is an SE
// project.
func workspaceIO(mem filerules.Memory, env map[string]string, top string, told func(error)) (doorset.IO, bool) {
	x, ok := world.IO(mem, env, top)
	x.Programs, x.Refused = programs.Real{Dir: top}, told
	x.Calls = doorset.Calls{"E7.io_stale": testsel.IOStaleCall}
	return x, ok
}

// startChecks starts the element on the checks port of the workspace bus h, and with it the owner of the findings
// (checks.Own).
func startChecks(_ string, x doorset.IO, h sio.Hub) func() {
	x.Hub = h
	p, err := h.Port(sentinelname.ModuleName)
	if err != nil {
		return func() {}
	}
	x.Files = filerules.Of(x.Files).Waits(true) // it reads the whole project, in the background
	x = gate.For(sentinelname.ModuleName, x)
	b := testsel.NewBackground(x)
	var stopOwner func()
	b.Checks = func(on bool) {
		switch {
		case on && stopOwner == nil:
			stopOwner, _ = checks.Own(x, p)
		case !on && stopOwner != nil:
			stopOwner()
			stopOwner = nil
		}
	}
	stop, err := b.Start(p, func(fs []checks.Finding) { _ = checks.Apply(x, fs) })
	if err != nil {
		return func() {}
	}
	return stop
}
