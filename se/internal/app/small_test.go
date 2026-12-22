package app

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"se/internal/checks"
	"se/internal/guard"
	sio "se/internal/io"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/settings"
	"se/internal/state"
	"se/internal/testkit/fivesteps"
	"se/internal/testkit/outputs"
	"se/internal/testsel"
)

// The outputs of the small process for a small tool, one per step, as a person or an agent writes them.
const (
	goodNeed = `# Find duplicate photos

## Who and why

Kim keeps the family photos in one folder. Many stand there twice, and Kim compares them by eye today.

## Requirements

- R1: It lists the photos with the same content. Check: put a copy of one photo in the folder; "a.jpg" and "b.jpg" stand in one group.
- R2: It changes no file. Check: "ls -l photos" before and after a run gives the same list.

## Not in it

It finds no similar photos, only equal ones.
`
	goodShape = `# Shape

## Shape

Kim runs "dupes FOLDER" and reads one group per line. It compares a hash of the bytes; names and dates say nothing.

## Parts

- src/dupes.py: walks the folder, groups the files by hash and prints the groups (R1). It opens files only to read (R2).

Test command: ` + "`python3 -m unittest discover -s tests`" + `
`
	goodTest = `import unittest, dupes

class Dupes(unittest.TestCase):
    def test_r1_groups_equal_photos(self):
        self.assertEqual(dupes.groups(["a", "b"]), [["a", "b"]])

    def test_r2_changes_nothing(self):
        self.assertEqual(dupes.written(), [])
`
	goodCode       = "def groups(names):\n    return [names]\n\n\ndef written():\n    return []\n"
	goodAcceptance = `# Acceptance

- R1: Result: pass. Seen: "dupes photos" on three real photos printed the two equal names in one group.
- R2: Result: pass. Seen: "ls -l photos" gave the same list before and after the run.
`
)

const testLine = "sh -c python3 -m unittest discover -s tests"

