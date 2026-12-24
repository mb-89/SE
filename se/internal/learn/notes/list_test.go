package notes

import (
	"encoding/json"
	"testing"

	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/hubkit"
)

// C-T5: notes/list gives the text only to a person; an agent is refused and nothing is read. The person's ask is
// the example "a click on N".
//
// Contract: CT.learn.notes/list.1
func TestListGivesTextOnlyToPerson(t *testing.T) {
	h := learnOn(t)
	_, err := h.AskAs("agent", ListName, &msg.Request{Kind: ListName, Args: map[string]any{}, Actor: "agent",
		Session: "s-41"})
	kit.Refused(t, err)
	if len(h.Made()) != 0 {
		t.Errorf("an agent's list made calls: %v", h.Made())
	}
	ask, _ := json.Marshal(map[string]any{"op": "return", "id": "n-1"})
	reply, _ := json.Marshal(map[string]any{"answer": map[string]any{"type": "note", "v": 1, "id": "n-1",
		"session": "s-41", "text": "check whether the cold start test needs a climate chamber"}})
	h.Script(local(map[string]any{"op": "list"}, []any{wire("n-1", "s-41")}), hubkit.Call{Name: "notes/local", Ask: ask, Reply: reply})
	a, err := h.AskAs("pages", ListName, &msg.Request{Kind: ListName, Args: map[string]any{}, Actor: "person",
		Proof: "page button"})
	if err != nil || len(a) != 1 {
		t.Fatalf("list: %v, %v", a, err)
	}
	if n, ok := a[0].(*msg.Note); !ok || n.ID != "n-1" || n.Text == "" {
		t.Errorf("the list answered %+v; want n-1 with its text", a[0])
	}
	h.Done()
}

// notes/list refuses an ask of a newer major version, with Q5 and no call.
//
// Contract: CT.learn.notes/list.2
func TestContractListRefusesNewer(t *testing.T) {
	h := learnOn(t)
	raw, _ := json.Marshal(map[string]any{"type": "request", "v": 2, "kind": ListName, "args": map[string]any{},
		"actor": "person", "proof": "page button", "session": "s-41"})
	_, err := h.AskRaw(ListName, raw)
	kit.Refused(t, err)
	if len(h.Made()) != 0 {
		t.Errorf("a newer ask made calls: %v", h.Made())
	}
}

// The example "two open notes" of notes/open and its default. An open note carries no text and no disposition.
//
// Contract: CT.learn.notes/open.1 CT.learn.notes/open.2
func TestContractOpenTwoNotes(t *testing.T) {
	h := learnOn(t)
	if o := open(t, h); len(o) != 0 {
		t.Errorf("the default notes/open: %v; want empty", o)
	}
	var holds []any
	for _, m := range kit.Load(t, "note/two-open-notes.yaml") {
		holds = append(holds, wire(m.(*msg.Note).ID, m.(*msg.Note).Session))
	}
	list := local(map[string]any{"op": "list"}, holds)
	h.Script(list, list)
	if err := Taken(h.Port(), nil); err != nil {
		t.Fatal(err)
	}
	o := open(t, h)
	if len(o) != 2 || o["n-1"] == nil || o["n-2"] == nil {
		t.Errorf("notes/open: %v; want n-1 and n-2", o)
	}
	for id, n := range o {
		if n.Text != "" || n.Disposition != "" || n.Op != "" {
			t.Errorf("notes/open %s carries text, disposition or op: %+v", id, n)
		}
	}
}
