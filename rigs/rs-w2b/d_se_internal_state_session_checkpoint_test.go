diff --git a/se/internal/state/checkpoint_test.go b/se/internal/state/session/checkpoint_test.go
similarity index 79%
rename from se/internal/state/checkpoint_test.go
rename to se/internal/state/session/checkpoint_test.go
index 90ac46dcf..91c21bf69 100644
--- a/se/internal/state/checkpoint_test.go
+++ b/se/internal/state/session/checkpoint_test.go

-package state
+package session
 
 import (
-	"errors"
 	"se/internal/testkit/fivesteps"
 	"slices"
 	"strings"

 
 	"se/internal/cli"
 	"se/internal/derived"
+	"se/internal/install"
 	sio "se/internal/io"
 	"se/internal/io/files"
 	"se/internal/io/harness"
 	"se/internal/io/vcs"
 	"se/internal/resolve"
+	"se/internal/state"
 )
 
 // Finding 4 of the wave 1 review: the local files of C41 are not in the step's owned-path check and never

 	for _, p := range []string{".se/op.log", ".se/sessions/c1.yaml", ".se/results/t.json"} {
 		seed(p, "x\n")
 	}
-	if a := CommitStep(x, "kickoff"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "has no output") {
+	if a := CommitStep(x, "kickoff", Ending{}); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "has no output") {
 		t.Fatalf("only local files: %+v", a)
 	}
 	seed("ch6/goals.md", "# Goals\n")
-	a := CommitStep(x, "kickoff")
+	a := CommitStep(x, "kickoff", Ending{})
 	if a.Kind != cli.Done || !strings.Contains(a.Result, "(1 file)") {
 		t.Fatalf("got %+v", a)
 	}

 		}
 		_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
 		x := sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Env: map[string]string{}}
