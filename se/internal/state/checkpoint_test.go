package state

import (
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// Finding 4 of the wave 1 review: the local files of C41 are not in the step's owned-path check and never
// committed, with or without a .gitignore.
func TestCheckpointLeavesLocalFiles(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	seed := func(p, s string) {
		if err := tree.Seed(p, []byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	seed("se.yaml", "{}\n")
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	if err := g.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	x := sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Env: map[string]string{}}
	for _, p := range []string{".se/op.log", ".se/sessions/c1.yaml", ".se/results/t.json"} {
		seed(p, "x\n")
	}
	if a := CommitStep(x, "kickoff"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "has no output") {
		t.Fatalf("only local files: %+v", a)
	}
	seed("ch6/goals.md", "# Goals\n")
	a := CommitStep(x, "kickoff")
	if a.Kind != cli.Done || !strings.Contains(a.Result, "(1 file)") {
		t.Fatalf("got %+v", a)
	}
	l, _ := g.Log("HEAD")
	if !slices.Equal(l[0].Files, []string{"ch6/goals.md"}) {
		t.Fatalf("committed %v", l[0].Files)
	}
	if b, err := tree.Read(".se/op.log"); err != nil || string(b) != "x\n" {
		t.Fatalf("the op log is %q %v", b, err)
	}
}

// Finding 13 of the wave 2 review (C02 error 4): with no default branch known, or with no branch checked out, an E2
// commit is refused, as the landing refuses.
func TestCheckpointNeedsAWorkBranch(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(g *vcs.Fake) error
		cause string
	}{
		{"one branch, trunk", func(*vcs.Fake) error { return nil }, "no default branch"},
		{"detached HEAD", func(g *vcs.Fake) error {
			l, _ := g.Log("HEAD")
			return g.Checkout(l[0].ID)
		}, "no branch"},
	} {
		tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
		g := vcs.NewFake(tree)
		g.Init("trunk")
		_ = tree.Seed("se.yaml", []byte("{}\n"))
		if _, err := g.CommitAll("start", false); err != nil {
			t.Fatal(err)
		}
		if err := c.setup(g); err != nil {
			t.Fatal(err)
		}
		_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
		x := sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Env: map[string]string{}}
		if a := CommitStep(x, "kickoff"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, c.cause) {
			t.Errorf("%s: %+v", c.name, a)
		}
		if a := StepCmd(x, []string{"done", "kickoff", "--reason", "r"}); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, c.cause) {
			t.Errorf("%s: step done: %+v", c.name, a)
		}
	}
}

// C02 use 3 (CR-7 G8): a file an element owns and no step owns goes with the checkpoint of the step in which it
// changed; the project settings file does not, and a file no one owns is still refused.
func TestCheckpointTakesElementFiles(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	if err := g.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	x := sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Env: map[string]string{}}
	_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
	_ = tree.Seed("AGENTS.md", []byte("# Agents\n"))
	_ = tree.Seed("se.yaml", []byte("rule.des-004.on: false\n"))
	if a := CommitStep(x, "kickoff"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "se.yaml") {
		t.Fatalf("se.yaml: %+v", a)
	}
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	a := CommitStep(x, "kickoff")
	if a.Kind != cli.Done || !strings.Contains(a.Result, "(2 files)") {
		t.Fatalf("got %+v", a)
	}
	l, _ := g.Log("HEAD")
	if !slices.Equal(l[0].Files, []string{"AGENTS.md", "ch6/goals.md"}) {
		t.Fatalf("committed %v", l[0].Files)
	}
}

