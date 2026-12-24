// Package notes is the Learn element's note capture (LN1.1). It answers notes/add: it keeps the note in the private
// store on this machine (notes/local), writes notes/open from what the store holds, without a text, and answers
// "noted" at once. se retro reads the open notes (Read) and closes them (Taken).
//
// Not connected, on purpose: the notes artifact (Shared, LN1.2, with se/internal/agent/notes) and the collectors with their reports (Collector,
// Reporter, LN1.3, LN1.4).
package notes

import (
	"errors"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
)

// The names the note capture answers, calls and writes.
const (
	AddName     = "notes/add"
	CollectName = "notes/collect"
	ListName    = "notes/list"
	DoneName    = "notes/done"
	LocalName   = "notes/local"
	OpenName    = "notes/open"
	LogName     = "log/append"
)

// ShellSession is the session of a note that the person writes in a terminal, outside any chat.
const ShellSession = "terminal"

// noNote stands for the id and the session of an ask that names no note (notes/local, list).
const noNote = "*"

// List calls notes/local with op list: the kept notes, by id, without their text. What the store holds is what is open.
func List(port sio.HubPort) ([]*msg.Note, error) {
	a, err := port.Call(LocalName, &msg.Note{Op: "list", ID: noNote, Session: noNote})
	if err != nil {
		return nil, err
	}
	out := make([]*msg.Note, 0, len(a))
	for _, m := range a {
		if n, ok := m.(*msg.Note); ok && n.ID != "" {
			out = append(out, &msg.Note{ID: n.ID, Session: n.Session, Step: n.Step, Path: n.Path})
		}
	}
	return out, nil
}

// Open is an open note with its text, for the person's own report on this machine. Path is the file that it is on, where it is a
// comment of a review.
type Open struct{ ID, Session, Text, Path string }

// Read gives the open notes with their text from notes/local, by id. unread names each note that does not read, with
// why.
func Read(port sio.HubPort) (open []Open, unread map[string]error, err error) {
	list, err := List(port)
	if err != nil {
		return nil, nil, err
	}
	unread = map[string]error{}
	for _, n := range list { // unbatched: the store gives one text per ask, and a retro reads few
		a, err := port.Call(LocalName, &msg.Note{Op: "return", ID: n.ID, Session: n.Session})
		if t := noteOf(a); err == nil && t != nil {
			open = append(open, Open{ID: n.ID, Session: n.Session, Text: t.Text, Path: n.Path})
		} else {
			unread[n.ID] = err
		}
	}
	return open, unread, nil
}

// Taken closes the notes that a retro took into its report: it deletes each from notes/local and writes notes/open.
func Taken(port sio.HubPort, taken []Open) error {
	var errs []error
	for _, n := range taken { // unbatched: the store deletes one note per ask
		if _, err := port.Call(LocalName, &msg.Note{Op: "delete", ID: n.ID, Session: n.Session}); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(append(errs, tell(port))...)
}

// tell writes notes/open from the list of the store, never with a text. Two may do it at once (two adds, an add and a
// retro): each lists again after its write, so the last one to write has written what the store holds.
func tell(port sio.HubPort) error {
	list, err := List(port)
	for range 10 {
		if err != nil {
			return err
		}
		ms := make([]msg.Message, len(list))
		for i, n := range list {
			ms[i] = n
		}
		if err := port.Write(OpenName, ms...); err != nil {
			return err
		}
		var now []*msg.Note
		if now, err = List(port); err == nil && slices.EqualFunc(list, now, func(a, b *msg.Note) bool { return a.ID == b.ID }) {
			return nil
		}
		list = now
	}
	return err
}

// ID gives the id of the note text in session: "n-" and the first 12 hex digits of SHA-256 of the session, a
// newline and the text (N3). A retry of the same note gets the same id.
func ID(session, text string) string { return api.NoteID(session, text) }

// Add answers one ask of notes/add on port, the port of the instance learn (N2 to N8).
func Add(port sio.HubPort, ask msg.Message) ([]msg.Message, error) {
	return add(port, ask, func(n *msg.Note) (string, string, error) { return "locally", "", keepLocal(port, n) }, func() error { return tell(port) })
}

// keepLocal keeps n in notes/local.
func keepLocal(port sio.HubPort, n *msg.Note) error {
	a, err := port.Call(LocalName, &msg.Note{Op: "keep", ID: n.ID, Session: n.Session, Path: n.Path, Text: n.Text})
	if err != nil {
		return err
	}
	return kept(noteOf(a))
}

// add answers one ask of notes/add: keep keeps the note and says where it is, and why it is not in the better place; count writes notes/open.
func add(port sio.HubPort, ask msg.Message, keep func(*msg.Note) (where, why string, err error), count func() error) ([]msg.Message, error) {
	r, err := request(AddName, ask)
	if err != nil {
		return nil, err
	}
	text, _ := r.Args["text"].(string)
	if strings.TrimSpace(text) == "" {
		return nil, msg.Refuse(errid.NotesNoText, "the note has no text", "a note with a text",
			"write the note after the command: /se:note <text>")
	}
	session := r.Session
	if session == "" && r.Actor == "person" { // the person's own shell has no session: the note is theirs all the same
		session = ShellSession
	}
	if session == "" {
		return nil, msg.Refuse(errid.NotesNoSession, "the note comes from no session", "a note with its session",
			"send the note from a session: /se:note in the agent, or se note in a session's shell")
	}
	on, _ := r.Args["path"].(string) // the file that a comment of a review is on
	id := ID(session, text)
	where, why, err := keep(&msg.Note{ID: id, Session: session, Path: on, Text: text})
	if err != nil {
		return nil, err
	}
	if count() != nil { // the note is kept, and the next note or retro counts it: no reason to send it again
		return []msg.Message{&msg.Answer{Text: "noted " + id + " (kept; SE cannot count the open notes now)"}}, nil
	}
	// The log line is a trace only: a failed append does not undo a kept note (N7).
	_, _ = port.Call(LogName, &msg.Log{Session: session, Kind: "note", Text: id + " kept " + where})
	text = "noted " + id
	if why != "" {
		text += " (" + why + ")"
	}
	return []msg.Message{&msg.Answer{Text: text}}, nil
}

// noteOf gives the one note of an answer, or nil.
func noteOf(a []msg.Message) *msg.Note {
	if len(a) != 1 {
		return nil
	}
	n, _ := a[0].(*msg.Note)
	return n
}

// kept refuses the answer of a keep that is no note with an id.
func kept(n *msg.Note) error {
	if n == nil || n.ID == "" {
		return msg.Refuse(errid.NotesNoId, "notes/local answered the keep with no note id",
			"notes/local answers a keep with the kept note's id",
			"check the Log element's notes store (LOG1.3), then send the note again")
	}
	return nil
}
