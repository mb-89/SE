package notes

import (
	"encoding/json"
	"testing"

	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/fakehub"
)

// listOn answers notes/list on a test hub from the notes of this machine, as Learn does.
func listOn(t *testing.T) *fakehub.Hub {
	t.Helper()
	h := fakehub.New(t, instance)
	p := h.Port()
	stop, err := p.Answer(ListName, func(ask msg.Message) ([]msg.Message, error) { return ListLocal(p, ask) })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	return h
}

// notes/list gives the text only to a person: an agent is refused, and nothing is read. The person's ask is the example "a click
// on N".
//
// Contract: CT.learn.notes/list.1
func TestListGivesTextOnlyToPerson(t *testing.T) {
	h := listOn(t)
	_, err := h.AskAs("agent", ListName, &msg.Request{Kind: ListName, Args: map[string]any{}, Actor: "agent", Session: "s-41"})
	kit.Refused(t, err)
	if len(h.Made()) != 0 {
		t.Errorf("an agent's list made calls: %v", h.Made())
	}
	note := map[string]any{"type": "note", "v": 1, "id": "n-1", "session": "s-41"}
	ask, _ := json.Marshal(map[string]any{"op": "list"})
	reply, _ := json.Marshal(map[string]any{"answer": []any{note}})
	h.Script(fakehub.Call{Name: LocalName, Ask: ask, Reply: reply})
	note["text"] = "check whether the cold start test needs a climate chamber"
	ask, _ = json.Marshal(map[string]any{"op": "return", "id": "n-1"})
	reply, _ = json.Marshal(map[string]any{"answer": note})
	h.Script(fakehub.Call{Name: LocalName, Ask: ask, Reply: reply})
	a, err := h.AskAs("pages", ListName, &msg.Request{Kind: ListName, Args: map[string]any{}, Actor: "person", Proof: "page button"})
	if err != nil || len(a) != 1 {
		t.Fatalf("list: %v, %v", a, err)
	}
	if n, ok := a[0].(*msg.Note); !ok || n.ID != "n-1" || n.Text != note["text"] {
		t.Errorf("the list answered %+v; want n-1 with its text", a[0])
	}
	h.Done()
}

// notes/list refuses an ask of a newer major version, with Q5 and no call.
//
// Contract: CT.learn.notes/list.2
func TestContractListRefusesNewer(t *testing.T) {
	h := listOn(t)
	raw, _ := json.Marshal(map[string]any{"type": "request", "v": 2, "kind": ListName, "args": map[string]any{},
		"actor": "person", "proof": "page button", "session": "s-41"})
	_, err := h.AskRaw(ListName, raw)
	kit.Refused(t, err)
	if len(h.Made()) != 0 {
		t.Errorf("a newer ask made calls: %v", h.Made())
	}
}
