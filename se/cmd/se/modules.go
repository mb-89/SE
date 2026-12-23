package main

import (
	"time"

	agentpart "se/internal/agent/part"
	"se/internal/app"
	sio "se/internal/io"
	"se/internal/io/clock"
	clockpart "se/internal/io/clock/part"
	"se/internal/io/files"
	"se/internal/io/localdoor"
	"se/internal/io/vcs"
	"se/internal/items"
	"se/internal/learn"
	"se/internal/log"
	"se/internal/module"
	"se/internal/pages/forms"
	processpart "se/internal/process/part"
	"se/internal/sedoc"
	"se/internal/testsel/part"
	"se/internal/work"
)

// hostParts gives the part of each module that has one (module.yaml part: true), by the module's name. door is the socket
// of the local door that the hub holds. own goes before the name of the file in which this program keeps its memory: two
// programs never write one file.
func hostParts(door *localdoor.Socket, own string) map[string]module.Part {
	mem := newMemory(environ())
	vcs.Tidy(mem, clock.Real{}.Now())
	keeps := remembers(mem, own+memoryFile)
	parts := map[string]module.Part{"agent": agentpart.Run(agentCommands(), door), "checks": part.Run, "help": answers(helpAnswers()), "install": func(h module.Host) (func(), error) { return updatesPart(h, door.News) },
		"items": itemsPart, "learn": learn.Run, "log": log.Part(openCount), "pages": both(answers(pagesAnswers()), forms.Run), "process": processpart.Run, "sedoc": sedoc.Run,
		"settings": settingsPart, "shell": answers(app.Answerers()...), "toolfile": toolFiles(), "vc": vcPart, "work": work.Run}
	for name, p := range parts {
		parts[name] = keeps(p)
	}
	parts["clock"] = clockpart.Run
	return parts
}

// agentCommands gives the hook door the commands of the command line that answer the events of a session.
func agentCommands() agentpart.Commands {
	return agentpart.Commands{Desk: func() agentpart.Desk { return new(app.Desk) }, Prompt: app.PromptText, Foreign: processpart.Foreign, Mark: items.Mark,
		IO: func(mem *files.Memory, env map[string]string, top string) sio.IO {
			return modules(top, env, new([]*vcs.Real), nil, mem, time.Time{})
		}}
}
