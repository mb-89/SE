// Package notes is the Learn element's note capture (LN1.1). It answers notes/add: it keeps the note in a private
// note store (today the local store of the Log, notes/local), adds it to notes/open without its text, and answers
// "noted" at once.
package notes

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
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

// Store is a private note store. Keep keeps the note (id, session, text) and gives the kept note without its text.
// Where names the store in the log line ("locally"). Today there is one store, Local; the artifact store
// (notes/artifact) is added behind this interface once the SP8 spike reports.
type Store interface {
	Keep(note *msg.Note) (*msg.Note, error)
	Where() string
}

// Local is the store on notes/local, the Log element's local notes store (LOG1.3).
type Local struct{ Port sio.HubPort }

// Keep calls notes/local with op keep.
func (s Local) Keep(n *msg.Note) (*msg.Note, error) {
	a, err := s.Port.Call(LocalName, &msg.Note{Op: "keep", ID: n.ID, Session: n.Session, Text: n.Text})
	if err != nil {
		return nil, err
	}
	return kept(answerOf(a))
}

// Where gives "locally".
func (Local) Where() string { return "locally" }

// Learn is the note capture of the Learn element. It holds notes/open, a set of {id, session} keyed by id.
type Learn struct {
	port  sio.HubPort
	store Store
	mu    sync.Mutex // one add at a time, so two adds cannot lose each other's entry in notes/open
	open  map[string]*msg.Note
}

// New gives the note capture on port, the port of the instance learn, with the local store. saved is the value of
// notes/open that the element saved at its last idle stop (DEC-U41, N5); members that are not notes are skipped.
func New(port sio.HubPort, saved []msg.Message) *Learn {
	return NewWith(port, Local{Port: port}, saved)
}

// NewWith gives the note capture on port with the store store.
func NewWith(port sio.HubPort, store Store, saved []msg.Message) *Learn {
	l := &Learn{port: port, store: store, open: map[string]*msg.Note{}}
	for _, m := range saved {
		if n, ok := m.(*msg.Note); ok && n.ID != "" {
			l.open[n.ID] = &msg.Note{ID: n.ID, Session: n.Session, Step: n.Step, Path: n.Path,
				Disposition: n.Disposition}
		}
	}
	return l
}

// Serve writes the saved notes/open, so readers see it, and answers notes/add on the port until stop.
func (l *Learn) Serve() (stop func(), err error) {
	l.mu.Lock()
	err = l.write()
	l.mu.Unlock()
	if err != nil {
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
		return nil, &msg.Refusal{Cause: fmt.Sprintf("notes/add got a %s message", msg.NameOf(ask)),
			Expectation: "a request message", Remedy: "send a request on notes/add"}
	}
	if want := msg.Version("request"); r.V != 0 && r.V != want {
		return nil, &msg.Refusal{Cause: fmt.Sprintf("request v%d is not the version this se reads (v%d)", r.V, want),
			Expectation: fmt.Sprintf("request with v %d", want),
			Remedy:      "update se on this machine, so that every process on the hub reads the same versions",
			Link:        msg.Contracts}
	}
	text, _ := r.Args["text"].(string)
	if strings.TrimSpace(text) == "" {
		return nil, &msg.Refusal{Cause: "the note has no text", Expectation: "a note with a text",
			Remedy: "write the note after the command: /se:note <text>"}
	}
	if r.Session == "" {
		return nil, &msg.Refusal{Cause: "the note comes from no session", Expectation: "a note with its session",
			Remedy: "send the note from a session: /se:note in the agent, or se note in a session's shell"}
	}
	note := &msg.Note{ID: ID(r.Session, text), Session: r.Session}

	l.mu.Lock()
	defer l.mu.Unlock()
	if _, err := l.store.Keep(&msg.Note{ID: note.ID, Session: note.Session, Text: text}); err != nil {
		return nil, err
	}
	_, had := l.open[note.ID]
	l.open[note.ID] = note
	if err := l.write(); err != nil {
		if !had {
			delete(l.open, note.ID)
		}
		return nil, err
	}
	// The log line is a trace only: a failed append does not undo a kept note (N7).
	_, _ = l.port.Call(LogName, &msg.Log{Session: note.Session, Kind: "note", Text: note.ID + " kept " + l.store.Where()})
	return []msg.Message{&msg.Answer{Text: "noted " + note.ID}}, nil
}

// write writes notes/open: the open notes, sorted by id, never with their text.
func (l *Learn) write() error {
	ids := make([]string, 0, len(l.open))
	for id := range l.open {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	ms := make([]msg.Message, 0, len(ids))
	for _, id := range ids {
		ms = append(ms, l.open[id])
	}
	return l.port.Write(OpenName, ms...)
}

// answerOf gives the one message of an answer, or nil.
func answerOf(a []msg.Message) msg.Message {
	if len(a) != 1 {
		return nil
	}
	return a[0]
}

// kept reads the answer of a keep: a note with an id.
func kept(m msg.Message) (*msg.Note, error) {
	n, ok := m.(*msg.Note)
	if !ok || n.ID == "" {
		return nil, &msg.Refusal{Cause: "notes/local answered the keep with no note id",
			Expectation: "notes/local answers a keep with the kept note's id",
			Remedy:      "check the Log element's notes store (LOG1.3), then send the note again"}
	}
	return n, nil
}
