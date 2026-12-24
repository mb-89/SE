package land

import (
	"errors"
	"strings"
	"testing"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/state"
	"se/internal/testkit/faults"
)

// Where a push sends the work: the branches of the remote before and after se push, in a project that se-flow manages, and
// from the default branch.

// mustDo stops the test at the first error.
func mustDo(t *testing.T, errs ...error) {
	t.Helper()
	if err := errors.Join(errs...); err != nil {
		t.Fatal(err)
	}
}

// onCard is world with the flow tool on main, a remote that holds main, and the branch work/12, checked out, with one commit.
func onCard(t *testing.T) (sio.IO, *files.Fake, *vcs.Fake, *vcs.Bare) {
	t.Helper()
	x, tree, g := world(t)
	mustDo(t, g.Checkout("main"))
	put(t, tree, g, state.FlowTool, "the flow tool\n")
	b := far(t, g)
	mustDo(t, g.CheckoutNew("work/12"))
	put(t, tree, g, "c.md", "c\n")
	return x, tree, g, b
}

// elsewhere pushes one commit to the branch of the remote, as another machine does, and leaves this one as it was.
func elsewhere(t *testing.T, tree *files.Fake, g *vcs.Fake, branch, p string) {
	t.Helper()
	on, err := g.Branch()
	mustDo(t, err)
	was, err := g.Tip(branch)
	mustDo(t, err)
	mustDo(t, g.Checkout(was))
	put(t, tree, g, p, "from elsewhere\n")
	id, err := g.Tip("HEAD")
	mustDo(t, err, g.Push("origin", id+":refs/heads/"+branch))
	g.DropRef("refs/remotes/origin/" + branch)
	mustDo(t, g.Checkout(on))
}

// se push of a card pushes the branch of the card as it is, or nothing. No main moves, here or at the remote, and the branch
// stays checked out.
//
// serves: F53.a
func TestPushOfACardMovesTheBranchOfTheCardAlone(t *testing.T) {
	for name, c := range map[string]struct {
		does       func(t *testing.T, x sio.IO, tree *files.Fake, g *vcs.Fake, b *vcs.Bare)
		says, then string // the answer, and its remedy or what it says last
		goes       bool
	}{
		"the first push": {nil, "pushed ", "next: " + state.HandIn, true},
		"a second commit": {func(t *testing.T, x sio.IO, tree *files.Fake, g *vcs.Fake, _ *vcs.Bare) {
			PushWork(x, schema(), "")
			put(t, tree, g, "d.md", "d\n")
		}, "pushed ", "next: " + state.HandIn, true},
		"nothing new": {func(_ *testing.T, x sio.IO, _ *files.Fake, _ *vcs.Fake, _ *vcs.Bare) { PushWork(x, schema(), "") }, "nothing to push\norigin/work/12 holds every commit of work/12", state.HandIn, true},
		"no commit of its own": {func(t *testing.T, _ sio.IO, _ *files.Fake, g *vcs.Fake, _ *vcs.Bare) {
			mustDo(t, g.Checkout("main"), g.CheckoutNew("work/13"))
		}, "nothing to push: work/13 has no commit that origin/main lacks", "commit the work on work/13", false},
		"a branch of no card": {func(t *testing.T, _ sio.IO, _ *files.Fake, g *vcs.Fake, _ *vcs.Bare) {
			mustDo(t, g.CheckoutNew("side"))
		}, "you are on side: se-flow manages this project", state.ToCard, false},
		"another commit at the remote": {func(t *testing.T, x sio.IO, tree *files.Fake, g *vcs.Fake, _ *vcs.Bare) {
			PushWork(x, schema(), "")
			elsewhere(t, tree, g, "work/12", "e.md")
			put(t, tree, g, "d.md", "d\n")
		}, "origin/work/12 has commits that work/12 lacks", "git merge origin/work/12, then se push", false},
		"a main that moved on, with the same file": {func(t *testing.T, _ sio.IO, tree *files.Fake, g *vcs.Fake, _ *vcs.Bare) {
			elsewhere(t, tree, g, "main", "c.md")
		},
			"merge conflict with origin/main in c.md", "merge origin/main into work/12", false},
		"a main that moved on": {func(t *testing.T, _ sio.IO, tree *files.Fake, g *vcs.Fake, _ *vcs.Bare) {
			elsewhere(t, tree, g, "main", "e.md")
		}, "pushed ", state.HandIn, true},
		"a remote that refuses": {func(_ *testing.T, _ sio.IO, _ *files.Fake, _ *vcs.Fake, b *vcs.Bare) { b.Refuse("denied by policy") },
			"not pushed, work/12 is as before: remote: denied by policy", "fix what the remote names, then se push; a file that it refuses stays in its commit: git reset --soft ", false},
		"an open error": {func(t *testing.T, x sio.IO, _ *files.Fake, _ *vcs.Fake, _ *vcs.Bare) {
			given(t, x, api.Finding{Rule: "chk-039", Path: "x", Severity: "critical", Cause: "it does not read", Remedy: "repair it"})
		}, "critical chk-039 in x: it does not read", "repair it", false},
		"no remote": {func(t *testing.T, x sio.IO, _ *files.Fake, g *vcs.Fake, _ *vcs.Bare) {
			g.SetConfig("branch.main.remote", "none")
		}, "cannot read", "make it answer, then se push", false},
	} {
		x, tree, g, b := onCard(t)
		if c.does != nil {
			c.does(t, x, tree, g, b)
		}
		on, _ := g.Branch()
		main, was, here := b.Refs["main"], b.Refs[on], mustLog(t, g, "main")
		a := PushWork(x, schema(), "")
		says, then := a.Result, a.Result
		if !c.goes {
			says, then = a.Note.Cause, a.Note.Remedy
		}
		if (a.Kind == cli.Done) != c.goes || !strings.HasPrefix(says, c.says) || !strings.Contains(then, c.then) {
			t.Errorf("%s: %+v", name, a)
		}
		want := was
		if c.goes {
			want = mustLog(t, g, on)
		}
		if now, _ := g.Branch(); b.Refs[on] != want || b.Refs["main"] != main || mustLog(t, g, "main") != here || now != on || len(b.Refs) > 2 {
			t.Errorf("%s: the remote has %v, main here is at %s, on %s; want %s at %s, and main as it was", name, b.Refs, mustLog(t, g, "main"), now, on, want)
		}
	}
}

