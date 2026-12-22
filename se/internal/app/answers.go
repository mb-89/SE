package app

import (
	"se/internal/checks"
	"se/internal/cli"
	"se/internal/help"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/pages"
	"se/internal/process"
	"se/internal/work"
)

// Answerer is one element's answers that the daemon gives, once per workspace: the module that must be installed, and
// Serve, which answers on the hub of x until its stop. With the hub off the process of the call runs them.
type Answerer struct {
	Module string
	Serve  func(x sio.IO) (stop func(), err error)
}

// Answerers gives the answers of the daemon that need the elements of this package. What needs the folder, the chat or
// the terminal of the caller, the caller's own process answers (here).
func Answerers() []Answerer {
	on := func(module string, serve func(p sio.HubPort, x sio.IO) (func(), error)) Answerer {
		return Answerer{module, func(x sio.IO) (func(), error) {
			if x.Hub == nil {
				return func() {}, nil
			}
			p, err := x.Hub.Port(module)
			if err != nil {
				return nil, err
			}
			return serve(p, x)
		}}
	}
	return []Answerer{
		on(pages.ModuleName, func(p sio.HubPort, x sio.IO) (func(), error) { return ServeCockpit(p, x.VCS) }),
		on(help.ModuleName, func(p sio.HubPort, _ sio.IO) (func(), error) { return help.Serve(p) }),
		on(process.ModuleName, serveNew),
		on(process.ModuleName, serveVerdict),
		{checks.ModuleName, serveFirst},
	}
}

// serveFirst checks a small project once when its workspace opens, beside the other work: a new hub knows no findings.
func serveFirst(x sio.IO) (stop func(), err error) {
	if x.Hub != nil && x.Files != nil && x.VCS != nil {
		go func() { _ = checks.First(withCalls(x), checks.SmallTree) }()
	}
	return func() {}, nil
}

// derived asks the Work queue to derive the step states again, after a command that ended a step or made a project: the
// status bar then shows them at once. An answer that does not come changes nothing: the queue looks each minute.
func derived(x sio.IO) {
	if x.Hub == nil {
		return
	}
	if p, err := x.Hub.Port(cli.ModuleName); err == nil {
		_, _ = p.Call(work.NextName, &msg.Request{Kind: work.NextName, Actor: "person"})
	}
}
