package main

import (
	"os"

	"se/internal/guard"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
)

// sentinel is the part of the daemon that starts the owner of the settings and then the sentinel (PS3.1), the
// responder of guard/check, in each workspace the daemon opens (PS3.7). The program hands it to hub.Serve before the
// local door; the hub names neither (DEC-U88). When MOD1's resolver starts the process module, that module starts the sentinel and this part goes.
func sentinel(env map[string]string) hub.Part {
	return func(h hub.Host) (func(), error) {
		h.Each(func(top string, hb sio.Hub) func() {
			follow, stopSettings := startSettings(disk(env, top), hb, clock.Real{})
			stop := startSentinel(top, hb, follow)
			return func() { stop(); stopSettings() }
		})
		return func() {}, nil
	}
}

// startSentinel starts the sentinel on the bus h of the workspace at top, as the module of the wiring, and
// gives its stop. follow is the owner of the settings, nil for none. A sentinel that cannot start leaves guard/check
// with no responder: each call passes, and its answer says that it was not checked (DEC-U84, PS3.7 S11).
func startSentinel(top string, h sio.Hub, follow func() error) func() {
	p, err := h.Port(guard.Instance)
	if err != nil {
		return func() {}
	}
	e, err := guard.New(p, guard.Instance) // the log session of the element is its instance (LOG1.1)
	if err != nil {
		return func() {}
	}
	// The rule card.direct-write reads the body file of a gh write: in the workspace, or in the temp folder where
	// an agent keeps its drafts (TR1).
	e.WithFiles(files.Real{Root: top, Rules: files.Rules{Temp: os.TempDir()}}).WithSettings(follow)
	stop, err := e.Serve()
	if err != nil {
		return func() {}
	}
	return stop
}
