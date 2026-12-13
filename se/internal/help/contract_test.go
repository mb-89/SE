package help

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/hub/fakehub"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/msg/kit"
)

// instance is the instance of wiring.yaml that this package is.
const instance = "help"

// given is the fixture that every example of help/ask gives as registry/manifests.
const given = "item/registry-help-entries.yaml"

// served gives the element on a fake hub, with registry/manifests given as the examples give it.
func served(t *testing.T) *fakehub.Hub {
	t.Helper()
	h := fakehub.New(t, instance)
	h.Given(ManifestsName, given)
	stop, err := Serve(h.Port())
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	t.Cleanup(stop)
	return h
}

// example is an example of help/ask in contracts.cue: the ask's question (none: no argument) and the session.
type example struct {
	name, question, session string
	check                   func(t *testing.T, a *msg.Answer)
}

func ask(e example) *msg.Request {
	args := map[string]any{}
	if e.question != "" {
		args["question"] = e.question
	}
	return &msg.Request{Kind: Name, Args: args, Actor: "person", Proof: "typed command", Session: e.session}
}

var examples = []example{
	{"the general help", "", "", func(t *testing.T, a *msg.Answer) {
		if len(a.Lines) < 2 {
			t.Errorf("the general help: %+v; want a line per command", a)
		}
	}},
	{"how does a step work", "how does a step work?", "s-41", func(t *testing.T, a *msg.Answer) {
		if a.Link != "se help how a step works" {
			t.Errorf("how does a step work: %+v; want the topic how a step works", a)
		}
	}},
	{"what is DSM, in the chat", "what is DSM?", "s-41", func(t *testing.T, a *msg.Answer) {
		kit.Sends(t, a, "answer/what-is-dsm.yaml")
	}},
	{"what is DSM, in the shell", "DSM", "", func(t *testing.T, a *msg.Answer) {
		kit.Sends(t, a, "answer/what-is-dsm.yaml")
	}},
	{"gate has no exact entry", "gate", "", func(t *testing.T, a *msg.Answer) {
		kit.Sends(t, a, "answer/gate-has-no-exact-entry.yaml")
		if a.Link != "" || !strings.HasPrefix(a.Lines[0], "gate review") {
			t.Errorf("se help gate: %+v; want no link and gate review first", a)
		}
	}},
	{"what do we do next", "what do we do next?", "s-41", func(t *testing.T, a *msg.Answer) {
		if !strings.Contains(a.Text, "se next") {
			t.Errorf("what do we do next: %q; want it to name se next", a.Text)
		}
	}},
}

// C1 to C6, help/ask: the element answers each example; the answer meets guarantee (#Answer, text not empty) and
// the example; the element makes no call.
func TestContractAnswersTheExamples(t *testing.T) {
	for _, e := range examples {
		t.Run(e.name, func(t *testing.T) {
			h := served(t)
			ms, err := h.Ask(Name, ask(e))
			if err != nil || len(ms) != 1 {
				t.Fatalf("Ask: %v %v", ms, err)
			}
			a, ok := ms[0].(*msg.Answer)
			if !ok || a.Text == "" || a.NeedsPerson {
				t.Fatalf("the answer: %#v; want an answer with text, needs_person false", ms[0])
			}
			if _, err := msg.Encode(a); err != nil {
				t.Errorf("the answer is not of this build: %v", err)
			}
			e.check(t, a)
			if m := h.Made(); len(m) != 0 {
				t.Errorf("the element made calls: %+v", m)
			}
			h.Done()
		})
	}
}

// C7, help/ask: the first example's ask with v: 2 is refused with Q5.
func TestContractRefusesNewer(t *testing.T) {
	h := served(t)
	b, err := msg.Encode(ask(examples[0]))
	if err != nil {
		t.Fatal(err)
	}
	b = []byte(strings.Replace(string(b), `"v":1`, `"v":2`, 1))
	_, err = h.AskRaw(Name, b)
	kit.Refused(t, err)
}

// C8, items/query: a question with no entry in a session asks items/query within assume.
func TestContractQuerySendsWithinAssume(t *testing.T) {
	h := served(t)
	h.Script(fakehub.Call{Name: QueryName, Reply: json.RawMessage(`{"answer": []}`)})
	ms, err := h.Ask(Name, ask(example{question: "what is a zebra?", session: "s-41"}))
	if err != nil || len(ms) != 1 {
		t.Fatalf("Ask: %v %v", ms, err)
	}
	made := h.Made()
	if len(made) != 1 {
		t.Fatalf("calls: %+v; want one items/query", made)
	}
	m, err := msg.Decode(made[0].Ask)
	if err != nil {
		t.Fatalf("the ask: %v", err)
	}
	a := m.(*msg.Request)
	for k, v := range a.Args {
		if s, ok := v.(string); (k != "template" && k != "filter") || !ok || s == "" {
			t.Errorf("the ask's arg %s = %v is outside assume", k, v)
		}
	}
	if a.Kind != QueryName || a.Args["template"] != TermTemplate || a.Session != "s-41" {
		t.Errorf("the ask: %+v", a)
	}
	kit.Sends(t, a, "request/the-interface-requirements.yaml")
	if ans := ms[0].(*msg.Answer); !strings.Contains(ans.Text, "no help entry") {
		t.Errorf("the answer: %+v; want no help entry", ans)
	}
	h.Done()
}

