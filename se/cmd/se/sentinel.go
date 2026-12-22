package main

import (
	"se/internal/app"
	"se/internal/guard"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/io/vcs"
)

// sentinel is the part of the daemon that makes the sentinel (PS3.1) the responder of guard/check in each workspace
// the daemon opens (PS3.7). The program hands it to hub.Serve before the local door; the hub names neither
// (DEC-U88). When MOD1's resolver starts the process module, that module starts the sentinel and this part goes.
func sentinel(env map[string]string) hub.Part {
	return func(h hub.Host) (func(), error) {
		h.Each(func(top string, b sio.Hub) func() { return startSentinel(env, top, b) })
		return func() {}, nil
	}
}

// startSentinel starts the sentinel on the bus h of the workspace at top, as the module of the wiring, and
// gives its stop. A sentinel that cannot start leaves guard/check with no responder: each call passes and is
// counted (DEC-U84).
func startSentinel(env map[string]string, top string, h sio.Hub) func() {
	p, err := h.Port(guard.Instance)
	if err != nil {
		return func() {}
	}
	x := sio.IO{Files: disk(env, top), Harness: harness.NewReal(top, env), Env: env}
	e, err := app.Sentinel(p, func(cwd string) (sio.IO, func()) {
		g := &vcs.Real{Dir: top} // it keeps a git process for its reads, so each call has its own and closes it
		y := x
		y.VCS, y.Dir = g, cwd
		return y, func() { _ = g.Close() }
	})
	if err != nil {
		return func() {}
	}
	stop, err := e.Serve()
	if err != nil {
		return func() {}
	}
	return stop
}
