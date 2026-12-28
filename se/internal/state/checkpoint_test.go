package state

import (
	"errors"
	"se/internal/testkit/fivesteps"
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/resolve"
	"se/internal/templates"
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
	seed(fivesteps.Path, fivesteps.CUE)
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
		_ = tree.Seed(fivesteps.Path, []byte(fivesteps.CUE))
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
// changed; the project settings file does not.
func TestCheckpointTakesElementFiles(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	_ = tree.Seed(fivesteps.Path, []byte(fivesteps.CUE))
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	if err := g.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	x := sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Env: map[string]string{}}
	_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
	_ = tree.Seed("AGENTS.md", []byte("# Agents\n"))
	_ = tree.Seed("se.yaml", []byte("rule.chk-029.on: false\n"))
	a := CommitStep(x, "kickoff")
	if a.Kind != cli.Done || !strings.Contains(a.Result, "(2 files); left as they are: git commits se.yaml") {
		t.Fatalf("got %+v", a)
	}
	l, _ := g.Log("HEAD")
	if !slices.Equal(l[0].Files, []string{"AGENTS.md", "ch6/goals.md"}) {
		t.Fatalf("committed %v", l[0].Files)
	}
}

// C02 error 3, CR-7 G8: outside the step's owned paths a checkpoint takes only AGENTS.md, .se/corrections.yaml,
// .se/frozen/ and docs/decisions/. A changed file of another step, of a person (cli/) or of an element (process/) does not stop the step:
// an existing project always has some. It stays as it is, a removed one too, and the answer says what commits it.
func TestCheckpointLeavesOtherFiles(t *testing.T) {
	x, tree, g := project(t, "work")
	_ = tree.Seed("ch6/designs/a.md", []byte("x\n"))
	if _, err := g.Commit("before", nil, []string{"ch6/designs/a.md"}); err != nil {
		t.Fatal(err)
	}
	tree.Delete("ch6/designs/a.md")
	others := []string{"cli/main.go", "process/notes.txt", "docs/my notes.md", "ch6/designs/b.md"}
	for _, p := range append(others, "ch6/goals.md", ".gitignore", ".se/corrections.yaml", "docs/decisions/0001.md", ".se/frozen/1a/versions.yaml") {
		_ = tree.Seed(p, []byte("x\n"))
	}
	a := CommitStep(x, "kickoff")
	if a.Kind != cli.Done || !strings.Contains(a.Result, "(5 files); left as they are: git commits cli/main.go, docs/my notes.md, process/notes.txt; "+
		"se 6.2 commits ch6/designs/a.md, ch6/designs/b.md") {
		t.Fatalf("got %+v", a)
	}
	if left, err := g.Changed("HEAD"); err != nil || len(left) != len(others)+1 {
		t.Errorf("still changed: %v %v", left, err)
	}
	if a := CommitStep(x, "6.1"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "step 6.1 has no output") {
		t.Errorf("only files of others: %+v", a)
	}
	for _, p := range []string{"a", "b", "c", "d", "e", "f", "g"} {
		_ = tree.Seed("cli/"+p+".go", []byte("x\n"))
	}
	_ = tree.Seed("ch6/contracts.json", []byte("{}\n"))
	if a := CommitStep(x, "6.1"); a.Kind != cli.Done || !strings.Contains(a.Result, " more; se 6.2") {
		t.Errorf("many files of others: %+v", a)
	}
}

// PS2.4 (F44.c, F51.a): the checkpoint of a step warns of a page that SE derived, with the item to edit; se push stops for it.
func TestCheckpointWarnsOfADerivedPage(t *testing.T) {
	x, tree, g := project(t, "work")
	_ = tree.Seed("ch6/goals.md", templates.Stamp("a.md", "docs/a.md", "note@1", []byte("# Goals\n")))
	before, _ := g.Head("HEAD")
	a := CommitStep(x, "kickoff")
	if a.Kind != cli.Done || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "ch6/goals.md (from docs/a.md)") ||
		!strings.Contains(a.Warnings[0].Remedy, "a push stops for it") {
		t.Fatalf("%+v", a)
	}
	if after, _ := g.Head("HEAD"); after.ID == before.ID {
		t.Fatal("it committed nothing")
	}
}

// F51.a: a checkpoint on the default branch goes on and warns, as does a step marked done there.
func TestCheckpointOnTheDefaultBranchWarns(t *testing.T) {
	x, tree, g := project(t, "main")
	if err := g.AddRemote("origin", "/o"); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
	if a := CommitStep(x, "kickoff"); a.Kind != cli.Done || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "main is the default branch") {
		t.Errorf("se kickoff: %+v", a)
	}
	if a := StepCmd(x, []string{"done", "kickoff", "--reason", "r"}); a.Kind != cli.Done || len(a.Warnings) != 1 {
		t.Errorf("se step done: %+v", a)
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

// Before the first commit a written output counts as written, and the end of its step names what it leaves.
func TestCheckpointBeforeTheFirstCommit(t *testing.T) {
	x, tree, _ := project(t, "main")
	g := vcs.NewFake(tree)
	g.Init("main")
	x.VCS = g
	_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
	if st, err := ReadStatus(x); err != nil || !slices.Equal(st.Changed["kickoff"], []string{"ch6/goals.md"}) {
		t.Errorf("%+v %v", st.Changed, err)
	}
	if a := CommitStep(x, "kickoff"); a.Kind != cli.Done || !strings.Contains(a.Result, "git commits process/steps.cue, se.yaml") {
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

// A push has a commit of its own checked out while its record is there and no branch is. The record is read again only after
// a change of it.
func TestMerges(t *testing.T) {
	tree := files.NewFake(files.Rules{})
	on := errors.New("no branch")
	m := &Merges{Files: tree, Git: branchFunc(func() error { return on })}
	if m.Now() {
		t.Error("with no record a push has the tree")
	}
	_ = tree.Seed(UnderWayPath, []byte("branch: work\n"))
	if m.Now() {
		t.Error("the record is read with no word of a change")
	}
	m.Heard("a.md")
	m.Heard(UnderWayPath)
	if !m.Now() {
		t.Error("with the record and no branch no push has the tree")
	}
	if on = nil; m.Now() {
		t.Error("a person checked a branch out after a push that was ended half way, and the push still has the tree")
	}
	tree.Delete(UnderWayPath)
	if on = errors.New("no branch"); m.Now() {
		t.Error("the push ended, and it still has the tree")
	}
}

type branchFunc func() error

func (f branchFunc) Branch() (string, error) { return "", f() }