// Finding 4 of the wave 4 review (C02 error 3, CR-7 G8): outside the step's owned paths a checkpoint takes only
// AGENTS.md, .se/corrections.yaml and docs/decisions/; a person's file elsewhere (cli/, process/) is refused.
func TestCheckpointRefusesOtherElementPaths(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	if err := g.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	x := sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Env: map[string]string{}}
	_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
	for _, p := range []string{"cli/main.go", "checks/a.go", ".gitignore", "process/notes.txt"} {
		_ = tree.Seed(p, []byte("x\n"))
		if a := CommitStep(x, "kickoff"); a.Kind != cli.Refusal ||
			!strings.HasPrefix(a.Note.Cause, p+" is outside the owned paths of step kickoff; its owner is ") {
			t.Fatalf("%s: %+v", p, a)
		}
		tree.Delete(p)
	}
	_ = tree.Seed(".se/corrections.yaml", []byte("x\n"))
	_ = tree.Seed("docs/decisions/0001.md", []byte("x\n"))
	a := CommitStep(x, "kickoff")
	if a.Kind != cli.Done || !strings.Contains(a.Result, "(3 files)") {
		t.Fatalf("got %+v", a)
	}
}

// CR-9 K4 (C36, Q3): a person's file in a folder of SE's own code (cli/, checks/) has no SE owner: the checkpoint
// treats it as any file of the person outside the step's owned paths.
func TestCheckpointPersonsFileInACodeFolder(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	if err := g.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	x := sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Env: map[string]string{}}
	_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
	for _, p := range []string{"cli/main.go", "checks/a.go"} {
		_ = tree.Seed(p, []byte("x\n"))
		if a := CommitStep(x, "kickoff"); a.Kind != cli.Refusal ||
			a.Note.Cause != p+" is outside the owned paths of step kickoff; its owner is no step" {
			t.Errorf("%s: %+v", p, a)
		}
		tree.Delete(p)
	}
}

// A changed file of no step has no checkpoint that takes it: the refusal names git, and what it names lets the step end.
// A file of another step is put aside meanwhile: each of the two steps would refuse the file of the other.
func TestCheckpointNamesAWayOn(t *testing.T) {
	x, tree, g := project(t, "work")
	_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
	for p, want := range map[string]string{
		"docs/other.md":      "commit it with git (git add docs/other.md, then git commit), then se kickoff",
		"ch6/contracts.json": "git stash push -u -- ch6/contracts.json, se kickoff, git stash pop, then se 6.1",
	} {
		_ = tree.Seed(p, []byte("x\n"))
		if a := CommitStep(x, "kickoff"); a.Kind != cli.Refusal || a.Note.Remedy != want {
			t.Errorf("%s: %+v; want the remedy %q", p, a.Note, want)
		}
		tree.Delete(p)
	}
	_ = tree.Seed("docs/other.md", []byte("x\n"))
	if _, err := g.Commit("docs", nil, []string{"docs/other.md"}); err != nil {
		t.Fatal(err)
	}
	if a := CommitStep(x, "kickoff"); a.Kind != cli.Done {
		t.Errorf("after the commit: %+v", a)
	}
}

// The commands of the remedy take what there is: a name with a space, a removed file (git add takes no removal that is
// staged), and every file of other steps in one stash, for git stash pop gives back one.
func TestCheckpointNamesCommandsThatWork(t *testing.T) {
	for name, c := range map[string]struct {
		was, now []string
		want     string
	}{
		"a space":           {nil, []string{"docs/my notes.md"}, `commit it with git (git add "docs/my notes.md", then git commit), then se kickoff`},
		"removed":           {[]string{"docs/a.md"}, nil, "commit its removal with git (git commit -- docs/a.md), then se kickoff"},
		"two other steps":   {nil, []string{"ch6/contracts.json", "ch6/designs/a.md"}, "git stash push -u -- ch6/contracts.json ch6/designs/a.md, se kickoff, git stash pop, then se 6.1"},
		"renamed elsewhere": {[]string{"ch6/designs/a.md"}, []string{"ch6/designs/b.md"}, "git stash push -u -- ch6/designs/, se kickoff, git stash pop, then se 6.2"},
	} {
		x, tree, g := project(t, "work")
		for _, p := range c.was {
			_ = tree.Seed(p, []byte("x\n"))
			if _, err := g.Commit("before", nil, []string{p}); err != nil {
				t.Fatal(err)
			}
			tree.Delete(p)
		}
		for _, p := range append(c.now, "ch6/goals.md") {
			_ = tree.Seed(p, []byte("x\n"))
		}
		if a := CommitStep(x, "kickoff"); a.Kind != cli.Refusal || a.Note.Remedy != c.want {
			t.Errorf("%s: %+v; want the remedy %q", name, a.Note, c.want)
		}
	}
}

