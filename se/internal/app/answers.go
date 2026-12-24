package app

import (
	"se/internal/checks"
	"se/internal/cli"
	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/doorset"
	"se/internal/msg"
	"se/internal/process"
)

// Answerer is one element's answers, given once per workspace: the module that must be installed, and
// Serve, which answers on the hub of x until its stop. With the hub off the process of the call runs them.
type Answerer struct {
	Module string
	Serve  func(x doorset.IO) (stop func(), err error)
}

// Answerers gives the answers that need the commands of this package: the part of the command line. What needs the folder, the chat or
// the terminal of the caller, the caller's own process answers (here). The program that runs the parts adds the answers
// of the other modules: the command line names no module that only answers requests (MOD1.9.3).
func Answerers() []Answerer {
	return []Answerer{On(process.ModuleName, serveNew), {checks.Instance, serveFirst}}
}

// On gives the answers of module that serve gives on the module's port. A run with no hub has none.
func On(module string, serve func(p sio.HubPort, x doorset.IO) (func(), error)) Answerer {
	return Answerer{module, func(x doorset.IO) (func(), error) {
		if x.Hub == nil {
			return func() {}, nil
		}
		p, err := x.Hub.Port(module)
		if err != nil {
			return nil, err
		}
		return serve(p, gate.For(module, x))
	}}
}

// serveFirst checks a small project once when its workspace opens, beside the other work: a new hub knows no findings.
func serveFirst(x doorset.IO) (stop func(), err error) {
	if x.Hub != nil && x.Files != nil && x.VCS != nil {
		go func() { _ = checks.First(WithCalls(gate.For("sentinel", x)), checks.SmallTree) }()
	}
	return func() {}, nil
}

// nextName is the request of se next, which the Work module answers.
const nextName = "next/get"

// derived asks the Work queue to derive the step states again, after a command that ended a step or made a project: the
// status bar then shows them at once. An answer that does not come changes nothing: the queue looks each minute.
func derived(x doorset.IO) {
	if x.Hub == nil {
		return
	}
	if p, err := x.Hub.Port(cli.ModuleName); err == nil {
		_, _ = p.Call(nextName, &msg.Request{Kind: nextName, Actor: "person"})
	}
}