// small is a new project of the small process, with the test runner's answers taught.
func small(t *testing.T) (sio.IO, func(p, text string), func(exit int, out string)) {
	t.Helper()
	x, tree := worldWith(t, true, false)
	p := programs.NewFake()
	x.Programs = p
	write := func(path, text string) {
		t.Helper()
		if err := tree.Seed(path, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	return x, write, func(exit int, out string) { p.Teach(testLine, sio.Result{Exit: exit, Stderr: out}) }
}

func green(t *testing.T, x sio.IO) []string {
	t.Helper()
	st, err := state.ReadStatus(x)
	if err != nil {
		t.Fatal(err)
	}
	return st.Green
}

// A new project goes from the need to the acceptance with one call per step: each checkpoint names the next step and
// what its output must hold.
func TestSmallProcessFromNeedToAcceptance(t *testing.T) {
	x, write, tests := small(t)
	code, out, _ := run(x, "", "need")
	if code != 0 || !strings.Contains(out, "docs/need.md") || !strings.Contains(out, "Who and why") || !strings.Contains(out, "Check") {
		t.Fatalf("se need: %d %q", code, out)
	}
	for _, s := range []struct{ id, path, text, next string }{
		{"need", "docs/need.md", goodNeed, "next: shape"},
		{"shape", "docs/shape.md", goodShape, "next: red"},
		{"red", "tests/test_dupes.py", goodTest, "next: build"},
		{"build", "src/dupes.py", goodCode, "next: acceptance"},
		{"acceptance", "docs/acceptance.md", goodAcceptance, "the work is done"},
	} {
		switch s.id {
		case "red":
			tests(1, "ModuleNotFoundError: No module named 'dupes'\nRan 1 test in 0.000s\nFAILED (errors=1)")
		case "build":
			tests(0, "Ran 2 tests in 0.001s\nOK")
		}
		write(s.path, s.text)
		code, out, errs := run(x, "", s.id)
		if code != 0 || !strings.Contains(out, s.next) {
			t.Fatalf("se %s: %d %q %q", s.id, code, out, errs)
		}
	}
	if got := green(t, x); !slices.Equal(got, []string{"need", "shape", "red", "build", "acceptance"}) {
		t.Errorf("green: %v", got)
	}
}

// No step of the way ends on "{}", "x" or a filler: SE commits nothing and names what is missing.
func TestSmallProcessRefusesEmptyOutputs(t *testing.T) {
	x, write, tests := small(t)
	tests(1, "Ran 1 test in 0.000s\nFAILED (failures=1)")
	good := map[string]string{"docs/need.md": goodNeed, "docs/shape.md": goodShape, "tests/test_dupes.py": goodTest,
		"src/dupes.py": goodCode, "docs/acceptance.md": goodAcceptance}
	for _, s := range []struct{ id, path, names string }{
		{"need", "docs/need.md", "docs/need.md"}, {"shape", "docs/shape.md", "docs/shape.md"},
		{"red", "tests/test_dupes.py", "tests/"}, {"build", "src/dupes.py", "src/"},
		{"acceptance", "docs/acceptance.md", "docs/acceptance.md"},
	} {
		if s.id == "build" {
			tests(0, "Ran 2 tests in 0.001s\nOK")
		}
		before := green(t, x)
		for _, junk := range []string{"{}", "x", "TODO\n", "# TODO\n\ntbd\n"} {
			write(s.path, junk)
			code, _, errs := run(x, "", s.id)
			if code != 2 || !strings.Contains(errs, s.names) || !strings.Contains(errs, "nothing committed") {
				t.Errorf("se %s on %q: %d %q", s.id, junk, code, errs)
			}
		}
		if got := green(t, x); !slices.Equal(got, before) {
			t.Fatalf("%s went green on nothing: %v", s.id, got)
		}
		write(s.path, good[s.path])
		if code, _, errs := run(x, "", s.id); code != 0 {
			t.Fatalf("se %s: %d %q", s.id, code, errs)
		}
	}
}

// The tests must be red for the right reason before the build, and green after it.
func TestRedAndGreen(t *testing.T) {
	x, write, tests := small(t)
	write("docs/need.md", goodNeed)
	run(x, "", "need")
	write("docs/shape.md", goodShape)
	run(x, "", "shape")
	write("tests/test_dupes.py", goodTest)
	for _, c := range []struct {
		exit      int
		out, want string
	}{
		{0, "Ran 2 tests in 0.001s\nOK", "pass before the build"},
		{127, "sh: 1: python3: not found", "does not run"},
		{5, "Ran 0 tests in 0.000s\nNO TESTS RAN", "runs no test"},
		{2, "/usr/bin/sh: 1: Syntax error: EOF in backquote substitution", "does not run"},
		{1, "SyntaxError: invalid syntax\nRan 1 test in 0.000s", "wrong reason"},
	} {
		tests(c.exit, c.out)
		if code, _, errs := run(x, "", "red"); code != 2 || !strings.Contains(errs, c.want) {
			t.Errorf("red with exit %d: %d %q, want %q", c.exit, code, errs, c.want)
		}
	}
	tests(1, "Ran 2 tests in 0.001s\nFAILED (failures=2)")
	if code, _, errs := run(x, "", "red"); code != 0 {
		t.Fatalf("red: %q", errs)
	}
	write("src/dupes.py", goodCode)
	if code, _, errs := run(x, "", "build"); code != 2 || !strings.Contains(errs, "the tests fail") || !strings.Contains(errs, "failures=2") {
		t.Errorf("build with red tests: %d %q", code, errs)
	}
	// an edit marks each test it touches as one with no pass; the green tests of the build close that
	open := func() []checks.Finding {
		o, err := checks.Open(x)
		if err != nil {
			t.Fatal(err)
		}
		return slices.DeleteFunc(o.Findings, func(f checks.Finding) bool { return !testsel.Waits(f.Rule) })
	}
	if err := checks.ReportFinding(x, checks.Finding{Rule: testsel.AffectedRule, Path: "tests/test_dupes.py", Severity: "error",
		Cause: "Dupes has no pass since a change it builds from", Remedy: "fix it, then se test"}); err != nil || len(open()) != 1 {
		t.Fatalf("the finding of the edit: %v %v", err, open())
	}
	tests(0, "Ran 2 tests in 0.001s\nOK")
	if code, _, errs := run(x, "", "build"); code != 0 {
		t.Fatalf("build: %q", errs)
	}
	if fs := open(); len(fs) != 0 {
		t.Errorf("the tests passed in the build, and SE still says: %v", fs)
	}
	// a test repaired after the build passes at once: that is no first red run
	write("tests/test_dupes.py", goodTest+"\n    # clearer\n")
	if code, _, errs := run(x, "", "red"); code != 0 {
		t.Errorf("a repaired test after the build: %q", errs)
	}
}

// A result "fail" stops the acceptance, and a requirement that nobody answers is named.
func TestAcceptanceNamesWhatFails(t *testing.T) {
	x, write, _ := small(t)
	write("docs/need.md", goodNeed)
	run(x, "", "need")
	write("docs/acceptance.md", "- R1: Result: fail. Seen: the run on real photos printed no group at all.\n")
	_, _, errs := run(x, "", "acceptance")
	if !strings.Contains(errs, "R1 of docs/acceptance.md failed") || !strings.Contains(errs, "does not name R2") {
		t.Errorf("acceptance: %q", errs)
	}
}

// A check that only the person can do is open: the step ends, and SE names what waits for the person. A result that is
// open for every check says that nobody looked.
func TestAnOpenCheckWaitsForThePerson(t *testing.T) {
	x, write, tests := small(t)
	write("docs/need.md", goodNeed)
	run(x, "", "need")
	write("docs/acceptance.md", "- R1: Result: open. Seen: this machine has no desktop; look at the window on yours.\n"+
		"- R2: Result: open. Seen: this machine has no desktop; look at the window on yours.\n")
	if code, _, errs := run(x, "", "acceptance"); code != 2 || !strings.Contains(errs, "has only open results") {
		t.Errorf("only open: %d %q", code, errs)
	}
	_ = tests
	write("docs/acceptance.md", "- R1: Result: open. Seen: this machine has no desktop; look at the window on yours.\n"+
		"- R2: Result: pass. Seen: \"ls -l photos\" gave the same list before and after the run.\n")
	code, out, errs := run(x, "", "acceptance")
	if code != 0 || !strings.Contains(out, "step acceptance") || !strings.Contains(errs, "for the person to check: R1 of docs/acceptance.md") {
		t.Errorf("one open: %d %q %q", code, out, errs)
	}
}

// An output that a hand commit empties makes its step out of date again, with a finding that names what is missing.
func TestEmptiedOutputIsAFinding(t *testing.T) {
	x, write, _ := small(t)
	write("docs/need.md", "{}")
	if _, err := x.VCS.Commit("step need", sio.Trailers{{Key: "SE-Step", Value: "need"}}, []string{"docs/need.md"}); err != nil {
		t.Fatal(err)
	}
	st, err := state.ReadStatus(x)
	if err != nil {
		t.Fatal(err)
	}
	if st.Is("need", "green") || st.Next == nil || st.Next.ID != "need" {
		t.Fatalf("a hand checkpoint of {} made need %v", st.Green)
	}
	found := false
	for _, f := range st.Found {
		found = found || f.Rule == state.OutputRule && f.Path == "docs/need.md" && strings.Contains(f.Cause, "Who and why")
	}
	if !found {
		t.Errorf("no finding names what docs/need.md lacks: %+v", st.Found)
	}
	if _, _, errs := run(x, "", "state"); errs != "" || !strings.Contains(findingsOf(x), state.OutputRule) {
		t.Errorf("the finding is not kept: %q %s", errs, findingsOf(x))
	}
}

// A new requirement that nobody answered yet makes no error of the finished steps: they wait for the need, and se state
// says so. Once the need is ended with it, each output that does not name it is an error.
func TestANewRequirementIsNoErrorOfTheNextSteps(t *testing.T) {
	x, write, _ := small(t)
	write("docs/need.md", goodNeed)
	run(x, "", "need")
	write("docs/shape.md", goodShape)
	run(x, "", "shape")
	lacks := func() bool {
		if _, _, errs := run(x, "", "state"); errs != "" {
			t.Fatal(errs)
		}
		return strings.Contains(findingsOf(x), state.OutputRule)
	}
	write("docs/need.md", strings.Replace(goodNeed, "- R1:", "- R7: It is quick. Check: run it on 10 photos and see the end in 1 s.\n- R1:", 1))
	if lacks() {
		t.Errorf("the shape is an error before the need is done: %s", findingsOf(x))
	}
	run(x, "", "need")
	if !lacks() {
		t.Errorf("the shape does not name R7, and no finding says it: %s", findingsOf(x))
	}
}

// A project that outgrows the small process gets the full one proposed, in one sentence; the person decides.
func TestGrownProjectGetsTheFullProcessProposed(t *testing.T) {
	x, write, _ := small(t)
	many := goodNeed
	for i := 3; i < 16; i++ {
		many += "- R" + string(rune('0'+i/10)) + string(rune('0'+i%10)) + ": It does one more thing. Check: run it once and see that thing.\n"
	}
	write("docs/need.md", strings.Replace(many, "## Not in it", "## Left out", 1)+"\n## Not in it\n\nNo similar photos are found.\n")
	code, out, errs := run(x, "", "need")
	if code != 0 || strings.Count(out, "has grown") != 1 || !strings.Contains(out, "process.size full") {
		t.Errorf("a grown project: %d %q %q", code, out, errs)
	}
}

// se new answers in the shell (F4): it names the process in one sentence, and the first step.
func TestNewNamesTheProcess(t *testing.T) {
	x, _ := world(t, false)
	defer answering(t, x)()
	code, out, errs := run(x, "", "new", "dupes")
	if code != 0 || !strings.Contains(out, "process: small, need, shape, red, build, acceptance") || !strings.Contains(out, "se need") {
		t.Fatalf("se new dupes: %d %q %q", code, out, errs)
	}
	if code, out, errs = run(x, "", "new"); code != 0 || !strings.Contains(out, "se.yaml") {
		t.Errorf("se new in a repository: %d %q %q", code, out, errs)
	}
}

// PS6.1: se new --module makes the repository of a module in the shell. A wrong name makes no folder and no repository.
func TestNewMakesAModule(t *testing.T) {
	x, tree := world(t, false)
	for _, words := range [][]string{{"new", "--module", "Demo"}, {"new", "--module"}} {
		before := tree.Snapshot()
		if code, _, errs := run(x, "", words...); code != 2 || !strings.Contains(errs, "not a module name") {
			t.Errorf("se %v: %d %q", words, code, errs)
		}
		if _, err := tree.Read("Demo/se.yaml"); err == nil || len(tree.Snapshot()) != len(before) {
			t.Errorf("se %v wrote files", words)
		}
	}
	code, out, errs := run(x, "", "new", "--module", "demo")
	if _, err := tree.Read("demo/skills/.gitkeep"); err != nil || code != 0 || !strings.HasPrefix(out, "new module repository demo in the new folder demo: ") ||
		!strings.Contains(out, ": se.yaml, .gitignore, skills/.gitkeep, first commit") {
		t.Errorf("se new --module demo: %d %q %q, %v", code, out, errs, err)
	}
}

// A tool of one evening may be one program at the top: the build takes it, and a change of it is a change of the build. A
// data file at the top may be the person's own, so the build refuses it.
func TestAProgramAtTheTopIsTheBuilds(t *testing.T) {
	x, write, tests := small(t)
	tests(1, "Ran 2 tests in 0.001s\nFAILED (failures=2)")
	write("docs/need.md", goodNeed)
	write("docs/shape.md", goodShape)
	write("tests/test_dupes.py", goodTest)
	for _, id := range []string{"need", "shape", "red"} {
		if code, out, errs := run(x, "", id); code != 0 {
			t.Fatalf("se %s: %d %q %q", id, code, out, errs)
		}
	}
	tests(0, "Ran 2 tests in 0.001s\nOK")
	write("src/dupes.py", goodCode)
	write("dupes.py", "import src.dupes\n")
	write("expenses.txt", "2026-12-03 4.50 coffee\n")
	if code, out, errs := run(x, "", "build"); code != 0 || !strings.Contains(out, "step build (2 files); left as they are: git commits expenses.txt") {
		t.Fatalf("se build: %d %q %q", code, out, errs)
	}
	write("docs/acceptance.md", goodAcceptance)
	if code, out, errs := run(x, "", "acceptance"); code != 0 {
		t.Fatalf("se acceptance: %d %q %q", code, out, errs)
	}
	write("dupes.py", "import src.dupes  # changed\n")
	if _, out, _ := run(x, "", "state"); !strings.Contains(out, "build changed after its last checkpoint: dupes.py") {
		t.Errorf("se state after a change of the program: %q", out)
	}
}

// The outputs of several steps may be written at once: each step commits its own files and leaves the others for
// their steps.
func TestSeveralStepsWrittenAtOnce(t *testing.T) {
	x, write, tests := small(t)
	tests(1, "Ran 2 tests in 0.001s\nFAILED (failures=2)")
	write("docs/need.md", goodNeed)
	write("docs/shape.md", goodShape)
	write("tests/test_dupes.py", goodTest)
	for _, c := range []struct{ id, left string }{{"need", "docs/shape.md"}, {"shape", "tests/test_dupes.py"}, {"red", ""}} {
		code, out, errs := run(x, "", c.id)
		if code != 0 || !strings.Contains(out, c.left) || strings.Contains(out, "left as they are") != (c.left != "") {
			t.Fatalf("se %s: %d %q %q", c.id, code, out, errs)
		}
	}
	write("src/dupes.py", goodCode)
	write("stray.txt", "a file of no step")
	tests(0, "Ran 2 tests in 0.001s\nOK")
	if code, out, errs := run(x, "", "build"); code != 0 || !strings.Contains(out, "git commits stray.txt") {
		t.Errorf("a file of no step: %d %q %q", code, out, errs)
	}
}

// The full process can be walked from the vision to the last gate with the command line alone: each step is the next
// one after the step before it, and each gate stands open, then passed.
func TestFullProcessFromVisionToTheLastGate(t *testing.T) {
	x, tree := worldWith(t, false, false)
	if err := tree.Seed("se.yaml", []byte("project: {}\nprocess:\n  size: full\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := x.VCS.Commit("start", nil, []string{"se.yaml"}); err != nil {
		t.Fatal(err)
	}
	p := programs.NewFake()
	x.Programs, x.Identity = p, x.VCS.(*vcs.Fake)
	localNotes(t, x, nil)
	model, err := state.Model(x.Files, x.VCS)
	if err != nil || len(model) < 50 {
		t.Fatalf("%d steps, %v", len(model), err)
	}
	for i, s := range model {
		st, err := state.ReadStatus(x)
		if err != nil || st.Next == nil || st.Next.ID != s.ID {
			t.Fatalf("before %s: next is %+v, %v", s.ID, st.Next, err)
		}
		if s.Gate { // the reviewer gets the chapter and the method, and nothing else (F61.b)
			code, out, _ := run(x, "", s.ID)
			_, brief, ok := strings.Cut(out, "start a reviewer with a fresh context, and give it only this:")
			n := strings.TrimPrefix(s.ID, "gate-")
			for _, w := range []string{"Review " + s.ID, "ch" + n + "/gate-prep/", "round 1 understand", "round 8 verdict", "Write the report into ch" + n + "/gate/"} {
				ok = ok && strings.Contains(brief, w)
			}
			for m := '1'; m <= '7'; m++ {
				ok = ok && (string(m) == n || !strings.Contains(brief, "ch"+string(m)+"/"))
			}
			if code != 0 || !ok {
				t.Errorf("se %s before its review: %d %q", s.ID, code, out)
			}
		}
		exit := 0
		for _, h := range s.Holds {
			path := h.In
			if strings.HasSuffix(path, "/") {
				path += "out.md"
			}
			if err := tree.Seed(path, []byte(outputs.Text(h))); err != nil {
				t.Fatal(err)
			}
			if h.Tests == "fail" {
				exit = 1
			}
		}
		p.Teach("sh -c make test", sio.Result{Exit: exit, Stdout: "Ran 2 tests"})
		if code, out, errs := run(x, "", s.ID); code != 0 || !strings.Contains(out, "committed") {
			t.Fatalf("se %s (%d of %d): %d %q %q", s.ID, i+1, len(model), code, out, errs)
		}
		if s.Gate { // no answer is no verdict; y is one
			if st, err := state.ReadStatus(x); err != nil || st.Next == nil || st.Next.ID != s.ID {
				t.Fatalf("%s passed with no verdict of the person: next is %+v, %v", s.ID, st.Next, err)
			}
			if code, out, errs := run(x, "y\n", s.ID); code != 0 || !strings.Contains(out, s.ID+": passed, by SE Test") {
				t.Fatalf("the verdict on %s: %d %q %q", s.ID, code, out, errs)
			}
		}
	}
	if code, out, _ := run(x, "", "state"); code != 0 || !strings.Contains(out, "the work is done") {
		t.Errorf("at the end: %d %q", code, out)
	}
}

// The verdict of a gate is the person's (F61.d): the end of the gate commits the report of the reviewer, and an agent, also
// one with no chat named, is told that the gate waits. Its answer to the question counts for nothing. The person's does.
func TestAgentCannotPassAGate(t *testing.T) {
	for by, env := range map[string]string{"an agent": "SE_CHAT", "a command inside a session": "CLAUDECODE", "the person": ""} {
		x, tree := worldWith(t, true, false)
		x.Identity = x.VCS.(*vcs.Fake)
		_ = tree.Seed(fivesteps.Path, []byte(`package model
uses: g: #Step & {kind: "gate", owns: ["g/"], holds: [{in: "g/", verdict: true}]}
`))
		if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
			t.Fatal(err)
		}
		if env != "" {
			x.Env[env] = "c1"
		}
		_ = tree.Seed("g/gate.md", []byte("## Open points\n\nnone\n\nVerdict: passed, by the reviewer\n"))
		for _, again := range []bool{false, true} {
			code, out, errs := run(x, "y\n", "g")
			st, err := state.ReadStatus(x)
			passed := st.Gate["g"] == "passed"
			if code != 0 || err != nil || passed != (env == "") {
				t.Errorf("%s, again %v: %d %q %q; passed %v", by, again, code, out, errs, passed)
			}
			if env != "" && (!strings.Contains(out, "waits for the verdict of the person; the reviewer proposes: passed") || !strings.Contains(errs, "terminal of their own")) {
				t.Errorf("%s, again %v: %q %q; want it to say that the gate waits", by, again, out, errs)
			}
		}
	}
}

// gate/verdict in the daemon: an agent is refused, with a proof too, and told where the person does it; the person's page
// gives the verdict.
func TestVerdictThroughTheHub(t *testing.T) {
	x, tree := worldWith(t, true, false)
	x.Identity = x.VCS.(*vcs.Fake)
	_ = tree.Seed(fivesteps.Path, []byte(`package model
uses: g: #Step & {kind: "gate", owns: ["g/"], holds: [{in: "g/", verdict: true}]}
`))
	if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
		t.Fatal(err)
	}
	x.Env["SE_CHAT"] = "c1"
	_ = tree.Seed("g/gate.md", []byte("## Open points\n\nnone\n\nVerdict: passed, by the reviewer\n"))
	if code, _, errs := run(x, "", "g"); code != 0 {
		t.Fatal(errs)
	}
	stop, err := serveVerdictOn(x)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	ask := func(actor, proof string) error {
		p, err := x.Hub.Port("pages")
		if err != nil {
			t.Fatal(err)
		}
		_, err = p.Call(verdictName, &msg.Request{Kind: verdictName, Actor: actor, Proof: proof, Args: map[string]any{"gate": "g", "verdict": "passed"}})
		return err
	}
	var r *msg.Refusal
	if err := ask("agent", "page button"); !errors.As(err, &r) || !strings.Contains(r.Remedy, "terminal of their own") {
		t.Errorf("an agent: %v; want refused, with the place", err)
	}
	if st, _ := state.ReadStatus(x); st.Gate["g"] != "open" {
		t.Errorf("the gate is %s after the ask of an agent", st.Gate["g"])
	}
	if err := ask("person", "page button"); err != nil {
		t.Errorf("the person: %v", err)
	}
	if st, _ := state.ReadStatus(x); st.Gate["g"] != "passed" {
		t.Errorf("the gate is %s after the verdict of the person", st.Gate["g"])
	}
}

// The request follows the setting guard.acts.reserved, as a command does: one switch for the guard.
func TestVerdictThroughTheHubFollowsTheSetting(t *testing.T) {
	for level, passes := range map[string]bool{"block": false, "warn": true, "off": true} {
		x, tree := worldWith(t, true, false)
		x.Identity = x.VCS.(*vcs.Fake)
		_ = tree.Seed(fivesteps.Path, []byte(`package model
uses: g: #Step & {kind: "gate", owns: ["g/"], holds: [{in: "g/", verdict: true}]}
`))
		_ = tree.Seed("g/gate.md", []byte("## Open points\n\nnone\n\nVerdict: passed, by the reviewer\n"))
		if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
			t.Fatal(err)
		}
		if code, _, errs := run(x, "", "g"); code != 0 {
			t.Fatal(errs)
		}
		sp, err := busOf(t, x).Port(settings.ModuleName)
		if err != nil {
			t.Fatal(err)
		}
		stopSettings, err := (&settings.Service{Port: sp, Files: x.Files, Elsewhere: OldSettings()}).Serve(x.Clock)
		if err != nil {
			t.Fatal(err)
		}
		if code, _, errs := run(x, "y\n", "cfg", "set", "guard.acts.reserved", level, "--project", "--why", "test"); code != 0 {
			t.Fatal(errs)
		}
		p, err := busOf(t, x).Port(guard.Instance)
		if err != nil {
			t.Fatal(err)
		}
		e, err := Sentinel(p, func(string) (sio.IO, func()) { return x, func() {} })
		if err != nil {
			t.Fatal(err)
		}
		stop, err := e.Serve()
		if err != nil {
			t.Fatal(err)
		}
		stopVerdict, err := serveVerdictOn(x)
		if err != nil {
			t.Fatal(err)
		}
		ask, err := busOf(t, x).Port("pages")
		if err != nil {
			t.Fatal(err)
		}
		_, err = ask.Call(verdictName, &msg.Request{Kind: verdictName, Actor: "agent", Args: map[string]any{"gate": "g", "verdict": "passed"}})
		if (err == nil) != passes {
			t.Errorf("at %s: %v", level, err)
		}
		stopVerdict()
		stop()
		stopSettings()
	}
}

