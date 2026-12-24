package land

import (
	"slices"
	"strings"
	"testing"

	"se/internal/checks/joinloss"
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
	if a := Push(x, schema(), "", verify); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, want) {
		t.Errorf("se push: %+v", a)
	}
	if _, err := g.CommitEmpty("F1 goes: UC1 says it already", nil); err != nil {
		t.Fatal(err)
	}
	if a := asked(x, lineTo(t, x, "work", main)); a.Kind != cli.Done {
		t.Errorf("by hand, with a message that names it: %+v", a)
	}
	if a := Push(x, schema(), "", verify); a.Kind != cli.Done {
		t.Errorf("se push, with a message that names it: %+v", a)
	}
}

// The highest level of the rule stops a push by hand too: it is stricter than an error.
//
// serves: F26.a
func TestALostJoinAtTheLevelBlockStopsAPushByHand(t *testing.T) {
	x, tree, g := world(t)
	main := lostJoin(t, x, g)
	_ = tree.Seed("se.yaml", []byte("rule."+joinloss.LostRule+".level: block\n"))
	x.Hub = indexHub(t, x.Files, g)
	if a := asked(x, lineTo(t, x, "work", main)); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "critical "+joinloss.LostRule) {
		t.Errorf("%+v", a)
	}
}

// serves: F26.a, F31.h
// A push that takes away what somebody still wants stops at the default branch, by hand and with se push. On a branch of work the person
// hears it and the push goes. Once a message names the thing, each push goes, and still tells it.
func TestAPushSaysWhatItsDeletionLoses(t *testing.T) {
	x, tree, g := world(t)
	must := func(_ string, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("docs/UC1.md", []byte("---\nid: UC1\nkind: use-case\ntitle: Fill in a form\ntraces: [Story 1]\n---\n\nUse it.\n"))
	_ = tree.Seed("docs/S1.md", []byte("---\nid: Story 1\nkind: story\ntitle: ask a colleague\ntraces: [Trust]\n---\n\nAsk.\n"))
	must(g.Commit("the use case", nil, []string{"docs"}))
	main, err := g.Head("main")
	if err != nil {
		t.Fatal(err)
	}
	if err := g.CheckoutNew("shorter"); err != nil {
		t.Fatal(err)
	}
	tree.Delete("docs/UC1.md")
	must(g.Commit("less to read", nil, []string{"docs/UC1.md"}))
	x.Hub = indexHub(t, x.Files, g)
	const want = "the use case UC1 (Fill in a form) is gone; the stories: Story 1 ask a colleague; the values: Trust"
	if a := asked(x, lineTo(t, x, "main", main.ID)); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, want) {
		t.Errorf("by hand to main: %+v", a)
	}
	if a := asked(x, lineTo(t, x, "shorter", main.ID)); a.Kind != cli.Done || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, want) {
		t.Errorf("by hand to a branch of work: %+v", a)
	}
	if a := Push(x, schema(), "", verify); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, want) {
		t.Errorf("se push: %+v", a)
	}
	must(g.CommitEmpty("UC1 goes: nobody fills in forms", nil))
	if a := asked(x, lineTo(t, x, "main", main.ID)); a.Kind != cli.Done || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "goes on purpose") {
		t.Errorf("by hand, with a message that names it: %+v", a)
	}
	if a := Push(x, schema(), "", verify); a.Kind != cli.Done || !slices.ContainsFunc(a.Warnings, func(n cli.Note) bool { return strings.Contains(n.Cause, want) }) {
		t.Errorf("se push, with a message that names it: %+v", a)
	}
}
