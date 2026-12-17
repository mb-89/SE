package main

import (
	"errors"
	"os"

	"se/internal/checks"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/resolve"
	"se/internal/settings"
	"se/internal/testsel"
)

// background is the part of the daemon that runs the Checks element's background work in each workspace it opens
// (CK3.3 L1, L2): the clock part writes clock/minute, and in an SE project the checks part starts the element, which
// checks and tests the files once they are quiet. The program hands it to hub.Serve; the hub names neither.
func background(env map[string]string) hub.Part {
	return func(h hub.Host) (func(), error) {
		h.Each(minutes(clock.Real{}))
		h.Each(checker(func(top string) (sio.IO, bool) { return workspaceIO(env, top) }, startChecks))
		return func() {}, nil
	}
}

// minutes gives the starter of the clock part: clock/minute on the bus of each workspace, on the clock c (CL1), until
// its stop. It is the one writer of clock/minute in a running SE.
func minutes(c sio.Clock) func(top string, h sio.Hub) func() {
	return func(_ string, h sio.Hub) func() {
		p, err := h.Port("clock")
		if err != nil {
			return func() {}
		}
		w, err := clock.Start(c, p)
		if err != nil {
			return func() {}
		}
		return w.Stop
	}
}

// checker gives the starter of the checks part: for the workspace at top, the I/O of io(top), and only where io says
// it is an SE project (C13: SE keeps nothing in a foreign project), it runs start.
func checker(io func(top string) (sio.IO, bool), start func(top string, x sio.IO, h sio.Hub) func()) func(string, sio.Hub) func() {
	return func(top string, h sio.Hub) func() {
		x, ok := io(top)
		if !ok {
			return func() {}
		}
		return start(top, x, h)
	}
}

// workspaceIO gives the I/O modules of the workspace at top that the element needs, and whether it is an SE project.
func workspaceIO(env map[string]string, top string) (sio.IO, bool) {
	fs := disk(env, top)
	if _, err := fs.Read(settings.ProjectFile); err != nil {
		return sio.IO{}, false
	}
	return sio.IO{Files: fs, VCS: &vcs.Real{Dir: top, Local: resolve.BuiltinTable().Local}, Clock: clock.Real{}, Programs: programs.Real{Dir: top},
		Harness: harness.NewReal(top, env), Env: env, Dir: top}, true
}

// startChecks starts the element on the checks port of the workspace bus h: the checks run as `se check` at a low
// priority in the folder top, and the findings of a run that did not start go to findings/checks.
func startChecks(top string, x sio.IO, h sio.Hub) func() {
	x.Hub = h
	p, err := h.Port("checks")
	if err != nil {
		return func() {}
	}
	b := testsel.NewBackground(x)
	run := programs.Real{Dir: top, Env: os.Environ()}
	b.Check = func(args []string) error {
		err := run.RunSelf(args)
		var exit interface{ ExitCode() int }
		if errors.As(err, &exit) && exit.ExitCode() == 1 { // se check found errors: the run did its work
			return nil
		}
		return err
	}
	stop, err := b.Start(p, func(fs []checks.Finding) { _ = checks.Apply(x, fs) })
	if err != nil {
		return func() {}
	}
	return stop
}
