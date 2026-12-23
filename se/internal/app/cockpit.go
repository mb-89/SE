package app

import (
	"strings"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/issues"
	"se/internal/msg"
	"se/internal/pages/data"
)

// The cockpit is se-flow's page: se cockpit, /se:cockpit and the agent's se_cockpit get its link for the project's
// repository from the daemon. No server starts, and no file of the page is in SE.

// ServeCockpit answers pages/open on the port p of the module pages with the cockpit's link for the repository of vc,
// until stop. Another page is refused: it is a file, and pages/snapshot makes it.
func ServeCockpit(p sio.HubPort, vc sio.VersionControl) (stop func(), err error) {
	return p.Answer(data.OpenName, func(ask msg.Message) ([]msg.Message, error) {
		page := ""
		if r, ok := ask.(*msg.Request); ok {
			page, _ = r.Args["page"].(string)
		}
		if p := strings.TrimSpace(page); p != "" && p != "cockpit" {
			return nil, msg.Refuse(errid.PagesUnknown, "no page "+p+" to open", "the page cockpit",
				"se cockpit; se snapshot "+p+" makes a page of SE as a file")
		}
		repo, _ := issues.Origin(vc) // with no answer of git the link has no repository
		return data.OpenCockpit(repo), nil
	})
}
