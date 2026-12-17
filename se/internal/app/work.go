package app

import (
	"slices"
	"time"

	sio "se/internal/io"
	"se/internal/io/forge"
	"se/internal/issues"
	"se/internal/msg"
	"se/internal/settings"
)

// The answers of the Work queue that `se mcp` runs on the machine's hub, so the agent's tools reach them (IS1.1,
// after the send-back). Today one: plan/publish. The Work queue module takes them over when it runs in the hub
// (DEC-U46); then this file goes.

// workInstance is the instance of wiring.yaml that answers plan/publish.
const workInstance = "work"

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
		p := &issues.Publisher{Deps: issues.Deps{Files: x.Files, VC: x.Git, Clock: x.Clock, Host: h},
			Repos: planRepos(x.Files)}
		return p.Ask(ask)
	}
}

// serveWork starts the Work queue's answers on the hub of x. It gives the requests it answers and the stop. With no
// hub, it answers none.
func serveWork(x sio.IO, host planHost) (answered []string, stop func(), err error) {
	if x.Hub == nil || x.Files == nil || x.Git == nil || x.Clock == nil {
		return nil, func() {}, nil
	}
	p, err := x.Hub.Port(workInstance)
	if err != nil {
		return nil, nil, err
	}
	s, err := p.Answer("plan/publish", publish(x, host))
	if err != nil {
		return nil, nil, err
	}
	return []string{"plan/publish"}, s, nil
}

// answeredBy gives the Answered function of the command line for the requests given.
func answeredBy(requests []string) func(string) bool {
	return func(r string) bool { return slices.Contains(requests, r) }
}
