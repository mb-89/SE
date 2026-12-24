package log

import (
	"slices"
	"strings"
	"testing"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/hubkit"
)

const keepAsk = "note/keep-a-note-locally.yaml"

// notesOn gives the notes store on a test hub as the instance log, on the fake door store.
func notesOn(t *testing.T, bucket hub.Bucket) *hubkit.Hub {
	t.Helper()
	h := hubkit.New(t, "log")
	stop, err := h.Port().Answer(NotesName, NewNotes(bucket).Local)
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	t.Cleanup(stop)
	return h
}

func keepAskOf(t *testing.T) *msg.Note { return kit.Load(t, keepAsk)[0].(*msg.Note) }

// note asks notes/local with op on the note id n-1 of the example, and gives the one note of the answer.
func note(t *testing.T, h *hubkit.Hub, op string) (*msg.Note, error) {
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

// A note that was kept without its file gets it when it comes again, and is still one note. Without a file, or with another one, it stays as it is.
func TestAKeptNoteGetsItsFile(t *testing.T) {
	h := notesOn(t, newBucket(t))
	for i, c := range [][2]string{{"", ""}, {"docs/need.md", "docs/need.md"}, {"", "docs/need.md"}, {"docs/other.md", "docs/need.md"}} {
		ask := keepAskOf(t)
		ask.Path = c[0]
		if _, err := h.Ask(NotesName, ask); err != nil {
			t.Fatalf("keep %d: %v", i, err)
		}
		if n, err := note(t, h, "return"); err != nil || n.Path != c[1] || n.Text != keepAskOf(t).Text {
			t.Errorf("keep %d on %q: %+v %v; want the file %q", i, c[0], n, err, c[1])
		}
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

// N-7 (LN1.6): list gives each kept note by its id and session, never its text. An entry that does not read is in the list
// too: the person's note must not get lost in silence.
func TestListGivesNoText(t *testing.T) {
	store := newBucket(t)
	h := notesOn(t, store)
	list := func() (out []string) {
		t.Helper()
		ms, err := h.Ask(NotesName, &msg.Note{Op: "list", ID: NoNote, Session: NoNote})
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range ms {
			n := m.(*msg.Note)
			out = append(out, n.ID+" "+n.Session+n.Text)
		}
		return out
	}
	if got := list(); len(got) != 0 {
		t.Errorf("an empty store lists %q", got)
	}
	for _, id := range []string{"n-2", "n-1"} {
		if _, err := h.Ask(NotesName, &msg.Note{Op: "keep", ID: id, Session: "s-1", Text: "secret"}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := store.Put("n-3", []byte("{broken")); err != nil {
		t.Fatal(err)
	}
	if got, want := list(), []string{"n-1 s-1", "n-2 s-1", "n-3 *"}; !slices.Equal(got, want) {
		t.Errorf("list %q; want %q", got, want)
	}
}

// newBucket gives the notes bucket of a static router.
func newBucket(t *testing.T) hub.Bucket {
	t.Helper()
	conn := hub.NewStatic(clock.NewFake(at)).Conn()
	t.Cleanup(conn.Close)
	b, err := conn.Bucket(NotesBucket("ws-log"), hub.File)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
