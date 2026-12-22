package main

import (
	"se/internal/hub"
	"se/internal/learn"
	"se/internal/log"
	"se/internal/module"
	"se/internal/sedoc"
	"se/internal/testsel/part"
	"se/internal/work"
)

// hostCommand is the command of the module host: `se modules <module>...` runs the parts of the modules named
// (MOD1.9.2 P2). The hub starts it; it is no tool of the registry.
const hostCommand = "modules"

// hostParts gives the part of each module that has one (module.yaml part: true), by the module's name.
func hostParts() map[string]module.Part {
	return map[string]module.Part{"checks": part.Run, "work": work.Run, "sedoc": sedoc.Run,
		"log": log.Part(hub.Workspace), "learn": learn.Run}
}
