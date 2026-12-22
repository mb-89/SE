package app

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/forge"
	"se/internal/issues"
	"se/internal/land"
	"se/internal/msg"
	"se/internal/settings"
	"se/internal/work"
)

// The answers of the Work queue that need this package: plan/publish (IS1.1), next/get with the Work module's writer of
// work/state (WQ1.2), and the push.

// workInstance is the module of the wiring that answers plan/publish.
const workInstance = work.ModuleName

// realPlanHost is the forge door of plan/publish: GitHub's REST API, with the token of GH_TOKEN.
func realPlanHost(env map[string]string, now func() time.Time) (issues.Host, error) {
	h, err := forge.New(env, now)
	if err != nil {
		return nil, err
	}
	return h, nil
}

// planHost gives the forge door of plan/publish: realPlanHost, or a fake in a test.
type planHost func(env map[string]string, now func() time.Time) (issues.Host, error)

// planRepos reads the setting plan.repos from se.yaml at each ask, so a hand edit applies at once. A missing file,
// key or list is none: issues.Write then takes the origin remote alone.
func planRepos(f sio.Files) []string {
	b, err := f.Read("se.yaml")
	if err != nil {
		return nil
	}
	es, _ := settings.ParseProject(b)
	list, _ := es["plan.repos"].Value.([]any)
	var out []string
	for _, v := range list {
		if s, ok := v.(string); ok && s != "" {
			out = append(out, s)
		}
	}
	return out
}

// publish answers one ask of plan/publish. The forge door is made per ask: no token gives its refusal.
func publish(x sio.IO, newPlanHost planHost) func(msg.Message) ([]msg.Message, error) {
	return func(ask msg.Message) ([]msg.Message, error) {
		h, err := newPlanHost(x.Env, x.Clock.Now)
		if err != nil {
			return nil, err
		}
		p := &issues.Publisher{Deps: issues.Deps{Files: x.Files, VC: x.VCS, Clock: x.Clock, Host: h},
			Repos: planRepos(x.Files)}
		return p.Ask(ask)
	}
}

// serveWork runs the Work queue on the hub of x: its writer of work/state (WQ1.2) and its answers to next/get,
// push/package and plan/publish. What it reads, vc/read and steps/resolved, the daemon's other parts give (PS1.5). It
// gives the stop. With no hub, it answers none.
func serveWork(x sio.IO, host planHost) (stop func(), err error) {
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
		work.PushName:  pushes(x, m),
		"plan/publish": publish(x, host),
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
