package notes

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/hubkit"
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

// learnOn serves the part on a test hub as the instance learn.
func learnOn(t *testing.T) *hubkit.Hub {
	t.Helper()
	h := hubkit.New(t, instance)
	for name, answer := range map[string]func(sio.HubPort, msg.Message) ([]msg.Message, error){AddName: Add, ListName: ListLocal} {
		stop, err := h.Port().Answer(name, func(ask msg.Message) ([]msg.Message, error) { return answer(h.Port(), ask) })
		if err != nil {
			t.Fatalf("Answer: %v", err)
		}
		t.Cleanup(stop)
	}
	return h
}

func askOf(t *testing.T, fixture string) *msg.Request { return kit.Load(t, fixture)[0].(*msg.Request) }

func textOf(r *msg.Request) string { s, _ := r.Args["text"].(string); return s }

// local is the scripted notes/local call with the fields of ask, and its answer: a note, or the list of the store.
func local(ask map[string]any, answer any) hubkit.Call {
	a, _ := json.Marshal(ask)
	reply, _ := json.Marshal(map[string]any{"answer": answer})
	return hubkit.Call{Name: LocalName, Ask: a, Reply: reply}
}

// wire gives a note as the store answers it (LOG1.3): without its text.
func wire(id, session string) map[string]any {
	return map[string]any{"type": "note", "v": 1, "id": id, "session": session}
}

// holds are n scripted lists of a store that holds the notes.
func holds(n int, notes ...*msg.Note) []hubkit.Call {
	list := []any{}
	for _, x := range notes {
		list = append(list, wire(x.ID, x.Session))
	}
	return slices.Repeat([]hubkit.Call{local(map[string]any{"op": "list"}, list)}, n)
}

// keepCalls are the scripted calls that keep text of session in a store that holds had, and count what it holds then.
func keepCalls(session, text string, had ...*msg.Note) []hubkit.Call {
	id := ID(session, text)
	keep := local(map[string]any{"op": "keep", "id": id, "session": session, "text": text}, wire(id, session))
	return append([]hubkit.Call{keep}, holds(2, append(had, &msg.Note{ID: id, Session: session})...)...)
}

// open gives notes/open as a reader reads it, by id.
func open(t *testing.T, h *hubkit.Hub) map[string]*msg.Note {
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

// example runs the ask of fixture, with notes/local scripted, and checks the answer and the write.
func example(t *testing.T, fixture string) {
	h := learnOn(t)
	ask := askOf(t, fixture)
	h.Script(keepCalls(ask.Session, textOf(ask))...)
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
	h.Script(keepCalls(ask.Session, textOf(ask))...)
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
			if n := m.(*msg.Note); n.Op == "keep" {
				sent = n
			}
		}
	}
	if sent == nil {
		t.Fatal("no notes/local call")
	}
	kit.Sends(t, sent, localAsk)
	if sent.Op != "keep" || sent.Text == "" || sent.ID == "" || sent.Session == "" {
		t.Errorf("the keep: %+v; want op keep with id, session and text (assume)", sent)
	}
	kit.Expects(t, func(m msg.Message) error { return kept(noteOf([]msg.Message{m})) }, localAnswer, "id", "session")
}

// C6, C7: the log/append ask is within assume (kind note, a text, the session); the answer of "an operation" is
// taken.
func TestContractLogAppend(t *testing.T) {
	h := learnOn(t)
	ask := askOf(t, climateAsk)
	h.Script(keepCalls(ask.Session, textOf(ask))...)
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
func logLine(t *testing.T, h *hubkit.Hub) *msg.Log {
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