// serveVerdictOn answers gate/verdict on the hub of x, as the daemon does.
func serveVerdictOn(x sio.IO) (func(), error) {
	p, err := x.Hub.Port(process.ModuleName)
	if err != nil {
		return nil, err
	}
	return serveVerdict(p, x)
}

// A project that worked in the full process before there were sizes sets none: its commits say it, so it does not start
// again at the first step of the small one. The first start says so once, with the name of the setting.
func TestAProjectOfTheFullProcessGoesOn(t *testing.T) {
	for _, c := range []struct{ name, step, output, yaml, want string }{
		{"a step of the full process", "6.4", "ch6/work-packages/a.md", "project: {}\n", process.Full},
		{"a step with no output in its commit", "6.4", "notes/a.txt", "project: {}\n", process.Small},
		{"a step of the process before the sizes, with the id of another one now", "6.1", "ch6/contracts.json", "project: {}\n", process.Small},
		{"a step of the small process", "need", "docs/need.md", "project: {}\n", process.Small},
		{"the person took the small one", "6.4", "ch6/work-packages/a.md", "project: {}\nprocess:\n  size: small\n", process.Small},
	} {
		t.Run(c.name, func(t *testing.T) {
			x, write, _ := small(t)
			write("se.yaml", c.yaml)
			write(c.output, "a\n")
			if _, err := x.VCS.Commit("a step", sio.Trailers{{Key: "SE-Step", Value: c.step}}, []string{"se.yaml", c.output}); err != nil {
				t.Fatal(err)
			}
			st, err := state.ReadStatus(x)
			if err != nil || st.Size != c.want || (len(st.Model) > 50) != (c.want == process.Full) {
				t.Errorf("size %q with %d steps, %v; want %s", st.Size, len(st.Model), err, c.want)
			}
			said := 0
			for range 2 {
				a := new(Desk).Answer(x, sio.Event{Kind: "session-start", Dialect: "claude", Chat: "c1", Raw: []byte(`{"source":"startup"}`)})
				if n := strings.Count(a.Notice, process.SizeKey); n != strings.Count(a.Context, process.SizeKey) {
					t.Errorf("the person reads %q, the agent %q", a.Notice, a.Context)
				} else {
					said += n
				}
			}
			if want := map[string]int{process.Full: 1}[c.want]; said != want {
				t.Errorf("two starts say it %d times; want %d", said, want)
			}
		})
	}
}

