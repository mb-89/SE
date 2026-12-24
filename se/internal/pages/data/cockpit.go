package data

import (
	sio "se/internal/io"
	"se/internal/io/vcport"
	"se/internal/msg"
)

// ServeCockpit answers pages/open on the port p of the module pages with the cockpit's link for the repository of vc,
// until stop.
func ServeCockpit(p sio.HubPort, vc vcport.VersionControl) (stop func(), err error) {
	return p.Answer(OpenName, func(ask msg.Message) ([]msg.Message, error) {
		repo, _ := sio.Origin(vc) // with no answer of git the link has no repository
		return AnswerOpen(repo, ask)
	})
}
