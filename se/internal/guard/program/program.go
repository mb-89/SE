// Package program is the program of the guard (MOD2): it judges each tool call and does nothing else. The program se-guard is this
// package; a copy of SE that has no se-guard beside se runs it as se modules.
package program

import (
	"se/internal/agent/door"
	"se/internal/hub/revive"
	"se/internal/io/localdoor"
	"se/internal/io/programs"
	"se/internal/module"
	"se/internal/module/world"
	"se/internal/process/sentinel"
	"se/internal/vc"
)

// Main runs the parts names until the hub ends, and gives the exit code. se is the path of the program se, which can start a hub again.
func Main(names []string, se string) int {
	return module.MainHost(Parts(&localdoor.Socket{File: programs.Process{}.Door()}), names, revive.Hub(se))
}

// Parts gives the part of each module that has one in the guard (module.yaml guard: true). socket is that of the local door, which the
// hub holds.
func Parts(socket *localdoor.Socket) map[string]module.Part {
	return world.KeptParts(world.Memory(world.Environ()), "guard-"+world.MemoryFile, map[string]module.Part{"process": sentinel.Judge,
		"agent": door.Door(door.Judge{Foreign: sentinel.Foreign, Mark: vc.Mark}, socket)})
}
