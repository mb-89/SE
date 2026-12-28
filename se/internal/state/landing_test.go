package state

import (
	"testing"

	"se/internal/io/vcs"
)

const intoIteration = "components:\n  se:\n    config:\n      checks:\n        landing.branch: iteration/2\n"

// named is Git during a landing: it says where the work goes (package land).
type named struct{ *vcs.Fake }

func (named) Into() string { return "main" }

// One function says where work lands: the word first, then the setting of the project, then the default branch. A chat has
// no say, and in a project of the flow the setting has none.
func TestTarget(t *testing.T) {
	x, tree, g := project(t, "work")
	want := func(what, asked, branch string) {
		t.Helper()
		if to, err := Target(x, asked); err != nil || to.Branch != branch || to.Default != "main" {
			t.Errorf("%s: %+v %v; want %s", what, to, err, branch)
		}
	}
	want("nothing said", "", "main")
	_ = tree.Seed("se.yaml", []byte(intoIteration))
	want("the setting", "", "iteration/2")
	want("the word", "other", "other")
	x.VCS = named{g}
	want("a landing that runs", "", "main")
	x.VCS = g
	_ = tree.Seed("se.yaml", []byte("project: {}\n"))
	_ = tree.Seed(".se/sessions/c1.yaml", []byte("landing.branch: iteration/2\n"))
	x.Env = map[string]string{"SE_CHAT": "c1"}
	want("a chat", "", "main")
	_ = tree.Seed("se.yaml", []byte(intoIteration))
	_ = tree.Seed(FlowTool, []byte("the tool\n"))
	if _, err := g.CommitAll("the flow", false); err != nil {
		t.Fatal(err)
	}
	want("the flow", "", "main")
}

// C02 error 4: no step commits on the branch that work lands in, nor on the default branch beside it. Another branch takes it.
func TestNoCommitOnTheLanding(t *testing.T) {
	x, tree, g := project(t, "work")
	_ = tree.Seed("se.yaml", []byte(intoIteration))
	if err := g.AddRemote("origin", "/o"); err != nil {
		t.Fatal(err)
	}
	if err := g.CheckoutNew("iteration/2"); err != nil {
		t.Fatal(err)
	}
	for branch, want := range map[string]string{
		"iteration/2": "iteration/2 is the branch that work lands in (landing.branch); only se push --into iteration/2 writes it",
		"main":        "main is the default branch; only se push --into main writes it",
		"work":        "",
	} {
		if err := g.Checkout(branch); err != nil {
			t.Fatal(err)
		}
		if cause, _, _ := OnDefault(x); cause != want {
			t.Errorf("%s: %q; want %q", branch, cause, want)
		}
	}
}

// se state tells the two apart: work that is on this machine only, and work that is pushed and not in the branch that it
// lands in. Once it is there it says nothing.
func TestStatusOfAPushedBranch(t *testing.T) {
	x, tree, g := project(t, "work")
	_ = tree.Seed("w.md", []byte("w\n"))
	if _, err := g.CommitAll("work", false); err != nil {
		t.Fatal(err)
	}
	g.InitBare("/o")
	if err := g.AddRemote("origin", "/o"); err != nil {
		t.Fatal(err)
	}
	says := func(want string) {
		t.Helper()
		if got := unpushed(x); got != want {
			t.Errorf("%q; want %q", got, want)
		}
	}
	if err := g.Push("origin", "main"); err != nil {
		t.Fatal(err)
	}
	says("not pushed: origin does not have the branch work as it is here")
	if err := g.Push("origin", "work"); err != nil {
		t.Fatal(err)
	}
	says("pushed to origin/work, and not in main yet: se push --into main lands it there")
	if err := g.Push("origin", "work:refs/heads/main"); err != nil {
		t.Fatal(err)
	}
	says("")
}
