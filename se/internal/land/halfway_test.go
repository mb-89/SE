package land

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"se/internal/api"
	"se/internal/cli"
	doors "se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/osdoor"
	"se/internal/io/vcs"
	"se/internal/resolve"
	"se/internal/state"
)

// A push or a release can be ended at any moment: Ctrl-C, the time limit of an agent's shell, a full disk, a power loss.
// No work is lost then, and the same command run again does the whole job.

// ended is a repository whose program is killed at the write number at: before the write, or right after it.
type ended struct {
	*vcs.Fake
	at    int
	after bool
	n     int
	last  string // the last write
}

type killed struct{}

func (e *ended) write(name string, do func()) {
	e.n++
	e.last = fmt.Sprint(name, " ", e.n)
	if e.n == e.at && !e.after {
		panic(killed{})
	}
	do()
	if e.n == e.at {
		panic(killed{})
	}
}

func (e *ended) Stash() (err error) {
	e.write("stash", func() { err = e.Fake.Stash() })
	return err
}

func (e *ended) Unstash() (err error) {
	e.write("unstash", func() { err = e.Fake.Unstash() })
	return err
}

func (e *ended) Checkout(ref string) (err error) {
	e.write("checkout", func() { err = e.Fake.Checkout(ref) })
	return err
}

func (e *ended) Merge(ref, message string, ts sio.Trailers) (id string, conflicts []string, err error) {
	e.write("merge", func() { id, conflicts, err = e.Fake.Merge(ref, message, ts) })
	return id, conflicts, err
}

func (e *ended) Commit(message string, ts sio.Trailers, paths []string) (id string, err error) {
	if e.n+1 == e.at && !e.after { // git add has run when git commit is killed
		for _, p := range paths {
			e.Stage(p)
		}
	}
	e.write("commit", func() { id, err = e.Fake.Commit(message, ts, paths) })
	return id, err
}

func (e *ended) FastForward(branch, id string) (err error) {
	e.write("fast-forward", func() { err = e.Fake.FastForward(branch, id) })
	return err
}

func (e *ended) Push(remote, ref string) (err error) {
	e.write("push", func() { err = e.Fake.Push(remote, ref) })
	return err
}

func (e *ended) Tag(name, message string) (err error) {
	e.write("tag", func() { err = e.Fake.Tag(name, message) })
	return err
}

// eachEnd runs the command once for each write that it makes, killed there, and then once more. check looks at the world
// after it.
func eachEnd(t *testing.T, world func() (sio.IO, *vcs.Fake), command func(x sio.IO) cli.Answer, check func(x sio.IO, g *vcs.Fake, a cli.Answer) error) {
	t.Helper()
	for at := 1; ; at++ {
		for _, after := range []bool{false, true} {
			x, g := world()
			e := &ended{Fake: g, at: at, after: after}
			x.VCS = e
			dead := func() (dead bool) {
				defer func() {
					if r := recover(); r != nil {
						if _, ok := r.(killed); !ok {
							panic(r)
						}
						dead = true
					}
				}()
				command(x)
				return false
			}()
			if !dead {
				if at < 5 {
					t.Fatalf("the command makes %d writes only", at-1)
				}
				return
			}
			x.VCS = g
			a := command(x)
			if err := check(x, g, a); err != nil {
				t.Errorf("killed at %s (after it: %v): %v\n%+v", e.last, after, err, a)
			}
		}
	}
}

// far adds the remote origin, which holds main.
func far(t *testing.T, g *vcs.Fake) *vcs.Bare {
	t.Helper()
	b := g.InitBare("/far")
	if err := errors.Join(g.AddRemote("origin", "/far"), g.Push("origin", "main")); err != nil {
		t.Fatal(err)
	}
	return b
}

// serves: Q19.a
func TestPushEndedHalfWay(t *testing.T) {
	for _, remote := range []bool{true, false} {
		eachEnd(t, func() (sio.IO, *vcs.Fake) {
			x, tree, g := world(t)
			if remote {
				far(t, g)
			}
			_ = tree.Seed("a.md", []byte("changed\n"))
			return x, g
		}, func(x sio.IO) cli.Answer { return Push(x, schema(), "", verify) }, func(x sio.IO, g *vcs.Fake, a cli.Answer) error {
			return pushed(x, g, a, remote)
		})
	}
}

