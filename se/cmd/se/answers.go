package main

import (
	"fmt"
	"os"
	"time"

	"se/internal/app"
	"se/internal/cli"
	"se/internal/help"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/module"
	"se/internal/pages"
	"se/internal/pages/data"
)

// daemonAnswers gives the answers that the daemon runs: those of the pages and of the help. The ones of the command line run
// in the module host (cliPart).
func daemonAnswers() []app.Answerer {
	return []app.Answerer{
		app.On(pages.ModuleName, func(p sio.HubPort, x sio.IO) (func(), error) { return data.ServeCockpit(p, x.VCS) }),
		app.On(help.ModuleName, func(p sio.HubPort, _ sio.IO) (func(), error) { return help.Serve(p) })}
}

// cliPart is the part of the command line in the module host: its answers in each workspace. The hook door runs commands
// there too, and they ask the other modules in the name of the command line.
func cliPart(h module.Host) (func(), error) {
	for _, a := range app.Answerers() {
		if _, err := answers(h.Env, a)(h); err != nil {
			return nil, err
		}
	}
	return func() {}, nil
}

// answers is the part that runs the answers a of one element in each workspace the hub opens. They run once, whatever
// number of sessions and shells ask.
func answers(env map[string]string, a app.Answerer) module.Part {
	return func(h module.Host) (func(), error) {
		h.Each(func(top string, hb sio.Hub) func() { return startAnswers(h.Memory, env, top, hb, a) })
		return func() {}, nil
	}
}

// startAnswers runs the answers a on the bus h of the workspace at top, over the real modules of the workspace, and gives
// the stop. Answers that do not start leave their requests with no responder: the caller is told so.
func startAnswers(mem *files.Memory, env map[string]string, top string, h sio.Hub, a app.Answerer) func() {
	var opened []*vcs.Real // the git modules: each keeps a git process for its reads
	x := modules(top, env, &opened, nil, mem, time.Time{})
	x.Hub = h
	stop, err := a.Serve(x)
	if err != nil {
		fmt.Fprintf(os.Stderr, "se: the answers of %s do not start in %s\n%s\n", a.Module, top, cli.RefusedLine(err))
		stop = func() {}
	}
	return func() {
		stop()
		for _, g := range opened {
			_ = g.Close()
		}
	}
}
