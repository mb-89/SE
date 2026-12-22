// Package notes is the Learn element's note capture (LN1.1). It answers notes/add: it keeps the note in the private
// store on this machine (notes/local), writes notes/open from what the store holds, without a text, and answers "noted"
// at once. se retro reads the open notes (Read) and closes them (Taken).
package notes

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"slices"
	"strings"
	"sync"

	sio "se/internal/io"
	"se/internal/msg"
)

// The names the note capture answers, calls and writes.
const (
	AddName   = "notes/add"
	LocalName = "notes/local"
	OpenName  = "notes/open"
	LogName   = "log/append"
)

// ShellSession is the session of a note that the person writes in a terminal, outside any chat.
const ShellSession = "terminal"

// noNote stands for the id and the session of an ask that names no note (notes/local, list).
const noNote = "*"

// Store is the private store of the notes. What it holds is what is open.
type Store interface {
	Keep(n *msg.Note) error
	List() ([]*msg.Note, error) // by id, without their text
}

// Local is the store on notes/local, the Log element's notes store (LOG1.3).
type Local struct{ Port sio.HubPort }

// Keep keeps the note n, with its text.
func (s Local) Keep(n *msg.Note) error {
	a, err := s.Port.Call(LocalName, &msg.Note{Op: "keep", ID: n.ID, Session: n.Session, Text: n.Text})
	if err != nil {
		return err
	}
	return kept(a)
}

// List gives the kept notes.
func (s Local) List() ([]*msg.Note, error) {
	a, err := s.Port.Call(LocalName, &msg.Note{Op: "list", ID: noNote, Session: noNote})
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

// kept reads the answer of a keep: one note with an id.
func kept(a []msg.Message) error {
	if len(a) == 1 {
		if n, ok := a[0].(*msg.Note); ok && n.ID != "" {
			return nil
		}
	}
	return &msg.Refusal{Cause: "notes/local answered the keep with no note id",
		Expectation: "notes/local answers a keep with the kept note's id",
		Remedy:      "check the Log element's notes store (LOG1.3), then send the note again"}
}

// Open is an open note with its text, for the person's own report on this machine.
type Open struct{ ID, Session, Text string }

// Read gives the open notes with their text from notes/local, by id. unread names each note that does not read, with
// why.
func Read(port sio.HubPort) (open []Open, unread map[string]error, err error) {
	list, err := Local{Port: port}.List()
	if err != nil {
		return nil, nil, err
	}
	unread = map[string]error{}
	for _, n := range list { // unbatched: the store gives one text per ask, and a retro reads few
		a, err := port.Call(LocalName, &msg.Note{Op: "return", ID: n.ID, Session: n.Session})
		if err == nil && len(a) == 1 {
			if t, ok := a[0].(*msg.Note); ok {
				open = append(open, Open{ID: n.ID, Session: n.Session, Text: t.Text})
				continue
			}
		}
		unread[n.ID] = err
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
	return errors.Join(append(errs, tell(port, Local{Port: port}))...)
}

// tell writes notes/open from the list of the store. Two processes may do it at once (an add, a retro): each lists
// again after its write, so the last one to write has written what the store holds.
func tell(port sio.HubPort, s Store) error {
	list, err := s.List()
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
		if now, err = s.List(); err == nil && slices.EqualFunc(list, now, func(a, b *msg.Note) bool { return a.ID == b.ID }) {
			return nil
		}
		list = now
	}
	return err
}

// Learn is the note capture of the Learn element.
type Learn struct {
	port  sio.HubPort
	store Store
	mu    sync.Mutex // one add at a time
}

// New gives the note capture on port, the port of the instance learn, with the store store.
func New(port sio.HubPort, store Store) *Learn { return &Learn{port: port, store: store} }

// Serve writes notes/open from the store, so readers see the notes of an earlier run, and answers notes/add on the port
// until stop.
func (l *Learn) Serve() (stop func(), err error) {
	if err := tell(l.port, l.store); err != nil {
		return nil, err
	}
	return l.port.Answer(AddName, l.Add)
}

// ID gives the id of the note text in session: "n-" and the first 12 hex digits of SHA-256 of the session, a
// newline and the text (N3). A retry of the same note gets the same id.
func ID(session, text string) string {
	sum := sha256.Sum256([]byte(session + "\n" + text))
	return "n-" + hex.EncodeToString(sum[:])[:12]
}

// Add answers one ask of notes/add (N2 to N8).
func (l *Learn) Add(ask msg.Message) ([]msg.Message, error) {
	r, ok := ask.(*msg.Request)
	if !ok {
		return nil, &msg.Refusal{Cause: AddName + " got a " + msg.NameOf(ask), Expectation: "a request",
			Remedy: "send a request message"}
	}
	text, _ := r.Args["text"].(string)
	if strings.TrimSpace(text) == "" {
		return nil, &msg.Refusal{Cause: "the note has no text", Expectation: "a note with a text",
			Remedy: "write the note after the command: /se:note <text>"}
	}
	session := r.Session
	if session == "" && r.Actor == "person" { // the person's own shell has no session: the note is theirs all the same
		session = ShellSession
	}
	if session == "" {
		return nil, &msg.Refusal{Cause: "the note comes from no session", Expectation: "a note with its session",
			Remedy: "send the note from a session: /se:note in the agent, or se note in a session's shell"}
	}
	id := ID(session, text)

	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.store.Keep(&msg.Note{ID: id, Session: session, Text: text}); err != nil {
		return nil, err
	}
	said := "noted " + id
	if err := tell(l.port, l.store); err != nil { // the note is kept, and the next note or retro counts it: no reason to send it again
		said += " (kept; SE cannot count the open notes now)"
	}
	// The log line is a trace only: a failed append does not undo a kept note (N7).
	_, _ = l.port.Call(LogName, &msg.Log{Session: session, Kind: "note", Text: id + " kept locally"})
	return []msg.Message{&msg.Answer{Text: said}}, nil
}
