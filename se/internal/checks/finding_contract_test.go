package checks

import (
	"testing"

	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/fakehub"
)

// The contract tests of findings/checks for its writer, the instance checks (verification.md, CK1.1).

// C1: writes example "a link that names no item": the value holds a message that meets then and the invariant.
func TestContractWritesExampleALinkThatNamesNoItem(t *testing.T) {
	h := fakehub.New(t, "checks")
	f := New("links.missing", "error", "docs/plan.md", 14, "", "link [[F99]] names no item",
		"every link names an existing item", "fix the link or add F99")
	if err := Publish(h.Port(), FindingsName, []msg.Finding{f}); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	v := h.Read(FindingsName)
	if !v.Provided || len(v.Messages) != 1 {
		t.Fatalf("findings/checks: %+v", v)
	}
	got, ok := v.Messages[0].(*msg.Finding)
	want := kit.Load(t, "finding/a-link-that-names-no-item.yaml")[0].(*msg.Finding)
	if !ok || got.ID != "links.missing@docs/plan.md:14" || got.Rule != want.Rule || got.Severity != want.Severity ||
		got.Path != want.Path || got.Line != want.Line || got.Cause != want.Cause ||
		got.Expectation != want.Expectation || got.Remedy != want.Remedy || got.Link != want.Link {
		t.Errorf("then: %+v; want %+v with the id links.missing@docs/plan.md:14", got, want)
	}
	kit.Sends(t, got, "finding/a-link-that-names-no-item.yaml")
}

// C3: writes within the invariant: every finding of the existing checks is written, and the kit checks each.
func TestContractWritesWithinTheInvariant(t *testing.T) {
	var all []msg.Finding
	for _, fs := range everyFinding(t) {
		all = append(all, fs...)
	}
	h := fakehub.New(t, "checks")
	if err := Publish(h.Port(), FindingsName, all); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	v := h.Read(FindingsName)
	if len(v.Messages) != len(all) {
		t.Errorf("%d findings written, %d read", len(all), len(v.Messages))
	}
	ids := map[string]bool{}
	for _, m := range v.Messages {
		f := m.(*msg.Finding)
		if ids[f.ID] {
			t.Errorf("two findings with the id %s", f.ID)
		}
		ids[f.ID] = true
		kit.Sends(t, f, fixtureOf(*f))
	}
}
