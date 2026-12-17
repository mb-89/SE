package main

import (
	"se/internal/guard"
	"se/internal/hub"
	sio "se/internal/io"
)

// sentinel is the part of the daemon that makes the sentinel (PS3.1) the responder of guard/check in each workspace
// the daemon opens (PS3.7). The program hands it to hub.Serve before the local door; the hub names neither
// (DEC-U88). When MOD1's resolver starts the process module, that module starts the sentinel and this part goes.
func sentinel() hub.Part {
	return func(h hub.Host) (func(), error) {
		h.Each(startSentinel)
		return func() {}, nil
	}
}

// startSentinel starts the sentinel on the bus h of the workspace at top, as the instance of wiring.yaml, and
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
	stop, err := e.Serve()
	if err != nil {
		return func() {}
	}
	return stop
}