func TestReleaseEndedHalfWay(t *testing.T) {
	eachEnd(t, func() (sio.IO, *vcs.Fake) {
		x, tree, g, _ := releaseWorld(t)
		commit(t, tree, g, "notes/a.txt", "feat: a")
		far(t, g)
		return x, g
	}, func(x sio.IO) cli.Answer {
		a, _ := release(x, "y\n")
		return a
	}, released("v0.1.0"))
}

// staged is a repository whose program was killed between git add and git commit of the release record.
type staged struct{ *vcs.Fake }

func (g staged) Untracked() ([]string, error) {
	ps, err := g.Fake.Untracked()
	return slices.DeleteFunc(ps, func(p string) bool { return strings.HasPrefix(p, ".se/releases/") }), err
}

func (g staged) Uncommitted() (untracked, changed []string, err error) {
	if untracked, err = g.Untracked(); err != nil {
		return nil, nil, err
	}
	changed, err = g.Fake.Changed("HEAD")
	return untracked, slices.DeleteFunc(changed, func(p string) bool { return slices.Contains(untracked, p) }), err
}

// The record of the release is SE's own file: the next release does not ask the person to commit it.
func TestReleaseEndedWithItsRecordStaged(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	commit(t, tree, g, "notes/a.txt", "feat: a")
	func() {
		defer func() { _ = recover() }()
		for at := 1; ; at++ {
			e := &ended{Fake: g, at: at}
			x.VCS = e
			func() {
				defer func() {
					if r := recover(); r != nil && strings.HasPrefix(e.last, "commit") {
						panic(r)
					}
				}()
				release(x, "y\n")
			}()
		}
	}()
	x.VCS = staged{g}
	if _, dirty, _ := local(x.VCS); len(dirty) != 1 {
		t.Fatalf("changed: %v; want the record alone", dirty)
	}
	if a, _ := release(x, "y\n"); a.Kind != cli.Done || !strings.Contains(a.Result, "tagged v0.1.0") {
		t.Errorf("%+v", a)
	}
}

// half is a push that was killed while it ran the tests, with an uncommitted change of a.md.
func half(t *testing.T) (sio.IO, *files.Fake, *vcs.Fake) {
	t.Helper()
	x, tree, g := world(t)
	_ = tree.Seed("a.md", []byte("changed\n"))
	func() {
		defer func() { _ = recover() }()
		x.VCS = &ended{Fake: g, at: 4} // probe, stash, checkout, merge
		Push(x, schema(), "", verify)
	}()
	x.VCS = g
	if _, err := g.Branch(); err == nil {
		t.Fatal("a branch is checked out")
	}
	return x, tree, g
}

// What a person did after the end half way is not lost: a commit on no branch
// stops the next push, which names the way out;
// another branch stays checked out.
func TestPushAfterAPersonWentOn(t *testing.T) {
	x, tree, g := half(t)
	_ = tree.Seed("b.md", []byte("mine\n"))
	mine, err := g.Commit("mine, on no branch", nil, []string{"b.md"})
	if err != nil {
		t.Fatal(err)
	}
	a := Push(x, schema(), "", verify)
	if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, mine[:7]) || !strings.HasPrefix(a.Note.Remedy, "git branch <name> "+mine[:7]+", git checkout work, then se push") {
		t.Fatalf("a commit on no branch: %+v", a)
	}
	if _, err := g.Head(mine); err != nil {
		t.Fatal(err)
	}
	_ = g.Checkout("work")
	if a := Push(x, schema(), "", verify); a.Kind != cli.Done || !strings.HasPrefix(a.Result, "a push was ended half way: work is checked out, and the uncommitted changes of work are back; merged ") {
		t.Errorf("back on work: %+v", a)
	}

	x, tree, g = half(t)
	if err := g.CheckoutNew("other"); err != nil {
		t.Fatal(err)
	}
	if a := Push(x, schema(), "", verify); !strings.Contains(a.Note.Cause, "other is checked out, and the uncommitted changes of work are back") {
		t.Errorf("on another branch: %+v", a)
	}
	if b, _ := tree.Read("a.md"); string(b) != "changed\n" {
		t.Errorf("a.md is %q", b)
	}
}

