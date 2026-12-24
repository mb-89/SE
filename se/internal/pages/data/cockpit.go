package data

import (
	sio "se/internal/io/port"
	"se/internal/msg"
)

// ServeCockpit answers pages/open on the port p of the module pages with the cockpit's link for the repository of vc,
// until stop.
func ServeCockpit(p sio.HubPort, vc interface{ Remotes() ([]sio.Remote, error) }) (stop func(), err error) {
	return p.Answer(OpenName, func(ask msg.Message) ([]msg.Message, error) {
		repo, _ := sio.Origin(vc) // with no answer of git the link has no repository
		return AnswerOpen(repo, ask)
	})
}
