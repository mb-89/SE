package review

import (
	"encoding/json"
	"testing"

	"se/internal/testkit/hubkit"
)

// The wire pages.add: notes/add: a comment's note reaches the existing request notes/add, with the text alone.
func TestNotesGoThroughNotesAdd(t *testing.T) {
	h := hubkit.New(t, "pages")
	text := notePrefix + "Ana Lima on queue: The Bless button does nothing."
	ask, _ := json.Marshal(map[string]any{"kind": "notes/add", "args": map[string]any{"text": text}, "actor": "agent"})
	h.Script(hubkit.Call{Name: "notes/add", Ask: ask, Reply: json.RawMessage(`{"answer":{"type":"answer","v":1,"text":"noted","needs_person":false}}`)})
	if _, err := (HubNotes{Port: h.Port()}).Add(text); err != nil {
		t.Fatal(err)
	}
	h.Done()
}
