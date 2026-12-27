package state

import (
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/testkit/fivesteps"
)

// withPerson is a project whose step 1.1 ends with the person, and step 5.3 with its checks.
func withPerson(t *testing.T) (sio.IO, *files.Fake, *vcs.Fake) {
	t.Helper()
	x, tree, g := project(t, "work")
	seed := func(p, text string) {
		if err := tree.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	seed(fivesteps.Path, `package model
uses: {
	"1.1": #Step & {tags: "chapter-1": true, owns: ["ch1/a/"], holds: [{in: "ch1/a/", sections: [{name: "Vision", says: "what it is for"}]}]}
	"5.3": #Step & {tags: "chapter-5": true, inputs: ["1.1"], owns: ["ch5/a/"]}
}
`)
	if _, err := g.Commit("process", nil, []string{fivesteps.Path}); err != nil {
		t.Fatal(err)
	}
	seed("ch1/a/a.md", "# Vision\n\nA rig that tests brakes.\n")
	x.Env["SE_CHAT"] = "c1"
	x.Harness = harness.NewFake(nil)
	return x, tree, g
}

// serves: F8.c
// A step up to the chapter of the setting ends only with the yes of the person, and a step that needs none takes none.
func TestAStepWithThePersonNeedsTheirYes(t *testing.T) {
	x, tree, g := withPerson(t)
	was, _ := g.Tip("HEAD")
	refused := func(a cli.Answer, cause string) {
		t.Helper()
		if now, _ := g.Tip("HEAD"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, cause) || now != was {
			t.Fatalf("%+v; want refused with %q and no commit", a, cause)
		}
	}
	a := CommitStep(x, "1.1")
	refused(a, "step 1.1 waits for the yes of the person")
	if !strings.Contains(a.Note.Remedy, `se 1.1 --decided "<what>" --yes "<their words>"`) {
		t.Errorf("the remedy: %q", a.Note.Remedy)
	}
	if _, err := x.Files.Read("docs/gates/decided-1.1.md"); err == nil {
		t.Error("a refusal wrote a decision")
	}
	refused(StepCmd(x, []string{"done", "1.1", "--reason", "it holds"}), "")
	if a := CommitStep(x, "1.1", Ending{Said: []Decision{{What: "the vision", Words: "good, take it"}}}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	was, _ = g.Tip("HEAD")
	_ = tree.Seed("ch5/a/a.md", []byte("the parts of the rig"))
	refused(CommitStep(x, "5.3", Ending{Said: []Decision{{What: "the parts", Words: "yes"}}}), "does not end with a yes in the chat")
	if a := CommitStep(x, "5.3"); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	_ = tree.Seed("se.yaml", []byte("project: {}\nprocess.with-person: 0\n"))
	_ = tree.Seed("ch1/a/a.md", []byte("# Vision\n\nA rig that tests old brakes.\n"))
	if a := CommitStep(x, "1.1"); a.Kind != cli.Done {
		t.Errorf("with the setting at 0: %+v", a)
	}
}

// serves: F8.d
// The words of the person, the time and who wrote them down stand in the commit of the step. A step that ends again needs a new yes, and the old rows stay.
func TestTheYesStandsInTheCommitOfTheStep(t *testing.T) {
	x, tree, g := withPerson(t)
	said := []Decision{{What: "the vision | its name", Words: "good,\ntake it"}, {What: "the unit", Words: "bar"}}
	if a := CommitStep(x, "1.1", Ending{Said: said}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	model, err := Model(x.Files, x.VCS)
	if err != nil {
		t.Fatal(err)
	}
	ds, err := Decided(x, model[0])
	if err != nil || len(ds) != 2 || ds[0].What != "the vision | its name" || ds[0].Words != "good, take it" || ds[1].Words != "bar" ||
		!strings.HasPrefix(ds[0].By, "session:") || !strings.HasSuffix(ds[0].At, "Z") {
		t.Errorf("%+v, %v", ds, err)
	}
	if _, err := g.Show("HEAD", "docs/gates/decided-1.1.md"); err != nil {
		t.Errorf("the commit lacks the decisions: %v", err)
	}
	if st, err := ReadStatus(x); err != nil || !st.Is("1.1", "green") {
		t.Errorf("the step is not green: %v %v", st.OutOfDate, err)
	}
	_ = tree.Seed("ch1/a/a.md", []byte("# Vision\n\nA rig that tests all brakes.\n"))
	if a := CommitStep(x, "1.1"); a.Kind != cli.Refusal {
		t.Errorf("a changed step ended with the old yes: %+v", a)
	}
	if a := CommitStep(x, "1.1", Ending{Own: true}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	if ds, _ := Decided(x, model[0]); len(ds) != 3 || ds[2].By != "terminal" {
		t.Errorf("%+v; want the old rows and one from the terminal", ds)
	}
}

// serves: F7.b
// In a project of the flow SE names no step of its own, but for one that the person ends: no worker of the flow takes it.
// A kickoff is one with each value of the setting.
func TestAStepWithYouIsNamedInAProjectOfTheFlow(t *testing.T) {
	x, tree, _ := project(t, "work")
	tree.Delete(fivesteps.Path)
	_ = tree.Seed(".flow/flow.html", []byte("the flow tool"))
	for yaml, want := range map[string]bool{"process:\n  size: full\n": true, "process:\n  size: full\n  with-person: 0\n": true, "project: {}\n": false} {
		_ = tree.Seed("se.yaml", []byte("project: {}\n"+strings.TrimPrefix(yaml, "project: {}\n")))
		st, err := ReadStatus(x)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(strings.Join(st.Lines(), "\n"), "next, with you: 1.0 Kickoff; this step is done with the person"); got != want {
			t.Errorf("%q: named %v, want %v\n%s", yaml, got, want, strings.Join(st.Lines(), "\n"))
		}
	}
}

// A project in the middle of a chapter: what was done before SE asked for a yes stays done, and nobody is asked for it again. A
// step whose output still holds after a change of its input ends with a yes and no new text.
func TestAStepThatIsDoneIsNotAskedForAgain(t *testing.T) {
	x, tree, g := withPerson(t)
	_ = tree.Seed(fivesteps.Path, []byte(`package model
uses: {
	"1.1": #Step & {tags: "chapter-1": true, owns: ["ch1/a/"]}
	"1.2": #Step & {tags: "chapter-1": true, inputs: ["1.1"], owns: ["ch1/b/"]}
	"1.3": #Step & {tags: "chapter-1": true, inputs: ["1.2"], owns: ["ch1/c/"]}
}
`))
	_ = tree.Seed("se.yaml", []byte("project: {}\nprocess.with-person: 0\n")) // as an older SE
	_ = tree.Seed("ch1/b/b.md", []byte("the parts\n"))
	for _, id := range []string{"1.1", "1.2"} {
		if a := CommitStep(x, id); a.Kind != cli.Done {
			t.Fatalf("%s: %+v", id, a)
		}
	}
	_ = tree.Seed("se.yaml", []byte("project: {}\n"))
	st, err := ReadStatus(x)
	if err != nil || !st.Is("1.1", "green") || !st.Is("1.2", "green") || st.Next == nil || st.Next.ID != "1.3" {
		t.Fatalf("%v; green %v, next %v", err, st.Green, st.Next)
	}
	_ = tree.Seed("ch1/a/a.md", []byte("# Vision\n\nA rig that tests all brakes.\n"))
	said := Ending{Said: []Decision{{What: "it still holds", Words: "yes, keep it"}}}
	if a := CommitStep(x, "1.1", said); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	if st, _ := ReadStatus(x); st.Is("1.2", "green") {
		t.Fatal("1.2 does not follow its input")
	}
	was, _ := g.Tip("HEAD")
	if a := StepCmd(x, []string{"done", "1.2", "--reason", "it holds"}); a.Kind != cli.Refusal || !strings.Contains(a.Note.Remedy, "--yes") {
		t.Fatalf("%+v", a)
	}
	if now, _ := g.Tip("HEAD"); now != was {
		t.Error("a refusal committed")
	}
	if a := CommitStep(x, "1.2", said); a.Kind != cli.Done { // the remedy
		t.Fatalf("the remedy leads nowhere: %+v", a)
	}
	if st, _ := ReadStatus(x); !st.Is("1.2", "green") {
		t.Errorf("1.2 is not green: %v", st.OutOfDate)
	}
	if a := StepCmd(x, []string{"done", "1.2", "--reason", "a squash took its mark"}); a.Kind != cli.Done {
		t.Errorf("the yes to this text does not count: %+v", a)
	}
}
