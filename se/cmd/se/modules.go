package main

import (
	"se/internal/io/doorset"
	sentinelpart "se/internal/sentinel/part"
	"time"

	agentpart "se/internal/agent/part"
	"se/internal/app"
	"se/internal/io/clock"
	clockpart "se/internal/io/clock/part"
	"se/internal/io/files/filerules"
	"se/internal/io/localdoor"
	"se/internal/io/vcs"
	"se/internal/items"
	"se/internal/land"
	"se/internal/learn"
	"se/internal/log"
	"se/internal/module"
	"se/internal/pages/forms"
	processpart "se/internal/process/part"
	sedocpart "se/internal/sedoc/part"
	"se/internal/testsel/part"
	"se/internal/work"
)

// hostParts gives the part of each module that has one (module.yaml part: true), by the module's name, and each part that runs apart, by its own. door is the socket
// of the local door that the hub holds.
func hostParts(door *localdoor.Socket) map[string]module.Part {
	mem := newMemory(environ())
	vcs.Tidy(mem, clock.Real{}.Now())
	keeps := remembers(mem, memoryFile)
	parts := map[string]module.Part{"agent": agentpart.Run(agentCommands(), door), "sentinel": part.Run, "help": answers(helpAnswers()), "install": func(h module.Host) (func(), error) { return updatesPart(h, door.News) },
		"items": itemsPart, "learn": learn.Run, "log": log.Part(openCount), "pages": both(answers(pagesAnswers()), forms.Run), "process": processpart.Run, "sedoc": sedocpart.Run,
		"settings": settingsPart, "shell": answers(app.Answerers()...), "toolfile": toolFiles(), "vc": vcPart, "work": work.Run}
	for name, p := range parts {
		parts[name] = keeps(p)
	}
	parts["clock"], parts["judge"] = clockpart.Run, remembers(mem, "judge-"+memoryFile)(sentinelpart.Judge)
	return parts
}

// agentCommands gives the hook door the commands of the command line that answer the events of a session.
func agentCommands() agentpart.Commands {
	return agentpart.Commands{Desk: func() agentpart.Desk { return new(app.Desk) }, Prompt: app.PromptText, Used: app.Used, Passed: app.Passed, Foreign: sentinelpart.Foreign, Mark: items.Mark,
		ReleaseDue: func() func(x doorset.IO) (bool, error) { return new(land.Waiting).ReleaseDue },
		IO: func(mem filerules.Memory, env map[string]string, top string) doorset.IO {
			return modules(top, env, new([]*vcs.Real), nil, mem, time.Time{})
		}}
}
