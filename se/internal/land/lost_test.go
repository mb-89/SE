package land

import (
	"strings"
	"testing"

	"se/internal/cli"
)

// serves: F26.a
// A push that brings a join which lost something stops, by hand to any branch and with se push. It goes once a message
// names what went.
func TestAPushStopsAtAJoinThatLostWork(t *testing.T) {
	x, tree, g := world(t)
	x = withIndex(t, x)
	must := func(id string, err error) string {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	main, err := g.Head("main")
	if err != nil {
		t.Fatal(err)
	}
	if err := g.CheckoutNew("side"); err != nil {
		t.Fatal(err)
	}
	const item = "docs/F1.md"
	_ = tree.Seed(item, []byte("---\nid: F1\nkind: requirement\ntraces: [UC1]\n---\n\nIt works.\n"))
	_ = tree.Seed("docs/UC1.md", []byte("---\nid: UC1\nkind: story\n---\n\nUse it.\n"))
	must(g.Commit("side: F1", nil, []string{"docs"}))
	if err := g.Checkout("work"); err != nil {
		t.Fatal(err)
	}
	join, conflicts, err := g.Merge("side", "join side", nil)
	if err != nil || len(conflicts) > 0 {
		t.Fatal(conflicts, err)
	}
	tree.Delete(item)
	g.SolveJoin(join, must(g.Commit("solve", nil, []string{item})))
	const want = "lost the item F1, which its parent "
	if a := asked(x, lineTo(t, x, "work", main.ID)); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, want) {
		t.Errorf("by hand: %+v", a)
	}
	if a := Push(x, schema(), ""); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, want) {
		t.Errorf("se push: %+v", a)
	}
	must(g.CommitEmpty("F1 goes: UC1 says it already", nil))
	if a := asked(x, lineTo(t, x, "work", main.ID)); a.Kind != cli.Done {
		t.Errorf("by hand, with a message that names it: %+v", a)
	}
	if a := Push(x, schema(), ""); a.Kind != cli.Done {
		t.Errorf("se push, with a message that names it: %+v", a)
	}
}
