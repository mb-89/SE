package checks

import (
	"testing"

	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/fakehub"
)

// The contract tests of trace/current for its writer, the instance checks (verification.md, CK2.1). The writer is
// publishTrace: the owner of the findings calls it.

// published gives the trace that the checks write for the items of the fixture and the open looks at the ids open, each
// for the change of on.
func published(t *testing.T, fixture, on string, open ...string) *msg.Trace {
	t.Helper()
	var ns []Node
	for _, m := range kit.Load(t, fixture) {
		it := m.(*msg.Item)
		id, _ := it.Fields["id"].(string)
		kind, _ := it.Fields["kind"].(string)
		n := Node{ID: id, Kind: kind, Path: it.Path, Text: it.Body}
		for _, k := range []string{"serves", "traces"} {
			l, _ := it.Fields[k].([]any)
			for _, v := range l {
				n.rests(v.(string), whyServes)
			}
		}
		if l, _ := it.Fields["touches"].([]any); it.Fields["state"] == "open" {
			for _, v := range l {
				n.Changes = append(n.Changes, v.(string))
			}
		}
		ns = append(ns, n)
	}
	g := newGraph(ns)
	var looks []Look
	for _, id := range open {
		looks = append(looks, Look{At: g.nodes[g.at[id]], On: g.nodes[g.at[on]]})
	}
	h := fakehub.New(t, "checks")
	if err := h.Port().Write(TraceName, traceOf(g, looks, nil)); err != nil {
		t.Fatalf("the write: %v", err)
	}
	v := h.Read(TraceName)
	if !v.Provided || len(v.Messages) != 1 {
		t.Fatalf("%s: %+v; want one written trace", TraceName, v)
	}
	return v.Messages[0].(*msg.Trace)
}

// C1: writes example "F12 has 2 suspects".
func TestContractWritesExampleF12Has2Suspects(t *testing.T) {
	got := published(t, "item/f12-with-two-suspects.yaml", "F12", "D4", "T7")
	if len(got.Suspects["F12"]) != 2 {
		t.Errorf("then: suspects %v; want F12 with 2", got.Suspects)
	}
	kit.Sends(t, got, "trace/f12-has-2-suspects.yaml")
}

// C2: writes example "the trace after CR-4": the change request has what it changes, and is no suspect.
func TestContractWritesExampleTheTraceAfterCR4(t *testing.T) {
	got := published(t, "item/project-with-cr-4-at-chapter-3.yaml", "F3", "F7", "Pump")
	if len(got.Links["CR-4"]) == 0 {
		t.Errorf("then: links %v; want CR-4 with at least one", got.Links)
	}
	kit.Sends(t, got, "trace/f12-has-2-suspects.yaml")
}

// C3: the default is unknown until the first write.
func TestContractTraceDefault(t *testing.T) {
	h := fakehub.New(t, "checks")
	if v := h.Read(TraceName); v.Provided || !v.Unknown {
		t.Errorf("%s before a write: %+v; want the default, unknown", TraceName, v)
	}
}

// C4: every written message meets the invariant.
func TestContractWritesATraceWithinTheInvariant(t *testing.T) {
	for _, f := range []string{"item/f12-with-two-suspects.yaml", "item/project-with-cr-4-at-chapter-3.yaml"} {
		if err := kit.Check(t, published(t, f, "")); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
}
