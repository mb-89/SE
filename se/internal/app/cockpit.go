package app

import (
	"strings"

	sio "se/internal/io"
	"se/internal/issues"
	"se/internal/msg"
	"se/internal/pages/data"
)

// The cockpit is se-flow's page: se cockpit, /se:cockpit and the agent's se_cockpit get its link for the project's
// repository from the daemon. No server starts, and no file of the page is in SE.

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
// until stop. Another page is refused: no element of this build serves it.
func ServeCockpit(p sio.HubPort, vc sio.VersionControl) (stop func(), err error) {
	return p.Answer(data.OpenName, func(ask msg.Message) ([]msg.Message, error) {
		page := ""
		if r, ok := ask.(*msg.Request); ok {
			page, _ = r.Args["page"].(string)
		}
		if p := strings.TrimSpace(page); p != "" && p != "cockpit" {
			return nil, &msg.Refusal{Cause: "no page " + p + " in this build", Expectation: "the page cockpit",
				Remedy: "se cockpit"}
		}
		return data.OpenCockpit(cockpitRepo(vc)), nil
	})
}
