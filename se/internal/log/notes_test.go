package log

import (
	"strings"
	"testing"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/fakehub"
)

const keepAsk = "note/keep-a-note-locally.yaml"

// notesOn gives the notes store on a fake hub as the instance log, on the fake door store.
func notesOn(t *testing.T, bucket hub.Bucket) *fakehub.Hub {
	t.Helper()
	h := fakehub.New(t, "log")
	stop, err := NewNotes(bucket).Serve(h.Port())
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	t.Cleanup(stop)
	return h
}

func keepAskOf(t *testing.T) *msg.Note { return kit.Load(t, keepAsk)[0].(*msg.Note) }

// note asks notes/local with op on the note id n-1 of the example, and gives the one note of the answer.
func note(t *testing.T, h *fakehub.Hub, op string) (*msg.Note, error) {
	t.Helper()
	ask := keepAskOf(t)
	ask.Op = op
	if op != "keep" {
		ask.Text = ""
	}
	a, err := h.Ask(NotesName, ask)
	if err != nil {
		return nil, err
	}
	if len(a) != 1 {
		t.Fatalf("%s: the answer holds %d notes", op, len(a))
	}
	return a[0].(*msg.Note), nil
}

// N-1, contract test 1: notes/local answers example "a session without artifact tools": id n-1; the answer meets
// guarantee and the kit; the element makes no call.
func TestContractNotesAnswersTheExample(t *testing.T) {
	h := notesOn(t, newBucket(t))
	a, err := h.Ask(NotesName, keepAskOf(t))
	if err != nil || len(a) != 1 {
		t.Fatalf("Ask: %v %v", a, err)
	}
	kit.Sends(t, a[0], "note/a-note-kept-locally.yaml")
	if n := a[0].(*msg.Note); n.ID != "n-1" || n.Text != "" || n.Op != "" {
		t.Errorf("the answer: %+v; want id n-1, no text and no op", n)
	}
	if m := h.Made(); len(m) != 0 {
		t.Errorf("the element made calls: %+v", m)
	}
	h.Done()
}

// N-2, contract test 2: the first example's ask with v: 2 is refused with Q5, through the hub and by the element.
func TestContractNotesRefusesNewer(t *testing.T) {
	store := newBucket(t)
	h := notesOn(t, store)
	_, err := h.AskRaw(NotesName, kit.Newer(t, keepAsk))
	if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Remedy, "update se") {
		t.Errorf("the remedy: %q", r.Remedy)
	}
	ask := keepAskOf(t)
	ask.V = 2
	_, err = NewNotes(store).Local(ask)
	kit.Refused(t, err)
	if _, _, err := store.Get("n-1"); err == nil {
		t.Error("a newer ask was kept")
	}
}

// N-3, the card (G4): a note survives a restart. A note kept by one element is returned, with its text, by a new
// element on the same bucket after the hub stopped and started.
func TestNoteSurvivesARestart(t *testing.T) {
	r := newRig(t)
	if _, err := note(t, notesOn(t, r.notes()), "keep"); err != nil {
		t.Fatal(err)
	}
	r.restart()
	n, err := note(t, notesOn(t, r.notes()), "return")
	if err != nil {
		t.Fatal(err)
	}
	want := keepAskOf(t)
	if n.ID != want.ID || n.Session != want.Session || n.Text != want.Text || n.Op != "" {
		t.Errorf("the note after a restart: %+v; want %+v without op", n, want)
	}
}

// N-4: the same note again is answered; another note under its id is refused, and the first stays.
func TestKeepTwice(t *testing.T) {
	h := notesOn(t, newBucket(t))
	for range 2 {
		if _, err := note(t, h, "keep"); err != nil {
			t.Fatalf("keep: %v", err)
		}
	}
	other := keepAskOf(t)
	other.Text = "another note"
	_, err := h.Ask(NotesName, other)
	if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Cause, "n-1") {
		t.Errorf("the refusal does not name the id: %v", r)
	}
	if n, err := note(t, h, "return"); err != nil || n.Text != keepAskOf(t).Text {
		t.Errorf("the first note: %+v %v", n, err)
	}
}

