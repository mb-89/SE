package app

import (
	"slices"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/learn/notes"
	"se/internal/sedoc"
	"se/internal/settings"
	"se/internal/work"
)

// nextRequests gives next/get (WQ1.2) when there is a hub: the Work queue's part answers it, in the daemon or, with the
// hub off, in this process.
func nextRequests(x sio.IO) []string {
	if x.Hub == nil {
		return nil
	}
	return []string{work.NextName}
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

// noteRequests gives notes/add (LN1.1) when there is a hub: the Learn module's part answers it, in the daemon or, with
// the hub off, in this process.
func noteRequests(x sio.IO) []string {
	if x.Hub == nil {
		return nil
	}
	return []string{notes.AddName}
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
