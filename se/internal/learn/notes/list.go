package notes

import (
	"maps"
	"slices"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
)

// ListName is the request that gives the open notes with their text, to a person only.
const ListName = "notes/list"

// personOnly refuses an ask of notes/list that is not a person's.
func personOnly(ask msg.Message) error {
	r, err := request(ListName, ask)
	if err == nil && (r.Actor != "person" || r.Proof == "") {
		return msg.Refuse(errid.NotesPersonOnly, "notes/list is asked by "+r.Actor+", not by the person",
			"only the person reads the text of the open notes, with a proof (a page button or a typed command)",
			"the person types se note list in a terminal of their own; an agent collects the notes with se retro")
	}
	return err
}

// ListLocal answers notes/list from the store of this machine: each open note with its text, and one that does not read without.
func ListLocal(p sio.HubPort, ask msg.Message) ([]msg.Message, error) {
	if err := personOnly(ask); err != nil {
		return nil, err
	}
	open, unread, err := Read(p)
	if err != nil {
		return nil, err
	}
	var out []msg.Message
	for _, n := range open {
		out = append(out, &msg.Note{ID: n.ID, Session: n.Session, Text: n.Text})
	}
	for _, id := range slices.Sorted(maps.Keys(unread)) {
		out = append(out, &msg.Note{ID: id, Session: "unknown"}) // a note message names a session
	}
	return out, nil
}