// N-5: return gives the text; after a delete, return is refused; a second delete is answered.
func TestReturnAndDelete(t *testing.T) {
	h := notesOn(t, newBucket(t))
	_, err := note(t, h, "return")
	if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Cause, "n-1") {
		t.Errorf("return of a missing note: %v", r)
	}
	if _, err := note(t, h, "keep"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		n, err := note(t, h, "delete")
		if err != nil || n.ID != "n-1" || n.Session != "s-41" || n.Text != "" {
			t.Errorf("delete: %+v %v", n, err)
		}
		_, err = note(t, h, "return")
		kit.Refused(t, err)
	}
}

// N-6: a bad id, a keep with no text, no op and another type are refused with Q5; nothing is kept.
func TestBadNoteAsks(t *testing.T) {
	store := newBucket(t)
	n := NewNotes(store)
	for _, id := range []string{"../x", "a/b", `a\b`, "..", "."} {
		ask := keepAskOf(t)
		ask.ID = id
		_, err := n.Local(ask)
		kit.Refused(t, err)
	}
	ask := keepAskOf(t)
	ask.Text = ""
	_, err := n.Local(ask)
	kit.Refused(t, err)
	ask = keepAskOf(t)
	ask.Op = ""
	_, err = n.Local(ask)
	kit.Refused(t, err)
	ask = keepAskOf(t)
	ask.Session = ""
	_, err = n.Local(ask)
	kit.Refused(t, err)
	_, err = n.Local(kit.Load(t, "log/an-operation.yaml")[0])
	kit.Refused(t, err)
	if _, _, err := store.Get("n-1"); err == nil {
		t.Error("a bad ask was kept")
	}
}

// T2 TestListGivesNoText (LN1.6): list answers each kept note's id and session, never its text, in id order; an
// empty store gives an empty list.
func TestListGivesNoText(t *testing.T) {
	h := notesOn(t, newBucket(t))
	if a, err := h.Ask(NotesName, &msg.Note{Op: "list"}); err != nil || len(a) != 0 {
		t.Fatalf("list of an empty store: %v %v; want an empty answer", a, err)
	}
	for _, id := range []string{"n-2", "n-1"} {
		ask := keepAskOf(t)
		ask.ID = id
		if _, err := h.Ask(NotesName, ask); err != nil {
			t.Fatalf("keep %s: %v", id, err)
		}
	}
	a, err := h.Ask(NotesName, &msg.Note{Op: "list"})
	if err != nil || len(a) != 2 {
		t.Fatalf("list: %v %v; want two notes", a, err)
	}
	for i, id := range []string{"n-1", "n-2"} {
		n := a[i].(*msg.Note)
		if n.ID != id || n.Session != "s-41" || n.Text != "" || n.Op != "" {
			t.Errorf("list entry %d: %+v; want %s, session s-41, no text, no op", i, n, id)
		}
	}
	h.Done()
}

// An entry that is no note is skipped: one bad entry does not hide the other notes.
func TestListSkipsWhatIsNoNote(t *testing.T) {
	store := newBucket(t)
	if _, err := store.Put("n-9", []byte("not json")); err != nil {
		t.Fatal(err)
	}
	h := notesOn(t, store)
	if _, err := h.Ask(NotesName, keepAskOf(t)); err != nil {
		t.Fatalf("keep: %v", err)
	}
	a, err := h.Ask(NotesName, &msg.Note{Op: "list"})
	if err != nil || len(a) != 1 || a[0].(*msg.Note).ID != "n-1" {
		t.Errorf("list: %v %v; want the one note n-1", a, err)
	}
	h.Done()
}

// newBucket gives the notes bucket of a static router.
func newBucket(t *testing.T) hub.Bucket {
	t.Helper()
	conn := hub.NewStatic(clock.NewFake(at)).Conn()
	t.Cleanup(conn.Close)
	b, err := OpenNotes(conn, "ws-log")
	if err != nil {
		t.Fatal(err)
	}
	return b
}
