package app

import (
	"path/filepath"
	"slices"
	"time"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/forge"
	"se/internal/issues"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/sedoc"
	"se/internal/settings"
	"se/internal/state"
	"se/internal/vc"
	"se/internal/work"
)

// The answers of the Work queue that `se mcp` runs on the machine's hub, so the agent's tools reach them (IS1.1,
// after the send-back): plan/publish, and next/get with the Work module's writer of work/state (WQ1.2). The Work
// queue module takes them over when it runs in the hub (DEC-U46); then this file goes.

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
		p := &issues.Publisher{Deps: issues.Deps{Files: x.Files, VC: x.VCS, Clock: x.Clock, Host: h},
			Repos: planRepos(x.Files)}
		return p.Ask(ask)
	}
}

// serveWork starts the Work queue's answers on the hub of x. It gives the requests it answers and the stop. With no
// hub, it answers none.
func serveWork(x sio.IO, host planHost) (answered []string, stop func(), err error) {
	if x.Hub == nil || x.Files == nil || x.VCS == nil || x.Clock == nil {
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
	n, stopNext, err := serveNext(x)
	if err != nil {
		s()
		return nil, nil, err
	}
	return append([]string{"plan/publish"}, n...), func() { stopNext(); s() }, nil
}

// serveNext runs the Work module on the hub of x (WQ1.2): its writer of work/state and its answer to next/get. Until
// the elements run in the hub, it also hosts what the module reads: vc/read over the Git door, and steps/resolved
// from the project's process model. It gives the requests it answers and the stop. With no hub, it answers none.
func serveNext(x sio.IO) (answered []string, stop func(), err error) {
	if x.Hub == nil || x.Files == nil || x.VCS == nil {
		return nil, func() {}, nil
	}
	var stops []func()
	stop = func() {
		for i := len(stops) - 1; i >= 0; i-- {
			stops[i]()
		}
	}
	fail := func(err error) ([]string, func(), error) { stop(); return nil, nil, err }
	vcPort, err := x.Hub.Port("vc")
	if err != nil {
		return fail(err)
	}
	s, err := vcPort.Answer("vc/read", func(ask msg.Message) ([]msg.Message, error) {
		data, err := msg.Encode(ask)
		if err != nil {
			return nil, err
		}
		m, err := vc.Serve(x.VCS, data)
		if err != nil {
			return nil, err
		}
		return []msg.Message{m}, nil
	})
	if err != nil {
		return fail(err)
	}
	stops = append(stops, s)
	if err := writeSteps(x); err != nil {
		return fail(err)
	}
	if err := writeSettings(x); err != nil {
		return fail(err)
	}
	p, err := x.Hub.Port(workInstance)
	if err != nil {
		return fail(err)
	}
	m := &work.Module{Port: p, Files: x.Files, Folder: filepath.Base(filepath.Clean(x.Dir))}
	if x.Dir == "" {
		m.Folder = ""
	}
	if s, err = m.Run(); err != nil {
		return fail(err)
	}
	stops = append(stops, s)
	if s, err = m.Serve(); err != nil {
		return fail(err)
	}
	stops = append(stops, s)
	return []string{work.NextName}, stop, nil
}

// writeSteps writes steps/resolved from the project's process model, as the Process element will (PS1.1): the
// static definition of each step. A model SE cannot read writes nothing: next/get then names steps/resolved.
func writeSteps(x sio.IO) error {
	model, err := state.Model(x.Files)
	if err != nil {
		return nil
	}
	ms := []msg.Message{}
	for _, s := range model {
		m := &msg.Step{Type: "step", V: msg.Version("step"), ID: s.ID, Kind: "step",
			Guidance: []string{}, Tools: []string{}, Parameters: map[string]any{}, Templates: map[string]string{},
			Inputs: s.Inputs, Owns: s.Owns, DefHash: s.DefHash}
		if s.Gate {
			m.Kind, m.State = "gate", "not ready"
		}
		ms = append(ms, m)
	}
	p, err := x.Hub.Port("process")
	if err != nil {
		return err
	}
	return p.Write("steps/resolved", ms...)
}

// writeSettings writes settings/effective from the built-in manifests and se.yaml, as the settings element will
// (ST1.1): the Work module reads the project's name there (WQ1.6). A foreign project, with no se.yaml,
// takes the defaults. A value se.yaml cannot set is left out, as Resolve gives it.
func writeSettings(x sio.IO) error {
	fsys, root := resolve.Builtin()
	items, err := resolve.Value(fsys, root)
	if err != nil {
		return err
	}
	ms := make([]msg.Message, len(items))
	for i, it := range items {
		ms[i] = it
	}
	params, err := settings.Params(sio.Value{Name: "registry/manifests", Messages: ms, Provided: true},
		sio.Value{Name: "install/record"})
	if err != nil {
		return err
	}
	project := map[string]settings.Entry{}
	if b, err := x.Files.Read(settings.ProjectFile); err == nil {
		project, _ = settings.ParseProject(b)
	}
	ss, _ := settings.Resolve(params, project, nil)
	out := make([]msg.Message, len(ss))
	for i, s := range ss {
		out[i] = s
	}
	p, err := x.Hub.Port("settings")
	if err != nil {
		return err
	}
	return p.Write(settings.Name, out...)
}

// answeredBy gives the Answered function of the command line for the requests given.
func answeredBy(requests []string) func(string) bool {
	return func(r string) bool { return slices.Contains(requests, r) }
}

// documentRequests gives the requests of SE documents that the daemon's part sedoc answers in each workspace
// (SET1.1): none with no hub, or with the hub off, where no daemon runs.
func documentRequests(x sio.IO) []string {
	if x.Hub == nil || hub.Off(x.Env) {
		return nil
	}
	return []string{sedoc.CreateName, sedoc.PatchName, sedoc.GetName, sedoc.RenderName}
}
