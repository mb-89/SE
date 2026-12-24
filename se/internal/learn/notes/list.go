package notes

// This file is what one reads and closes: notes/list gives the open notes with their text to a person only, and notes/done closes some.

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
)

// request checks that ask is a request of name in a version this se reads.
func request(name string, ask msg.Message) (*msg.Request, error) {
	r, ok := ask.(*msg.Request)
	if !ok {
		return nil, msg.Refuse(errid.MsgType, fmt.Sprintf("%s got a %s message", name, msg.NameOf(ask)),
			"a request message", "send a request on "+name)
	}
	if want := msg.Version("request"); r.V != 0 && r.V != want {
		return nil, msg.Refuse(errid.MsgVersion, fmt.Sprintf("request v%d is not the version this se reads (v%d)", r.V, want),
			fmt.Sprintf("request with v %d", want),
			"update se on this machine, so that every process on the hub reads the same versions").See(msg.Contracts)
	}
	return r, nil
}

// personOnly refuses an ask of notes/list that is not a person's.
func personOnly(ask msg.Message) error {
	r, err := request(ListName, ask)
	if err == nil && (r.Actor != "person" || r.Proof == "") {
		return msg.Refuse(errid.NotesPersonOnly, "nothing proves that the person asks: "+asker(r),
			"only the person reads the text of the open notes, with a proof (a page button or a typed command)",
			"the person types se note list in a terminal of their own; an agent collects the notes with se retro")
	}
	return err
}

// asker says where an ask came from that is not the person's.
func asker(r *msg.Request) string {
	if r.Actor == "person" {
		return "a session started this shell"
	}
	return "it comes from the " + r.Actor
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

// Done answers notes/done from the store of this machine: it closes the open notes that ids names, once somebody says what became of
// them (F54.c). The log keeps the words, and with one wrong number it closes none.
func Done(p sio.HubPort, ask msg.Message) ([]msg.Message, error) {
	r, err := request(DoneName, ask)
	if err != nil {
		return nil, err
	}
	why, _ := r.Args["why"].(string)
	ids, _ := r.Args["ids"].(string)
	open, _, err := Read(p)
	if err != nil {
		return nil, err
	}
	var closing []Open
	for _, id := range strings.FieldsFunc(ids, func(c rune) bool { return c == ',' || unicode.IsSpace(c) }) {
		i := slices.IndexFunc(open, func(n Open) bool { return n.ID == id })
		if i < 0 {
			return nil, msg.Refuse(errid.NotesUnknown, "no open note has the number "+id+"; none is closed", "the number of an open note, such as n-1a2b3c4d5e6f",
				"the person finds it with se note list; an agent has the number from the answer that made the note, or from se retro")
		}
		closing = append(closing, open[i])
	}
	if len(closing) == 0 || strings.TrimSpace(why) == "" {
		return nil, msg.Refuse(errid.NotesUnknown, "no note is named, or nothing says what became of it", "the number of an open note, and what became of it",
			`se note done <number> --why "<what became of it>"`)
	}
	if err := Taken(p, closing); err != nil {
		return nil, err
	}
	for _, n := range closing { // unbatched: one line of the log for each note
		_, _ = p.Call(LogName, &msg.Log{Session: n.Session, Kind: "note", Text: n.ID + " done: " + strings.Join(strings.Fields(why), " ")})
	}
	return []msg.Message{&msg.Answer{Text: count(len(closing), "note is", "notes are") + " done; " + count(len(open)-len(closing), "stays", "stay") + " open"}}, nil
}

// count gives "1 entry" or "3 entries".
func count(n int, one, more string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, more)
}
