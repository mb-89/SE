package state

import (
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
// changed; the project settings file does not, and a file no one owns is still refused.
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
	_ = tree.Seed("se.yaml", []byte("rule.des-004.on: false\n"))
	if a := CommitStep(x, "kickoff"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "se.yaml") {
		t.Fatalf("se.yaml: %+v", a)
	}
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	_ = tree.Seed(fivesteps.Path, []byte(fivesteps.CUE))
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
	_ = tree.Seed(fivesteps.Path, []byte(fivesteps.CUE))
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	if err := g.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	x := sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Env: map[string]string{}}
	_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
	for _, p := range []string{"cli/main.go", "checks/a.go", "process/notes.txt"} {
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
	_ = tree.Seed(fivesteps.Path, []byte(fivesteps.CUE))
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
