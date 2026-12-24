package session

import (
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/state"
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
	a := CommitStep(x, "1.1", Ending{})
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
	if a := CommitStep(x, "5.3", Ending{}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	_ = tree.Seed("se.yaml", []byte("project: {}\ncomponents: {se: {config: {process: {process.with-person: 0}}}}\n"))
	_ = tree.Seed("ch1/a/a.md", []byte("# Vision\n\nA rig that tests old brakes.\n"))
	if a := CommitStep(x, "1.1", Ending{}); a.Kind != cli.Done {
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
	model, err := state.Model(x.Files, x.VCS)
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
	if a := CommitStep(x, "1.1", Ending{}); a.Kind != cli.Refusal {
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
func TestAStepWithYouIsNamedInAProjectOfTheFlow(t *testing.T) {
	x, tree, _ := project(t, "work")
	tree.Delete(fivesteps.Path)
	_ = tree.Seed(".flow/flow.html", []byte("the flow tool"))
	for yaml, want := range map[string]bool{"components: {se: {config: {process: {process.size: full}}}}\n": true, "components: {se: {config: {process: {process.size: full, process.with-person: 0}}}}\n": false, "project: {}\n": false} {
		_ = tree.Seed("se.yaml", []byte("project: {}\n"+strings.TrimPrefix(yaml, "project: {}\n")))
		st, err := ReadStatus(x)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(strings.Join(st.Lines(), "\n"), "next, with you: 1.0 Kickoff, in the issue of gate-1"); got != want {
			t.Errorf("%q: named %v, want %v\n%s", yaml, got, want, strings.Join(st.Lines(), "\n"))
		}
	}
}
