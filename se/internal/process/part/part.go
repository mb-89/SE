// Package part is the part of the Process module (MOD1.12): in each workspace the hub opens, the steps of the project. It is a package of its own: the process model is a library of other modules.
package part

import (
	sio "se/internal/io"
	"se/internal/module"
	"se/internal/module/world"
)

// Run is the part of the Process module: it writes steps/resolved (PS1.5) in each workspace.
func Run(h module.Host) (func(), error) {
	h.Each(func(top string, hb sio.Hub) func() {
		g := world.Git(h.Memory, top)
		stop := Steps(world.Disk(h.Memory, h.Env, top), g, hb)
		return func() { stop(); _ = g.Close() }
	})
	return func() {}, nil
}
