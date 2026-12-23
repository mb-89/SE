package main

import (
	clockpart "se/internal/io/clock/part"
	"se/internal/io/files"
	"se/internal/learn"
	"se/internal/module"
	"se/internal/pages/forms"
	"se/internal/sedoc"
	"se/internal/testsel/part"
	"se/internal/work"
)

// hostCommand is the command of the module host: `se modules <module>...` runs the parts of the modules named
// (MOD1.9.2 P2). The hub starts it; it is no tool of the registry.
const hostCommand = "modules"

// hostParts gives the part of each module that has one (module.yaml part: true), by the module's name.
func hostParts() map[string]module.Part {
	keeps := remembers(files.NewMemory())
	return map[string]module.Part{"checks": keeps(part.Run), "work": keeps(work.Run), "sedoc": keeps(sedoc.Run), "learn": keeps(learn.Run), "pages": keeps(forms.Run), "clock": clockpart.Run,
		"toolfile": keeps(toolFiles())}
}
