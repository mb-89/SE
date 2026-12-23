package main

import (
	"se/internal/agent/door"
	agentpart "se/internal/agent/part"
	"se/internal/app"
	"se/internal/hub/core"
	sio "se/internal/io"
	"se/internal/io/clock"
	clockpart "se/internal/io/clock/part"
	"se/internal/io/files"
	"se/internal/io/statedir"
	"se/internal/io/vcs"
	"se/internal/land"
	"se/internal/learn"
	"se/internal/log"
	"se/internal/module"
	"se/internal/module/kept"
	"se/internal/pages/forms"
	processpart "se/internal/process/part"
	"se/internal/sedoc"
	"se/internal/testsel/part"
	"se/internal/work"
)

// hostParts gives the part of each module that has one (module.yaml part: true), by the module's name.
func hostParts(me core.Build) map[string]module.Part {
	mem := kept.Memory(kept.Environ())
	vcs.Tidy(mem, clock.Real{}.Now())
	parts := map[string]module.Part{"agent": agentpart.Run(agentCommands(me), door.News), "checks": part.Run, "help": answers(helpAnswers()), "install": func(h module.Host) (func(), error) { return updatesPart(h, door.News(h)) },
		"items": itemsPart(me), "learn": learn.Run, "log": log.Part(func(env map[string]string) func(string, int) { return openCount(env, me.SE) },
			func(env map[string]string) string { return statedir.Keeper(env, me.SE) }), "pages": both(answers(pagesAnswers()), forms.Run), "process": processpart.Run, "sedoc": sedoc.Run,
		"settings": settingsPart, "shell": answers(app.Answerers()...), "toolfile": toolFiles(), "vc": vcPart, "work": work.Run}
	parts = kept.Parts(mem, kept.File, parts)
	parts["clock"] = clockpart.Run
	return parts
}

// agentCommands gives the hook door the commands of the command line that answer the events of a session.
func agentCommands(me core.Build) agentpart.Commands {
	return agentpart.Commands{Desk: func() agentpart.Desk { return new(app.Desk) }, Prompt: app.PromptText, Used: app.Used, Passed: app.Passed,
		ReleaseDue: func() func(x sio.IO) (bool, error) { return new(land.Waiting).ReleaseDue },
		IO: func(mem *files.Memory, env map[string]string, top string) sio.IO {
			return modules(top, env, new([]*vcs.Real), nil, mem, way{me: me})
		}}
}
