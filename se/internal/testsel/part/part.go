// Package part is the part of the Checks module (MOD1.9.2 H2). It is a package of its own: the programs door's tests
// use testsel.
package part

import (
	"se/internal/checks"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/module"
	"se/internal/module/world"
	"se/internal/testsel"
)

// Run is the part of the Checks module (MOD1.9.2 H2): its background work in each workspace (CK3.3 L1, L2). In
// an SE project it starts the element, which checks each file when it changes and tests the files once they are quiet.
func Run(h module.Host) (func(), error) {
	env := h.Env
	h.Each(Checker(func(top string) (sio.IO, bool) { return workspaceIO(h.Memory, env, top) }, startChecks))
	return func() {}, nil
}

// Checker gives the starter of the checks part: for the workspace at top, the I/O of io(top), and only where io
// says it is an SE project (C13: SE keeps nothing in a foreign project), it runs start.
func Checker(io func(top string) (sio.IO, bool), start func(top string, x sio.IO, h sio.Hub) func()) func(string, sio.Hub) func() {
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
func workspaceIO(mem *files.Memory, env map[string]string, top string) (sio.IO, bool) {
	x, ok := world.IO(mem, env, top)
	x.Programs = programs.Real{Dir: top}
	x.Calls = sio.Calls{"E7.io_stale": testsel.IOStaleCall, "E7.seen": testsel.SeenCall}
	return x, ok
}

// startChecks starts the element on the checks port of the workspace bus h, and with it the owner of the findings
// (checks.Own).
func startChecks(_ string, x sio.IO, h sio.Hub) func() {
	x.Hub = h
	p, err := h.Port(checks.ModuleName)
	if err != nil {
		return func() {}
	}
	x.Files = files.Patient(x.Files) // it reads the whole project, in the background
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
	stopCall := Answer(x, p)
	stop, err := b.Start(p, func(fs []checks.Finding) { _ = checks.Apply(x, fs) })
	if err != nil {
		return stopCall
	}
	return func() { stopCall(); stop() }
}

// Answer answers what the guard asks of a tool call (checks.CallName) in the project of x, and gives the stop.
func Answer(x sio.IO, p sio.HubPort) func() {
	stop, err := p.Answer(checks.CallName, checks.Call(x, byHand{x}))
	if err != nil {
		return func() {}
	}
	return stop
}

// byHand is what se test knows of a run by hand in the project of x.
type byHand struct{ x sio.IO }

func (b byHand) Why(match string) string                { return testsel.ByHand(b.x, match) }
func (b byHand) Line(dir string, words []string) string { return testsel.Instead(b.x, dir, words) }
