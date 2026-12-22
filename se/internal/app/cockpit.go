package app

import (
	"strings"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/issues"
	"se/internal/msg"
	"se/internal/pages"
	"se/internal/pages/data"
)

// The cockpit is se-flow's page (the person, 21 Dec): se cockpit and the agent's se_cockpit answer pages/open with
// its link for the project's repository. No server starts, and no file of the page is in SE.

// cockpitInstance is the module of the wiring that answers pages/open.
const cockpitInstance = pages.ModuleName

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

// openCockpit answers one ask of pages/open: the cockpit's link. Another page is refused: no element of this build
// serves it.
func openCockpit(x sio.IO) func(msg.Message) ([]msg.Message, error) {
	return func(ask msg.Message) ([]msg.Message, error) {
		page := ""
		if r, ok := ask.(*msg.Request); ok {
			page, _ = r.Args["page"].(string)
		}
		if p := strings.TrimSpace(page); p != "" && p != "cockpit" {
			return nil, &msg.Refusal{Cause: "no page " + p + " in this build", Expectation: "the page cockpit",
				Remedy: "se cockpit"}
		}
		return data.OpenCockpit(cockpitRepo(x.VCS)), nil
	}
}

// serveCockpit starts the answer to pages/open on the hub of x. It gives the requests it answers and the stop. With
// no hub, it answers none.
func serveCockpit(x sio.IO) (answered []string, stop func(), err error) {
	if x.Hub == nil {
		return nil, func() {}, nil
	}
	if hub.Resident(x.Hub) {
		return []string{data.OpenName}, func() {}, nil
	}
	p, err := x.Hub.Port(cockpitInstance)
	if err != nil {
		return nil, nil, err
	}
	s, err := p.Answer(data.OpenName, openCockpit(x))
	if err != nil {
		return nil, nil, err
	}
	return []string{data.OpenName}, s, nil
}
