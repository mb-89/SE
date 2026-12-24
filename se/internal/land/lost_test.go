package land

import (
	"strings"
	"testing"

	"se/internal/checks"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
)

// lostJoin joins the branch side, which adds the item F1, into work, by a hand that takes the item out. It gives the commit that main had.
func lostJoin(t *testing.T, x sio.IO, g *vcs.Fake) string {
	t.Helper()
	tree := x.Files.(*files.Fake)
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
	return main.ID
}

// serves: F26.a
// A push that brings a join which lost something stops, by hand to any branch and with se push. It goes once a message
// names what went.
func TestAPushStopsAtAJoinThatLostWork(t *testing.T) {
	x, _, g := world(t)
	main := lostJoin(t, x, g)
	x.Hub = indexHub(t, x.Files, g)
	const want = "lost the item F1, which its parent "
	if a := asked(x, lineTo(t, x, "work", main)); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, want) {
		t.Errorf("by hand: %+v", a)
	}
	if a := Push(x, schema(), ""); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, want) {
		t.Errorf("se push: %+v", a)
	}
	tree := x.Files.(*files.Fake)
	was, _ := tree.Read("se.yaml")
	_ = tree.Seed("se.yaml", []byte(string(was)+"rule."+checks.LostRule+".level: block\n"))
	if a := asked(x, lineTo(t, x, "work", main)); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, want) {
		t.Errorf("by hand, at the highest level: %+v", a)
	}
	_ = tree.Seed("se.yaml", was)
	if _, err := g.CommitEmpty("F1 goes: UC1 says it already", nil); err != nil {
		t.Fatal(err)
	}
	if a := asked(x, lineTo(t, x, "work", main)); a.Kind != cli.Done {
		t.Errorf("by hand, with a message that names it: %+v", a)
	}
	if a := Push(x, schema(), ""); a.Kind != cli.Done {
		t.Errorf("se push, with a message that names it: %+v", a)
	}
}
