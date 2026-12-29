package app

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	"se/internal/checks"
	sio "se/internal/io"
	"se/internal/io/programs"
	"se/internal/msg"
	"se/internal/state"
	"se/internal/testkit/fivesteps"
	"se/internal/testkit/outputs"
	"se/internal/testkit/ownsteps"
	"se/internal/testsel"
	wstate "se/internal/work/state"
)

// The outputs of a process of a project's own (testkit/ownsteps) for a small tool, one per step, as a person or an agent writes them.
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

// small is a project with a process of its own of five steps (testkit/ownsteps), with the test runner's answers taught.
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
	write(ownsteps.Path, ownsteps.CUE)
	if _, err := x.VCS.Commit("the process of the project", nil, []string{ownsteps.Path}); err != nil {
		t.Fatal(err)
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
func TestOwnProcessFromNeedToAcceptance(t *testing.T) {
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
	// the step of the build ran the tests: who asks whether a requirement holds gets that pass, while the code is the same
	pass := func() string {
		got, err := testsel.HoldsCall(x, []byte(`{"tests": ["tests/test_dupes.py::test_finds"]}`))
		if err != nil {
			t.Fatal(err)
		}
		return got.(map[string]string)["tests/test_dupes.py::test_finds"]
	}
	if got := pass(); got != "pass" {
		t.Errorf("after the build: %q", got)
	}
	write("src/dupes.py", goodCode+"\n# more\n")
	if got := pass(); got != "" {
		t.Errorf("the code changed since: %q", got)
	}
}

// installed is a project with the installed process and the places of its outputs, how one writes a file and a whole output, and
// how one ends a step.
func installed(t *testing.T) (x sio.IO, set func(places string), write func(p, text string), text func(step string) string, ends func(step string)) {
	t.Helper()
	x, tree := worldWith(t, true, false)
	write = func(p, text string) {
		t.Helper()
		if err := tree.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	set = func(places string) { write("se.yaml", "project: {}\nprocess:\n  outputs: "+places+"\n") }
	text = func(step string) string {
		t.Helper()
		model, err := state.Model(x.Files, x.VCS)
		if err != nil {
			t.Fatal(err)
		}
		out := ""
		for _, s := range model {
			if s.ID == step {
				for _, h := range s.Holds {
					out += outputs.Text(h)
				}
			}
		}
		return out
	}
	ends = func(step string) {
		t.Helper()
		if code, out, errs := run(x, "", step); code != 0 || !strings.Contains(out, "committed") {
			t.Fatalf("se %s: %d %q %q", step, code, out, errs)
		}
	}
	return x, set, write, text, ends
}

// A project may name the place of a step's output: the step asks for it there, commits it there, and the steps after it read
// it there. A place that is set later leaves the step open until the output stands at it.
func TestOutputsStandWhereTheProjectSays(t *testing.T) {
	x, set, write, text, ends := installed(t)
	set("1.0 = goals/, 1.1 = vision.md")
	if code, out, errs := run(x, "", "1.0"); code != 0 || !strings.Contains(out, "goals/") || strings.Contains(out, "ch1/kickoff/") {
		t.Fatalf("se 1.0: %d %q %q", code, out, errs)
	}
	write("ch1/kickoff/a.md", text("1.0")) // the old place counts for nothing
	if got := green(t, x); len(got) != 0 {
		t.Fatalf("green with the output at the old place: %v", got)
	}
	for _, s := range []struct{ id, path string }{{"1.0", "goals/a.md"}, {"1.1", "vision.md"}, {"1.2", "ch1/as-is/a.md"}} {
		write(s.path, text(s.id))
		ends(s.id)
	}
	if got := green(t, x); !slices.Equal(got, []string{"1.0", "1.1", "1.2"}) {
		t.Errorf("green: %v", got)
	}

	set("1.0 = goals/, 1.1 = plans/vision.md")
	if got := green(t, x); slices.Contains(got, "1.1") || !slices.Contains(got, "1.0") {
		t.Errorf("green after the vision got another place: %v", got)
	}
	write("plans/vision.md", text("1.1"))
	ends("1.1")

	set("1.0 = ../elsewhere/, 1.1 = plans/vision.md")
	code, _, errs := run(x, "", "1.2")
	if code != 0 || !strings.Contains(errs, "se.yaml") || !strings.Contains(errs, "not below the folder of the project; SE takes ch1/kickoff/ for 1.0") {
		t.Errorf("a place outside: %d %q", code, errs)
	}
	if _, _, errs := run(x, "", "state"); !strings.Contains(errs, "SE takes ch1/kickoff/ for 1.0") {
		t.Errorf("se state: %q", errs)
	}
}

// Several steps may write in one file, each below its heading. A step rests on its part alone: the text of another part opens
// it not, and one that another step's commit took along ends all the same.
func TestStepsInPartsOfOneFile(t *testing.T) {
	x, set, write, text, ends := installed(t)
	set("1.0 = SPEC.md#1. Goals, 1.1 = SPEC.md#2. Vision, 1.2 = SPEC.md#3. Today")
	spec := func(parts ...string) {
		all := "# Spec\n"
		for i, name := range []string{"1. Goals", "2. Vision", "3. Today"} {
			all += "\n## " + name + "\n"
			if i < len(parts) {
				all += strings.ReplaceAll("\n"+parts[i], "\n## ", "\n#### ")
			}
		}
		write("SPEC.md", all)
	}
	is := func(when string, want ...string) {
		t.Helper()
		if got := green(t, x); !slices.Equal(got, want) {
			t.Errorf("%s: green %v, want %v", when, got, want)
		}
	}
	if _, out, _ := run(x, "", "1.0"); !strings.Contains(out, `SPEC.md below the heading "1. Goals"`) {
		t.Errorf("se 1.0: %q", out)
	}
	goals, vision, today := text("1.0"), text("1.1"), text("1.2")
	spec(goals)
	ends("1.0")
	is("after the goals", "1.0")
	if _, out, _ := run(x, "", "1.1"); strings.Contains(out, "committed") {
		t.Errorf("se 1.1 with nothing written: %q", out)
	}
	spec(goals, vision)
	is("the vision is written", "1.0")
	if _, err := x.VCS.Commit("by hand", nil, []string{"SPEC.md"}); err != nil { // the file is in Git, and the step did not end yet
		t.Fatal(err)
	}
	ends("1.1")
	is("after the vision", "1.0", "1.1")
	spec(goals, vision, today)
	is("the third part is written", "1.0", "1.1")
	mark := func(step string) (int, string) { // the unfinished third part is no matter of another step
		code, out, errs := run(x, "", "step", "done", step, "--reason", "it holds")
		return code, out + errs
	}
	if code, said := mark("1.1"); code != 0 || !strings.Contains(said, "marked done") {
		t.Errorf("1.1 marked beside an open part: %d %q", code, said)
	}
	if code, said := mark("1.2"); code != 2 || !strings.Contains(said, "is in no commit") {
		t.Errorf("1.2 marked with its part in no commit: %d %q", code, said)
	}
	ends("1.2")
	is("at the end", "1.0", "1.1", "1.2")
	spec(goals, vision+"\nOne word more.\n", today)
	if got := green(t, x); !slices.Contains(got, "1.0") || slices.Contains(got, "1.1") {
		t.Errorf("after a change in the vision: green %v", got)
	}
}

// No step of the way ends on "{}", "x" or a filler: SE commits nothing and names what is missing.
func TestOwnProcessRefusesEmptyOutputs(t *testing.T) {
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
		{2, "usage: python3 -m unittest discover [-h] [-v]\npython3 -m unittest discover: error: argument -t: expected one argument", "called wrongly"},
		{2, "make: *** No rule to make target 'test'.  Stop.", "called wrongly"},
		{1, "npm error Missing script: \"test\"", "called wrongly"},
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

// Red means that a test failed. Where the output names the code that is not there, it is red too. Where SE cannot tell, as in
// a language that it does not know, the step ends, and the answer and the commit say that SE saw no test.
func TestRedThatSEDoesNotSee(t *testing.T) {
	for _, c := range []struct {
		exit int
		out  string
		seen bool
	}{
		{1, "Ran 2 tests in 0.001s\nFAILED (failures=2)", true},
		{2, "ImportError: cannot import name 'dupes'\n1 error during collection", true},
		{1, "# demo\n./a_test.go:7:9: undefined: Dupes\nFAIL\tdemo [build failed]", true},
		{101, "error[E0432]: unresolved import `dupes`\nerror: could not compile `demo`", true},
		{3, "kaputt", false},
		{1, "", false},
	} {
		x, write, tests := small(t)
		write("docs/need.md", goodNeed)
		run(x, "", "need")
		write("docs/shape.md", goodShape)
		run(x, "", "shape")
		write("tests/test_dupes.py", goodTest)
		tests(c.exit, c.out)
		code, _, errs := run(x, "", "red")
		if code != 0 || strings.Contains(errs, "saw no test") == c.seen || !c.seen && !strings.Contains(errs, c.out) {
			t.Errorf("%q: %d %q; want a test seen: %v", c.out, code, errs, c.seen)
		}
		log, err := x.VCS.Log("HEAD")
		if err != nil || len(log) == 0 || strings.Contains(log[0].Trailers.Get("SE-Tests"), "no test seen") == c.seen {
			t.Errorf("%q: the commit says %+v %v", c.out, log, err)
		}
	}
}

// A step that is marked done runs its tests too: "it holds" is no word against a command that does not run, or against
// tests that fail after the build.
func TestAStepMarkedDoneRunsItsTests(t *testing.T) {
	x, write, tests := small(t)
	write("docs/need.md", goodNeed)
	run(x, "", "need")
	write("docs/shape.md", goodShape)
	run(x, "", "shape")
	write("tests/test_dupes.py", goodTest)
	tests(1, "Ran 2 tests in 0.001s\nFAILED (failures=2)")
	run(x, "", "red")
	write("src/dupes.py", goodCode)
	tests(0, "Ran 2 tests in 0.001s\nOK")
	run(x, "", "build")
	done := func(id string) (int, string) {
		code, _, errs := run(x, "", "step", "done", id, "--reason", "it holds")
		return code, errs
	}
	for _, id := range []string{"red", "build"} { // the code is there now, so the tests of red pass
		if code, errs := done(id); code != 0 {
			t.Errorf("%s with green tests: %d %q", id, code, errs)
		}
	}
	tests(2, "usage: python3 -m unittest discover [-h]")
	for _, id := range []string{"red", "build"} {
		if code, errs := done(id); code != 2 || !strings.Contains(errs, "called wrongly") {
			t.Errorf("%s with a wrong command: %d %q", id, code, errs)
		}
	}
	tests(1, "Ran 2 tests in 0.001s\nFAILED (failures=1)")
	if code, errs := done("build"); code != 2 || !strings.Contains(errs, "the tests fail") {
		t.Errorf("build with red tests: %d %q", code, errs)
	}
}

// A new test command makes each step that runs it out of date, also where the file that names it is no input of the step: the
// red of the old command says nothing of the new one. Another edit of that file changes nothing for the step.
func TestANewTestCommandOpensItsSteps(t *testing.T) {
	x, tree := worldWith(t, true, false)
	_ = tree.Seed(fivesteps.Path, []byte(`package model
uses: {
	c: #Step & {owns: ["c/"], holds: [{in: "c/", lines: [{name: "Test command", says: "the command"}]}]}
	r: #Step & {owns: ["tests/"], holds: [{in: "tests/", tests: "fail", command: "c/"}]}
}
`))
	p := programs.NewFake()
	x.Programs = p
	p.Teach("sh -c make old", sio.Result{Exit: 1, Stdout: "2 failed"})
	command := func(line string) {
		t.Helper()
		_ = tree.Seed("c/c.md", []byte(line))
		if code, _, errs := run(x, "", "c"); code != 0 {
			t.Fatal(errs)
		}
	}
	command("Test command: make old\n")
	_ = tree.Seed("tests/a_test.py", []byte("def test_a(): assert dupes() == 2\n"))
	if code, _, errs := run(x, "", "r"); code != 0 {
		t.Fatal(errs)
	}
	command("Test command: make old\n\nIt takes a minute.\n")
	if got := green(t, x); !slices.Equal(got, []string{"c", "r"}) {
		t.Errorf("a new remark beside the command: green %v", got)
	}
	command("Test command: make new\n")
	if got := green(t, x); !slices.Equal(got, []string{"c"}) {
		t.Errorf("a new command: green %v; want r to run it", got)
	}
}

// What a test run leaves behind opens no step again, and no checkpoint takes it, also where .gitignore does not name it: a
// project that was there before SE has a .gitignore of its own.
func TestWhatATestRunLeavesIsNoOutput(t *testing.T) {
	x, write, tests := small(t)
	write("docs/need.md", goodNeed)
	run(x, "", "need")
	write("docs/shape.md", goodShape)
	run(x, "", "shape")
	write("tests/test_dupes.py", goodTest)
	tests(1, "Ran 2 tests in 0.001s\nFAILED (failures=2)")
	run(x, "", "red")
	const left = "tests/__pycache__/test_dupes.cpython-313.pyc"
	write(left, "x")
	if got := green(t, x); !slices.Contains(got, "red") {
		t.Errorf("green %v; want red to stay", got)
	}
	write("tests/test_dupes.py", goodTest+"\n    # clearer\n")
	if code, _, errs := run(x, "", "red"); code != 0 {
		t.Fatal(errs)
	}
	if log, err := x.VCS.Log("HEAD"); err != nil || slices.Contains(log[0].Files, left) {
		t.Errorf("the checkpoint took %v %v", log[0].Files, err)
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

// se new answers in the shell (F4): it names the process in one sentence, and the first step.
func TestNewNamesTheProcess(t *testing.T) {
	x, _ := world(t, false)
	defer answering(t, x)()
	code, out, errs := run(x, "", "new", "dupes")
	if code != 0 || !strings.Contains(out, "steps in chapters with gates; it starts with se 1.0") {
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
	if err := tree.Seed("se.yaml", []byte("project: {}\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := x.VCS.Commit("start", nil, []string{"se.yaml"}); err != nil {
		t.Fatal(err)
	}
	p := programs.NewFake()
	x.Programs = p
	localNotes(t, x, nil)
	model, err := state.Model(x.Files, x.VCS)
	if err != nil || len(model) < 50 {
		t.Fatalf("%d steps, %v", len(model), err)
	}
	if err := tree.Seed("docs/raid.md", []byte(outputs.Register)); err != nil {
		t.Fatal(err)
	}
	var decides []string // the steps that wait for the person
	for i, s := range model {
		st, err := state.ReadStatus(x)
		if err != nil || st.Next == nil || st.Next.ID != s.ID {
			t.Fatalf("before %s: next is %+v, %v", s.ID, st.Next, err)
		}
		if s.ID == "gate-7" { // the preparation says that the tests of the plan are green: a change of them, or of the plan, asks for that again
			for _, p := range []string{"tests/out-more.md", "ch6/work-plan/out.md"} {
				was, err := x.Files.Read(p)
				if err != nil {
					t.Fatal(err)
				}
				_ = tree.Seed(p, append(slices.Clone(was), "\nAnother line.\n"...))
				if st, err := state.ReadStatus(x); err != nil || st.Is("7.5", "green") {
					t.Errorf("7.5 stays green after a change of %s (%v)", p, err)
				}
				_ = tree.Seed(p, was)
			}
		}
		if s.Gate { // the reviewer gets the chapter and the method, and nothing else (F61.b)
			code, out, _ := run(x, "", s.ID)
			_, brief, ok := strings.Cut(out, "start a reviewer with a fresh context for round 1, and give it only this:")
			n := strings.TrimPrefix(s.ID, "gate-")
			for _, w := range []string{"Review " + s.ID, "ch" + n + "/gate-prep/", "\n1 Understandable and in form\n", "\n8 Verdict, by the person\n", "Write your report into ch" + n + "/gate/round-1.md",
				"start a second reviewer with a fresh context", "Write your report into ch" + n + "/gate/report.md"} {
				ok = ok && strings.Contains(brief, w)
			}
			for m := '1'; m <= '7'; m++ {
				ok = ok && (string(m) <= n || !strings.Contains(brief, "ch"+string(m)+"/")) // the earlier ones are for round 4
			}
			if code != 0 || !ok {
				t.Errorf("se %s before its review: %d %q", s.ID, code, out)
			}
		}
		if want := map[string]string{"1.1": "The cards for 1.1:", "4.1": "How 4.1 is done:"}[s.ID]; want != "" { // a step with cards and no way of its own says so
			if _, out, _ := run(x, "", s.ID); !strings.Contains(out, want) {
				t.Errorf("se %s: %q; want %q", s.ID, out, want)
			}
		}
		if s.ID == "7.5" {
			if _, out, _ := run(x, "", s.ID); !strings.Contains(out, "se 7.5 runs the test command of ch6/package-verification/, not the one here") {
				t.Errorf("se 7.5 does not say which command it runs: %q", out)
			}
		}
		exit := 0
		for n, h := range s.Holds { // a folder can hold the answers to several
			head, _ := x.VCS.Head("")
			outputs.Write(h, "out"+strings.Repeat("-more", n)+".md", func(p, text string) {
				if err := tree.Seed(p, []byte(strings.ReplaceAll(text, outputs.Commit, head.ID))); err != nil {
					t.Fatal(err)
				}
			})
			if h.Tests == "fail" {
				exit = 1
			}
		}
		if s.ID == "7.5" { // the tests of chapter 6 are still red: chapter 7 does not end, whatever the line here says
			text, _ := x.Files.Read("ch7/gate-prep/out.md")
			if err := tree.Seed("ch7/gate-prep/out.md", []byte(strings.NewReplacer("Test command: `make test`", "Test command: none", "Left out: `make test`", "Left out: none").Replace(string(text)))); err != nil {
				t.Fatal(err)
			}
			p.Teach("sh -c make test", sio.Result{Exit: 1, Stdout: "FAILED tests/out_test.py::test_all\n1 failed, 1 passed"})
			refuses(t, x, "", s.ID, "nothing committed: the tests fail: make test")
			p.Teach("sh -c make test", sio.Result{Exit: 127, Stderr: "sh: make: not found"})
			refuses(t, x, "", s.ID, "repair the command in ch6/package-verification/")
		}
		p.Teach("sh -c make test", sio.Result{Exit: exit, Stdout: "Ran 2 tests"})
		says := ""
		if slices.ContainsFunc(s.Holds, func(h msg.Hold) bool { return len(h.Person) > 0 }) { // the person decides here, in their own terminal
			says = "yes\n"
			decides = append(decides, s.ID)
			if wstate.OneByOne(s.Holds) { // the packages go on while one waits for an answer
				says = ""
			} else if _, out, _ := run(x, "", s.ID); strings.Contains(out, "committed") || !strings.Contains(out, s.ID+" waits") {
				t.Errorf("se %s without the word of the person: %q", s.ID, out)
			}
		}
		if code, out, errs := run(x, says, s.ID); code != 0 || !strings.Contains(out, "committed") {
			t.Fatalf("se %s (%d of %d): %d %q %q", s.ID, i+1, len(model), code, out, errs)
		}
		if s.Gate {
			st, err := state.ReadStatus(x)
			if err != nil || st.Gate[s.ID] != "open" || st.Next == nil || st.Next.ID != s.ID { // nothing after it starts meanwhile
				t.Fatalf("%s passed with no bless of the person, or does not hold: %q, next %+v, %v", s.ID, st.Gate[s.ID], st.Next, err)
			}
			blesses(t, x, s.ID)
		}
	}
	if code, out, _ := run(x, "", "state"); code != 0 || !strings.Contains(out, "the work is done") {
		t.Errorf("at the end: %d %q", code, out)
	}
	for _, id := range []string{"4.1", "4.2", "4.4", "5.1", "5.2", "5.3", "5.4", "5.5", "5.6"} {
		if !slices.Contains(decides, id) {
			t.Errorf("%s does not wait for the person: %v", id, decides)
		}
	}
}

// serves: F61.a, F61.b
// The brief alone is enough: it says what SE asks of the report, it names each file that the chapter has, also the program at the
// top of the project, and it puts the report in place of the last one.
func TestTheBriefSaysAllThatTheReviewerNeeds(t *testing.T) {
	x, tree := worldWith(t, false, false)
	for p, text := range map[string]string{"se.yaml": "project: {}\n", "main.py": "print(1)\n", "go.mod": "module x\n", "notes.txt": "mine\n"} {
		if err := tree.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := x.VCS.Commit("start", nil, []string{"se.yaml", "main.py", "go.mod", "notes.txt"}); err != nil {
		t.Fatal(err)
	}
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		t.Fatal(err)
	}
	of := func(id string) string {
		return brief(x, model[slices.IndexFunc(model, func(s state.Step) bool { return s.ID == id })], false)
	}
	text := of("gate-7")
	for _, w := range []string{"ch7/kickoff/", "src/", "main.py", "go.mod", `a heading "Understandable and in form"`, `a heading "Rate every finding"`, `a heading "Listed fixes"`, `a heading "Open points"`} {
		if !strings.Contains(text, w) {
			t.Errorf("the brief of gate-7 has no %s:\n%s", w, text)
		}
	}
	first, second, _ := strings.Cut(text, "start a second reviewer") // each has its rounds, and only these
	if strings.Contains(first, "2 Verify") || strings.Contains(first, `a heading "Red team"`) || strings.Contains(second, "1 Understandable") {
		t.Errorf("the rounds of the two reviewers are mixed:\n%s", text)
	}
	for _, w := range []string{"notes.txt", "*.py", "Cargo.toml", "in place of the last one"} {
		if strings.Contains(text, w) {
			t.Errorf("the brief of gate-7 has %s:\n%s", w, text)
		}
	}
	if text := of("gate-6"); strings.Contains(text, "main.py") {
		t.Errorf("the brief of gate-6 has the program:\n%s", text)
	}
	if err := tree.Seed("ch7/gate/r.md", []byte("The last review.\n")); err != nil {
		t.Fatal(err)
	}
	if text := of("gate-7"); !strings.Contains(text, "Write your report into ch7/gate/report.md, in place of an older one") {
		t.Errorf("the brief says nothing of an older report:\n%s", text)
	}
}

// A project that walked the five steps that SE had before keeps its history: none of them is strange, and it goes on at the first
// step of chapter 1. Its old setting gets one line that says it means nothing any more.
func TestAProjectOfTheOldFiveStepsGoesOn(t *testing.T) {
	x, tree := worldWith(t, true, false)
	for p, s := range map[string]string{"docs/need.md": goodNeed, "se.yaml": "project: {}\nprocess:\n  size: small\n"} {
		if err := tree.Seed(p, []byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := x.VCS.Commit("a step", sio.Trailers{{Key: "SE-Step", Value: "need"}}, []string{"se.yaml", "docs/need.md"}); err != nil {
		t.Fatal(err)
	}
	code, out, errs := run(x, "", "state")
	if code != 0 || errs != "" || !strings.Contains(out, "next: 1.0") || strings.Contains(findingsOf(x), "chk-040") {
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

// A requirement in a line of chapter 3 is held to its form as soon as it is saved: an error for each thing that it lacks, in the file
// that defines it. It is what the end of the step refuses, word for word, in every case: both read the whole output. What the output
// as a whole lacks is no finding yet.
func TestASavedRequirementOffItsForm(t *testing.T) {
	const (
		dir   = "ch3/functional-requirements/"
		whole = "# Requirements\n\n- F1: The rig shall hold the pressure. Kind: functional. Phase: 5a. Verification: test. Why: a leak hurts people. From: UC1. Adds: for one minute.\n"
		off   = "- F2: The rig shall show the pressure. Kind: functional. Phase: 12. Verification: test. From: UC1. Adds: in bar.\n"
	)
	for name, c := range map[string]struct {
		places string
		files  map[string]string
		want   []string // file:line and the item, and a word of the fault
	}{
		"a whole one":              {files: map[string]string{"a.md": whole}},
		"none yet":                 {files: map[string]string{"a.md": "Ideas for later, and nothing yet.\n"}},
		"no reason, and a phase":   {files: map[string]string{"a.md": whole + off}, want: []string{`a.md:4 F2 "Phase:" has none of`, `a.md:4 F2 no "Why: ..."`}},
		"the line ends of Windows": {files: map[string]string{"a.md": strings.ReplaceAll(whole+off, "\n", "\r\n")}, want: []string{`a.md:4 F2 "Phase:" has none of`, `a.md:4 F2 no "Why: ..."`}},
		"a table beside it":        {files: map[string]string{"a.md": whole, "z.md": "| F1 | UC1 |\n|---|---|\n"}},
		"a mention in a list":      {files: map[string]string{"a.md": whole, "z.md": "- F1: see a.md\n"}},
		"a wrapped line":           {files: map[string]string{"a.md": whole, "z.md": "Of all that the rig does,\nF1 comes before the rest.\n"}},
		"an example in code":       {files: map[string]string{"a.md": whole, "z.md": "```\nF1: example\n```\n"}},
		"the second file is off":   {files: map[string]string{"a.md": whole, "z.md": "More.\n\n" + off}, want: []string{`z.md:3 F2 "Phase:" has none of`, `z.md:3 F2 no "Why: ..."`}},
		"a file of its own": {files: map[string]string{"a.md": "---\nid: F2\ntype: functional\nphases: [5a]\nfrom: [UC1]\n---\n\nThe rig shall show the pressure.\n\nVerification: test\n\nWhy: nobody guesses whether the rig is safe to open.\n"},
			want: []string{`a.md:1 F2 no "Adds: ..."`}},
		"a part of a file": {places: "3.2 = SPEC.md#Requirements", files: map[string]string{"SPEC.md": "# Spec\n\nWords.\n\n## Requirements\n\n" + off + "\n## After\n\n- F3: no part of it\n"},
			want: []string{`SPEC.md:7 F2 "Phase:" has none of`, `SPEC.md:7 F2 no "Why: ..."`}},
	} {
		x, set, write, _, _ := installed(t)
		at := func(p string) string { return dir + p }
		if c.places != "" {
			set(c.places)
			at = func(p string) string { return p }
		}
		names := slices.Sorted(maps.Keys(c.files))
		for _, p := range names {
			write(at(p), c.files[p])
		}
		for _, p := range names {
			run(x, "", "check", at(p))
		}
		o, err := checks.Open(x)
		if err != nil {
			t.Fatal(err)
		}
		step := "" // what the end of 3.2 refuses with; it is asked here, for se 3.2 itself waits for two gates
		model, err := state.Model(x.Files, x.VCS)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range model {
			if s.ID == "3.2" {
				lacks, err := wstate.Missing(s.Holds, x.Files)
				if err != nil {
					t.Fatal(err)
				}
				step = strings.Join(lacks, "; ")
			}
		}
		if step == "" {
			t.Fatalf("%s: the end of 3.2 has nothing to say, and each case lacks something as a whole", name)
		}
		got := 0
		for _, f := range o.Findings {
			if f.Rule != "chk-105" {
				continue
			}
			got++
			if f.Severity != "error" || !strings.Contains(step, f.Cause) {
				t.Errorf("%s: the finding %s %q, and the end of the step says %q", name, f.Severity, f.Cause, step)
			}
			if !slices.ContainsFunc(c.want, func(w string) bool {
				place, rest, _ := strings.Cut(w, " ")
				id, fault, _ := strings.Cut(rest, " ")
				return fmt.Sprintf("%s:%d", f.Path, f.Line) == at(place) && strings.HasPrefix(f.Cause, id+" of ") && strings.Contains(f.Cause, fault)
			}) {
				t.Errorf("%s: %s:%d %s; want one of %q", name, f.Path, f.Line, f.Cause, c.want)
			}
		}
		if got != len(c.want) {
			t.Errorf("%s: %d findings; want %q", name, got, c.want)
		}
		if n := len(regexp.MustCompile(`F[0-9]+ of (ch3/|SPEC)`).FindAllString(step, -1)); n != len(c.want) {
			t.Errorf("%s: the end of the step names %d faults of requirements, and the check %d: %q", name, n, len(c.want), step)
		}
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
	if strings.Contains(out, "chk-028") { // a rule of the whole tree is for the push and se check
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

// Where a project's own process has a shape, it names each file with the requirement that it serves, and a test names its requirement in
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
		if f.Rule == "chk-028" {
			got = append(got, f.Path+": "+f.Remedy)
		}
	}
	if len(got) != 1 || !strings.HasPrefix(got[0], "src/stray.py: name the file in docs/shape.md") {
		t.Errorf("trace findings %q; want the one of src/stray.py", got)
	}
}