// C9, items/query: the answer of example "the interface requirements" does not fail the caller; a term item answers.
func TestContractQueryTakesTheExample(t *testing.T) {
	h := served(t)
	reqs, _ := json.Marshal(map[string]any{"answer": kit.Load(t, "item/a-hand-edit-of-f12.yaml")})
	h.Script(fakehub.Call{Name: QueryName, Reply: reqs})
	ms, err := h.Ask(Name, ask(example{question: "what is a zebra?", session: "s-41"}))
	if err != nil || len(ms) != 1 {
		t.Fatalf("Ask on the answer \"the interface requirements\": %v %v", ms, err)
	}
	h.Done()

	h = served(t)
	term := &msg.Item{Stamp: msg.Stamp{Type: "item", V: 1}, Path: "docs/glossary/zebra.md", Template: "term/1",
		Hash: "abc", Fields: map[string]any{"term": "zebra"}, Body: "A zebra is a test rig with stripes.\n"}
	b, _ := msg.Encode(term)
	reply, _ := json.Marshal(map[string]any{"answer": []json.RawMessage{b}})
	h.Script(fakehub.Call{Name: QueryName, Reply: reply})
	ms, err = h.Ask(Name, ask(example{question: "what is a zebra?", session: "s-41"}))
	if err != nil || len(ms) != 1 {
		t.Fatalf("Ask: %v %v", ms, err)
	}
	if a := ms[0].(*msg.Answer); !strings.Contains(a.Text, "test rig with stripes") || a.Link != "docs/glossary/zebra.md" {
		t.Errorf("the answer from a term item: %+v", a)
	}
	h.Done()
}

// C10, registry/manifests: no writer answers; the reader gets the default, marked not provided, and does not fail.
func TestContractManifestsReadsTheDefault(t *testing.T) {
	h := fakehub.New(t, instance)
	v, err := h.Port().Read(ManifestsName)
	if err != nil || v.Provided {
		t.Fatalf("Read: %+v %v; want the default, not provided", v, err)
	}
	es, err := EntriesOf(v)
	if err != nil || len(es) == 0 {
		t.Fatalf("EntriesOf the default: %d entries, %v", len(es), err)
	}
	stop, err := Serve(h.Port())
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	ms, err := h.Ask(Name, ask(example{question: "help"}))
	if err != nil || len(ms) != 1 || ms[0].(*msg.Answer).Link != "se help help" {
		t.Errorf("se help help on the default: %v %v", ms, err)
	}
	h.Done()
}

// C11, registry/manifests: the reader takes example "se -h" (MSG1 Expects), given through the hub.
func TestContractManifestsReadsTheExample(t *testing.T) {
	h := fakehub.New(t, instance)
	h.Given(ManifestsName, "item/manifests-built-into-se.yaml")
	v, err := h.Port().Read(ManifestsName)
	if err != nil || !v.Provided {
		t.Fatalf("Read: %+v %v", v, err)
	}
	if es, err := EntriesOf(v); err != nil || len(es) == 0 {
		t.Errorf("EntriesOf: %d entries, %v", len(es), err)
	}
	kit.Expects(t, func(m msg.Message) error {
		_, err := EntriesOf(sio.Value{Name: ManifestsName, Messages: []msg.Message{m}, Provided: true})
		return err
	}, "item/manifests-built-into-se.yaml", "fields")
	h.Done()
}

// C12, registry/manifests: the example message with v: 2 is refused with Q5.
func TestContractManifestsRefusesNewer(t *testing.T) {
	kit.Refused(t, ReadManifestsRaw(kit.Newer(t, "item/manifests-built-into-se.yaml")))
}

// E2 (card): help changes nothing. Every example asked through the hub makes no call and leaves the value
// registry/manifests as it was.
func TestHelpChangesNothing(t *testing.T) {
	h := served(t)
	before, _ := json.Marshal(h.Read(ManifestsName).Messages)
	for _, e := range examples {
		if _, err := h.Ask(Name, ask(e)); err != nil {
			t.Errorf("%s: %v", e.name, err)
		}
	}
	after, _ := json.Marshal(h.Read(ManifestsName).Messages)
	if string(before) != string(after) {
		t.Errorf("registry/manifests changed")
	}
	if m := h.Made(); len(m) != 0 {
		t.Errorf("the element made calls: %+v", m)
	}
	h.Done()
}
