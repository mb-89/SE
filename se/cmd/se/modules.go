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
	"se/internal/land"
	"se/internal/learn"
	"se/internal/log"
	"se/internal/module"
	"se/internal/pages/forms"
	processpart "se/internal/process/part"
	"se/internal/sedoc"
	"se/internal/testsel/part"
	"se/internal/work"
)

// hostParts gives the part of each module that has one (module.yaml part: true), by the module's name.
func hostParts() map[string]module.Part {
	mem := newMemory(environ())
	vcs.Tidy(mem, clock.Real{}.Now())
	parts := map[string]module.Part{"agent": agentpart.Run(agentCommands(), agentpart.News), "checks": part.Run, "help": answers(helpAnswers()), "install": func(h module.Host) (func(), error) { return updatesPart(h, agentpart.News(h)) },
		"items": itemsPart, "learn": learn.Run, "log": log.Part(openCount), "pages": both(answers(pagesAnswers()), forms.Run), "process": processpart.Run, "sedoc": sedoc.Run,
		"settings": settingsPart, "shell": answers(app.Answerers()...), "toolfile": toolFiles(), "vc": vcPart, "work": work.Run}
	parts = kept(mem, memoryFile, parts)
	parts["clock"] = clockpart.Run
	return parts
}

// guardParts gives the parts of the program that checks each tool call (module.yaml guard: true). door is the socket of the local
// door that the hub holds.
func guardParts(door *localdoor.Socket) map[string]module.Part {
	return kept(newMemory(environ()), "guard-"+memoryFile, map[string]module.Part{"process": processpart.Judge,
		"agent": agentpart.Door(agentpart.Judge{Foreign: processpart.Foreign, Mark: items.Mark}, door)})
}

// kept gives the parts with the memory mem, which the program keeps in the file name: two programs never write one file.
func kept(mem *files.Memory, name string, parts map[string]module.Part) map[string]module.Part {
	keeps := remembers(mem, name)
	for n, p := range parts {
		parts[n] = keeps(p)
	}
	return parts
}

// agentCommands gives the hook door the commands of the command line that answer the events of a session.
func agentCommands() agentpart.Commands {
	return agentpart.Commands{Desk: func() agentpart.Desk { return new(app.Desk) }, Prompt: app.PromptText, Used: app.Used,
		ReleaseDue: func() func(x sio.IO) (bool, error) { return new(land.Waiting).ReleaseDue },
		IO: func(mem *files.Memory, env map[string]string, top string) sio.IO {
			return modules(top, env, new([]*vcs.Real), nil, mem, time.Time{})
		}}
}
