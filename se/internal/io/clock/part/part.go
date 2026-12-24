// Package part is the part of the clock module (MOD1.16). It is a package of its own: the module host uses the clock.
package part

import (
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/module"
	"se/internal/module/modname"
)

// Run is the part of the clock module (MOD1.16): it writes clock/minute in each workspace. The writers stop with their
// workspaces.
func Run(h module.Host) (func(), error) {
	h.Each(Minutes(clock.Real{}))
	return func() {}, nil
}

// Minutes gives the starter of the clock part: clock/minute on the bus of each workspace, on the clock c (CL1),
// until its stop. It is the one writer of clock/minute in a running SE.
func Minutes(c sio.Clock) func(top string, h sio.Hub) func() {
	return func(_ string, h sio.Hub) func() {
		p, err := h.Port(modname.Clock)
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
