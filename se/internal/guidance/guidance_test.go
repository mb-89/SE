package guidance

import (
	"se/internal/testkit/fivesteps"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// repo is a Git repository in memory over the tree: SE's mode needs one (C13).
func repo(tree *files.Fake) *vcs.Fake {
	g := vcs.NewFake(tree)
	g.Init("main")
	return g
}

// seProject is an SE project in memory, with the files seeded.
func seProject(t *testing.T, seed map[string]string) (sio.IO, *files.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	_ = tree.Seed(fivesteps.Path, []byte(fivesteps.CUE))
	for p, s := range seed {
		_ = tree.Seed(p, []byte(s))
	}
	return sio.IO{Files: tree, VCS: repo(tree), Harness: harness.NewFake(nil), Env: map[string]string{}}, tree
}

// C08: ids count up from the highest; the same words again (case, blanks, stop) are kept once; other keys stay.
func TestCorrect(t *testing.T) {
	x, tree := seProject(t, map[string]string{correctionsPath: "format: corrections/1\ncorrection:\n" +
		"  - id: c-011\n    words: Use tabs\n    check: fmt-001\n    on: true\n"})
	if a := Correct(x, []string{"Never", "commit generated files"}); a.Result != "kept as c-012; proposed check: none (derive one from the words)" {
		t.Fatalf("%+v", a)
	}
	if a := Correct(x, []string{"never commit  generated FILES."}); a.Result != "c-012 already kept; it has no check yet" {
		t.Fatalf("%+v", a)
	}
	if a := Correct(x, []string{"use tabs"}); a.Result != "c-011 already kept; its check is fmt-001" {
		t.Fatalf("%+v", a)
	}
	b, _ := tree.Read(correctionsPath)
	if !strings.Contains(string(b), "on: true\n  - id: c-012\n    words: Never commit generated files\n") {
		t.Fatalf("%s", b)
	}
}

// C41: a newer major of the corrections file is refused; so is a file with no format line (finding 11 of the wave 3
// review: the file is the cause, not SE).
func TestCorrectFormats(t *testing.T) {
	x, _ := seProject(t, map[string]string{correctionsPath: "format: corrections/2\n"})
	if a := Correct(x, []string{"x"}); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "corrections/2 is newer") {
		t.Fatalf("%+v", a)
	}
	x, _ = seProject(t, map[string]string{correctionsPath: "correction:\n  - id: c-001\n"})
	if a := Correct(x, []string{"x"}); a.Kind != cli.Refusal {
		t.Fatalf("%+v", a)
	}
}

// C14, C25 error 1: the SE line is added to the house rules there after the person confirms, and only once.
func TestHouseRules(t *testing.T) {
	x, tree := seProject(t, map[string]string{agentsPath: "# Rules\n\n- Tabs."})
	var out strings.Builder
	if a := HouseRules(x, cli.Term{In: strings.NewReader("\n"), Out: &out}); a.Kind != cli.Refusal {
		t.Fatalf("%+v", a)
	}
	if a := HouseRules(x, cli.Term{In: strings.NewReader("Yes\n"), Out: &out}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	b, _ := tree.Read(agentsPath)
	if string(b) != "# Rules\n\n- Tabs.\n\n- "+seLine+".\n" {
		t.Fatalf("%q", b)
	}
	if a := HouseRules(x, cli.Term{Out: &out}); a.Result != agentsPath+" holds the SE line; nothing to change" {
		t.Fatalf("%+v", a)
	}
}

// C15 with a project model: a step with no guidance has empty lists; an unknown step names the closest steps.
func TestStepContext(t *testing.T) {
	x, _ := seProject(t, map[string]string{"process/steps.cue": "package model\n\nuses: {\n\t\"6.1\": #Step\n\t\"7.1\": #Step\n\t\"7.2\": #Step\n}\n"})
	c, err := StepContext(x, "7.1")
	if err != nil || len(c.Skills)+len(c.Rules)+len(c.Tools) != 0 || c.Skills == nil || c.Template != "" {
		t.Fatalf("%+v %v", c, err)
	}
	if _, err := StepContext(x, "7.9"); err == nil || err.Error() != "no step 7.9 in the process model; steps: 7.1, 7.2" {
		t.Fatalf("%v", err)
	}
}

// Finding 11 of the wave 3 review (C43 use 2): a corrections file SE cannot read is a refusal, not SE's failure.
func TestCorrectUnreadableIsRefusal(t *testing.T) {
	for _, text := range []string{"correction:\n  - id: c-001\n", "format: corrections/1\ncorrection: [\n"} {
		x, tree := seProject(t, map[string]string{correctionsPath: text})
		if a := Correct(x, []string{"x"}); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, correctionsPath) {
			t.Errorf("%q: %+v", text, a)
		}
		if b, _ := tree.Read(correctionsPath); string(b) != text {
			t.Errorf("changed: %s", b)
		}
	}
}

