package land

import (
	"errors"
	"slices"
	"strings"
	"testing"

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
