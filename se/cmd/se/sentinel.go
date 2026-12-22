package main

import (
	"se/internal/app"
	"se/internal/guard"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
)

// sentinel is the part of the daemon that starts the owner of the settings and then the sentinel (PS3.1), the
// responder of guard/check, in each workspace the daemon opens (PS3.7). The program hands it to hub.Serve before the
// local door; the hub names neither (DEC-U88). When MOD1's resolver starts the process module, that module starts the sentinel and this part goes.
func sentinel(env map[string]string) hub.Part {
	return func(h hub.Host) (func(), error) {
		h.Each(func(top string, hb sio.Hub) func() {
			follow, stopSettings := startSettings(disk(h.Memory, env, top), hb, clock.Real{})
			stop := startSentinel(h.Memory, env, top, hb, follow)
			return func() { stop(); stopSettings() }
		})
		return func() {}, nil
	}
}

// startSentinel starts the sentinel on the bus h of the workspace at top, as the module of the wiring, and
// gives its stop. follow is the owner of the settings, nil for none. A sentinel that cannot start leaves guard/check
// with no responder: each call passes, its answer says that it was not checked, and SE counts it (DEC-U84, PS3.7 S11).
func startSentinel(mem *files.Memory, env map[string]string, top string, h sio.Hub, follow func() error) func() {
	p, err := h.Port(guard.Instance)
	if err != nil {
		return func() {}
	}
	x := sio.IO{Files: disk(mem, env, top), Harness: harness.NewReal(top, env), Env: env}
	g := &vcs.Real{Dir: top} // one for all calls: it knows the repository, and ends its process when nothing is read
	x.VCS = g
	e, err := app.Sentinel(p, func(cwd string) (sio.IO, func()) {
		y := x
		y.Dir = cwd
		return y, func() {}
	})
	if err != nil {
		return func() {}
	}
	stop, err := e.WithSettings(follow).Serve()
	if err != nil {
		return func() {}
	}
	return func() { stop(); _ = g.Close() }
}
