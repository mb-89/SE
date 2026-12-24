package main

import (
	"fmt"
	"os"
	"slices"
	"time"

	"se/internal/app"
	"se/internal/cli"
	"se/internal/help"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/module/host"
	"se/internal/pages"
	"se/internal/pages/data"
)

// pagesAnswers gives the answers of the module pages.
func pagesAnswers() app.Answerer {
	return app.On(pages.ModuleName, func(p sio.HubPort, x sio.IO) (func(), error) { return data.ServeCockpit(p, x.VCS) })
}

// helpAnswers gives the answers of the module help.
func helpAnswers() app.Answerer {
	return app.On(help.ModuleName, func(p sio.HubPort, x sio.IO) (func(), error) { return help.Serve(p, x.Files) })
}

// answers is the part that runs the answers as in each workspace the hub opens. They run once, whatever number of sessions
// and shells ask. The part of the command line is one: the hook door runs commands in the module host too, and they ask the
// other modules in the name of the command line.
func answers(as ...app.Answerer) host.Part {
	var ps []host.Part
	for _, a := range as {
		ps = append(ps, each(func(h host.Host, top string, hb sio.Hub) func() {
			return startAnswers(files.Of(h.Memory), h.Env, top, hb, a, h.Refused)
		}))
	}
	return both(ps...)
}

// each is the part that runs start in each workspace that the hub opens (host.Host.Each).
func each(start func(h host.Host, top string, hb sio.Hub) (stop func())) host.Part {
	return func(h host.Host) (func(), error) {
		h.Each(func(top string, hb sio.Hub) func() { return start(h, top, hb) })
		return func() {}, nil
	}
}

// both is the part that starts each of the parts ps, and stops them in the opposite order.
func both(ps ...host.Part) host.Part {
	return func(h host.Host) (func(), error) {
		var stops []func()
		stop := func() {
			for _, s := range slices.Backward(stops) {
				s()
			}
		}
		for _, p := range ps {
			s, err := p(h)
			if err != nil {
				stop()
				return nil, err
			}
			stops = append(stops, s)
		}
		return stop, nil
	}
}

// startAnswers runs the answers a on the bus h of the workspace at top, over the real modules of the workspace, and gives
// the stop. Answers that do not start leave their requests with no responder: the caller is told so.
func startAnswers(mem *files.Memory, env map[string]string, top string, h sio.Hub, a app.Answerer, told func(error)) func() {
	var opened []*vcs.Real // the git modules: each keeps a git process for its reads
	x := modules(top, env, &opened, nil, mem, time.Time{})
	x.Hub, x.Refused = h, told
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
