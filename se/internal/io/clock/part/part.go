// Package part is the part of the clock module (MOD1.16). It is a package of its own: the module host uses the clock, and the clock knows no host.
package part

import (
	"se/internal/io/clock"
	sio "se/internal/io/port"
)

// Run is the part of the clock module (MOD1.16): it writes clock/minute in each workspace that each hands out (host.Host.Each). The
// writers stop with their workspaces.
func Run(each func(start func(top string, h sio.Hub) (stop func()))) { each(Minutes(clock.Real{})) }

// Minutes gives the starter of the clock part: clock/minute on the bus of each workspace, on the clock c (CL1),
// until its stop. It is the one writer of clock/minute in a running SE.
func Minutes(c sio.Clock) func(top string, h sio.Hub) func() {
	return func(_ string, h sio.Hub) func() {
		p, err := h.Port(clock.ModuleName)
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
