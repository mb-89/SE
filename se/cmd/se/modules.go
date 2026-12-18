package main

import (
	agentpart "se/internal/agent/part"
	"se/internal/module"
	processpart "se/internal/process/part"
	"se/internal/sedoc"
	checkspart "se/internal/testsel/part"
	"se/internal/vc"
	"se/internal/work"
)

// hostCommand is the command of the module host: `se modules <module>...` runs the parts of the modules named
// (MOD1.9.2 P2). The hub starts it; it is no tool of the registry.
const hostCommand = "modules"

// hostParts gives the part of each module that has one (module.yaml part: true), by the module's name.
func hostParts() map[string]module.Part {
	return map[string]module.Part{"agent": agentpart.Run, "checks": checkspart.Run, "process": processpart.Run,
		"sedoc": sedoc.Run, "vc": vc.Run, "work": work.Run}
}
