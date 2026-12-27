package state

import (
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/msg"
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
	x.Hub = &hears{}
	return x, tree, g
}

// hears is SE's server that finds the message typed in the session; "" for none.
type hears struct {
	sio.HubPort
	typed string
	ask   *msg.Request
}

func (h *hears) Port(string) (sio.HubPort, error) { return h, nil }
func (h *hears) Close()                           {}
func (h *hears) Call(_ string, ask msg.Message) ([]msg.Message, error) {
	h.ask = ask.(*msg.Request)
	if named, _ := h.ask.Args["words"].(string); h.typed != "" && named == h.typed {
		return []msg.Message{&msg.Answer{Text: "typed: " + h.typed}}, nil
	}
	return []msg.Message{&msg.Answer{Text: "Is it right?", NeedsPerson: true, Lines: []string{"nobody said so"}}}, nil
}

// types makes the person type the words.
func types(x sio.IO, words string) { x.Hub.(*hears).typed = words }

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
	if !strings.Contains(a.Note.Remedy, `se 1.1 --decided "<what>" --yes "<their whole message>"`) {
		t.Errorf("the remedy: %q", a.Note.Remedy)
	}
	if _, err := x.Files.Read("docs/gates/decided/1.1.md"); err == nil {
		t.Error("a refusal wrote a decision")
	}
	refused(StepCmd(x, []string{"done", "1.1", "--reason", "it holds"}), "")
	// The agent's word that the person said it is not enough: SE looks for it, and gives the question.
	a = CommitStep(x, "1.1", Ending{Said: []Decision{{What: "the vision", Words: "good, take it"}}})
	refused(a, "waits for the yes of the person; nothing committed: nobody said so")
	if !strings.Contains(a.Note.Remedy, "word for word: Is it right? When they answered") || strings.Contains(a.Note.Remedy, "terminal") {
		t.Errorf("the remedy: %q", a.Note.Remedy)
	}
	refused(CommitStep(x, "1.1", Ending{Said: []Decision{{What: "a", Words: "good"}, {What: "b", Words: "yes"}}}), "different words")
	was1 := x.Hub.(*hears).ask.Args["seen"]
	_ = tree.Seed("ch1/a/a.md", []byte("# Vision\n\nA rig that tests new brakes.\n"))
	CommitStep(x, "1.1")
	if ask := x.Hub.(*hears).ask; ask.Args["seen"] == was1 || ask.Session != "c1" {
		t.Errorf("the request does not say which text or session: %+v", ask)
	}
	hub := x.Hub
	x.Hub = nil
	refused(CommitStep(x, "1.1", Ending{Said: []Decision{{What: "the vision", Words: "good, take it"}}}), "server does not run")
	x.Hub = hub
	types(x, "good, take it")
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
	types(x, "good,\ntake | it")
	said := []Decision{{What: "the vision | its name", Words: "good,\ntake | it"}, {What: "the unit", Words: "good,\ntake | it"}}
	if a := CommitStep(x, "1.1", Ending{Said: said}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	model, err := Model(x.Files, x.VCS)
	if err != nil {
		t.Fatal(err)
	}
	ds, err := Decided(x, model[0])
	if err != nil || len(ds) != 2 || ds[0].What != "the vision | its name" || ds[0].Words != "typed: good, take | it" || ds[1].What != "the unit" ||
		!strings.HasPrefix(ds[0].By, "session:") || !strings.HasSuffix(ds[0].At, "Z") {
		t.Errorf("%+v, %v", ds, err)
	}
	if _, err := g.Show("HEAD", "docs/gates/decided/1.1.md"); err != nil {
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
	types(x, "yes, keep it")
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
	// A yes is for the text and the inputs that the person saw: no old one counts after a change of an input, nor for a text that
	// a squash brought together with the file of the decisions.
	_ = tree.Seed("ch1/a/a.md", []byte("# Vision\n\nA rig that tests no brakes.\n"))
	if a := CommitStep(x, "1.1", said); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	if a := StepCmd(x, []string{"done", "1.2", "--reason", "it holds"}); a.Kind != cli.Refusal {
		t.Errorf("an old yes counts after a change of the input: %+v", a)
	}
	row, _ := x.Files.Read("docs/gates/decided/1.1.md")
	_ = tree.Seed("docs/gates/decided/1.1.md", append(row, '\n'))
	_ = tree.Seed("ch1/a/a.md", []byte("a text that nobody saw\n"))
	if _, err := g.Commit("a squash", nil, []string{"docs/gates/decided/1.1.md", "ch1/a/a.md"}); err != nil {
		t.Fatal(err)
	}
	if a := StepCmd(x, []string{"done", "1.1", "--reason", "it holds"}); a.Kind != cli.Refusal {
		t.Errorf("an old yes counts for a new text: %+v", a)
	}
	if a := CommitStep(x, "1.1", said); a.Kind != cli.Done {
		t.Errorf("a text that Git committed takes no yes: %+v", a)
	}
}

// What the person types goes into the repository: a token and an address in it do not.
func TestNoSecretInADecision(t *testing.T) {
	x, _, _ := withPerson(t)
	words := "good, my key is ghp_0123456789abcdefghijABCDEFGHIJ012345 for the test"
	types(x, words)
	if a := CommitStep(x, "1.1", Ending{Said: []Decision{{What: "the vision", Words: words}}}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	b, err := x.Files.Read("docs/gates/decided/1.1.md")
	if err != nil || strings.Contains(string(b), "ghp_0123") || !strings.Contains(string(b), "good, my key is ") {
		t.Errorf("%v\n%s", err, b)
	}
}

// withProcess gives a project with the process text, and its files.
func withProcess(t *testing.T, process string, seeds map[string]string) (sio.IO, *files.Fake, *vcs.Fake) {
	t.Helper()
	x, tree, g := withPerson(t)
	seeds[fivesteps.Path] = process
	for p, text := range seeds {
		if err := tree.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := g.Commit("the process", nil, []string{fivesteps.Path}); err != nil {
		t.Fatal(err)
	}
	return x, tree, g
}

// seen gives what the command tells SE's server of the text and the inputs of the step.
func seen(x sio.IO, id string) any {
	CommitStep(x, id)
	return x.Hub.(*hears).ask.Args["seen"]
}

// A yes is for the text and the inputs: each change of them needs a new question. What a tool leaves in the folder, and SE's own
// file of the decisions, change nothing.
func TestWhatThePersonSaw(t *testing.T) {
	x, tree, _ := withProcess(t, `package model
uses: {
	"1.1": #Step & {tags: "chapter-1": true, owns: ["ch1/a/"]}
	"1.2": #Step & {tags: "chapter-1": true, inputs: ["1.1"], owns: ["*.go", "docs/"]}
}
`, map[string]string{"main.go": "one", "docs/x.md": "x"})
	was := seen(x, "1.2")
	for _, c := range []struct {
		path, text string
		other      bool
	}{{"main.go", "two", true}, {"ch1/a/a.md", "another vision", true}, {"docs/x.md", "y", true}, {"docs/gates/decided/1.2.md", "a row", false},
		{"docs/__pycache__/x.pyc", "junk", false}, {"docs/x.md", "y\r\n", true}, {"docs/x.md", "y\n", false}} {
		_ = tree.Seed(c.path, []byte(c.text))
		if now := seen(x, "1.2"); (now != was) != c.other {
			t.Errorf("%s %q: another text %v, want %v", c.path, c.text, now != was, c.other)
		} else {
			was = now
		}
	}
	types(x, "good")
	if a := CommitStep(x, "1.2", Ending{Said: []Decision{{What: "the parts", Words: "good"}}}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	if a := StepCmd(x, []string{"done", "1.2", "--reason", "a squash took its mark"}); a.Kind != cli.Done {
		t.Errorf("a step that owns docs/: its own row makes it another text: %+v", a)
	}
}

// An edit of the process that no commit has takes no step away from the person.
func TestTheCommittedProcessSaysWhoEndsAStep(t *testing.T) {
	const process = `package model
uses: "1.1": #Step & {tags: "chapter-1": true, owns: ["ch1/a/"]}
`
	x, tree, _ := withProcess(t, process, map[string]string{})
	_ = tree.Seed(fivesteps.Path, []byte(strings.Replace(process, `"chapter-1": true`, `{"chapter-1": true, package: true}`, 1)))
	if a := CommitStep(x, "1.1"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "waits for the yes") {
		t.Errorf("%+v", a)
	}
}

// writer is the test command of a step that writes into the text of the step, as a formatter does.
type writer struct {
	sio.Programs
	do func()
}

func (w writer) Run(string, []string, string) (sio.Result, error) { w.do(); return sio.Result{}, nil }

// The tests of a step run after the yes: when they change the text, the yes is for another one.
func TestTheTestsChangeNoTextOfThePerson(t *testing.T) {
	x, tree, g := withProcess(t, `package model
uses: "1.1": #Step & {tags: "chapter-1": true, owns: ["ch1/a/"], holds: [{in: "ch1/a/", tests: "pass", command: "ch1/a/"}]}
`, map[string]string{"ch1/a/a.md": "Test command: go test ./...\n"})
	types(x, "good")
	end := Ending{Said: []Decision{{What: "the text", Words: "good"}}}
	x.Programs = writer{x.Programs, func() { _ = tree.Seed("ch1/a/b.md", []byte("formatted\n")) }}
	was, _ := g.Tip("HEAD")
	if a := CommitStep(x, "1.1", end); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "changed its text") {
		t.Errorf("%+v", a)
	}
	if now, _ := g.Tip("HEAD"); now != was {
		t.Error("it committed")
	}
	if a := CommitStep(x, "1.1", end); a.Kind != cli.Done { // the same command changes nothing more
		t.Errorf("%+v", a)
	}
}
