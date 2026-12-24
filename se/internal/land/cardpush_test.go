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

// clone is a project on this machine, with its remote at.
type clone struct {
	x    sio.IO
	tree *files.Fake
	g    *vcs.Fake
	at   *vcs.Bare
}

func mustDo(t *testing.T, errs ...error) {
	t.Helper()
	if err := errors.Join(errs...); err != nil {
		t.Fatal(err)
	}
}

// elsewhere pushes one commit to the branch of the remote, as another machine does, and leaves this one as it was.
func (c *clone) elsewhere(t *testing.T, branch, p string) {
	t.Helper()
	on, err := c.g.Branch()
	mustDo(t, err, c.g.Checkout(mustLog(t, c.g, branch)))
	put(t, c.tree, c.g, p, "from elsewhere\n")
	mustDo(t, c.g.Push("origin", mustLog(t, c.g, "HEAD")+":refs/heads/"+branch))
	c.g.DropRef("refs/remotes/origin/" + branch)
	mustDo(t, c.g.Checkout(on))
}

// onCard has the flow tool on main, and the branch work/12, checked out, with one commit. onMain has one commit on main that the
// remote lacks.
func onCard(t *testing.T) *clone {
	t.Helper()
	x, tree, g := world(t)
	x.Home = "" // the private list is then in the project
	mustDo(t, g.Checkout("main"))
	put(t, tree, g, state.FlowTool, "the flow tool\n")
	c := &clone{x, tree, g, far(t, g)}
	mustDo(t, g.CheckoutNew("work/12"))
	put(t, tree, g, "c.md", "c\n")
	return c
}

func onMain(t *testing.T) *clone {
	t.Helper()
	x, tree, g := world(t)
	x.Home = ""
	c := &clone{x, tree, g, far(t, g)}
	mustDo(t, g.Checkout("main"))
	put(t, tree, g, "d.md", "d\n")
	return c
}

// se push sends the branch of a card, or main where the person works on it, as it is, or nothing: no other branch moves, here or at the
// remote. A refusal says why, and names the way on.
//
// serves: F53.a, F26.a, F54.d
func TestWhereAPushGoes(t *testing.T) {
	again := func(_ *testing.T, c *clone) { PushWork(c.x, schema(), "") }
	refuses := func(_ *testing.T, c *clone) { c.at.Refuse("denied by policy") }
	open := func(p, severity string) func(*testing.T, *clone) {
		return func(t *testing.T, c *clone) {
			given(t, c.x, api.Finding{Rule: "chk-029", Path: p, Severity: severity, Cause: "c", Remedy: "r"})
		}
	}
	unread := func(_ *testing.T, c *clone) { _ = c.tree.Seed(".se/private.local", []byte("Jane (Roe\n")) }
	for name, c := range map[string]struct {
		from       func(*testing.T) *clone
		does       func(*testing.T, *clone)
		goes       bool
		says, then string // the answer, or the cause; what stands in it too, or in the remedy
	}{
		"a card":              {onCard, nil, true, "pushed ", "origin/work/12 holds every commit of work/12; you are on work/12; every file is committed; next: " + state.HandIn},
		"a card, once more":   {onCard, func(t *testing.T, c *clone) { again(t, c); put(t, c.tree, c.g, "d.md", "d\n") }, true, "pushed ", state.HandIn},
		"a card with no news": {onCard, again, true, "nothing to push\n", state.HandIn},
		"an empty card": {onCard, func(t *testing.T, c *clone) { mustDo(t, c.g.Checkout("main"), c.g.CheckoutNew("work/13")) }, false,
			"nothing to push: work/13 has no commit that origin/main lacks", "commit the work on work/13"},
		"no card": {onCard, func(t *testing.T, c *clone) { mustDo(t, c.g.CheckoutNew("side")) }, false, "you are on side: se-flow manages this project", state.ToCard},
		"a card that has more there": {onCard, func(t *testing.T, c *clone) {
			again(t, c)
			c.elsewhere(t, "work/12", "e.md")
			put(t, c.tree, c.g, "d.md", "d\n")
		}, false,
			"origin/work/12 has commits that work/12 lacks", "git merge origin/work/12, then se push"},
		"a card, and main moved on":      {onCard, func(t *testing.T, c *clone) { c.elsewhere(t, "main", "e.md") }, true, "pushed ", state.HandIn},
		"a card, and main has its file":  {onCard, func(t *testing.T, c *clone) { c.elsewhere(t, "main", "c.md") }, false, "merge conflict with origin/main in c.md", "merge origin/main into work/12"},
		"a card that the remote refuses": {onCard, refuses, false, "not pushed, work/12 is as before: remote: denied by policy", "fix what the remote names, then se push; a file that it refuses stays in its commit: git reset --soft "},
		"a card with an open error":      {onCard, open("x", "critical"), false, "critical chk-029 in x: c", "r"},
		"a card, private list broken":    {onCard, unread, false, "the private list", "then se push"},
		"a card, to an empty remote":     {onCard, func(_ *testing.T, c *clone) { delete(c.at.Refs, "main"); c.g.DropRef("origin/main") }, true, "pushed ", state.HandIn},
		"a card with no remote": {func(t *testing.T) *clone {
			x, tree, g := world(t)
			put(t, tree, g, state.FlowTool, "the flow tool\n")
			mustDo(t, g.CheckoutNew("work/12"))
			return &clone{x, tree, g, &vcs.Bare{}}
		}, nil, false, "the project has no remote", state.RemoteOffer},
		"main":                      {onMain, nil, true, "pushed ", " to origin/main: no open error\norigin/main holds every commit of main; you are on main; every file is committed"},
		"main, to an empty remote":  {onMain, func(_ *testing.T, c *clone) { delete(c.at.Refs, "main"); c.g.DropRef("origin/main") }, true, "pushed ", done},
		"main with no news":         {onMain, again, true, "nothing to push\n", done},
		"main with an error":        {onMain, open("d.md", "error"), false, "error chk-029 in d.md: c", "r"},
		"main with an old error":    {onMain, open("b.md", "error"), true, "pushed ", done},
		"main that is refused":      {onMain, refuses, false, "origin does not take main: remote: denied by policy", "fix what the remote names, then se push"},
		"main, private list broken": {onMain, unread, false, "the private list", "then se push"},
		"main with no remote": {func(t *testing.T) *clone {
			x, tree, g := world(t)
			mustDo(t, g.Checkout("main"))
			return &clone{x, tree, g, &vcs.Bare{}}
		}, nil, false, "the project has no remote", state.RemoteOffer},
	} {
		w := c.from(t)
		if c.does != nil {
			c.does(t, w)
		}
		on, _ := w.g.Branch()
		main, was, here := w.at.Refs["main"], w.at.Refs[on], mustLog(t, w.g, "main")
		a := PushWork(w.x, schema(), "")
		says, then := a.Result, a.Result
		if !c.goes {
			says, then = a.Note.Cause, a.Note.Remedy
		} else if was = mustLog(t, w.g, on); on == "main" {
			main = was
		}
		if (a.Kind == cli.Done) != c.goes || !strings.HasPrefix(says, c.says) || !strings.Contains(then, c.then) {
			t.Errorf("%s: %+v", name, a)
		}
		if now, _ := w.g.Branch(); w.at.Refs[on] != was || w.at.Refs["main"] != main || mustLog(t, w.g, "main") != here || now != on || len(w.at.Refs) > 2 {
			t.Errorf("%s: the remote has %v, main here is at %s, on %s; want %s at %s, and main as it was", name, w.at.Refs, mustLog(t, w.g, "main"), now, on, was)
		}
	}
}

