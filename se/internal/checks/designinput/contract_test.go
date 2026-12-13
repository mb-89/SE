package designinput

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/hub/fakehub"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/msg/kit"
)

// Instance is the instance of wiring.yaml that runs the check.
const instance = "checks"

// C1, items/changed: no writer answers; the reader gets the default, not provided, and does not fail.
func TestContractChangedReadsTheDefault(t *testing.T) {
	h := fakehub.New(t, instance)
	v, err := h.Port().Read("items/changed")
	if err != nil || v.Provided {
		t.Fatalf("Read: %+v %v; want the default, not provided", v, err)
	}
	fs, err := Changed(v)
	if err != nil || len(fs) != 0 {
		t.Errorf("Changed: %+v %v; want no finding and no error", fs, err)
	}
	h.Done()
}

// C2, items/changed: the reader takes example "a hand edit of F12" (MSG1 Expects), given through the hub.
func TestContractChangedReadsTheExample(t *testing.T) {
	h := fakehub.New(t, instance)
	h.Given("items/changed", "item/a-hand-edit-of-f12.yaml")
	v, err := h.Port().Read("items/changed")
	if err != nil || !v.Provided || len(v.Messages) != 1 {
		t.Fatalf("Read: %+v %v", v, err)
	}
	kit.Expects(t, func(m msg.Message) error {
		fs, err := Changed(sioValue(m))
		if err == nil && len(fs) != 0 {
			t.Errorf("a requirement gives findings: %+v", fs)
		}
		return err
	}, "item/a-hand-edit-of-f12.yaml", "path", "template", "fields", "body")
	h.Done()
}

// C3, items/changed: the example message with v: 2 is refused with Q5.
func TestContractChangedRefusesNewer(t *testing.T) {
	_, err := ReadRaw(kit.Newer(t, "item/a-hand-edit-of-f12.yaml"))
	if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Remedy, "update se") {
		t.Errorf("the remedy: %q", r.Remedy)
	}
}

// C4, items/query: every ask the instance sends meets assume (args: template and filter, texts).
func TestContractQuerySendsWithinAssume(t *testing.T) {
	h := fakehub.New(t, instance)
	h.Script(fakehub.Call{Name: "items/query", Reply: json.RawMessage(`{"answer": []}`)})
	if _, err := Query(h.Port(), "s-41"); err != nil {
		t.Fatalf("Query: %v", err)
	}
	made := h.Made()
	if len(made) != 1 {
		t.Fatalf("calls: %+v", made)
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
	if a.Kind != "items/query" || a.Args["template"] != Template {
		t.Errorf("the ask: %+v", a)
	}
	kit.Sends(t, a, "request/the-interface-requirements.yaml")
	h.Done()
}

// C5, items/query: the answer of example "the interface requirements" does not fail the caller.
func TestContractQueryTakesTheExample(t *testing.T) {
	h := fakehub.New(t, instance)
	items := kit.Load(t, "item/a-hand-edit-of-f12.yaml")
	reply, _ := json.Marshal(map[string]any{"answer": items})
	h.Script(fakehub.Call{Name: "items/query", Reply: reply})
	fs, err := Query(h.Port(), "s-41")
	if err != nil {
		t.Fatalf("Query on the answer \"the interface requirements\": %v", err)
	}
	if len(fs) != 0 {
		t.Errorf("requirements give findings: %+v", fs)
	}
	h.Done()
}

// C5 with a design input in the answer: its findings come back.
func TestQueryChecksTheAnswer(t *testing.T) {
	h := fakehub.New(t, instance)
	it, err := msg.Encode(Parse(samplePath, []byte(strings.Replace(sample, "element: Checks\n", "", 1))))
	if err != nil {
		t.Fatal(err)
	}
	reply, _ := json.Marshal(map[string]any{"answer": []json.RawMessage{it}})
	h.Script(fakehub.Call{Name: "items/query", Reply: reply})
	fs, err := Query(h.Port(), "s-41")
	if err != nil || len(fs) != 1 || fs[0].Rule != RuleField {
		t.Errorf("Query: %+v %v; want one field finding", fs, err)
	}
	h.Done()
}

// sioValue is a value of items/changed that holds m.
func sioValue(m msg.Message) sio.Value {
	return sio.Value{Name: "items/changed", Messages: []msg.Message{m}, Provided: true}
}
