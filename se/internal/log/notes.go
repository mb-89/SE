package log

import (
	"errors"
	"fmt"
	"slices"
	"sync"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/msg"
)

// NotesName is the request notes.go answers.
const NotesName = "notes/local"

// noteKey is the key of the note id in the bucket: the id itself (LOG1.4 L4).
func noteKey(id string) string { return id }

// Notes is the Log element's local notes (LOG1.3), in a bucket of the hub: Learn's fallback where the harness has
// no artifact tools.
type Notes struct {
	bucket hub.Bucket
	mu     sync.Mutex // one ask at a time, so a keep cannot race another keep of the same id
}

// NewNotes gives the notes on the notes bucket of the workspace (OpenNotes).
func NewNotes(bucket hub.Bucket) *Notes { return &Notes{bucket: bucket} }

// Serve answers notes/local on the port of the instance log until stop.
func (n *Notes) Serve(p sio.HubPort) (stop func(), err error) { return p.Answer(NotesName, n.Local) }

// Local answers one ask of notes/local. list answers the id and session of every kept note, never its text (LN1.6).
// keep stores the note and answers it without its text; the same note again is answered again, another note under its
// id is refused (N4, N5). return gives the whole note. delete removes it and answers its id and session, also when it
// is gone already (N6).
func (n *Notes) Local(ask msg.Message) ([]msg.Message, error) {
	if err := checkAsk(NotesName, "note", "a note message", ask); err != nil {
		return nil, err
	}
	a := ask.(*msg.Note)
	if a.Op == "list" {
		return n.list()
	}
	if err := noteID(a.ID); err != nil {
		return nil, err
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	switch a.Op {
	case "keep":
		return n.keep(a)
	case "return":
		kept, err := n.get(a.ID)
		if err != nil {
			return nil, err
		}
		return []msg.Message{kept}, nil
	case "delete":
		if err := n.bucket.Delete(noteKey(a.ID)); err != nil {
			return nil, storeRefusal(a.ID, err)
		}
		return []msg.Message{&msg.Note{ID: a.ID, Session: a.Session}}, nil
	}
	return nil, &msg.Refusal{Cause: fmt.Sprintf("notes/local got the op %q", a.Op),
		Expectation: "op keep, return, delete or list", Remedy: "send the note with its op"}
}

// list answers the kept notes in id order, each with its id and session only. An entry that is no note is left out:
// one bad entry does not hide the other notes.
func (n *Notes) list() ([]msg.Message, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	ids, err := n.bucket.Keys()
	if err != nil {
		return nil, storeRefusal("list", err)
	}
	slices.Sort(ids)
	out := []msg.Message{}
	for _, id := range ids {
		if noteID(id) != nil {
			continue
		}
		if kept, err := n.load(id); err == nil && kept != nil {
			out = append(out, &msg.Note{ID: id, Session: kept.Session})
		}
	}
	return out, nil
}

// keep stores the note a (N4).
func (n *Notes) keep(a *msg.Note) ([]msg.Message, error) {
	if a.Text == "" || a.Session == "" {
		return nil, &msg.Refusal{Cause: "notes/local got a keep of note " + a.ID + " with no text or no session",
			Expectation: "a keep with id, session and text", Remedy: "send the note's text and its session"}
	}
	note := &msg.Note{ID: a.ID, Session: a.Session, Step: a.Step, Path: a.Path, Text: a.Text,
		Disposition: a.Disposition}
	data, err := msg.Encode(note)
	if err != nil {
		return nil, err
	}
	old, err := n.load(a.ID)
	switch {
	case err != nil:
		return nil, err
	case old == nil:
		if _, err := n.bucket.Put(noteKey(a.ID), data); err != nil {
			return nil, storeRefusal(a.ID, err)
		}
	case *old != *note:
		return nil, &msg.Refusal{Cause: "notes/local keeps another note under the id " + a.ID,
			Expectation: "one note per id", Remedy: "give the new note a new id; the kept note stays"}
	}
	return []msg.Message{&msg.Note{ID: note.ID, Session: note.Session, Step: note.Step, Path: note.Path,
		Disposition: note.Disposition}}, nil
}

// get reads the kept note id. A missing note is refused with Q5.
func (n *Notes) get(id string) (*msg.Note, error) {
	kept, err := n.load(id)
	if err == nil && kept == nil {
		return nil, &msg.Refusal{Cause: "no local note " + id, Expectation: "a kept note",
			Remedy: "ask for a note that was kept with notes/local; it may have been deleted"}
	}
	return kept, err
}

// load reads the kept note id, without its op; nil when there is none.
func (n *Notes) load(id string) (*msg.Note, error) {
	data, _, err := n.bucket.Get(noteKey(id))
	if errors.Is(err, hub.ErrNoKey) {
		return nil, nil
	}
	if err != nil {
		return nil, storeRefusal(id, err)
	}
	var kept msg.Note
	if err := msg.DecodeInto(data, &kept); err != nil {
		return nil, &msg.Refusal{Cause: fmt.Sprintf("the local note %s cannot be read: %v", id, err),
			Expectation: "a note entry written by notes/local",
			Remedy:      "delete the note with notes/local and keep it again"}
	}
	kept.Op = ""
	return &kept, nil
}

// storeRefusal is the refusal of a store fault on the note id.
func storeRefusal(id string, err error) error {
	return &msg.Refusal{Cause: fmt.Sprintf("the local note %s: %v", id, err),
		Expectation: "the hub's notes bucket is readable and writable",
		Remedy:      stateRemedy}
}

// noteID refuses an id that is no key of the bucket, as session does for a session.
func noteID(id string) error {
	if err := session(id); err != nil {
		return &msg.Refusal{Cause: fmt.Sprintf("the note id %q is no key of the notes", id),
			Expectation: "a note id of letters, digits, \".\", \"_\" and \"-\"",
			Remedy:      "send the id that Learn gave the note"}
	}
	return nil
}