// Git names a repository inside this one by its folder: it is no file of the project, and no step waits for it.
func TestCheckpointLeavesARepositoryInside(t *testing.T) {
	x, tree, g := project(t, "work")
	x.VCS = nested{g}
	if a := CommitStep(x, "kickoff"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "has no output") {
		t.Errorf("only a repository inside: %+v", a)
	}
	_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
	if a := CommitStep(x, "kickoff"); a.Kind != cli.Done || !strings.Contains(a.Result, "(1 file)") {
		t.Errorf("%+v", a)
	}
}

// nested is a repository with a linked working tree in a folder of its own.
type nested struct{ *vcs.Fake }

func (g nested) Changed(base string) ([]string, error) {
	ps, err := g.Fake.Changed(base)
	return append([]string{".claude/worktrees/w1/"}, ps...), err
}

// An output that was committed with git is there: the refusal says so and names the command that marks the step done.
func TestCheckpointOfACommittedOutput(t *testing.T) {
	x, tree, g := project(t, "work")
	_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
	if _, err := g.Commit("goals", nil, []string{"ch6/goals.md"}); err != nil {
		t.Fatal(err)
	}
	a := CommitStep(x, "kickoff")
	if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "is committed already") || !strings.Contains(a.Note.Remedy, `se step done kickoff --reason "<why>"`) {
		t.Fatalf("%+v", a)
	}
	if a := StepCmd(x, []string{"done", "kickoff", "--reason", "committed by hand"}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	if st, err := ReadStatus(x); err != nil || !st.Is("kickoff", "green") {
		t.Errorf("%+v %v", st, err)
	}
}

// Before the first commit a written output counts as written, and the end of its step names what has to come first.
func TestCheckpointBeforeTheFirstCommit(t *testing.T) {
	x, tree, _ := project(t, "main")
	g := vcs.NewFake(tree)
	g.Init("main")
	x.VCS = g
	_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
	if st, err := ReadStatus(x); err != nil || !slices.Equal(st.Changed["kickoff"], []string{"ch6/goals.md"}) {
		t.Errorf("%+v %v", st.Changed, err)
	}
	if a := CommitStep(x, "kickoff"); a.Kind != cli.Refusal || a.Note.Remedy != "commit it with git (git add se.yaml, then git commit), then se kickoff" {
		t.Errorf("%+v", a)
	}
}

// While a push or a release has the tree, or after it was ended half way, no branch is checked out: a new branch there
// would stand on SE's own commit. The status and the end of a step name the command that puts the branch back.
func TestHalfWayIsNamed(t *testing.T) {
	x, tree, g := project(t, "work")
	l, _ := g.Log("HEAD")
	if err := g.Checkout(l[0].ID); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed(UnderWayPath, []byte("branch: work\nat: "+l[0].ID+"\naside: [a.md]\n"))
	_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
	if a := CommitStep(x, "kickoff"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "the uncommitted changes of work are put aside") ||
		!strings.Contains(a.Note.Remedy, "se push") {
		t.Errorf("%+v", a)
	}
	if st, err := ReadStatus(x); err != nil || !strings.Contains(strings.Join(st.Lines(), "\n"), "se push") {
		t.Errorf("%v %v", st.Lines(), err)
	}
	for _, src := range []string{"startup", "resume", "clear"} { // the session that comes after the killed one hears of it
		if a := Start(x, schema, startEvent(src)); strings.Count(a.Result, "a se push or se release works on work, or was ended half way") != 1 {
			t.Errorf("the session start (%s): %+v", src, a)
		}
	}
}
