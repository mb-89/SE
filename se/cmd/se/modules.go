package main

import (
	"se/internal/hub"
	sentinelpart "se/internal/sentinel/part"
	"time"

	agentpart "se/internal/agent/part"
	"se/internal/app"
	"se/internal/checks/edits"
	"se/internal/checks/takes"
	"se/internal/install"
	sio "se/internal/io"
	"se/internal/io/clock"
	clockpart "se/internal/io/clock/part"
	"se/internal/io/files"
	"se/internal/io/localdoor"
	"se/internal/io/programs"
	"se/internal/io/releases"
	"se/internal/io/vcs"
	"se/internal/items"
	"se/internal/land"
	"se/internal/learn"
	"se/internal/log"
	"se/internal/module/host"
	"se/internal/module/world/mygit"
	"se/internal/pages/forms"
	"se/internal/process"
	processpart "se/internal/process/part"
	sedocpart "se/internal/sedoc/part"
	"se/internal/state"
	"se/internal/testsel"
	"se/internal/testsel/part"
	"se/internal/work"
)

// hostParts gives the part of each module that has one (module.yaml part: true), by the module's name, and each part that runs apart, by its own. door is the socket
// of the local door that the hub holds.
func hostParts(door *localdoor.Socket) map[string]host.Part {
	mem := newMemory(programs.Process{}.Env())
	vcs.Tidy(mem, clock.Real{}.Now())
	vcs.Sweep(clock.Real{}.Now())
	keeps := remembers(mem, memoryFile)
	parts := map[string]host.Part{"agent": agentpart.Run(agentCommands(), install.Installed, install.Date, door), "sentinel": part.Run, "help": answers(helpAnswers()), "install": func(h host.Host) (func(), error) { return updatesPart(h, door.News) },
		"items": each(watched), "learn": learn.Run, "log": log.Part(openCount), "pages": both(answers(pagesAnswers()), forms.Run), "process": processpart.Run, "sedoc": sedocpart.Run,
		"settings": each(startSettings), "shell": answers(app.Answerers()...), "toolfile": toolFiles(), "vc": each(startVC()), "work": work.Part(process.Source{}, plainGit, merges)}
	for name, p := range parts {
		parts[name] = keeps(p)
	}
	parts["clock"], parts["judge"] = clockPart, remembers(mem, "judge-"+memoryFile)(theSentinel().Judge)
	return parts
}

// watched starts the item index with a look at each change of the files.
func watched(h host.Host, top string, hb sio.Hub) func() { return startItems(h, top, hb, true) }

// alone gives the parts of one workspace that a process with no hub runs itself, on its bus b, in the order of their start.
func alone(b *hub.Bus) []host.Part {
	return []host.Part{each(startSettings), processpart.Run, each(func(h host.Host, top string, hb sio.Hub) func() {
		stop := theSentinel().Start(files.Of(h.Memory), h.Env, top, hb, nil, h.Refused)
		_, _ = hub.ServeServices(b, releases.This(), nil)
		return stop
	}, startVC()), answers(append(app.Answerers(), pagesAnswers(), helpAnswers())...), each(func(h host.Host, top string, hb sio.Hub) func() {
		return startItems(h, top, hb, false)
	}, func(h host.Host, top string, hb sio.Hub) func() {
		return work.Start(top, disk(work.ModuleName, files.Of(h.Memory), h.Env, top, h.Refused), process.Source{}, hb)
	})}
}

// plainGit opens the Git of the repository at top, with no local paths.
func plainGit(mem *files.Memory, top string) sio.VersionControl {
	return &vcs.Real{Dir: top, Memory: mem}
}

// clockPart is the part of the clock.
func clockPart(h host.Host) (func(), error) {
	clockpart.Run(h.Each)
	return func() {}, nil
}

// theSentinel gives the part of the sentinel, with its questions to the checks and to the tests.
func theSentinel() sentinelpart.Part {
	return sentinelpart.New(edits.NewIn, takes.LineTakes, testsel.ByHand, testsel.Instead)
}

// merges says for the work whether a se push has the tree of the project with the files f and the Git g.
func merges(f sio.Files, g sio.VersionControl) work.Merges { return &state.Merges{Files: f, Git: g} }

// agentCommands gives the hook door the commands of the command line that answer the events of a session.
func agentCommands() agentpart.Commands {
	top := func(mem *files.Memory, dir string) (string, bool) { g := vcs.In(mem, dir); return g.Dir, g.Known() }
	return agentpart.Commands{Git: mygit.Of, Top: top, Desk: func() agentpart.Desk { return new(app.Desk) }, Prompt: app.PromptText, Used: app.Used, Passed: app.Passed, Foreign: sentinelpart.Foreign, Mark: items.Mark,
		ReleaseDue: func() func(x sio.IO) (bool, error) { return new(land.Waiting).ReleaseDue },
		IO: func(mem *files.Memory, env map[string]string, top string) sio.IO {
			return modules(top, env, new([]*vcs.Real), nil, mem, time.Time{})
		}}
}
