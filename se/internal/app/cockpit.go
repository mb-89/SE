package app

import (
	"strings"

	sio "se/internal/io"
	"se/internal/issues"
	"se/internal/msg"
	"se/internal/pages/data"
)

// The cockpit is se-flow's page (the person, 21 Dec): se cockpit and the agent's se_cockpit answer pages/open with
// its link for the project's repository. No server starts, and no file of the page is in SE.

// cockpitInstance is the module of the wiring that answers pages/open.
const cockpitInstance = "pages"

// CockpitBase is the address of se-flow's dev page; the part after # names the repositories it shows.
const CockpitBase = "https://mb-89.github.io/se-flow/dev/"

// cockpitLink gives the cockpit's link for the repository of the remote origin; with no origin on GitHub, the bare
// page, which shows the person's stored list.
func cockpitLink(vc sio.VersionControl) string {
	if vc == nil {
		return CockpitBase
	}
	rs, err := vc.Remotes()
	if err != nil {
		return CockpitBase
	}
	for _, r := range rs {
		if r.Name != "origin" {
			continue
		}
		if repo, ok := issues.RepoOf(r.URL); ok {
			return CockpitBase + "#repos=" + repo
		}
	}
	return CockpitBase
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
		link := cockpitLink(x.VCS)
		return []msg.Message{&msg.Answer{Text: "the cockpit is se-flow's page: " + link, Link: link}}, nil
	}
}

// serveCockpit starts the answer to pages/open on the hub of x. It gives the requests it answers and the stop. With
// no hub, it answers none.
func serveCockpit(x sio.IO) (answered []string, stop func(), err error) {
	if x.Hub == nil {
		return nil, func() {}, nil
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
