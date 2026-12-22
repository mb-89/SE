package app

import (
	"slices"

	"se/internal/help"
	"se/internal/learn/notes"
	"se/internal/pages/data"
	"se/internal/sedoc"
	"se/internal/settings"
	"se/internal/work"
)

// answeredBy gives the Answered function of the command line for the requests given.
func answeredBy(requests []string) func(string) bool {
	return func(r string) bool { return slices.Contains(requests, r) }
}

// daemonRequests gives the requests that the daemon's parts answer in each workspace; with the hub off this process
// runs the same parts itself.
func daemonRequests() []string {
	return []string{sedoc.CreateName, sedoc.PatchName, sedoc.GetName, sedoc.RenderName, sedoc.TrustName, settings.GetName, settings.SetName,
		"ids/take", help.Name, notes.AddName, data.OpenName, work.NextName}
}
