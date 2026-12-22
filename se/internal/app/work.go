package app

import (
	"maps"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/land"
	"se/internal/msg"
	"se/internal/work"
)

// workInstance is the module of the wiring that answers push/package.
const workInstance = work.ModuleName

// servePush answers push/package on the hub of x. The other answer of the Work queue, next/get, and its writer of
// work/state are the module's own part (work.Start). With no hub, it answers none.
func servePush(x sio.IO) (stop func(), err error) {
	if x.Hub == nil || x.Files == nil || x.VCS == nil || x.Clock == nil {
		return func() {}, nil
	}
	p, err := x.Hub.Port(workInstance)
	if err != nil {
		return nil, err
	}
	return p.Answer(work.PushName, pushes(x, &work.Module{Port: p, Files: x.Files}))
}

// pushes answers push/package: a worker session pushes the package it claimed (WQ4.2). Any other session, and a
// person's shell, pushes the checked work of the project as se push dev does.
func pushes(x sio.IO, m *work.Module) func(msg.Message) ([]msg.Message, error) {
	return func(ask msg.Message) ([]msg.Message, error) {
		r, ok := ask.(*msg.Request)
		if !ok || m.Package(r.Session) != "" {
			return m.AskPush(ask)
		}
		y := withCalls(x)
		if r.Session != "" { // the settings of the asking chat are in force
			y.Env = maps.Clone(x.Env)
			if y.Env == nil {
				y.Env = map[string]string{}
			}
			y.Env[chatVar] = r.Session
		}
		a := report(y, land.PushWork(y, schema()))
		if a.Kind != cli.Done {
			return nil, &msg.Refusal{Cause: a.Note.Cause, Expectation: "work that passes its checks, on a branch that a remote takes",
				Remedy: a.Note.Remedy}
		}
		v := &msg.Verdict{Type: "verdict", V: msg.Version("verdict"), Allow: true, Reason: strings.TrimSpace(a.Result)}
		return []msg.Message{v}, nil
	}
}
