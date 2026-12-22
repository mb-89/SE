package app

import (
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/programs"
	"se/internal/state"
	"se/internal/testkit/fivesteps"
	"se/internal/testkit/outputs"
)

// The outputs of the small process for a small tool, one per step, as a person or an agent writes them.
const (
	goodNeed = `# Find duplicate photos

- R1 It lists the photos with the same content | example: a.jpg and its copy b.jpg -> one group with both
- R2 It changes no file | example: list the folder before and after a run -> both lists are equal

Test command: ` + "`python3 -m unittest discover -s tests`" + `
`
	goodTest = `import unittest, dupes

class Dupes(unittest.TestCase):
    def test_r1_groups_equal_photos(self):
        self.assertEqual(dupes.groups(["a", "b"]), [["a", "b"]])

    def test_r2_changes_nothing(self):
        self.assertEqual(dupes.written(), [])
`
	goodCode = "def groups(names):\n    return [names]\n\n\ndef written():\n    return []\n"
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

// A new project goes from the need to the build with one call per step: each checkpoint names the next step and
// what its output must hold.
func TestSmallProcessFromNeedToBuild(t *testing.T) {
	x, write, tests := small(t)
	code, out, _ := run(x, "", "need")
	if code != 0 || !strings.Contains(out, "docs/need.md") || !strings.Contains(out, "example: ...") || !strings.Contains(out, "Test command") {
		t.Fatalf("se need: %d %q", code, out)
	}
	for _, s := range []struct{ id, path, text, next string }{
		{"need", "docs/need.md", goodNeed, "next: red"},
		{"red", "tests/test_dupes.py", goodTest, "next: build"},
		{"build", "src/dupes.py", goodCode, "the work is done"},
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
	if got := green(t, x); !slices.Equal(got, []string{"need", "red", "build"}) {
		t.Errorf("green: %v", got)
	}
}

// No step of the way ends on "{}", "x" or a filler: SE commits nothing and names what is missing.
func TestSmallProcessRefusesEmptyOutputs(t *testing.T) {
	x, write, tests := small(t)
	tests(1, "Ran 1 test in 0.000s\nFAILED (failures=1)")
	good := map[string]string{"docs/need.md": goodNeed, "tests/test_dupes.py": goodTest, "src/dupes.py": goodCode}
	for _, s := range []struct{ id, path, names string }{
		{"need", "docs/need.md", "docs/need.md"},
		{"red", "tests/test_dupes.py", "tests/"}, {"build", "src/dupes.py", "src/"},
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
	tests(0, "Ran 2 tests in 0.001s\nOK")
	if code, _, errs := run(x, "", "build"); code != 0 {
		t.Fatalf("build: %q", errs)
	}
	// a test repaired after the build passes at once: that is no first red run
	write("tests/test_dupes.py", goodTest+"\n    # clearer\n")
	if code, _, errs := run(x, "", "red"); code != 0 {
		t.Errorf("a repaired test after the build: %q", errs)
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
		found = found || f.Rule == state.OutputRule && f.Path == "docs/need.md" && strings.Contains(f.Cause, "Test command")
	}
	if !found {
		t.Errorf("no finding names what docs/need.md lacks: %+v", st.Found)
	}
	if _, _, errs := run(x, "", "state"); errs != "" || !strings.Contains(findingsOf(x), state.OutputRule) {
		t.Errorf("the finding is not kept: %q %s", errs, findingsOf(x))
	}
}

// A project that outgrows the small process gets the full one proposed, in one sentence; the person decides.
func TestGrownProjectGetsTheFullProcessProposed(t *testing.T) {
	x, write, _ := small(t)
	many := goodNeed
	for i := 3; i < 16; i++ {
		many += "- R" + string(rune('0'+i/10)) + string(rune('0'+i%10)) + " It does one more thing | example: one photo -> that thing\n"
	}
	write("docs/need.md", many)
	code, out, errs := run(x, "", "need")
	if code != 0 || strings.Count(out, "has grown") != 1 || !strings.Contains(out, "process.size full") {
		t.Errorf("a grown project: %d %q %q", code, out, errs)
	}
}

// se new answers in the shell (F4): it names the process in one sentence, and the first step.
func TestNewNamesTheProcess(t *testing.T) {
	x, _ := world(t, false)
	code, out, errs := run(x, "", "new", "dupes")
	if code != 0 || !strings.Contains(out, "process: small, need, red, build") || !strings.Contains(out, "se need") {
		t.Fatalf("se new dupes: %d %q %q", code, out, errs)
	}
	if code, out, errs = run(x, "", "new"); code != 0 || !strings.Contains(out, "se.yaml") {
		t.Errorf("se new in a repository: %d %q %q", code, out, errs)
	}
}

// The outputs of several steps may be written at once: each step commits its own files and leaves the others for
// their steps. A file that no step owns is still refused.
func TestSeveralStepsWrittenAtOnce(t *testing.T) {
	x, write, tests := small(t)
	tests(1, "Ran 2 tests in 0.001s\nFAILED (failures=2)")
	write("docs/need.md", goodNeed)
	write("tests/test_dupes.py", goodTest)
	for _, c := range []struct{ id, left string }{{"need", "tests/test_dupes.py"}, {"red", ""}} {
		code, out, errs := run(x, "", c.id)
		if code != 0 || !strings.Contains(out, c.left) || strings.Contains(out, "left for") != (c.left != "") {
			t.Fatalf("se %s: %d %q %q", c.id, code, out, errs)
		}
	}
	write("src/dupes.py", goodCode)
	write("stray.txt", "a file of no step")
	tests(0, "Ran 2 tests in 0.001s\nOK")
	if code, _, errs := run(x, "", "build"); code != 2 || !strings.Contains(errs, "stray.txt is outside") {
		t.Errorf("a file of no step: %d %q", code, errs)
	}
}

// The full process can be walked from the vision to the last gate with the command line alone: each step is the next
// one after the step before it, and each gate stands open, then passed.
func TestFullProcessFromVisionToTheLastGate(t *testing.T) {
	x, tree := worldWith(t, false, false)
	if err := tree.Seed("se.yaml", []byte("process:\n  size: full\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := x.VCS.Commit("start", nil, []string{"se.yaml"}); err != nil {
		t.Fatal(err)
	}
	p := programs.NewFake()
	x.Programs = p
	model, err := state.Model(x.Files)
	if err != nil || len(model) < 50 {
		t.Fatalf("%d steps, %v", len(model), err)
	}
	for i, s := range model {
		st, err := state.ReadStatus(x)
		if err != nil || st.Next == nil || st.Next.ID != s.ID {
			t.Fatalf("before %s: next is %+v, %v", s.ID, st.Next, err)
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
	}
	if code, out, _ := run(x, "", "state"); code != 0 || !strings.Contains(out, "the work is done") {
		t.Errorf("at the end: %d %q", code, out)
	}
	// a gate whose review failed is not passed
	if err := tree.Seed("ch1/gate/out.md", []byte("Verdict: failed, by Kim\n")); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := run(x, "", "gate-1"); code != 2 || !strings.Contains(errs, "verdict \"failed\"") {
		t.Errorf("a failed gate: %d %q", code, errs)
	}
}

// The verdict of a gate is the person's (F61.d): the checkpoint of an agent says that its verdict is a proposal.
func TestAgentsVerdictIsAProposal(t *testing.T) {
	for _, by := range []string{"agent", "person"} {
		x, tree := worldWith(t, true, false)
		_ = tree.Seed(fivesteps.Path, []byte(`package model
uses: g: #Step & {kind: "gate", owns: ["g/"], holds: [{in: "g/", verdict: true}]}
`))
		if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
			t.Fatal(err)
		}
		if by == "agent" {
			x.Env["SE_CHAT"] = "c1"
		}
		_ = tree.Seed("g/gate.md", []byte("Verdict: passed, by the reviewer\n"))
		code, _, errs := run(x, "", "g")
		if code != 0 || strings.Contains(errs, "a proposal until the person") != (by == "agent") {
			t.Errorf("%s: %d %q", by, code, errs)
		}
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
	write("se.yaml", "process:\n  size: full\n")
	code, out, errs := run(x, "", "state")
	if code != 0 || errs != "" || !strings.Contains(out, "next: 1.0") || strings.Contains(findingsOf(x), "se-005") {
		t.Errorf("after the change: %d %q %q %s", code, out, errs, findingsOf(x))
	}
}

// built is a small project with every step green.
func built(t *testing.T) (sio.IO, func(p, text string), func(exit int, out string)) {
	t.Helper()
	x, write, tests := small(t)
	for _, s := range []struct {
		id, path, text string
		exit           int
	}{{"need", "docs/need.md", goodNeed, 0}, {"red", "tests/test_dupes.py", goodTest, 1}, {"build", "src/dupes.py", goodCode, 0}} {
		write(s.path, s.text)
		tests(s.exit, "Ran 2 tests in 0.001s")
		if code, _, errs := run(x, "", s.id); code != 0 {
			t.Fatalf("se %s: %q", s.id, errs)
		}
	}
	return x, write, tests
}

// The person changes a line by hand and says nothing: the agent hears of it with their next message, with the words
// before and after and the tests that name the line.
func TestAHandEditIsTold(t *testing.T) {
	x, write, _ := built(t)
	if got := state.Tell(x); !strings.Contains(got, "every step is green") || strings.Contains(got, "changed since") {
		t.Errorf("nothing changed: %q", got)
	}
	write("docs/need.md", strings.Replace(goodNeed, "discover -s tests", "discover tests", 1))
	if got := state.Tell(x); strings.Contains(got, "R2") {
		t.Errorf("only the test command changed: %q", got)
	}
	write("docs/need.md", strings.Replace(goodNeed, "one group with both", "two groups", 1))
	got := state.Tell(x)
	for _, want := range []string{"R1 was:", "one group with both", "R1 is now:", "two groups", "tests/test_dupes.py", "person's word"} {
		if !strings.Contains(got, want) {
			t.Errorf("the agent does not hear %q: %q", want, got)
		}
	}
	if strings.Contains(got, "R2") {
		t.Errorf("R2 did not change: %q", got)
	}
}

// A line that changed and whose tests did not is refused at red, also when another line got its test; a changed test, or
// the word that the test still fits, ends the step.
func TestATestOfTheOldWordsIsRefused(t *testing.T) {
	x, write, tests := built(t)
	need := strings.Replace(goodNeed, "one group with both", "two groups", 1) +
		"- R3 It counts the groups | example: two groups -> 2 groups\n"
	write("docs/need.md", need)
	code, out, errs := run(x, "", "need")
	if code != 0 || !strings.Contains(out, "R1 changed (tests: tests/test_dupes.py)") || !strings.Contains(out, "R3 is new") {
		t.Fatalf("se need: %d %q %q", code, out, errs)
	}
	withR3 := goodTest + "\n    def test_r3_counts(self):\n        self.assertEqual(dupes.count(), 2)\n"
	write("tests/test_dupes.py", withR3)
	tests(1, "Ran 3 tests in 0.001s\nFAILED (failures=1)")
	if code, _, errs = run(x, "", "red"); code != 2 || !strings.Contains(errs, "R1 now says") || strings.Contains(errs, "R2 now") {
		t.Fatalf("a test of the old words: %d %q", code, errs)
	}
	write("tests/test_dupes.py", strings.Replace(withR3, `[["a", "b"]]`, `[["a"], ["b"]]`, 1))
	if code, _, errs = run(x, "", "red"); code != 0 {
		t.Errorf("a changed test: %q", errs)
	}
}