// A project that takes the full process keeps its history: no step of the small one is unknown, and it goes on at the
// first step of chapter 1.
func TestFromSmallToFull(t *testing.T) {
	x, write, _ := small(t)
	write("docs/need.md", goodNeed)
	if code, _, errs := run(x, "", "need"); code != 0 {
		t.Fatal(errs)
	}
	write("se.yaml", "project: {}\nprocess:\n  size: full\n")
	code, out, errs := run(x, "", "state")
	if code != 0 || errs != "" || !strings.Contains(out, "next: 1.0") || strings.Contains(findingsOf(x), "se-005") {
		t.Errorf("after the change: %d %q %q %s", code, out, errs, findingsOf(x))
	}
}

// Story 3: a requirement with no example of an input and the output is a warning; the example closes it. The warning
// stops no step and no push, and the project's setting takes it off.
func TestARequirementWithNoExampleIsAWarning(t *testing.T) {
	x, write, _ := small(t)
	warnings := func() []string {
		t.Helper()
		if code, _, errs := run(x, "", "check", "docs/need.md"); code != 0 {
			t.Fatalf("se check: %d %q", code, errs)
		}
		o, err := checks.Open(x)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, f := range o.Findings {
			if f.Rule == checks.ExampleRule {
				out = append(out, f.Severity+" "+f.Cause)
			}
		}
		return out
	}
	const vague = "- R3: It holds the pressure. Check: look whether the rig holds the pressure.\n"
	need := strings.Replace(goodNeed, "\n## Not in it", vague+"\n## Not in it", 1)
	write("docs/need.md", need)
	if w := warnings(); len(w) != 1 || !strings.HasPrefix(w[0], "warning R3 ") {
		t.Fatalf("warnings %q; want one, of R3", w)
	}
	if code, _, errs := run(x, "", "need"); code != 0 {
		t.Errorf("the warning stops the step: %q", errs)
	}
	write("docs/need.md", strings.Replace(need, "look whether the rig holds the pressure", "set 200 bar and read 200 bar after a minute", 1))
	if w := warnings(); len(w) != 0 {
		t.Errorf("with the example: %q", w)
	}
}

