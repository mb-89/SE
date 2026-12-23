package main

import (
	"io"
	"slices"

	"se/internal/app"
	"se/internal/cli"
	"se/internal/cli/route"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/module"
	"se/internal/msg"
	"se/internal/settings"
)

// commands is the part of the command line that runs what the program se sends (MOD2): each command on the real modules of the
// caller's folder, with the caller's environment and terminal. It reaches the other modules over the hub.
func commands(h module.Host) (func(), error) {
	runs := &route.Runs{Clock: clock.Real{}, Stays: func(words []string) bool { return slices.Equal(words, []string{"mcp"}) }, Do: func(c route.Call) int {
		var opened []*vcs.Real // the git modules: each keeps a git process for its reads
		defer func() {
			for _, g := range opened {
				_ = g.Close()
			}
		}()
		x := modules(c.Dir, c.Env, &opened, func(top string) sio.Hub {
			return settings.Fresh(&place{open: h.Workspace, top: top}, cli.ModuleName, clock.Real{})
		}, h.Memory)
		return app.Run(c.Words, c.In, c.Out, c.Err, ofCaller(x, c))
	}}
	h.Rest(runs.May)
	h.Each(func(_ string, hb sio.Hub) func() {
		p, err := hb.Port(cli.ModuleName)
		if err != nil {
			return func() {}
		}
		stop, err := runs.Serve(p)
		if err != nil {
			return func() {}
		}
		return stop
	})
	return func() {}, nil
}

// ofCaller gives x with the programs of the call c: the terminal is the caller's, and a program ends with the command.
func ofCaller(x sio.IO, c route.Call) sio.IO {
	p := x.Programs.(programs.Real)
	p.Cut = c.Cut
	x.Programs = callers{p, c}
	at := x.At
	x.At = func(dir string) sio.IO { return ofCaller(at(dir), c) }
	return x
}

// callers are the programs of a call.
type callers struct {
	programs.Real
	c route.Call
}

// Terminal says whether stdin is the terminal of the caller.
func (p callers) Terminal(stdin io.Reader) bool {
	return stdin != nil && stdin == p.c.In && p.c.Terminal
}

// Interactive runs the program in the terminal of the caller, who starts it.
func (p callers) Interactive(name string, args []string, _ io.Reader, _, _ io.Writer) (int, error) {
	return p.c.Program(name, args, p.Dir)
}

// place is the hub of the workspace at top, which opens at the first port.
type place struct {
	open func(top string) (sio.Hub, bool)
	top  string
}

func (p *place) Port(instance string) (sio.HubPort, error) {
	h, ok := p.open(p.top)
	if !ok {
		return nil, msg.Refuse(errid.HubRegister, "the hub does not open the workspace of "+p.top, "the hub opens each folder where se runs",
			"run the command again; if it fails again, run RUNME setup repair")
	}
	return h.Port(instance)
}

func (*place) Close() {}