// One command has the working tree at a time.
func TestPushWaitsForAnother(t *testing.T) {
	x, _, g := world(t)
	door := osdoor.NewFake("linux")
	x.OS, x.Dir = door, t.TempDir()
	x = doors.For("work", x) // as se push gets its doors
	if a := Push(x, schema(), "", verify); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	free, held, why := lock(x)
	if held || why != nil {
		t.Fatal("the lock stays after the push, or there is none: ", why)
	}
	defer free()
	before, _ := g.Head("HEAD")
	if a := Push(x, schema(), "", verify); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "another se push or se release") {
		t.Errorf("%+v", a)
	}
	if now, _ := g.Head("HEAD"); now.ID != before.ID {
		t.Error("the tree moved")
	}
}

// machine is another person's clone of the remote.
func machine(t *testing.T, g *vcs.Fake) func(p, text string) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	c, err := g.Clone("/far", tree)
	if err != nil {
		t.Fatal(err)
	}
	return func(p, text string) {
		t.Helper()
		_ = tree.Seed(p, []byte(text))
		if _, err := c.Commit("elsewhere: "+p, nil, []string{p}); err != nil {
			t.Fatal(err)
		}
		if err := c.Push("origin", "main"); err != nil {
			t.Fatal(err)
		}
	}
}

// Another person pushed to main: the push starts from the remote's main, with no step by hand.
// serves: C1.b
func TestPushAfterAnotherPersonPushed(t *testing.T) {
	x, _, g := world(t)
	b := far(t, g)
	machine(t, g)("c.md", "c\n")
	if a := Push(x, schema(), "", verify); a.Kind != cli.Done || !strings.HasPrefix(a.Result, "pushed ") {
		t.Fatalf("%+v", a)
	}
	for _, p := range []string{"c.md", "notes/a.md"} {
		if _, err := g.Show(b.Refs["main"], p); err != nil {
			t.Errorf("the remote's main lacks %s", p)
		}
	}
}

// They changed the same file: the refusal names the merge, and after that merge the push goes through.
func TestPushAfterAnotherPersonPushedAConflict(t *testing.T) {
	x, tree, g := world(t)
	far(t, g)
	machine(t, g)("notes/a.md", "Their note.\n")
	a := Push(x, schema(), "", verify)
	if a.Kind != cli.Refusal || !strings.HasPrefix(a.Note.Cause, "merge conflict with main in notes/a.md") || !strings.HasPrefix(a.Note.Remedy, "merge main into work") {
		t.Fatalf("%+v", a)
	}
	if b, err := g.Show("main", "notes/a.md"); string(b) != "Their note.\n" {
		t.Errorf("main, which the remedy merges, holds %q %v", b, err)
	}
	_ = tree.Seed("notes/a.md", []byte("Their note.\n"))
	if _, err := g.Commit("take theirs", nil, []string{"notes/a.md"}); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("notes/b.md", []byte("Mine.\n"))
	if _, err := g.Commit("mine", nil, []string{"notes/b.md"}); err != nil {
		t.Fatal(err)
	}
	if a := Push(x, schema(), "", verify); a.Kind != cli.Done {
		t.Errorf("%+v", a)
	}
}

// late is a remote that changes while the push runs, or whose answer is lost.
type late struct {
	*vcs.Fake
	before, after func() error
}

func (l late) Push(remote, ref string) error {
	if l.before != nil {
		_ = l.before()
	}
	err := l.Fake.Push(remote, ref)
	if l.after != nil {
		return l.after()
	}
	return err
}

// serves: C1.b
func TestPushWhileTheRemoteMoves(t *testing.T) {
	x, _, g := world(t)
	far(t, g)
	x.VCS = late{Fake: g, before: func() error { machine(t, g)("c.md", "c\n"); return nil }}
	before, _ := g.Head("main")
	a := Push(x, schema(), "", verify)
	if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "moved on meanwhile") || a.Note.Remedy != "se push" {
		t.Fatalf("%+v", a)
	}
	if now, _ := g.Head("main"); now.ID != before.ID {
		t.Error("main moved")
	}
	x.VCS = g
	if a := Push(x, schema(), "", verify); a.Kind != cli.Done {
		t.Errorf("the remedy: %+v", a)
	}
}

// The remote took the push and the line broke before it said so: that is a push.
func TestPushWhoseAnswerIsLost(t *testing.T) {
	x, _, g := world(t)
	b := far(t, g)
	x.VCS = late{Fake: g, after: func() error { return errors.New("fatal: the remote end hung up unexpectedly") }}
	a := Push(x, schema(), "", verify)
	if now, _ := g.Head("main"); a.Kind != cli.Done || b.Refs["main"] != now.ID {
		t.Errorf("%+v", a)
	}
}