// Finding 24 of the wave 3 review (C27 error 1, E3 design): with no load event from the harness, the step's guidance
// (C15) goes into the chat's load ledger, so se explain works from the next step on; another chat's ledger is not
// this session's. With no step open, explain gives the guidance of the next step (se <step> opens nothing; the
// se-process diagnostic: refused 5 times right after se kickoff).
func TestExplainFromTheLedger(t *testing.T) {
	x, tree := seProject(t, nil)
	x.Env["SE_CHAT"] = "c1"
	if a := Explain(x); a.Kind != cli.Done || a.Result != "loaded for this step: nothing for kickoff; follow the answer of se kickoff" {
		t.Fatalf("no ledger: %+v", a)
	}
	if _, err := StepContext(x, "6.1"); err != nil {
		t.Fatal(err)
	}
	a := Explain(x)
	if a.Kind != cli.Done || !strings.HasPrefix(a.Result, "loaded for this step: rule chk-029 (why: tags interfaces, source: the installed guidance), tool iface check (") {
		t.Fatalf("%+v", a)
	}
	if b, _ := tree.Read(ledgerPath); !strings.HasPrefix(string(b), "# format: ledger/1\nc1\t6.1\trule\tchk-029\ttags interfaces\t") {
		t.Fatalf("ledger %q", b)
	}
	x.Env["SE_CHAT"] = "c2"
	if a := Explain(x); strings.Contains(a.Result, "interfaces") { // c1's ledger is not this chat's
		t.Fatalf("another chat: %+v", a)
	}
	_, _ = StepContext(x, "6.2")
	x.Env["SE_CHAT"] = "c1"
	if a := Explain(x); !strings.HasPrefix(a.Result, "loaded for this step: rule chk-029 (why: tags interfaces") {
		t.Fatalf("c1 after c2 loaded: %+v", a)
	}
	tree.Delete("se.yaml")
	tree.Delete(ledgerPath)
	if _, err := StepContext(x, "6.1"); err != nil {
		t.Fatal(err)
	}
	if _, err := tree.Read(ledgerPath); err == nil {
		t.Fatal("a ledger in a foreign project")
	}
}

// C27 use 1 (CR-13): where the harness sent no load event and the chat has no ledger, explain lists the guidance
// of the open step's context (C15), and writes no ledger.
func TestExplainFromTheOpenStep(t *testing.T) {
	x, tree := seProject(t, nil)
	if _, err := x.VCS.(*vcs.Fake).CommitAll("start", true); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("ch6/contracts.json", []byte("{}\n"))
	a := Explain(x)
	if a.Kind != cli.Done || !strings.HasPrefix(a.Result, "loaded for this step: rule chk-029 (why: tags interfaces, source: the installed guidance), tool iface check (") {
		t.Fatalf("%+v", a)
	}
	if _, err := tree.Read(ledgerPath); err == nil {
		t.Fatal("explain wrote a ledger")
	}
}

// PS1.2 G-1 (the card, F8.a): a session loads only its step's guidance. Step 6.1 loads its four notes into the
// chat's ledger; step 6.2, whose tags pick none, loads nothing; neither loads the other's.
func TestSessionLoadsOnlyItsStepsGuidance(t *testing.T) {
	x, tree := seProject(t, nil)
	x.Env["SE_CHAT"] = "c1"
	c, err := StepContext(x, "6.1")
	if err != nil || strings.Join(c.Skills, ",") != "interfaces" || strings.Join(c.Rules, ",") != "chk-029" ||
		strings.Join(c.Tools, ",") != "iface check,iface list" || c.Template != "" {
		t.Fatalf("6.1: %+v %v", c, err)
	}
	x.Env["SE_CHAT"] = "c2"
	if c, err := StepContext(x, "6.2"); err != nil || len(c.Skills)+len(c.Rules)+len(c.Tools) != 0 {
		t.Fatalf("6.2: %+v %v", c, err)
	}
	b, _ := tree.Read(ledgerPath)
	var lines []string
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n")[1:] {
		lines = append(lines, strings.Join(strings.Split(l, "\t")[:4], " "))
	}
	if strings.Join(lines, "; ") != "c1 6.1 rule chk-029; c1 6.1 tool iface check; c1 6.1 tool iface list; c1 6.1 skill interfaces" {
		t.Fatalf("ledger: %q", lines)
	}
}
