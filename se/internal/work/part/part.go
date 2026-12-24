// Package part is the part of the Work module (MOD1.9.2 H2). It is a package of its own: the module is a library of other modules, and
// they need no gate and no real door.
package part

import (
	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/module/host"
	"se/internal/state"
	"se/internal/work"
)

// Run is the part of the Work module: in each workspace it runs the module, with the person's queue that se-flow saved on this machine.
func Run(h host.Host) (func(), error) {
	h.Each(func(top string, hb sio.Hub) func() {
		x := gate.For(work.ModuleName, sio.IO{Env: h.Env, Refused: h.Refused, Files: files.Real{Root: top, Clock: clock.Real{}, Memory: h.Memory}, VCS: &vcs.Real{Dir: top, Memory: h.Memory}})
		m := work.Module{Files: x.Files, Queue: work.SavedQueue(h.Memory, h.Env, top), Merges: &state.Merges{Files: x.Files, Git: x.VCS}}
		return m.Start(top, hb)
	})
	return func() {}, nil
}