// Whatever call fails, such a push says why, and one that says "done" is done. The next one does the whole job.
func TestTheOtherPushesWithAFault(t *testing.T) {
	raises := func(t *testing.T) *clone {
		x, tree, g := versionWorld(t)
		return &clone{x, tree, g, g.Bare("/far")}
	}
	for branch, from := range map[string]func(*testing.T) *clone{"work/12": onCard, "main": onMain, "work": raises} {
		bump := map[string]string{"work": "minor"}[branch]
		faults.Command(t, func() (sio.IO, func(cli.Answer) error) {
			c := from(t)
			_ = c.tree.Seed("a.md", []byte("changed\n"))
			main := c.at.Refs["main"]
			return c.x, func(cli.Answer) error {
				text, _ := c.tree.Read("a.md")
				on, _ := c.g.Branch()
				_, half, _ := state.ReadUnderWay(c.tree)
				if raised := versionOn(c.g, "origin/main"); bump != "" { // after a push that went out, the next one may raise again
					if raised < "1.4.0" || on != branch || half {
						return errors.New("the version is " + raised + "; on " + on)
					}
					return nil
				}
				if c.at.Refs[branch] != mustLog(t, c.g, branch) || branch != "main" && c.at.Refs["main"] != main || string(text) != "changed\n" || on != branch || half {
					return errors.New("the remote, the change or the branch is not as it has to be: on " + on + ", a.md " + string(text))
				}
				return nil
			}
		}, func(x sio.IO) cli.Answer {
			a := PushWork(x, versioned(), bump)
			if a.Note.Cause == "on main: no work branch to push" { // the branch did not read, and Push, which can put it back, read it
				a.Note.Cause += ": " + faults.Err.Error()
			}
			return a
		}, inLand)
	}
}

// Commits that a person made on main by hand were never checked: se push of a branch with nothing of its own does not bring them out.
//
// serves: F26.a
func TestCommitsOnMainByHandDoNotSlipOut(t *testing.T) {
	c := onMain(t)
	mustDo(t, c.g.CheckoutNew("idle"))
	was := c.at.Refs["main"]
	refusedDev(t, c.x, "nothing to push: idle has no commit that main lacks", "commit the work on idle")
	if c.at.Refs["main"] != was {
		t.Error("the remote has them")
	}
}

// In a project that is none of SE, no command pushes or tags: the answer names Git's own command.
//
// serves: F15.e
func TestNoPushFromAProjectOfNobody(t *testing.T) {
	for name, run := range map[string]func(x sio.IO) cli.Answer{
		"push with git":  func(x sio.IO) cli.Answer { return PushWork(x, schema(), "") },
		"push with git;": func(x sio.IO) cli.Answer { return Push(x, schema(), "") },
		"tag with git":   func(x sio.IO) cli.Answer { a, _ := release(x, "y\n"); return a },
	} {
		c := onMain(t)
		c.tree.Delete("se.yaml")
		was := c.at.Refs["main"]
		if a := run(c.x); a.Kind != cli.Refusal || !strings.HasPrefix(a.Note.Remedy, name) || c.at.Refs["main"] != was || len(c.at.Tags) > 0 {
			t.Errorf("%s: %+v", name, a)
		}
	}
}
