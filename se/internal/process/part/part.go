// Package part is the part of the Process module (MOD1.12): in each workspace the hub opens, the steps of the project and
// the sentinel, which answers sentinel/check. It is a package of its own: the process model is a library of other modules.
package part

import (
	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/module/host"
	"se/internal/module/world"
	"se/internal/module/world/mygit"
	"se/internal/process"
)

// Run is the part of the Process module: it writes steps/resolved (PS1.5).
func Run(h host.Host) (func(), error) {
	h.Each(func(top string, hb sio.Hub) func() {
		g := mygit.Real(files.Of(files.Of(h.Memory)), top)
		x := gate.For(process.ModuleName, sio.IO{Env: h.Env, Refused: h.Refused, Files: world.Disk(files.Of(files.Of(h.Memory)), h.Env, top), VCS: g})
		steps := Steps(x.Files, x.VCS, hb)
		return func() { steps(); _ = g.Close() }
	})
	return func() {}, nil
}
