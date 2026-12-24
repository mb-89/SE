package notes

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/fakehub"
)

// The contract tests of the instance learn for LN1.1 (verification.md, notes/add C1-C3, notes/local C4-C5,
// log/append C6-C7).

const (
	instance    = "learn"
	climateAsk  = "request/a-note-on-the-climate-chamber.yaml"
	examplesAsk = "request/a-note-on-the-examples.yaml"
	localAsk    = "note/keep-a-note-locally.yaml"
	localAnswer = "note/a-note-kept-locally.yaml"
)

// learnOn serves notes/add on a fake hub as the instance learn, with the saved notes/open and the local store only
// (the capture tests of LN1.1; the shared store has its own tests, store_test.go).
func learnOn(t *testing.T, saved ...msg.Message) *fakehub.Hub {
	t.Helper()
	h := fakehub.New(t, instance)
	stop, err := NewWith(h.Port(), Local{Port: h.Port()}, saved).Serve()
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	t.Cleanup(stop)
	return h
}

func askOf(t *testing.T, fixture string) *msg.Request { return kit.Load(t, fixture)[0].(*msg.Request) }

func textOf(r *msg.Request) string { s, _ := r.Args["text"].(string); return s }

// keepCall is the scripted notes/local call that keeps text of session, with the reply of LOG1.3 (no text).
func keepCall(t *testing.T, session, text string) fakehub.Call {
	t.Helper()
	id := ID(session, text)
	ask, _ := json.Marshal(map[string]any{"op": "keep", "id": id, "session": session, "text": text})
	reply, _ := json.Marshal(map[string]any{"answer": map[string]any{"type": "note", "v": 1, "id": id,
		"session": session}})
	return fakehub.Call{Name: "notes/local", Ask: ask, Reply: reply}
}

// open gives notes/open as a reader reads it, by id.
func open(t *testing.T, h *fakehub.Hub) map[string]*msg.Note {
	t.Helper()
	v := h.Read("notes/open")
	out := map[string]*msg.Note{}
	for _, m := range v.Messages {
		n, ok := m.(*msg.Note)
		if !ok {
			t.Fatalf("notes/open holds a %T", m)
		}
		out[n.ID] = n
	}
	return out
}

// example runs the ask of fixture, with notes/local scripted in place of the example's notes/artifact call (bless,
// Open 1), and checks the answer and the write.
func example(t *testing.T, fixture string) {
	h := learnOn(t)
	ask := askOf(t, fixture)
	h.Script(keepCall(t, ask.Session, textOf(ask)))
	a, err := h.Ask(AddName, ask)
	if err != nil || len(a) != 1 {
		t.Fatalf("Ask: %v %v", a, err)
	}
	kit.Sends(t, a[0], "answer/noted.yaml")
	id := ID(ask.Session, textOf(ask))
	if ans := a[0].(*msg.Answer); !strings.Contains(ans.Text, "noted") || ans.NeedsPerson {
		t.Errorf("the answer: %+v; want =~noted, needs_person false", ans)
	}
	o := open(t, h)
	if n := o[id]; n == nil || n.Session != ask.Session || n.Text != "" {
		t.Errorf("notes/open: %+v; want %s with session %s and no text", o, id, ask.Session)
	}
	h.Done()
}

// C1: example "a note on the climate chamber".
func TestContractAddClimateChamber(t *testing.T) { example(t, climateAsk) }

// C2: example "a note on the examples".
func TestContractAddExamples(t *testing.T) { example(t, examplesAsk) }

// C3: the ask with v: 2 is refused with Q5 through the hub, and no call is made.
func TestContractAddRefusesNewer(t *testing.T) {
	h := learnOn(t)
	_, err := h.AskRaw(AddName, kit.Newer(t, climateAsk))
	kit.Refused(t, err)
	if m := h.Made(); len(m) != 0 {
		t.Errorf("a newer ask made calls: %+v", m)
	}
}

// C4, C5: the notes/local ask is within assume (the kit's fixture of LOG1.3), and the example's answer is taken.
func TestContractLocalAskAndAnswer(t *testing.T) {
	h := learnOn(t)
	ask := askOf(t, climateAsk)
	h.Script(keepCall(t, ask.Session, textOf(ask)))
	if _, err := h.Ask(AddName, ask); err != nil {
		t.Fatalf("Ask: %v", err)
	}
	var sent *msg.Note
	for _, c := range h.Made() {
		if c.Name == "notes/local" {
			m, err := msg.Decode(c.Ask)
			if err != nil {
				t.Fatalf("the notes/local ask: %v", err)
			}
			sent = m.(*msg.Note)
		}
	}
	if sent == nil {
		t.Fatal("no notes/local call")
	}
	kit.Sends(t, sent, localAsk)
	if sent.Op != "keep" || sent.Text == "" || sent.ID == "" || sent.Session == "" {
		t.Errorf("the keep: %+v; want op keep with id, session and text (assume)", sent)
	}
	kit.Expects(t, func(m msg.Message) error { _, err := kept(m); return err }, localAnswer, "id", "session")
}

// C6, C7: the log/append ask is within assume (kind note, a text, the session); the answer of "an operation" is
// taken.
func TestContractLogAppend(t *testing.T) {
	h := learnOn(t)
	ask := askOf(t, climateAsk)
	h.Script(keepCall(t, ask.Session, textOf(ask)))
	if _, err := h.Ask(AddName, ask); err != nil {
		t.Fatalf("Ask: %v", err)
	}
	l := logLine(t, h)
	kit.Sends(t, l, "log/a-note-kept-locally.yaml")
	if l.Kind != "note" || l.Session != "s-41" || l.Text == "" {
		t.Errorf("the log line: %+v; want kind note, session s-41 and a text", l)
	}
	kit.Expects(t, func(m msg.Message) error {
		if _, ok := m.(*msg.Answer); !ok {
			return msg.Refuse(nil, "not an answer", "an answer", "-")
		}
		return nil
	}, "answer/a-log-line-appended.yaml")
}

// logLine gives the one log/append ask the element made.
func logLine(t *testing.T, h *fakehub.Hub) *msg.Log {
	t.Helper()
	var out []*msg.Log
	for _, c := range h.Made() {
		if c.Name == "log/append" {
			m, err := msg.Decode(c.Ask)
			if err != nil {
				t.Fatalf("the log/append ask: %v", err)
			}
			out = append(out, m.(*msg.Log))
		}
	}
	if len(out) != 1 {
		t.Fatalf("log/append calls: %d; want 1", len(out))
	}
	return out[0]
}

// The example "two open notes" of notes/open and its default. An open note carries no text and no disposition.
//
// Contract: CT.learn.notes/open.1 CT.learn.notes/open.2
func TestContractOpenTwoNotes(t *testing.T) {
	saved := kit.Load(t, "note/two-open-notes.yaml")
	h := learnOn(t, saved...)
	o := open(t, h)
	if len(o) != 2 || o["n-1"] == nil || o["n-2"] == nil {
		t.Errorf("notes/open: %v; want n-1 and n-2", o)
	}
	for id, n := range o {
		if n.Text != "" || n.Disposition != "" || n.Op != "" {
			t.Errorf("notes/open %s carries text, disposition or op: %+v", id, n)
		}
	}
	h2 := learnOn(t)
	if o := open(t, h2); len(o) != 0 {
		t.Errorf("the default notes/open: %v; want empty", o)
	}
}