// An agent writes its files with shell commands too, which no hook sees: the end of a step checks what it commits, and
// its answer names what it found.
func TestTheEndOfAStepNamesAMissingExample(t *testing.T) {
	x, write, _ := small(t)
	write("docs/need.md", strings.Replace(goodNeed, "\n## Not in it", "- R3: It holds the pressure. Check: look whether the rig holds the pressure.\n\n## Not in it", 1))
	code, out, errs := run(x, "", "need")
	if code != 0 || !strings.Contains(out, "R3 has no example") || !strings.Contains(out, "docs/need.md:") {
		t.Errorf("se need: %d %q %q; want the finding in the answer", code, out, errs)
	}
	o, err := checks.Open(x)
	if err != nil || !slices.ContainsFunc(o.Findings, func(f checks.Finding) bool { return f.Rule == checks.ExampleRule }) {
		t.Errorf("open findings %v %v; want the one of R3", o.Findings, err)
	}
	if strings.Contains(out, "trc-001") { // a rule of the whole tree is for the push and se check
		t.Errorf("se need: %q; want no finding of the trace", out)
	}
}

// go test ./... names each package with no test beside the ones that ran: that is a run of tests.
func TestAFolderWithNoTestBesideTestsThatRan(t *testing.T) {
	for out, want := range map[string]bool{
		"?   \trig/src\t[no test files]\nok  \trig/tests\t0.312s":   true,
		"ok  \trig/tests\t(cached)\n?   \trig/src\t[no test files]": true,
		"?   \trig/src\t[no test files]":                            false,
		"ok  \trig/tests\t0.312s [no tests to run]":                 false,
	} {
		x, write, tests := small(t)
		write("docs/need.md", goodNeed)
		run(x, "", "need")
		write("docs/shape.md", goodShape)
		run(x, "", "shape")
		write("tests/test_dupes.py", goodTest)
		tests(1, "FAILED (failures=2)\nRan 2 tests in 0.001s")
		run(x, "", "red")
		write("src/dupes.py", goodCode)
		tests(0, out)
		if code, _, errs := run(x, "", "build"); (code == 0) != want {
			t.Errorf("%q: %d %q; want done %v", out, code, errs, want)
		}
	}
}

// In the small process the shape names each file with the requirement that it serves, and a test names its requirement in
// its code: that is the trace. A file that no document names is a finding, with the place to name it.
func TestTheShapeIsTheTraceOfASmallProject(t *testing.T) {
	x, write, _ := small(t)
	write("docs/need.md", goodNeed)
	write("docs/shape.md", goodShape)
	write("tests/test_dupes.py", goodTest)
	write("src/dupes.py", goodCode)
	write("src/stray.py", "x = 1\n")
	if code, _, errs := run(x, "", "check", "--all"); code != 0 {
		t.Fatal(errs)
	}
	o, err := checks.Open(x)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range o.Findings {
		if f.Rule == "trc-001" {
			got = append(got, f.Path+": "+f.Remedy)
		}
	}
	if len(got) != 1 || !strings.HasPrefix(got[0], "src/stray.py: name the file in docs/shape.md") {
		t.Errorf("trace findings %q; want the one of src/stray.py", got)
	}
}
