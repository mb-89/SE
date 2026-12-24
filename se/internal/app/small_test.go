package app

import (
	"slices"
	"strings"
	"testing"

	"se/internal/checks"
	"se/internal/checks/store"
	sio "se/internal/io"
	"se/internal/io/programs"
	"se/internal/process"
	"se/internal/state"
	"se/internal/state/session"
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
	st, err := session.ReadStatus(x)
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
		{"acceptance", "docs/acceptance.md", goodAcceptance, "the work is done\nto bring it to the others: se push; to make a version of it"},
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

// A dropped requirement leaves nothing behind: its test and its result stop their steps. Where only its name stands, SE names the
// place and stops nothing: it can be a resistor R2, or the reason why it went. A resistor R12 is not even named.
func TestADroppedRequirementLeavesNothingBehind(t *testing.T) {
	x, write, tests := small(t)
	end := func(id, p, text, want string) {
		t.Helper()
		switch id {
		case "red":
			tests(1, "Ran 1 test in 0.000s\nFAILED (failures=1)")
		case "build":
			tests(0, "Ran 2 tests in 0.001s\nOK")
		}
		write(p, text)
		code, out, errs := run(x, "", id)
		if (code == 0) != (want == "") || !strings.Contains(errs, want) {
			t.Fatalf("se %s: %d %q %q; want %q", id, code, out, errs, want)
		}
	}
	named := func(id, p, text, want string) { // the step ends, and its answer names the place
		t.Helper()
		write(p, text)
		if code, out, errs := run(x, "", id); code != 0 || !strings.Contains(out+errs, want) || strings.Contains(out+errs, "R12") {
			t.Fatalf("se %s: %d %q %q; want the warning %q", id, code, out, errs, want)
		}
	}
	const code = goodCode + "\n# the divider R2 = 4.7 kOhm sets the pump; R12 is a resistor too\n"
	end("need", "docs/need.md", goodNeed, "")
	end("shape", "docs/shape.md", goodShape, "")
	end("red", "tests/test_dupes.py", goodTest, "")
	end("build", "src/dupes.py", code, "")
	end("acceptance", "docs/acceptance.md", goodAcceptance, "")
	r2 := func(text string) string { // the text without the line of R2
		var keep []string
		for _, l := range strings.Split(text, "\n") {
			if !strings.Contains(l, "R2:") && !strings.Contains(l, "r2_") {
				keep = append(keep, l)
			}
		}
		return strings.Join(keep, "\n")
	}
	const left, names = " still has R2, which docs/need.md dropped", " still names R2, which docs/need.md dropped"
	end("need", "docs/need.md", r2(goodNeed), "")
	named("shape", "docs/shape.md", strings.Replace(goodShape, " (R2)", "", 1)+"\nR2, no change of a file, was dropped: the folder is a copy.\n", "docs/shape.md"+names)
	end("red", "tests/test_dupes.py", goodTest+"\n", "tests/"+left)
	end("red", "tests/test_dupes.py", r2(goodTest), "")
	tests(0, "Ran 1 test in 0.001s\nOK")
	named("build", "src/dupes.py", code+"\n", "src/"+names)
	end("acceptance", "docs/acceptance.md", goodAcceptance+"\n", "docs/acceptance.md"+left)
	end("acceptance", "docs/acceptance.md", r2(goodAcceptance), "")
}

// The need and the shape are the person's: with an agent they end with the words of the person, and only those two do.
func TestTheNeedAndTheShapeWaitForThePerson(t *testing.T) {
	x, write, tests := small(t)
	x.Programs.(*programs.Fake).Headless = true // no terminal of a person
	tests(1, "Ran 1 test in 0.000s\nFAILED (failures=1)")
	for _, s := range [][3]string{{"need", "docs/need.md", goodNeed}, {"shape", "docs/shape.md", goodShape}} {
		write(s[1], s[2])
		if code, _, errs := run(x, "", s[0]); code == 0 || !strings.Contains(errs, "step "+s[0]+" waits for the yes of the person") {
			t.Errorf("se %s with no yes: %d %q", s[0], code, errs)
		}
		if code, _, errs := run(x, "", s[0], "--decided", "what it does", "--yes", "yes, so"); code != 0 {
			t.Errorf("se %s with the yes: %d %q", s[0], code, errs)
		}
	}
	write("tests/test_dupes.py", goodTest)
	if code, _, errs := run(x, "", "red"); code != 0 {
		t.Errorf("se red: %d %q; the person is not asked there", code, errs)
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
	open := func() []store.Finding {
		o, err := store.Open(x)
		if err != nil {
			t.Fatal(err)
		}
		return slices.DeleteFunc(o.Findings, func(f store.Finding) bool { return !testsel.Waits(f.Rule) })
	}
	if err := store.ReportFinding(x, store.Finding{Rule: testsel.AffectedRule, Path: "tests/test_dupes.py", Severity: "error",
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
	// story 3, played: the word that the step still holds makes no red test green
	tests(1, "Ran 2 tests in 0.001s\nFAILED (failures=1)")
	if code, _, errs := run(x, "", "step", "done", "build", "--reason", "it holds"); code != 2 || !strings.Contains(errs, "the tests fail") {
		t.Errorf("step done with red tests: %d %q", code, errs)
	}
	tests(0, "Ran 2 tests in 0.001s\nOK")
	if code, _, errs := run(x, "", "step", "done", "build", "--reason", "it holds"); code != 0 {
		t.Errorf("step done with green tests: %d %q", code, errs)
	}
	// a test repaired after the build passes at once: that is no first red run
	write("tests/test_dupes.py", goodTest+"\n    # clearer\n")
	if code, _, errs := run(x, "", "red"); code != 0 {
		t.Errorf("a repaired test after the build: %q", errs)
	}
}

// tracedTest is goodTest with the requirement that each test serves.
var tracedTest = strings.NewReplacer("    def test_r1", "    # serves: R1\n    def test_r1", "    def test_r2", "    # serves: R2\n    def test_r2").Replace(goodTest)

// The step build ran the tests of the project, so the trace counts them as passed, until the code changes. A run of se test
// after it finds nothing to run, and takes nothing away.
// serves: F31.b, F29.a
func TestTheBuildStepCountsForTheTrace(t *testing.T) {
	x, write, tests := small(t)
	trace := func(when, want string) {
		t.Helper()
		if _, out, errs := run(x, "", "check", "--trace"); !strings.Contains(out, want) {
			t.Errorf("%s: %q %q, want %q", when, out, errs, want)
		}
	}
	for _, s := range [][3]string{{"need", "docs/need.md", goodNeed}, {"shape", "docs/shape.md", goodShape}, {"red", "tests/test_dupes.py", tracedTest}} {
		tests(1, "Ran 2 tests in 0.001s\nFAILED (failures=2)")
		write(s[1], s[2])
		if code, _, errs := run(x, "", s[0]); code != 0 {
			t.Fatalf("se %s: %q", s[0], errs)
		}
	}
	trace("red keeps no pass", "NOT fine: 2 of 2 requirements (2 not run)")
	write("src/dupes.py", goodCode)
	tests(0, "Ran 2 tests in 0.001s\nOK")
	if code, _, errs := run(x, "", "build"); code != 0 {
		t.Fatalf("se build: %q", errs)
	}
	const fine = "fine: 2 requirements, each with a test that fits its text and passed"
	trace("after the build", fine)
	if _, out, errs := run(x, "", "test"); !strings.Contains(out, "NO TEST RAN: no file changed since HEAD") {
		t.Errorf("se test after the build: %q %q", out, errs)
	}
	trace("after se test", fine)
	write("src/dupes.py", goodCode+"\n\ndef more():\n    return 1\n")
	trace("the code changed", "NOT fine: 2 of 2 requirements (2 not run)")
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
	st, err := session.ReadStatus(x)
	if err != nil {
		t.Fatal(err)
	}
	if st.Is("need", "green") || st.Next == nil || st.Next.ID != "need" {
		t.Fatalf("a hand checkpoint of {} made need %v", st.Green)
	}
	found := false
	for _, f := range st.Found {
		found = found || f.Rule == session.OutputRule && f.Path == "docs/need.md" && strings.Contains(f.Cause, "Who and why")
	}
	if !found {
		t.Errorf("no finding names what docs/need.md lacks: %+v", st.Found)
	}
	if _, _, errs := run(x, "", "state"); errs != "" || !strings.Contains(findingsOf(x), session.OutputRule) {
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
		return strings.Contains(findingsOf(x), session.OutputRule)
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
	if err := tree.Seed("se.yaml", []byte("project: {}\ncomponents: {se: {config: {process: {process.size: full}}}}\n")); err != nil {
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
	for i, s := range model {
		st, err := session.ReadStatus(x)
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
		if s.Gate {
			if st, err := session.ReadStatus(x); err != nil || st.Next == nil || st.Next.ID != s.ID {
				t.Fatalf("%s passed with no bless of the person: next is %+v, %v", s.ID, st.Next, err)
			}
			blesses(t, x, s.ID)
		}
	}
	if code, out, _ := run(x, "", "state"); code != 0 || !strings.Contains(out, "the work is done") {
		t.Errorf("at the end: %d %q", code, out)
	}
}

// A project that worked in the full process before there were sizes sets none: its commits say it, so it does not start
// again at the first step of the small one. The first start says so once, with the name of the setting.
func TestAProjectOfTheFullProcessGoesOn(t *testing.T) {
	for _, c := range []struct{ name, step, output, yaml, want string }{
		{"a step of the full process", "6.4", "ch6/work-packages/a.md", "project: {}\n", process.Full},
		{"a step with no output in its commit", "6.4", "notes/a.txt", "project: {}\n", process.Small},
		{"a step of the process before the sizes, with the id of another one now", "6.1", "ch6/contracts.json", "project: {}\n", process.Small},
		{"a step of the small process", "need", "docs/need.md", "project: {}\n", process.Small},
		{"the person took the small one", "6.4", "ch6/work-packages/a.md", "project: {}\ncomponents: {se: {config: {process: {process.size: small}}}}\n", process.Small},
	} {
		t.Run(c.name, func(t *testing.T) {
			x, write, _ := small(t)
			write("se.yaml", c.yaml)
			write(c.output, "a\n")
			if _, err := x.VCS.Commit("a step", sio.Trailers{{Key: "SE-Step", Value: c.step}}, []string{"se.yaml", c.output}); err != nil {
				t.Fatal(err)
			}
			st, err := session.ReadStatus(x)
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
	write("se.yaml", "project: {}\ncomponents: {se: {config: {process: {process.size: full}}}}\n")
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
		o, err := store.Open(x)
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
	o, err := store.Open(x)
	if err != nil || !slices.ContainsFunc(o.Findings, func(f store.Finding) bool { return f.Rule == checks.ExampleRule }) {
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
	o, err := store.Open(x)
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
