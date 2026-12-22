// Package notes is the Learn element's note capture (LN1.1). It answers notes/add: it keeps the note in the private
// store on this machine (Local, notes/local), writes notes/open from what the store holds, without a text, and answers
// "noted" at once. se retro reads the open notes and closes them (Taken).
//
// Not connected, on purpose: the notes artifact (Shared, LN1.2, with se/internal/agent/notes) and the collectors with
// their reports (Collector, Reporter, LN1.3, LN1.4). No program of SE runs them. One local store does the job today; a
// queue for the artifact that no session drains would only lose notes.
package notes

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
	"se/internal/msg"
)

// The names the note capture answers, calls and writes.
const (
	AddName      = "notes/add"
	LocalName    = "notes/local"
	OpenName     = "notes/open"
	SessionsName = "session/events"
	LogName      = "log/append"
)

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

// Lister is a store that tells which notes it holds: notes/open is then its list, and nothing is remembered beside it.
type Lister interface {
	List() ([]*msg.Note, error)
}

// Local is the store on notes/local, the Log element's local notes store (LOG1.3).
type Local struct{ Port sio.HubPort }

// noNote stands for the id and the session of an ask that names no note (notes/local, list).
const noNote = "*"

// List calls notes/local with op list: the kept notes, by id, without their text.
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
		if t, ok := answerOf(a).(*msg.Note); err == nil && ok {
			open = append(open, Open{ID: n.ID, Session: n.Session, Text: t.Text})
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
	_, err := tell(port, Local{Port: port})
	return errors.Join(append(errs, err)...)
}

// tell writes notes/open from the list of the store and gives that list. Two processes may do it at once (an add, a
// retro): each lists again after its write, so the last one to write has written what the store holds.
func tell(port sio.HubPort, s Lister) ([]*msg.Note, error) {
	list, err := s.List()
	for range 10 {
		if err != nil {
			return nil, err
		}
		ms := make([]msg.Message, len(list))
		for i, n := range list {
			ms[i] = n
		}
		if err := port.Write(OpenName, ms...); err != nil {
			return nil, err
		}
		var now []*msg.Note
		if now, err = s.List(); err == nil && slices.EqualFunc(list, now, func(a, b *msg.Note) bool { return a.ID == b.ID }) {
			return list, nil
		}
		list = now
	}
	return list, err
}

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
	mu    sync.Mutex // one add at a time, so two adds cannot lose each other's entry in notes/open
	open  map[string]*msg.Note
	moved func(session string) // tests: called after a session event moved the notes
}

// New gives the note capture on port, the port of the instance learn, with the shared store (LN1.2). saved is the value of
// notes/open that the element saved at its last idle stop (DEC-U41, N5); members that are not notes are skipped.
func New(port sio.HubPort, saved []msg.Message) *Learn {
	return NewWith(port, NewShared(port, saved), saved)
}

// NewWith gives the note capture on port with the store store.
func NewWith(port sio.HubPort, store Store, saved []msg.Message) *Learn {
	l := &Learn{port: port, store: store, open: map[string]*msg.Note{}}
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

// Start answers notes/add on the port until stop, and writes notes/open from the store: at once, or as soon as the store
// answers, looking again each wait of the clock c.
func (l *Learn) Start(c sio.Clock) (stop func(), err error) {
	stopAdd, err := l.port.Answer(AddName, l.Add)
	if err != nil {
		return nil, err
	}
	done := make(chan struct{})
	go func() {
		for wait := 50 * time.Millisecond; ; wait = min(2*wait, time.Minute) {
			next := c.After(wait) // asked before the look, so that no turn of the clock is missed
			l.mu.Lock()
			err := l.write()
			l.mu.Unlock()
			if err == nil {
				return
			}
			select {
			case <-done:
				return
			case <-next:
			}
		}
	}()
	return func() { close(done); stopAdd() }, nil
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
	session := cmp.Or(r.Session, "shell") // a shell has no session of its own
	note := &msg.Note{ID: ID(session, text), Session: session}

	l.mu.Lock()
	defer l.mu.Unlock()
	k, err := l.store.Keep(&msg.Note{ID: note.ID, Session: note.Session, Text: text})
	if err != nil {
		return nil, err
	}
	_, had := l.open[note.ID]
	l.open[note.ID] = note
	if err := l.write(); err != nil {
		if _, ok := l.store.(Lister); ok { // the note is kept, and the next look counts it: no reason to send it again
			return []msg.Message{&msg.Answer{Text: "noted " + note.ID + " (kept; SE cannot count the open notes now)"}}, nil
		}
		if !had {
			delete(l.open, note.ID)
		}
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

// write writes notes/open: the open notes, sorted by id, never with their text. A store that lists its notes says
// which are open.
func (l *Learn) write() error {
	if s, ok := l.store.(Lister); ok {
		list, err := tell(l.port, s)
		if err != nil {
			return err
		}
		clear(l.open)
		for _, n := range list {
			l.open[n.ID] = n
		}
		return nil
	}
	ms := make([]msg.Message, 0, len(l.open))
	for _, id := range slices.Sorted(maps.Keys(l.open)) {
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
