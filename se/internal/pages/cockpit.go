package pages

import (
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
)

// The cockpit is se-flow's page: se cockpit, /se:cockpit and the agent's se_cockpit get its link for the project's
// repository from the daemon. No server starts, and no page is in SE.

// OpenName is the request that Pages answers.
const OpenName = "pages/open"

// CockpitBase is the address of se-flow's dev page (the person, 21 Dec); the part after # names the repositories it
// shows.
const CockpitBase = "https://mb-89.github.io/se-flow/dev/"

// CockpitLink gives the cockpit's link for the repository owner/name; with none, the bare page, which shows the
// person's stored list.
func CockpitLink(repo string) string {
	if repo == "" {
		return CockpitBase
	}
	return CockpitBase + "#repos=" + repo
}

// Serve answers pages/open on the port p with the link for the repository owner/name that repo gives, until stop.
func Serve(p sio.HubPort, repo func() string) (stop func(), err error) {
	return p.Answer(OpenName, func(ask msg.Message) ([]msg.Message, error) {
		page := ""
		if r, ok := ask.(*msg.Request); ok {
			page, _ = r.Args["page"].(string)
		}
		if page = strings.TrimSpace(page); page != "" && page != "cockpit" {
			return nil, &msg.Refusal{Cause: "no page " + page + " in this build", Expectation: "the page cockpit",
				Remedy: "se cockpit"}
		}
		link := CockpitLink(repo())
		return []msg.Message{&msg.Answer{Text: "the cockpit is se-flow's page: " + link, Link: link}}, nil
	})
}