// A remote that does not answer stops the push at its start: nothing is merged that could get out later, when the person
// has taken it back.
func TestPushWithTheRemoteAway(t *testing.T) {
	x, _, g := world(t)
	if err := g.AddRemote("origin", "/away"); err != nil {
		t.Fatal(err)
	}
	refusedDev(t, x, "cannot read main of origin", "se push")
}

// Both mains have commits that the other lacks: the refusal names the merge that joins them.
func TestPushWithTwoMains(t *testing.T) {
	x, tree, g := world(t)
	far(t, g)
	machine(t, g)("c.md", "c\n")
	_ = g.Checkout("main")
	_ = tree.Seed("d.md", []byte("d\n"))
	if _, err := g.Commit("d on main", nil, []string{"d.md"}); err != nil {
		t.Fatal(err)
	}
	_ = g.Checkout("work")
	refusedDev(t, x, "main and origin/main each have commits that the other lacks", "git merge origin/main, then se push")
	if _, _, err := g.Merge("origin/main", "join", nil); err != nil {
		t.Fatal(err)
	}
	if a := Push(x, schema(), "", verify); a.Kind != cli.Done {
		t.Errorf("after the merge: %+v", a)
	}
}

// The remote refuses the release branch: the next release does the whole job again.
func TestReleaseAfterARefusedPush(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	commit(t, tree, g, "notes/a.txt", "feat: a")
	b := far(t, g)
	b.Refuse("denied by policy")
	if a, _ := release(x, "y\n"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "denied by policy") {
		t.Fatalf("%+v", a)
	}
	if c, err := g.Head("release"); err != nil || c.Message == "release 0.1.0" {
		t.Errorf("the release branch here moved to a release that the remote refused: %+v %v", c, err)
	}
	b.Accept()
	if a, _ := release(x, "y\n"); a.Kind != cli.Done || !strings.Contains(a.Result, "tagged v0.1.0") {
		t.Errorf("%+v", a)
	}
}

// Killed inside a merge with a conflict: git checks nothing out before that merge is given up, and the refusal says so.
func TestPushEndedInsideAMerge(t *testing.T) {
	x, _, g := half(t)
	x.VCS = open{g}
	a := Push(x, schema(), "", verify)
	if a.Kind != cli.Critical || !strings.HasPrefix(a.Note.Remedy, "git merge --abort, if a merge is open; git checkout work; then se push") {
		t.Errorf("%+v", a)
	}
	x.VCS = g
	if a := Push(x, schema(), "", verify); a.Kind != cli.Done {
		t.Errorf("after the abort: %+v", a)
	}
}

// open is a repository with an open merge.
type open struct{ *vcs.Fake }

func (open) Checkout(string) error {
	return errors.New("error: you need to resolve your current index first")
}

// writer is a repository whose tests write the file p while the push runs.
type writer struct {
	*vcs.Fake
	tree *files.Fake
	p    string
	kept string // the last commit of a file
}

func (w *writer) Commit(message string, ts sio.Trailers, paths []string) (id string, err error) {
	w.kept, err = w.Fake.Commit(message, ts, paths)
	return w.kept, err
}

func (w *writer) Merge(ref, message string, ts sio.Trailers) (string, []string, error) {
	id, conflicts, err := w.Fake.Merge(ref, message, ts)
	return id, conflicts, errors.Join(err, w.tree.Seed(w.p, []byte("by a test\n")))
}

// A test writes a tracked file: one that the person changed too, and one that differs between main and work. The person's
// tree comes back all the same, and the answer names the commit that holds what the test wrote.
func TestPushWhoseTestsWriteATrackedFile(t *testing.T) {
	for _, p := range []string{"a.md", "b.md"} {
		x, tree, g := world(t)
		_ = g.Checkout("main")
		_ = tree.Seed("b.md", []byte("b on main\n"))
		if _, err := g.Commit("b on main", nil, []string{"b.md"}); err != nil {
			t.Fatal(err)
		}
		_ = g.Checkout("work")
		_ = tree.Seed("a.md", []byte("changed\n"))
		w := &writer{Fake: g, tree: tree, p: p}
		x.VCS = w
		a := Push(x, schema(), "", verify)
		if a.Kind != cli.Done || len(a.Warnings) == 0 {
			t.Fatalf("%s: %+v", p, a)
		}
		theTreeIsBack(t, p, a.Warnings[len(a.Warnings)-1], w)
	}

	x, tree, g := half(t) // the same when the push was killed: the next one says it
	_ = tree.Seed("a.md", []byte("by a test\n"))
	w := &writer{Fake: g, tree: tree, p: "report.txt"} // an untracked file is in nobody's way
	x.VCS = w
	a := Push(x, schema(), "", verify)
	if a.Kind != cli.Done || len(a.Warnings) == 0 {
		t.Fatalf("after a kill: %+v", a)
	}
	theTreeIsBack(t, "a.md", a.Warnings[0], w)
}

