package land

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"se/internal/api"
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
// Each push that brings a join which lost something shows it as a warning, and goes: by hand to any branch, se push, and the push of the
// default branch. A message that names what went ends the warning. In a project that makes the rule an error, each push stops.
func TestAPushTellsOfAJoinThatLostWork(t *testing.T) {
	const want = "lost the item F1, which its parent "
	for _, level := range []string{"", "error", "block"} {
		for name, push := range map[string]func(x sio.IO, g *vcs.Fake, main string) cli.Answer{
			"by hand to a branch": func(x sio.IO, _ *vcs.Fake, main string) cli.Answer { return asked(x, lineTo(t, x, "work", main)) },
			"by hand to main":     func(x sio.IO, _ *vcs.Fake, main string) cli.Answer { return asked(x, lineTo(t, x, "main", main)) },
			"se push":             func(x sio.IO, _ *vcs.Fake, _ string) cli.Answer { return Push(x, schema(), "") },
			"se push on main": func(x sio.IO, g *vcs.Fake, _ string) cli.Answer {
				tip, err := g.Head("work")
				if err = errors.Join(err, g.FastForward("main", tip.ID), g.Checkout("main")); err != nil {
					t.Fatal(err)
				}
				return PushWork(x, schema(), "")
			},
		} {
			for _, said := range []bool{false, true} {
				x, tree, g := world(t)
				if level != "" {
					_ = tree.Seed("se.yaml", []byte("rule.chk-115.level: "+level+"\n"))
					if _, err := g.Commit("the rule", nil, []string{"se.yaml"}); err != nil {
						t.Fatal(err)
					}
				}
				far(t, g)
				main := lostJoin(t, x, g)
				x.Hub = indexHub(t, x.Files, g)
				if said {
					if _, err := g.CommitEmpty("F1 goes: UC1 says it already", nil); err != nil {
						t.Fatal(err)
					}
				}
				a := push(x, g, main)
				shown := slices.ContainsFunc(a.Warnings, func(n cli.Note) bool {
					return strings.Contains(n.Cause, want) && strings.Contains(n.Remedy, "it is fine when the trace holds without it")
				})
				switch {
				case said && a.Kind == cli.Done && !shown:
				case !said && level == "" && a.Kind == cli.Done && shown:
				case !said && level != "" && a.Kind == cli.Refusal && strings.Contains(a.Note.Cause, want):
				default:
					t.Errorf("%s, the level %q, a message says it: %v: %+v", name, level, said, a)
				}
			}
		}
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
	if a := Push(x, schema(), ""); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, want) {
		t.Errorf("se push: %+v", a)
	}
	must(g.CommitEmpty("UC1 goes: nobody fills in forms", nil))
	if a := asked(x, lineTo(t, x, "main", main.ID)); a.Kind != cli.Done || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "goes on purpose") {
		t.Errorf("by hand, with a message that names it: %+v", a)
	}
	if a := Push(x, schema(), ""); a.Kind != cli.Done || !slices.ContainsFunc(a.Warnings, func(n cli.Note) bool { return strings.Contains(n.Cause, want) }) {
		t.Errorf("se push, with a message that names it: %+v", a)
	}
}

// What a join lost is said also where a later line, or a later check of the same line, stops the push: the person hears all of it at once.
// A new branch of a push to the address of the remote is compared with what the remote has, as one to its name.
//
// serves: F26.a
func TestALossIsToldWithARefusal(t *testing.T) {
	const want = "lost the item F1, which its parent "
	tells := func(a cli.Answer) bool {
		return slices.ContainsFunc(a.Warnings, func(n cli.Note) bool { return strings.Contains(n.Cause, want) })
	}
	x, _, g := world(t)
	far(t, g)
	main := lostJoin(t, x, g)
	x.Hub = indexHub(t, x.Files, g)
	if a := PrePush(x, schema(), []string{"/far", "--refs", "-"}, strings.NewReader(lineTo(t, x, "work", none))); a.Kind != cli.Done || !tells(a) {
		t.Errorf("a new branch, by the address: %+v", a)
	}
	given(t, x, api.Finding{Rule: "chk-034", Path: "docs/UC1.md", Severity: "error", Cause: "TestA failed", Remedy: "fix it"})
	if a := asked(x, lineTo(t, x, "main", main)); a.Kind != cli.Refusal || !tells(a) {
		t.Errorf("an error on the same line: %+v", a)
	}
	if a := asked(x, lineTo(t, x, "work", main)+lineTo(t, x, "main", main)); a.Kind != cli.Refusal || !tells(a) {
		t.Errorf("an error on the next line: %+v", a)
	}
}
