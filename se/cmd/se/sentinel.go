package main

import (
	"os"

	"se/internal/guard"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/module"
)

// sentinel is the part of the daemon that makes the sentinel (PS3.1) the responder of guard/check in each workspace
// the daemon opens (PS3.7). The program hands it to hub.Serve before the local door; the hub names neither
// (DEC-U88). When MOD1's resolver starts the process module, that module starts the sentinel and this part goes.
func sentinel() module.Part {
	return func(h module.Host) (func(), error) {
		h.Each(startSentinel)
		return func() {}, nil
	}
}

// startSentinel starts the sentinel on the bus h of the workspace at top, as the module of the wiring, and
// gives its stop. A sentinel that cannot start leaves guard/check with no responder: each call passes (DEC-U84).
func startSentinel(top string, h sio.Hub) func() {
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
	e.WithFiles(files.Real{Root: top, Rules: files.Rules{Temp: os.TempDir()}})
	stop, err := e.Serve()
	if err != nil {
		return func() {}
	}
	return stop
}
