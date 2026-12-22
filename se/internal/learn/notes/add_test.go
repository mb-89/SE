package notes

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/fakehub"
)

// A-1, the card: a note mid-step is recorded with its source (the session), and notes/open lists it without its
// text. The answer comes at once, so the step goes on.
func TestNoteMidStepRecordedWithSource(t *testing.T) {
	h := learnOn(t)
	ask := askOf(t, climateAsk)
	h.Script(keepCall(t, "s-41", textOf(ask)))
	a, err := h.Ask(AddName, ask)
	if err != nil {
		t.Fatalf("Ask: %v", err)
	}
	id := ID("s-41", textOf(ask))
	if ans := a[0].(*msg.Answer); ans.Text != "noted "+id {
		t.Errorf("the answer %q; want %q", ans.Text, "noted "+id)
	}
	o := open(t, h)
	if len(o) != 1 || o[id] == nil || o[id].Session != "s-41" || o[id].Text != "" {
		t.Errorf("notes/open: %+v; want one note %s of s-41, no text", o, id)
	}
	h.Done()
}

// A-2: the note goes to notes/local with the hash id.
func TestKeptLocallyOnly(t *testing.T) {
	h := learnOn(t)
	ask := askOf(t, examplesAsk)
	h.Script(keepCall(t, "s-41", textOf(ask)))
	if _, err := h.Ask(AddName, ask); err != nil {
		t.Fatalf("Ask: %v", err)
	}
	id := ID("s-41", textOf(ask))
	if !strings.HasPrefix(id, "n-") || len(id) != 14 || strings.Trim(id[2:], "0123456789abcdef") != "" {
		t.Errorf("the id %q; want n- and 12 hex digits", id)
	}
	h.Done()
}

// A-3: a refusal of the local store reaches the caller with Q5; notes/open is unchanged.
func TestLocalStoreRefuses(t *testing.T) {
	saved := &msg.Note{ID: "n-000000000001", Session: "s-40"}
	h := learnOn(t, saved)
	ask := askOf(t, climateAsk)
	c := keepCall(t, "s-41", textOf(ask))
	c.Reply, _ = json.Marshal(map[string]any{"refused": map[string]any{"cause": "the disk is full",
		"expectation": "the notes folder is writable", "remedy": "free some space"}})
	h.Script(c)
	_, err := h.Ask(AddName, ask)
	if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Cause, "the disk is full") {
		t.Errorf("the cause %q; want the store's cause", r.Cause)
	}
	if o := open(t, h); len(o) != 1 || o[saved.ID] == nil {
		t.Errorf("notes/open: %+v; want only the saved note", o)
	}
	h.Done()
}

// A-4: a retry of the same note gives the same id, the same keep and one entry.
func TestSameNoteSameId(t *testing.T) {
	h := learnOn(t)
	ask := askOf(t, climateAsk)
	c := keepCall(t, "s-41", textOf(ask))
	h.Script(c, c)
	a1, err1 := h.Ask(AddName, ask)
	a2, err2 := h.Ask(AddName, ask)
	if err1 != nil || err2 != nil {
		t.Fatalf("Ask: %v %v", err1, err2)
	}
	if a1[0].(*msg.Answer).Text != a2[0].(*msg.Answer).Text {
		t.Errorf("the answers differ: %v %v", a1[0], a2[0])
	}
	if o := open(t, h); len(o) != 1 {
		t.Errorf("notes/open: %d entries; want 1", len(o))
	}
	if ID("s-41", "a") == ID("s-42", "a") || ID("s-41", "a") == ID("s-41", "b") {
		t.Error("the id does not depend on session and text")
	}
	h.Done()
}

