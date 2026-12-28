package state

import (
	"encoding/json"
	"reflect"
	"testing"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/fakehub"
)

const instance = "work"

// write writes work/state on a fake hub and gives what a reader reads.
func write(t *testing.T, h *fakehub.Hub, w Writer) *msg.State {
	t.Helper()
	w.Port = h.Port()
	c, err := ReadCounts(w.Port)
	if err != nil {
		t.Fatalf("ReadCounts: %v", err)
	}
	w.Counts = c
	sent, err := w.Write()
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	v := h.Read(Name)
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
	h := fakehub.New(t, instance)
	h.Given("steps/resolved", "step/brake-test-rig-iteration-2-step-3.2.yaml")
	h.Given("findings/checks", "finding/i2-w1.yaml")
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
	if !reflect.DeepEqual(got["out_of_date"], []any{"3.2"}) ||
		!reflect.DeepEqual(got["steps"], map[string]any{"3.1": "green", "3.2": "out of date"}) {
		t.Errorf("out_of_date %v, steps %v", got["out_of_date"], got["steps"])
	}
	kit.Sends(t, s, "state/se-status.yaml")

	if _, on := got["provisional"]; on {
		t.Errorf("no gate waits: %v", got["provisional"])
	}
	states.Next, states.HandIn = "3.2", []string{"gate-2"} // F61.d: the work goes on behind a gate
	if got = values(t, write(t, h, Writer{States: func() (States, error) { return states, nil }})); !reflect.DeepEqual(got["provisional"], []any{"gate-2"}) {
		t.Errorf("behind an open gate: %v", got["provisional"])
	}
	states.Choices = []string{"3.1"}
	if got = values(t, write(t, h, Writer{States: func() (States, error) { return states, nil }})); !reflect.DeepEqual(got["choices"], []any{"3.1"}) || !reflect.DeepEqual(got["provisional"], []any{"gate-2"}) {
		t.Errorf("an open choice beside the gate: %v, %v", got["choices"], got["provisional"])
	}
	states.Next = "gate-2" // only the gate itself is left
	if got = values(t, write(t, h, Writer{States: func() (States, error) { return states, nil }})); got["provisional"] != nil {
		t.Errorf("at the gate itself: %v", got["provisional"])
	}
}

// TestContractWritesTheDefault: with only the inputs of the default, the value equals the default.
//
// Contract: CT.work.work/state.2
func TestContractWritesTheDefault(t *testing.T) {
	def := fakehub.New(t, instance).Read(Name)
	if def.Provided || len(def.Messages) != 1 {
		t.Fatalf("the default: %+v", def)
	}
	s := write(t, fakehub.New(t, instance), Writer{})
	want := def.Messages[0].(*msg.State)
	if !reflect.DeepEqual(values(t, s), values(t, want)) || s.Kind != want.Kind {
		t.Errorf("wrote %+v, the default is %+v", s, want)
	}
}

// TestContractQueueReadsTheDefault: no writer of work/packages answers; Q is "?", and the reader does not fail.
//
// Contract: CT.work.work/packages.4
func TestContractQueueReadsTheDefault(t *testing.T) {
	h := fakehub.New(t, instance)
	v, err := h.Port().Read("work/packages")
	if err != nil || v.Provided {
		t.Fatalf("Read: %+v %v; want the default, not provided", v, err)
	}
	if q, err := Queue(v); err != nil || q != "?" {
		t.Errorf("Q = %v %v, want ?", q, err)
	}
}

// TestContractQueueReadsTheExamples: the reader takes the examples of work/packages (MSG1 Expects).
//
// Contract: CT.work.work/packages.5
// Contract: CT.work.work/packages.6
func TestContractQueueReadsTheExamples(t *testing.T) {
	read := func(m msg.Message) error {
		q, err := Queue(sio.Value{Name: "work/packages", Messages: []msg.Message{m}, Provided: true})
		if err == nil && q != 0 && q != 1 {
			t.Errorf("Q = %v", q)
		}
		return err
	}
	kit.Expects(t, read, "package/wp-12-output-waiting.yaml", "state")
	kit.Expects(t, read, "package/three-waiting.yaml", "state")
}

// TestContractQueueRefusesNewer: a package of a newer major version is refused with Q5.
//
// Contract: CT.work.work/packages.7
func TestContractQueueRefusesNewer(t *testing.T) {
	var p msg.Package
	if err := json.Unmarshal(kit.Newer(t, "package/wp-12-output-waiting.yaml"), &p); err != nil {
		t.Fatal(err)
	}
	_, err := Queue(sio.Value{Name: "work/packages", Messages: []msg.Message{&p}, Provided: true})
	kit.Refused(t, err)
}

// Between two steps no step is open: the value names the next one, so the status bar and the agent's guidance follow the
// work. With every step done there is none.
func TestTheNextStepBetweenTwoSteps(t *testing.T) {
	for next, want := range map[string]any{"3.2": "3.2", "": nil} {
		states := States{Next: next, Green: []string{"3.1"}, Of: map[string]string{"3.1": Green}}
		s := write(t, fakehub.New(t, instance), Writer{States: func() (States, error) { return states, nil }})
		if got := values(t, s)["step"]; got != want {
			t.Errorf("next %q: step %v, want %v", next, got, want)
		}
	}
}
