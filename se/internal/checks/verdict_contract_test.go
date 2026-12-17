package checks

import (
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/fakehub"
)

// The contract tests of checks/verdict for its responder, the instance checks (verification.md, CK1.2: 3).

const askFixture = "request/the-merged-tree-of-wp-12.yaml"

// served gives the element on a fake hub as the instance checks, with items/changed given by fixture.
func served(t *testing.T, items string) *fakehub.Hub {
	t.Helper()
	h := fakehub.New(t, "checks")
	h.Given(ItemsName, items)
	stop, err := NewVerdicts().Serve(h.Port())
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	t.Cleanup(stop)
	return h
}

// exampleAsk gives the ask of the examples: tree 4f2a1c, target dev, from the agent's session w-12.
func exampleAsk(t *testing.T) *msg.Request { return kit.Load(t, askFixture)[0].(*msg.Request) }

// verdictOf asks h and gives the one verdict of the answer.
func verdictOf(t *testing.T, h *fakehub.Hub, ask *msg.Request) *msg.Verdict {
	t.Helper()
	a, err := h.Ask(VerdictName, ask)
	if err != nil || len(a) != 1 {
		t.Fatalf("Ask: %v %v", a, err)
	}
	v, ok := a[0].(*msg.Verdict)
	if !ok {
		t.Fatalf("the answer is a %s", msg.NameOf(a[0]))
	}
	return v
}

// C-1: answers example "the merged tree of WP-12": allowed, with no call.
func TestContractVerdictAnswersTheMergedTree(t *testing.T) {
	h := served(t, "item/clean-tree.yaml")
	v := verdictOf(t, h, exampleAsk(t))
	if !v.Allow || v.Cause != "" || !strings.Contains(v.Reason, "4f2a1c") {
		t.Errorf("the verdict: %+v; want allow, no cause, a reason that names the tree", v)
	}
	kit.Sends(t, v, "verdict/no-open-error.yaml")
	if m := h.Made(); len(m) != 0 {
		t.Errorf("the element made calls: %+v", m)
	}
	h.Done()
}

// C-2: answers the error "an open error finding": refused, and the cause names F99.
func TestContractVerdictRefusesAnOpenError(t *testing.T) {
	h := served(t, "item/plan-links-f99.yaml")
	v := verdictOf(t, h, exampleAsk(t))
	if v.Allow || !strings.Contains(v.Cause, "F99") || v.Expectation == "" || v.Remedy == "" {
		t.Errorf("the verdict: %+v; want refused with Q5, the cause naming F99", v)
	}
	kit.Sends(t, v, "verdict/an-open-error.yaml")
	if m := h.Made(); len(m) != 0 {
		t.Errorf("the element made calls: %+v", m)
	}
	h.Done()
}

// C-3: the example's ask with a newer major version is refused with Q5.
func TestContractVerdictRefusesNewer(t *testing.T) {
	h := served(t, "item/clean-tree.yaml")
	_, err := h.AskRaw(VerdictName, kit.Newer(t, askFixture))
	kit.Refused(t, err)
}

// V-8: the element holds the items of every write of items/changed. A later write with only the changed plan still
// sees F12 and F13; a write that adds F99 clears the refusal.
func TestHeldAcrossWrites(t *testing.T) {
	h := served(t, "item/clean-tree.yaml")
	if v := verdictOf(t, h, exampleAsk(t)); !v.Allow {
		t.Fatalf("the clean tree: %+v", v)
	}
	tree := kit.Load(t, "item/plan-links-f99.yaml")
	h.GivenMessages(ItemsName, tree[0]) // only the plan changed: it links F99
	if v := verdictOf(t, h, exampleAsk(t)); v.Allow || v.Cause != "link [[F99]] names no item" {
		t.Errorf("the changed plan: %+v; want refused for F99 alone", v)
	}
	f99 := *tree[1].(*msg.Item)
	f99.Path, f99.Hash, f99.Fields = "docs/requirements/F99.md", "99", map[string]any{"id": "F99"}
	h.GivenMessages(ItemsName, &f99)
	if v := verdictOf(t, h, exampleAsk(t)); !v.Allow {
		t.Errorf("after F99 was added: %+v; want allowed (the plan and F12 still held)", v)
	}
}

// V-9: an ask without a tree, with another target, with another argument, or of another type is refused with Q5.
func TestBadAskRefused(t *testing.T) {
	h := served(t, "item/clean-tree.yaml")
	for _, args := range []map[string]any{
		{"target": "dev"},
		{"tree": "4f2a1c", "target": "main"},
		{"tree": "4f2a1c", "target": "dev", "force": "yes"},
		{"tree": 7, "target": "dev"},
	} {
		ask := exampleAsk(t)
		ask.Args = args
		_, err := h.Ask(VerdictName, ask)
		kit.Refused(t, err)
	}
	_, err := NewVerdicts().Ask(h.Port(), &msg.Answer{Stamp: msg.Stamp{Type: "answer", V: 1}, Text: "x"})
	kit.Refused(t, err)
}
