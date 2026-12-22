package app

import (
	"path/filepath"
	"slices"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/module"
	"se/internal/msg"
	"se/internal/sedoc"
	"se/internal/settings"
	"se/internal/work"
)

// The answers of the resident's part Answers: next/get with the Work module's writer of work/state (WQ1.2),
// pages/open and retro/run. With no resident, on a hub of its own (the hub off, a test), the process that asks runs
// them itself.

// workInstance is the module of the wiring that answers next/get.
const workInstance = work.ModuleName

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

// Answers is the part of the resident that answers next/get, pages/open and retro/run in each workspace. open gives
// the I/O of the project at top, and its close.
func Answers(open func(top string) (x sio.IO, done func())) module.Part {
	return func(h module.Host) (func(), error) {
		h.Each(func(top string, hb sio.Hub) func() {
			x, done := open(top)
			x.Hub = hb
			stop, err := answers(withCalls(x))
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
func answers(x sio.IO) (stop func(), err error) {
	m, err := workModule(x)
	if err != nil {
		return nil, err
	}
	_, stopPages, err := serveCockpit(x)
	if err != nil {
		return nil, err
	}
	_, stopRetro, err := serveRetro(x)
	if err != nil {
		return nil, err
	}
	ready, stopRun := make(chan struct{}), func() {}
	sio.Go(x.Hub, func() {
		defer close(ready)
		if s, err := m.Run(); err == nil {
			stopRun = s
		}
	})
	stopNext, err := m.Port.Answer(work.NextName, func(ask msg.Message) ([]msg.Message, error) {
		<-ready
		if err := m.Refresh(true); err != nil { // the working tree may have changed: each ask reads it, as se next did
			return nil, err
		}
		return m.Ask(ask)
	})
	if err != nil {
		return nil, err
	}
	return func() { stopNext(); stopRetro(); stopPages(); <-ready; stopRun() }, nil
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

// settingRequests gives cfg/get and cfg/set (ST1.2) when there is a hub: the owner of the settings answers them, in the
// daemon or, with the hub off, in this process.
func settingRequests(x sio.IO) []string {
	if x.Hub == nil {
		return nil
	}
	return []string{settings.GetName, settings.SetName}
}

// idRequests gives ids/take (VC2.6) when there is a hub: the daemon's vc part answers it, and with the hub off this
// process runs that part itself.
func idRequests(x sio.IO) []string {
	if x.Hub == nil {
		return nil
	}
	return []string{"ids/take"}
}
