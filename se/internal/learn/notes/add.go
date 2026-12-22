// Package notes is the Learn element's note capture (LN1.1) and its store choice (LN1.2). It answers notes/add: it
// keeps the note in a private note store (Shared: the local store first, then the notes artifact), adds it to
// notes/open without its text, and answers "noted" at once.
package notes

import (
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"slices"
	"strings"
	"sync"

	sio "se/internal/io"
	"se/internal/msg"
)

// The names the note capture answers, calls and writes.
const (
	AddName      = "notes/add"
	LocalName    = "notes/local"
	OpenName     = "notes/open"
	MirrorName   = "notes/mirror" // the notes the artifact's binding saw: ids and sessions (LN1.6)
	SessionsName = "session/events"
	LogName      = "log/append"
)

// ShellSession is the session of a note that the person writes in a terminal, outside any chat.
const ShellSession = "terminal"

// Store is a private note store. Keep keeps the note (id, session, text) and says where it is (LN1.2).
type Store interface {
	Keep(note *msg.Note) (Kept, error)
}

// Kept is a kept note, without its text, and where it is.
type Kept struct {
	Note  *msg.Note
	Where string // for the log line: "<id> kept <Where>"
	Why   string // for the answer, when the note stays local: "noted <id> (<Why>)"; "" for none
}

// Mover is a store that moves notes later, on a session event (LN1.2).
type Mover interface {
	Move(session string)
}

// Local is the store on notes/local, the Log element's local notes store (LOG1.3).
type Local struct{ Port sio.HubPort }

// Keep calls notes/local with op keep.
func (s Local) Keep(n *msg.Note) (Kept, error) {
	a, err := s.Port.Call(LocalName, &msg.Note{Op: "keep", ID: n.ID, Session: n.Session, Text: n.Text})
	if err != nil {
		return Kept{}, err
	}
	k, err := kept(answerOf(a))
	return Kept{Note: k, Where: "locally"}, err
}

// Learn is the note capture of the Learn element. It holds notes/open, a set of {id, session} keyed by id.
type Learn struct {
	port  sio.HubPort
	store Store
	mu    sync.Mutex           // one add at a time, so two adds cannot lose each other's entry in notes/open
	open  map[string]*msg.Note // the notes kept here, saved, or found in the local store
	// mirror holds the notes the artifact's binding reports; closed the notes a collect closed, which a late
	// mirror does not bring back (LN1.6).
	mirror map[string]*msg.Note
	closed map[string]bool
	moved  func(session string) // tests: called after a session event moved the notes
}

// New gives the note capture on port, the port of the instance learn, with the shared store (LN1.2). saved is the value of
// notes/open that the element saved at its last idle stop (DEC-U41, N5); members that are not notes are skipped.
func New(port sio.HubPort, saved []msg.Message) *Learn {
	return NewWith(port, NewShared(port, saved), saved)
}

// NewWith gives the note capture on port with the store store.
func NewWith(port sio.HubPort, store Store, saved []msg.Message) *Learn {
	l := &Learn{port: port, store: store, open: map[string]*msg.Note{}, mirror: map[string]*msg.Note{},
		closed: map[string]bool{}}
	for _, m := range saved {
		if n, ok := m.(*msg.Note); ok && n.ID != "" {
			l.open[n.ID] = &msg.Note{ID: n.ID, Session: n.Session, Step: n.Step, Path: n.Path}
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
	stopAdd, err := l.port.Answer(AddName, l.Add)
	if err != nil {
		return nil, err
	}
	m, ok := l.store.(Mover)
	if !ok {
		return stopAdd, nil
	}
	stopWatch, err := l.port.Watch(SessionsName, func(v sio.Value) {
		for _, x := range v.Messages {
			if s, ok := x.(*msg.Session); ok && s.Session != "" {
				m.Move(s.Session)
				if l.moved != nil {
					l.moved(s.Session)
				}
			}
		}
	})
	if err != nil {
		stopAdd()
		return nil, err
	}
	return func() { stopWatch(); stopAdd() }, nil
}

// ID gives the id of the note text in session: "n-" and the first 12 hex digits of SHA-256 of the session, a
// newline and the text (N3). A retry of the same note gets the same id.
func ID(session, text string) string {
	sum := sha256.Sum256([]byte(session + "\n" + text))
	return "n-" + hex.EncodeToString(sum[:])[:12]
}

// Add answers one ask of notes/add (N2 to N8).
func (l *Learn) Add(ask msg.Message) ([]msg.Message, error) {
	r, err := request(AddName, ask)
	if err != nil {
		return nil, err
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
	note := &msg.Note{ID: ID(session, text), Session: session}

	l.mu.Lock()
	defer l.mu.Unlock()
	k, err := l.store.Keep(&msg.Note{ID: note.ID, Session: note.Session, Text: text})
	if err != nil {
		return nil, err
	}
	_, had := l.open[note.ID]
	wasClosed := l.closed[note.ID]
	l.open[note.ID] = note
	delete(l.closed, note.ID)
	if err := l.write(); err != nil {
		if !had {
			delete(l.open, note.ID)
		}
		l.closed[note.ID] = wasClosed
		return nil, err
	}
	// The log line is a trace only: a failed append does not undo a kept note (N7).
	_, _ = l.port.Call(LogName, &msg.Log{Session: note.Session, Kind: "note", Text: note.ID + " kept " + k.Where})
	text = "noted " + note.ID
	if k.Why != "" {
		text += " (" + k.Why + ")"
	}
	return []msg.Message{&msg.Answer{Text: text}}, nil
}

// view gives the open notes: the union by id of the notes kept here and the mirror's, less the closed ones (O4).
// A note in both counts once, with the entry kept here.
func (l *Learn) view() map[string]*msg.Note {
	all := make(map[string]*msg.Note, len(l.open)+len(l.mirror))
	for id, n := range l.mirror {
		if !l.closed[id] {
			all[id] = n
		}
	}
	maps.Copy(all, l.open)
	return all
}

// write writes notes/open: the open notes, sorted by id, never with their text.
func (l *Learn) write() error {
	all := l.view()
	ms := make([]msg.Message, 0, len(all))
	for _, id := range slices.Sorted(maps.Keys(all)) {
		ms = append(ms, all[id])
	}
	return l.port.Write(OpenName, ms...)
}

// Held gives the open notes with their text, as the retro reads them on the port of the instance learn. The text of a
// note that its store no longer gives stays empty.
func Held(p sio.HubPort) ([]*msg.Note, error) {
	v, err := p.Read(OpenName)
	if err != nil {
		return nil, err
	}
	var out []*msg.Note
	for _, m := range v.Messages {
		n, ok := m.(*msg.Note)
		if !ok {
			continue
		}
		if a, err := p.Call(LocalName, &msg.Note{Op: "return", ID: n.ID, Session: n.Session}); err == nil {
			if t, ok := answerOf(a).(*msg.Note); ok {
				n = t
			}
		}
		out = append(out, n)
	}
	return out, nil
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
