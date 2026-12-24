package state

import (
	"encoding/json"
	"reflect"
	"testing"

	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/tally"
	"se/internal/testkit/hubkit"
)

const instance = "work"

// write writes work/state on a test hub and gives what a reader reads.
func write(t *testing.T, h *hubkit.Hub, w Writer) *msg.State {
	t.Helper()
	w.Port = h.Port()
	c, err := tally.ReadCounts(w.Port)
	if err != nil {
		t.Fatalf("ReadCounts: %v", err)
	}
	w.Counts = c
	sent, err := w.Write()
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	v := h.Read(tally.Name)
	if !v.Provided || len(v.Messages) != 1 {
		t.Fatalf("work/state after Write: %+v", v)
	}
	s, ok := v.Messages[0].(*msg.State)
	if !ok {
		t.Fatalf("work/state holds a %T", v.Messages[0])
	}
	if err := kit.Check(t, s); err != nil {
		t.Errorf("the invariant: %v", err)
	}
	if sent == nil || !reflect.DeepEqual(values(t, sent), values(t, s)) {
		t.Errorf("Write gave %+v, the reader read %+v", sent, s)
	}
	return s
}

// values gives the values as JSON numbers and strings, as a reader of the wire sees them.
func values(t *testing.T, s *msg.State) map[string]any {
	t.Helper()
	b, _ := json.Marshal(s.Values)
	var out map[string]any
	_ = json.Unmarshal(b, &out)
	return out
}

// TestContractWritesSeStatus is example "se status" of work/state (story 3).
//
// Contract: CT.work.work/state.1
func TestContractWritesSeStatus(t *testing.T) {
	h := hubkit.New(t, instance)
	h.Given("steps/resolved", "step/brake-test-rig-iteration-2-step-3.2.yaml")
	h.Given("findings/sentinel", "finding/i2-w1.yaml")
	for _, none := range []string{"findings/hub", "findings/process", "findings/settings"} {
		h.GivenMessages(none)
	}
	h.Given("notes/open", "note/two-open.yaml")
	h.Given("trace/current", "trace/four-issues.yaml")
	h.Given("work/packages", "package/three-waiting.yaml")
	states := States{Open: []string{"3.2"}, OutOfDate: []string{"3.2"}, Green: []string{"3.1"},
		Of: map[string]string{"3.1": Green, "3.2": OutOfDate}}
	s := write(t, h, Writer{States: func() (States, error) { return states, nil }, Project: "brake-test-rig"})
	got := values(t, s)
	for k, want := range map[string]any{"Q": 3.0, "N": 2.0, "S": 4.0, "I": 2.0, "W": 1.0, "E": 0.0, "C": 0.0,
		"project": "brake-test-rig", "step": "3.2"} {
		if got[k] != want {
			t.Errorf("values.%s = %v, want %v", k, got[k], want)
		}
	}
	states.Next = "3.1" // one source: the bar shows the step that se next names, also when a later one changed
	if got := values(t, write(t, hubkit.New(t, instance), Writer{States: func() (States, error) { return states, nil }})); got["step"] != "3.1" {
		t.Errorf("the step is %v; want the next one", got["step"])
	}
	if !reflect.DeepEqual(got["out_of_date"], []any{"3.2"}) ||
		!reflect.DeepEqual(got["steps"], map[string]any{"3.1": "green", "3.2": "out of date"}) {
		t.Errorf("out_of_date %v, steps %v", got["out_of_date"], got["steps"])
	}
	kit.Sends(t, s, "state/se-status.yaml")
}

// TestContractWritesTheDefault: with only the inputs of the default, the value equals the default.
//
// Contract: CT.work.work/state.2
func TestContractWritesTheDefault(t *testing.T) {
	def := hubkit.New(t, instance).Read(tally.Name)
	if def.Provided || len(def.Messages) != 1 {
		t.Fatalf("the default: %+v", def)
	}
	s := write(t, hubkit.New(t, instance), Writer{})
	want := def.Messages[0].(*msg.State)
	if !reflect.DeepEqual(values(t, s), values(t, want)) || s.Kind != want.Kind {
		t.Errorf("wrote %+v, the default is %+v", s, want)
	}
}

// Between two steps no step is open: the value names the next one, so the status bar and the agent's guidance follow the
// work. With every step done there is none.
func TestTheNextStepBetweenTwoSteps(t *testing.T) {
	for next, want := range map[string]any{"3.2": "3.2", "": nil} {
		states := States{Next: next, Green: []string{"3.1"}, Of: map[string]string{"3.1": Green}}
		s := write(t, hubkit.New(t, instance), Writer{States: func() (States, error) { return states, nil }})
		if got := values(t, s)["step"]; got != want {
			t.Errorf("next %q: step %v, want %v", next, got, want)
		}
	}
}
