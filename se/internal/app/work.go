package app

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/land"
	"se/internal/msg"
	"se/internal/work"
)

// The answers of the Work queue that need this package: next/get with the Work module's writer of
// work/state (WQ1.2), and the push.

// workInstance is the module of the wiring that answers next/get.
const workInstance = work.ModuleName

// serveWork runs the Work queue on the hub of x: its writer of work/state (WQ1.2) and its answers to next/get and
// push/package. What it reads, vc/read and steps/resolved, the daemon's other parts give (PS1.5). It
// gives the stop. With no hub, it answers none.
func serveWork(x sio.IO) (stop func(), err error) {
	if x.Hub == nil || x.Files == nil || x.VCS == nil || x.Clock == nil {
		return func() {}, nil
	}
	p, err := x.Hub.Port(workInstance)
	if err != nil {
		return nil, err
	}
	m := &work.Module{Port: p, Files: x.Files}
	if x.Dir != "" {
		m.Folder = filepath.Base(filepath.Clean(x.Dir))
	}
	var stops []func()
	stop = func() {
		for _, s := range slices.Backward(stops) {
			s()
		}
	}
	for name, fn := range map[string]func(msg.Message) ([]msg.Message, error){
		work.NextName: func(ask msg.Message) ([]msg.Message, error) {
			_ = m.Refresh(true) // the files may have changed since the last derivation, and nothing tells the hub
			return m.Ask(ask)
		},
		work.PushName: pushes(x, m),
	} {
		s, err := p.Answer(name, fn)
		if err != nil {
			stop()
			return nil, err
		}
		stops = append(stops, s)
	}
	s, err := m.Run()
	if err != nil {
		stop()
		return nil, err
	}
	stops = append(stops, s)
	return stop, nil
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