func theTreeIsBack(t *testing.T, p string, said cli.Note, w *writer) {
	t.Helper()
	if b, _ := w.Branch(); b != "work" {
		t.Errorf("%s: on %q", p, b)
	}
	if b, _ := w.tree.Read("a.md"); string(b) != "changed\n" {
		t.Errorf("%s: a.md is %q", p, b)
	}
	if b, _ := w.tree.Read("b.md"); string(b) != "b\n" {
		t.Errorf("%s: b.md is %q", p, b)
	}
	if !strings.HasPrefix(said.Cause, p+" ") || !strings.HasPrefix(said.Remedy, "git show "+w.kept[:7]+",") {
		t.Errorf("%s: %+v", p, said)
	}
	if b, err := w.Show(w.kept, p); string(b) != "by a test\n" {
		t.Errorf("%s: the commit holds %q %v", p, b, err)
	}
}

// What was put aside is nowhere any more, as after the folder was moved: the answer names the files.
func TestPushNamesWhatDoesNotComeBack(t *testing.T) {
	for _, stops := range []bool{false, true} { // a refusal prints no warning, so its own line says it
		x, tree, g := half(t)
		mustDo(t, g.Unstash(), tree.Seed("a.md", []byte("a\n")))
		if stops {
			given(t, x, api.Finding{Rule: "chk-039", Path: "x", Severity: "critical", Cause: "c", Remedy: "r"})
		}
		a := Push(x, schema(), "", verify)
		said := a.Note.Cause
		if !stops && len(a.Warnings) > 0 {
			said = "; " + a.Warnings[len(a.Warnings)-1].Cause
		}
		if (a.Kind == cli.Done) == stops || !strings.Contains(said, "; a.md had uncommitted changes that this folder does not show") {
			t.Errorf("%+v", a)
		}
	}
}

// hooked is a repository whose hook, or whose key, refuses each commit of the program: git add has run by then.
type hooked struct{ *vcs.Fake }

func (g hooked) Commit(_ string, _ sio.Trailers, paths []string) (string, error) {
	for _, p := range paths {
		g.Stage(p)
	}
	return "", errors.New("the hook says no")
}

// A release whose record no commit takes leaves nothing behind: no record that the next commit of the person would take, and the next
// release does the whole job.
//
// serves: F15.e
func TestAReleaseThatCannotCommitLeavesNoRecord(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	commit(t, tree, g, "notes/a.txt", "feat: a")
	far(t, g)
	x.VCS = hooked{g}
	if a, _ := release(x, "y\n"); a.Kind != cli.Critical || !strings.Contains(a.Note.Cause, "the hook says no") {
		t.Fatalf("%+v", a)
	}
	untracked, dirty, err := g.Uncommitted()
	if s, _ := g.Staged(); err != nil || len(untracked)+len(dirty)+len(s) > 0 || fmt.Sprint(g.Branch()) != "main<nil>" {
		t.Errorf("left behind: %v %v, staged %v, %v", untracked, dirty, s, err)
	}
	x.VCS = g
	a, _ := release(x, "y\n")
	if err := released("v0.1.0")(x, g, a); err != nil {
		t.Error(err)
	}
}

// A commit that a branch holds is not lost when SE checks out another one, so it stops no release: here a person merged main into release by hand,
// and SE was ended while it wrote the question.
//
// serves: Q19.a
func TestACommitOfABranchStopsNoRelease(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	commit(t, tree, g, "notes/a.txt", "feat: a")
	if _, _, err := onto(g, "release", "main"); err != nil {
		t.Fatal(err)
	}
	tip, _ := g.Tip("release")
	dev, _ := g.Tip("main")
	mustDo(t, mark(x, state.UnderWay{Branch: "main", At: dev, Making: "push main to release"}), g.Checkout(tip))
	if a, _ := release(x, "y\n"); a.Kind != cli.Done || !strings.Contains(a.Result, "tagged v0.1.0") {
		t.Errorf("%+v", a)
	}
}
