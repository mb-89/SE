package main

import (
	"time"

	agentpart "se/internal/agent/part"
	"se/internal/app"
	sio "se/internal/io"
	clockpart "se/internal/io/clock/part"
	"se/internal/io/files"
	"se/internal/io/localdoor"
	"se/internal/io/vcs"
	"se/internal/learn"
	"se/internal/log"
	"se/internal/module"
	processpart "se/internal/process/part"
	"se/internal/sedoc"
	"se/internal/testsel/part"
	"se/internal/work"
)

// hostCommand is the command of the module host: `se modules <module>...` runs the parts of the modules named
// (MOD1.9.2 P2). The hub starts it; it is no tool of the registry.
const hostCommand = "modules"

// hostParts gives the part of each module that has one (module.yaml part: true), by the module's name. door is the socket
// of the local door that the hub holds.
func hostParts(door *localdoor.Socket) map[string]module.Part {
	keeps := remembers(files.NewMemory())
	parts := map[string]module.Part{"agent": agentpart.Run(agentCommands(), door), "checks": part.Run, "help": answers(helpAnswers()), "install": updatesPart,
		"items": itemsPart, "learn": learn.Run, "log": log.Part(openCount), "pages": answers(pagesAnswers()), "process": processpart.Run, "sedoc": sedoc.Run,
		"settings": settingsPart, "shell": answers(app.Answerers()...), "vc": vcPart, "work": work.Run}
	for name, p := range parts {
		parts[name] = keeps(p)
	}
	parts["clock"] = clockpart.Run
	return parts
}

// agentCommands gives the hook door the commands of the command line that answer the events of a session.
func agentCommands() agentpart.Commands {
	return agentpart.Commands{Desk: func() agentpart.Desk { return new(app.Desk) }, Prompt: app.PromptText, Foreign: processpart.Foreign,
		IO: func(mem *files.Memory, env map[string]string, top string) sio.IO {
			return modules(top, env, new([]*vcs.Real), nil, mem, time.Time{})
		}}
}
