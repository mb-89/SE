package app

import (
	"path/filepath"
	"slices"
	"sync"
	"time"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/forge"
	"se/internal/issues"
	"se/internal/module"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/sedoc"
	"se/internal/settings"
	"se/internal/work"
)

// The answers of the Work queue and of the cockpit: plan/publish (IS1.1), next/get with the Work module's writer of
// work/state (WQ1.2), and pages/open. The machine's resident runs them as its part Answers. With no resident, on a
// hub of its own (the hub off, a test), the process that asks runs them itself.

// workInstance is the module of the wiring that answers plan/publish.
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
	if hub.Resident(x.Hub) {
		return []string{"plan/publish", work.NextName}, func() {}, nil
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

// serveNext runs the Work module on the hub of x (WQ1.2): its writer of work/state and its answer to next/get. What
// the module reads, vc/read and steps/resolved, the daemon's parts give (PS1.5). It gives the requests it answers and
// the stop. With no hub, it answers none.
func serveNext(x sio.IO) (answered []string, stop func(), err error) {
	if x.Hub == nil || x.Files == nil || x.VCS == nil {
		return nil, func() {}, nil
	}
	if hub.Resident(x.Hub) {
		return []string{work.NextName}, func() {}, nil
	}
	var stops []func()
	stop = func() {
		for i := len(stops) - 1; i >= 0; i-- {
			stops[i]()
		}
	}
	fail := func(err error) ([]string, func(), error) { stop(); return nil, nil, err }
	var s func()
	if err := writeSettings(x); err != nil {
		return fail(err)
	}
	m, err := workModule(x)
	if err != nil {
		return fail(err)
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

// workModule gives the Work module over the project of x.
func workModule(x sio.IO) (*work.Module, error) {
	p, err := x.Hub.Port(workInstance)
	if err != nil {
		return nil, err
	}
	m := &work.Module{Port: p, Files: x.Files, Folder: filepath.Base(filepath.Clean(x.Dir))}
	if x.Dir == "" {
		m.Folder = ""
	}
	return m, nil
}

// Answers is the part of the resident that answers plan/publish, next/get and pages/open in each workspace. open
// gives the I/O of the project at top, and its close.
func Answers(open func(top string) (x sio.IO, done func())) module.Part {
	return func(h module.Host) (func(), error) {
		h.Each(func(top string, hb sio.Hub) func() {
			x, done := open(top)
			x.Hub = hb
			stop, err := answers(x, realPlanHost)
			if err != nil {
				done()
				panic(err) // the resident reports it, and starts the part again
			}
			return func() { stop(); done() }
		})
		return nil, nil
	}
}

// answers starts the answers of the part in the project of x. The Work module's first look at the repository runs in
// a goroutine: a next/get waits for it, the other asks do not.
func answers(x sio.IO, host planHost) (stop func(), err error) {
	m, err := workModule(x)
	if err != nil {
		return nil, err
	}
	stopPlan, err := m.Port.Answer("plan/publish", publish(x, host))
	if err != nil {
		return nil, err
	}
	_, stopPages, err := serveCockpit(x)
	if err != nil {
		return nil, err
	}
	project := func() string { b, _ := x.Files.Read(settings.ProjectFile); return string(b) }
	last, ready, stopRun := project(), make(chan struct{}), func() {}
	sio.Go(x.Hub, func() {
		defer close(ready)
		if err := writeSettings(x); err != nil {
			return
		}
		if s, err := m.Run(); err == nil {
			stopRun = s
		}
	})
	var mu sync.Mutex
	stopNext, err := m.Port.Answer(work.NextName, func(ask msg.Message) ([]msg.Message, error) {
		<-ready
		mu.Lock()
		defer mu.Unlock()
		if now := project(); now != last { // a hand edit of se.yaml applies at the next ask
			if err := writeSettings(x); err != nil {
				return nil, err
			}
			last = now
		}
		if err := m.Refresh(true); err != nil { // the working tree may have changed: each ask reads it, as se next did
			return nil, err
		}
		return m.Ask(ask)
	})
	if err != nil {
		return nil, err
	}
	return func() { stopNext(); stopPages(); stopPlan(); <-ready; stopRun() }, nil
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

// documentRequests gives the requests of SE documents that the resident's part sedoc answers in each workspace
// (SET1.1): none with no hub, or with the hub off, where no resident runs.
func documentRequests(x sio.IO) []string {
	if x.Hub == nil || hub.Off(x.Env) {
		return nil
	}
	return []string{sedoc.CreateName, sedoc.PatchName, sedoc.GetName, sedoc.RenderName}
}

// idRequests gives ids/take (VC2.6) when there is a hub: the daemon's vc part answers it, and with the hub off this
// process runs that part itself.
func idRequests(x sio.IO) []string {
	if x.Hub == nil {
		return nil
	}
	return []string{"ids/take"}
}