// onMain is a project whose person works on main, with a remote that holds all but the last commit.
func onMain(t *testing.T) (sio.IO, *files.Fake, *vcs.Fake, *vcs.Bare) {
	t.Helper()
	x, tree, g := world(t)
	b := far(t, g)
	mustDo(t, g.Checkout("main"))
	put(t, tree, g, "d.md", "d\n")
	return x, tree, g, b
}

// From the default branch itself se push sends what the remote lacks, after the same checks, or says why not.
//
// serves: F26.a, F54.d
func TestPushFromTheDefaultBranch(t *testing.T) {
	for name, c := range map[string]struct {
		does       func(t *testing.T, x sio.IO, tree *files.Fake, g *vcs.Fake, b *vcs.Bare)
		says, then string
		goes       bool
	}{
		"one commit": {nil, "pushed ", "to origin/main: no open error\norigin/main holds every commit of main; you are on main; every file is committed", true},
		"a remote that is empty": {func(_ *testing.T, _ sio.IO, _ *files.Fake, g *vcs.Fake, b *vcs.Bare) {
			delete(b.Refs, "main")
			g.DropRef("refs/remotes/origin/main")
		}, "pushed ", "origin/main holds every commit of main", true},
		"nothing new": {func(_ *testing.T, x sio.IO, _ *files.Fake, _ *vcs.Fake, _ *vcs.Bare) { PushWork(x, schema(), "") }, "nothing to push\n", done, true},
		"an error in what goes": {func(t *testing.T, _ sio.IO, tree *files.Fake, g *vcs.Fake, _ *vcs.Bare) {
			put(t, tree, g, "ch6/contracts.json", noUsers)
		}, "error chk-029 in ch6/contracts.json:1", "", false},
		"an error in what the remote has": {func(t *testing.T, x sio.IO, _ *files.Fake, _ *vcs.Fake, _ *vcs.Bare) {
			given(t, x, api.Finding{Rule: "chk-029", Path: "b.md", Severity: "error", Cause: "c", Remedy: "r"})
		}, "pushed ", "", true},
		"something private": {func(t *testing.T, x sio.IO, tree *files.Fake, g *vcs.Fake, b *vcs.Bare) {
			_ = tree.Seed(".se/private.local", []byte("Jane (Roe\n")) // a list that does not read
		}, "the private list", "then se push", false},
		"a remote that refuses": {func(_ *testing.T, _ sio.IO, _ *files.Fake, _ *vcs.Fake, b *vcs.Bare) { b.Refuse("denied by policy") },
			"origin does not take main: remote: denied by policy", "fix what the remote names, then se push", false},
	} {
		x, tree, g, b := onMain(t)
		x.Home = ""
		if c.does != nil {
			c.does(t, x, tree, g, b)
		}
		was := b.Refs["main"]
		a := PushWork(x, schema(), "")
		says, then := a.Result, a.Result
		if !c.goes {
			says, then = a.Note.Cause, a.Note.Remedy
		}
		if (a.Kind == cli.Done) != c.goes || !strings.HasPrefix(says, c.says) || !strings.Contains(then, c.then) {
			t.Errorf("%s: %+v", name, a)
		}
		if want := map[bool]string{true: mustLog(t, g, "main"), false: was}[c.goes]; b.Refs["main"] != want {
			t.Errorf("%s: the remote is at %s; want %s", name, b.Refs["main"], want)
		}
	}
	x, _, g := world(t)
	mustDo(t, g.Checkout("main"))
	if a := PushWork(x, schema(), ""); a.Kind != cli.Refusal || !strings.HasPrefix(a.Note.Cause, "the project has no remote") || a.Note.Remedy != state.RemoteOffer {
		t.Errorf("no remote: %+v", a)
	}
}

// Whatever call fails, a push of a card and one from the default branch say why, and a push that says "done" is done. The next one does
// the whole job.
func TestTheOtherPushesWithAFault(t *testing.T) {
	for branch, make := range map[string]func(*testing.T) (sio.IO, *files.Fake, *vcs.Fake, *vcs.Bare){"work/12": onCard, "main": onMain} {
		faults.Command(t, func() (sio.IO, func(cli.Answer) error) {
			x, tree, g, b := make(t)
			_ = tree.Seed("a.md", []byte("changed\n"))
			main := b.Refs["main"]
			return x, func(cli.Answer) error {
				tip, _ := g.Tip(branch)
				text, _ := tree.Read("a.md")
				on, _ := g.Branch()
				_, half, _ := state.ReadUnderWay(x.Files)
				if b.Refs[branch] != tip || branch != "main" && b.Refs["main"] != main || string(text) != "changed\n" || on != branch || half {
					return errors.New("the remote, the change or the branch is not as it has to be: on " + on + ", a.md " + string(text))
				}
				return nil
			}
		}, func(x sio.IO) cli.Answer { return PushWork(x, schema(), "") })
	}
}