// A-5: an ask with no session, or a blank text, is refused with Q5 before any call.
func TestNoSessionOrBlankTextRefused(t *testing.T) {
	h := learnOn(t)
	noSession := askOf(t, climateAsk)
	noSession.Session = "" // an agent's note names its session; a person's shell has none (TestNoteFromTheShell)
	noSession.Actor = "agent"
	blank := askOf(t, climateAsk)
	blank.Args["text"] = "   "
	noText := askOf(t, climateAsk)
	delete(noText.Args, "text")
	for name, ask := range map[string]*msg.Request{"no session": noSession, "blank": blank, "no text": noText} {
		_, err := New(h.Port(), Local{Port: h.Port()}).Add(ask)
		if r := kit.Refused(t, err); r == nil {
			t.Errorf("%s: not refused", name)
		}
	}
	if _, err := New(h.Port(), Local{Port: h.Port()}).Add(&msg.Note{ID: "n-1", Session: "s-41"}); kit.Refused(t, err) == nil {
		t.Error("a note message was not refused")
	}
	if m := h.Made(); len(m) != 0 {
		t.Errorf("a refused ask made calls: %+v", m)
	}
}

// A note from the person's terminal has no chat: its session is terminal.
func TestNoteFromTheShell(t *testing.T) {
	h := learnOn(t)
	ask := askOf(t, climateAsk)
	ask.Session = ""
	h.Script(keepCall(t, ShellSession, textOf(ask)))
	if _, err := h.Ask(AddName, ask); err != nil {
		t.Fatal(err)
	}
	h.Done()
}

// A-6: the log line names the note's id and never its text; neither does the answer.
func TestLogLineHasNoText(t *testing.T) {
	h := learnOn(t)
	ask := askOf(t, climateAsk)
	h.Script(keepCall(t, "s-41", textOf(ask)))
	a, err := h.Ask(AddName, ask)
	if err != nil {
		t.Fatalf("Ask: %v", err)
	}
	id := ID("s-41", textOf(ask))
	l := logLine(t, h)
	if l.Text != id+" kept locally" || strings.Contains(l.Text, "climate") {
		t.Errorf("the log line %q; want %q", l.Text, id+" kept locally")
	}
	if strings.Contains(a[0].(*msg.Answer).Text, "climate") {
		t.Error("the answer holds the note's text")
	}
}

// A-7: Learn starts from the notes of its store; two adds give three entries.
func TestOpenSetStartsFromSavedValue(t *testing.T) {
	saved := &msg.Note{ID: "n-000000000001", Session: "s-40"}
	h := learnOn(t, saved)
	c1, c2 := askOf(t, climateAsk), askOf(t, examplesAsk)
	h.Script(keepCall(t, "s-41", textOf(c1)), keepCall(t, "s-41", textOf(c2)))
	for _, ask := range []*msg.Request{c1, c2} {
		if _, err := h.Ask(AddName, ask); err != nil {
			t.Fatalf("Ask: %v", err)
		}
	}
	o := open(t, h)
	if len(o) != 3 || o[saved.ID] == nil {
		t.Errorf("notes/open: %+v; want the saved note and two new ones", o)
	}
	for id, n := range o {
		if n.Text != "" || n.Op != "" {
			t.Errorf("notes/open %s carries text or op: %+v", id, n)
		}
	}
	h.Done()
}

// A note that is kept and cannot be counted now is noted all the same: to send it again would be no help.
func TestKeptButNotCounted(t *testing.T) {
	h := fakehub.New(t, instance)
	l := New(h.Port(), blind{})
	a, err := l.Add(askOf(t, climateAsk))
	if err != nil || !strings.HasPrefix(a[0].(*msg.Answer).Text, "noted n-") || !strings.Contains(a[0].(*msg.Answer).Text, "cannot count") {
		t.Errorf("%v %v; want noted, and that the count is not known", a, err)
	}
}

// blind is a store that keeps and does not list.
type blind struct{}

func (blind) Keep(*msg.Note) error       { return nil }
func (blind) List() ([]*msg.Note, error) { return nil, errors.New("the folder does not read") }