-		if a := CommitStep(x, "kickoff"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, c.cause) {
+		if a := CommitStep(x, "kickoff", Ending{}); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, c.cause) {
 			t.Errorf("%s: %+v", c.name, a)
 		}
 		if a := StepCmd(x, []string{"done", "kickoff", "--reason", "r"}); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, c.cause) {

 	_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
 	_ = tree.Seed("AGENTS.md", []byte("# Agents\n"))
 	_ = tree.Seed("se.yaml", []byte("rule.chk-029.level: info\n"))
-	a := CommitStep(x, "kickoff")
+	a := CommitStep(x, "kickoff", Ending{})
 	if a.Kind != cli.Done || !strings.Contains(a.Result, "(2 files); left as they are: git commits se.yaml") {
 		t.Fatalf("got %+v", a)
 	}

 	for _, p := range append(others, "ch6/goals.md", ".gitignore", ".se/corrections.yaml", "docs/decisions/0001.md", ".se/frozen/1a/versions.yaml") {
 		_ = tree.Seed(p, []byte("x\n"))
 	}
-	a := CommitStep(x, "kickoff")
+	a := CommitStep(x, "kickoff", Ending{})
 	if a.Kind != cli.Done || !strings.Contains(a.Result, "(5 files); left as they are: git commits cli/main.go, docs/my notes.md, process/notes.txt; "+
 		"se 6.2 commits ch6/designs/a.md, ch6/designs/b.md") {
 		t.Fatalf("got %+v", a)

 	if left, err := g.Changed("HEAD"); err != nil || len(left) != len(others)+1 {
 		t.Errorf("still changed: %v %v", left, err)
 	}
-	if a := CommitStep(x, "6.1"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "step 6.1 has no output") {
+	if a := CommitStep(x, "6.1", Ending{}); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "step 6.1 has no output") {
 		t.Errorf("only files of others: %+v", a)
 	}
 	for _, p := range []string{"a", "b", "c", "d", "e", "f", "g"} {
 		_ = tree.Seed("cli/"+p+".go", []byte("x\n"))
 	}
 	_ = tree.Seed("ch6/contracts.json", []byte("{}\n"))
-	if a := CommitStep(x, "6.1"); a.Kind != cli.Done || !strings.Contains(a.Result, " more; se 6.2") {
+	if a := CommitStep(x, "6.1", Ending{}); a.Kind != cli.Done || !strings.Contains(a.Result, " more; se 6.2") {
 		t.Errorf("many files of others: %+v", a)
 	}
 }

 	x, tree, g := project(t, "work")
 	_ = tree.Seed("ch6/goals.md", derived.Stamp("a.md", "docs/a.md", "note@1", []byte("# Goals\n")))
 	before, _ := g.Head("HEAD")
-	a := CommitStep(x, "kickoff")
+	a := CommitStep(x, "kickoff", Ending{})
 	if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "ch6/goals.md (from docs/a.md)") || !strings.Contains(a.Note.Remedy, "se kickoff") {
 		t.Fatalf("%+v", a)
 	}

 func TestCheckpointLeavesARepositoryInside(t *testing.T) {
 	x, tree, g := project(t, "work")
 	x.VCS = nested{g}
-	if a := CommitStep(x, "kickoff"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "has no output") {
+	if a := CommitStep(x, "kickoff", Ending{}); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "has no output") {
 		t.Errorf("only a repository inside: %+v", a)
 	}
 	_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
-	if a := CommitStep(x, "kickoff"); a.Kind != cli.Done || !strings.Contains(a.Result, "(1 file)") {
+	if a := CommitStep(x, "kickoff", Ending{}); a.Kind != cli.Done || !strings.Contains(a.Result, "(1 file)") {
 		t.Errorf("%+v", a)
 	}
 }

 	if _, err := g.Commit("goals", nil, []string{"ch6/goals.md"}); err != nil {
 		t.Fatal(err)
 	}
-	a := CommitStep(x, "kickoff")
+	a := CommitStep(x, "kickoff", Ending{})
 	if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "is committed already") || !strings.Contains(a.Note.Remedy, `se step done kickoff --reason "<why>"`) {
 		t.Fatalf("%+v", a)
 	}

 	if st, err := ReadStatus(x); err != nil || !slices.Equal(st.Changed["kickoff"], []string{"ch6/goals.md"}) {
 		t.Errorf("%+v %v", st.Changed, err)
 	}
-	if a := CommitStep(x, "kickoff"); a.Kind != cli.Done || !strings.Contains(a.Result, "git commits process/steps.cue, se.yaml") {
+	if a := CommitStep(x, "kickoff", Ending{}); a.Kind != cli.Done || !strings.Contains(a.Result, "git commits process/steps.cue, se.yaml") {
 		t.Errorf("%+v", a)
 	}
 }

 	if err := g.Checkout(l[0].ID); err != nil {
 		t.Fatal(err)
 	}
-	_ = tree.Seed(UnderWayPath, []byte("branch: work\nat: "+l[0].ID+"\naside: [a.md]\n"))
+	_ = tree.Seed(state.UnderWayPath, []byte("branch: work\nat: "+l[0].ID+"\naside: [a.md]\n"))
 	_ = tree.Seed("ch6/goals.md", []byte("# Goals\n"))
-	if a := CommitStep(x, "kickoff"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "the uncommitted changes of work are put aside") ||
+	if a := CommitStep(x, "kickoff", Ending{}); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "the uncommitted changes of work are put aside") ||
 		!strings.Contains(a.Note.Remedy, "se push") {
 		t.Errorf("%+v", a)
 	}

 		t.Errorf("%v %v", st.Lines(), err)
 	}
 	for _, src := range []string{"startup", "resume", "clear"} { // the session that comes after the killed one hears of it
-		if a := Start(x, schema, startEvent(src)); strings.Count(a.Result, "a se push or se release works on work, or was ended half way") != 1 {
+		if a := Start(x, schema, startEvent(src), install.Verify, install.TestedOn()); strings.Count(a.Result, "a se push or se release works on work, or was ended half way") != 1 {
 			t.Errorf("the session start (%s): %+v", src, a)
 		}
 	}
 }
-
-// A push has a commit of its own checked out while its record is there and no branch is. The record is read again only after
-// a change of it.
-func TestMerges(t *testing.T) {
-	tree := files.NewFake(files.Rules{})
-	on := errors.New("no branch")
-	m := &Merges{Files: tree, Git: branchFunc(func() error { return on })}
-	if m.Now() {
-		t.Error("with no record a push has the tree")
-	}
-	_ = tree.Seed(UnderWayPath, []byte("branch: work\n"))
-	if m.Now() {
-		t.Error("the record is read with no word of a change")
-	}
-	m.Heard("a.md")
-	m.Heard(UnderWayPath)
-	if !m.Now() {
-		t.Error("with the record and no branch no push has the tree")
-	}
-	if on = nil; m.Now() {
-		t.Error("a person checked a branch out after a push that was ended half way, and the push still has the tree")
-	}
-	tree.Delete(UnderWayPath)
-	if on = errors.New("no branch"); m.Now() {
-		t.Error("the push ended, and it still has the tree")
-	}
-}
-
-type branchFunc func() error
-
-func (f branchFunc) Branch() (string, error) { return "", f() }
