package trace

import (
	"testing"

	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/fakehub"
)

// The contract tests of trace/current for its writer, the instance checks (verification.md, CK2.1: 4).

func written(t *testing.T, fixture string) *msg.Trace {
	t.Helper()
	h := fakehub.New(t, "checks")
	h.Given("items/changed", fixture)
	if _, err := Refresh(h.Port()); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	v := h.Read(Name)
	if !v.Provided || len(v.Messages) != 1 {
		t.Fatalf("%s: %+v; want one written trace", Name, v)
	}
	got, ok := v.Messages[0].(*msg.Trace)
	if !ok {
		t.Fatalf("%s: %T; want a trace", Name, v.Messages[0])
	}
	return got
}

// C1: writes example "F12 has 2 suspects".
func TestContractWritesExampleF12Has2Suspects(t *testing.T) {
	got := written(t, "item/f12-with-two-suspects.yaml")
	if len(got.Suspects["F12"]) != 2 {
		t.Errorf("then: suspects %v; want F12 with 2", got.Suspects)
	}
	kit.Sends(t, got, "trace/f12-has-2-suspects.yaml")
}

// C2: writes example "the trace after CR-4".
func TestContractWritesExampleTheTraceAfterCR4(t *testing.T) {
	got := written(t, "item/project-with-cr-4-at-chapter-3.yaml")
	if len(got.Links["CR-4"]) == 0 {
		t.Errorf("then: links %v; want CR-4 with at least one", got.Links)
	}
	kit.Sends(t, got, "trace/f12-has-2-suspects.yaml")
}

// C3: the default is unknown until the first write.
func TestContractDefault(t *testing.T) {
	h := fakehub.New(t, "checks")
	if v := h.Read(Name); v.Provided || !v.Unknown {
		t.Errorf("%s before a write: %+v; want the default, unknown", Name, v)
	}
}

// C4: every written message meets the invariant.
func TestContractWritesWithinTheInvariant(t *testing.T) {
	for _, f := range []string{"item/f12-with-two-suspects.yaml", "item/project-with-cr-4-at-chapter-3.yaml"} {
		if err := kit.Check(t, written(t, f)); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
}
