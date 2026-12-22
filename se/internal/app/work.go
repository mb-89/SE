package app

import (
	"path/filepath"
	"slices"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/sedoc"
	"se/internal/settings"
	"se/internal/work"
)

// The answer of the Work queue that `se mcp` runs on the machine's hub, so the agent's tools reach it: next/get, with
// the Work module's writer of work/state (WQ1.2). The Work queue module takes it over when it runs in the hub
// (DEC-U46); then this file goes.

// workInstance is the module of the wiring that answers next/get.
const workInstance = work.ModuleName

// serveNext runs the Work module on the hub of x (WQ1.2): its writer of work/state and its answer to next/get. What
// the module reads, vc/read and steps/resolved, the daemon's parts give (PS1.5). It gives the requests it answers and
// the stop. With no hub, it answers none.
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
	var s func()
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
