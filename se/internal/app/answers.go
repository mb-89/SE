package app

import (
	"se/internal/checks"
	"se/internal/cli"
	"se/internal/help"
	sio "se/internal/io"
	"se/internal/learn"
	"se/internal/msg"
	"se/internal/pages"
	"se/internal/process"
	"se/internal/work"
)

// Answerer is one element's answers to the requests of the shell and of the agent's tools: the module that must be
// installed, and Serve, which answers on the hub of x until its stop.
type Answerer struct {
	Module string
	Serve  func(x sio.IO) (stop func(), err error)
}

// Answerers gives the answers that need the elements of this package. The daemon runs each once per workspace, so two
// open sessions share one answer; with the hub off the process of the call runs them. No list says which requests are
// answered: the hub knows.
func Answerers() []Answerer {
	return []Answerer{
		{work.ModuleName, serveWork},
		{pages.ModuleName, serveCockpit},
		{help.ModuleName, serveHelp},
		{learn.ModuleName, serveRetro},
		{process.ModuleName, serveNew},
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
