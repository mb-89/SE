package app

import (
	"testing"

	sio "se/internal/io"
)

// countHub is a sio.Hub that counts its closes and opens no port.
type countHub struct{ ports, closes int }

func (h *countHub) Port(string) (sio.HubPort, error) { h.ports++; return nil, nil }
func (h *countHub) Close()                           { h.closes++ }

// HUB1.2: Run closes the hub when the command ends, for every kind of command; it opens no port for a command
// that uses no hub.
func TestRunClosesTheHub(t *testing.T) {
	for _, args := range [][]string{{"-h"}, {}, {"no-such-command"}, {"hook", "pre"}, {"cfg", "get", "x"}} {
		x, _ := world(t, true)
		h := &countHub{}
		x.Hub = h
		run(x, "{}", args...)
		if h.closes != 1 || h.ports != 0 {
			t.Errorf("se %v: %d closes and %d ports, want 1 close and no port", args, h.closes, h.ports)
		}
	}
}
