package app

import (
	sio "se/internal/io"
	"se/internal/issues"
	"se/internal/pages"
)

// cockpitRepo gives owner/name of the remote origin on GitHub; "" for none.
func cockpitRepo(vc sio.VersionControl) string {
	if vc == nil {
		return ""
	}
	rs, err := vc.Remotes()
	if err != nil {
		return ""
	}
	for _, r := range rs {
		if r.Name != "origin" {
			continue
		}
		if repo, ok := issues.RepoOf(r.URL); ok {
			return repo
		}
	}
	return ""
}

// ServeCockpit answers pages/open on the port p of the module pages with the cockpit's link for the repository of vc,
// until stop.
func ServeCockpit(p sio.HubPort, vc sio.VersionControl) (stop func(), err error) {
	return pages.Serve(p, func() string { return cockpitRepo(vc) })
}
