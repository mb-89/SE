package main

import (
	sentinelpart "se/internal/sentinel/part"
	"time"

	agentpart "se/internal/agent/part"
	"se/internal/app"
	"se/internal/gate"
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
	"se/internal/module/host"
	"se/internal/pages/forms"
	"se/internal/process"
	processpart "se/internal/process/part"
	sedocpart "se/internal/sedoc/part"
	"se/internal/state"
	"se/internal/testsel/part"
	"se/internal/work"
)

// hostParts gives the part of each module that has one (module.yaml part: true), by the module's name, and each part that runs apart, by its own. door is the socket
// of the local door that the hub holds.
func hostParts(door *localdoor.Socket) map[string]host.Part {
	mem := newMemory(environ())
	vcs.Tidy(mem, clock.Real{}.Now())
	keeps := remembers(mem, memoryFile)
	parts := map[string]host.Part{"agent": agentpart.Run(agentCommands(), door), "sentinel": part.Run, "help": answers(helpAnswers()), "install": func(h host.Host) (func(), error) { return updatesPart(h, door.News) },
		"items": itemsPart, "learn": learn.Run, "log": log.Part(openCount), "pages": both(answers(pagesAnswers()), forms.Run), "process": processpart.Run, "sedoc": sedocpart.Run,
		"settings": settingsPart, "shell": answers(app.Answerers()...), "toolfile": toolFiles(), "vc": vcPart, "work": work.Part(process.Source{}, merges, workDoors)}
	for name, p := range parts {
		parts[name] = keeps(p)
	}
	parts["clock"], parts["judge"] = clockpart.Run, remembers(mem, "judge-"+memoryFile)(sentinelpart.Judge)
	return parts
}

// workDoors gives the doors of the work for the workspace at top.
func workDoors(h host.Host, top string) sio.IO {
	mem := files.Of(h.Memory)
	return gate.For(work.ModuleName, sio.IO{Env: h.Env, Refused: h.Refused, Files: files.Real{Root: top, Clock: clock.Real{}, Memory: mem}, VCS: &vcs.Real{Dir: top, Memory: mem},
		Origin: func(top string) (string, error) { return vcs.Origin(mem, top) }})
}

// merges says for the work whether a se push has the tree of the project with the files f and the Git g.
func merges(f sio.Files, g sio.VersionControl) work.Merges { return &state.Merges{Files: f, Git: g} }

// agentCommands gives the hook door the commands of the command line that answer the events of a session.
func agentCommands() agentpart.Commands {
	return agentpart.Commands{Desk: func() agentpart.Desk { return new(app.Desk) }, Prompt: app.PromptText, Used: app.Used, Passed: app.Passed, Foreign: sentinelpart.Foreign, Mark: items.Mark,
		ReleaseDue: func() func(x sio.IO) (bool, error) { return new(land.Waiting).ReleaseDue },
		IO: func(mem *files.Memory, env map[string]string, top string) sio.IO {
			return modules(top, env, new([]*vcs.Real), nil, mem, time.Time{})
		}}
}
