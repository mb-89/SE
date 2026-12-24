package testsel

import (
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/resolve"
	"se/internal/testkit/hubkit"
)

const (
	feeReqs  = "# Requirements\n\n- R1: a day costs at most 15 euros\n- R2: the first hour is free\n"
	feeTests = "# serves: R1\ndef test_max():\n    assert fee(24) == 15\n\n\n# serves: R2\ndef test_free():\n    assert fee(1) == 0\n"
	feeRun   = "PASSED tests/test_fee.py::test_max\nPASSED tests/test_fee.py::test_free\n2 passed in 0.01s\n"
)

// feeWorld is a small Python project that SE did not make but for its se.yaml: one page of requirements, one test file.
// run is what pytest prints.
func feeWorld(t *testing.T) (x doorset.IO, write func(p, text string), run *string) {
	t.Helper()
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/r"})
	write = func(p, text string) {
		t.Helper()
		if err := tree.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	write("se.yaml", "{}\n")
	write("docs/requirements.md", feeReqs)
	write("fee.py", "def fee(h): return 15\n")
	write("tests/test_fee.py", feeTests)
	g := vcs.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	p, out := programs.NewFake(), feeRun
	p.TeachProgram("pytest", func([]string, string) sio.Result { return sio.Result{Stdout: out} })
	c := clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))
	m := hubkit.Machine(t, c)
	h := hub.NewLazy(func() (*hub.Bus, error) { return hubkit.Open(t, m, c) })
	t.Cleanup(h.Close)
	return doorset.IO{Files: tree, VCS: g, Programs: p, Clock: c, Harness: harness.NewFake(nil), Hub: h,
		Calls: doorset.Calls{"E7.holds": HoldsCall}}, write, &out
}

func reqStates(t *testing.T, x doorset.IO) string {
	t.Helper()
	vs, _, _, err := checks.Requirements(x)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, v := range vs {
		out = append(out, v.Req.ID+" "+v.State)
	}
	return strings.Join(out, ", ")
}

// The case of the experiment with no commit between: the tests are new and pass, the person changes the text, and
// se test is green again. Its answer names the suspect with both texts, and the finding chk-027 is open until the test
// changes.
func TestSeTestTellsTheSuspect(t *testing.T) {
	x, write, _ := feeWorld(t)
	write("tests/test_fee.py", feeTests+"\n\ndef test_new():\n    pass\n")
	a := Test(x, []string{"--all"}, nil)
	if !strings.Contains(a.Result, "requirements fine: 2 requirements, each with a test that fits its text and passed") {
		t.Fatalf("the first run:\n%s", a.Result)
	}
	write("docs/requirements.md", strings.Replace(feeReqs, "15", "20", 1))
	x.Clock.(*clock.Fake).Advance(time.Minute)
	a = Test(x, []string{"--all"}, nil)
	for _, l := range []string{"requirements NOT fine: 1 of 2 requirements (1 suspect); se check --trace names each",
		"R1 suspect (docs/requirements.md:3)", "a day costs at most 15 euros", "a day costs at most 20 euros"} {
		if !strings.Contains(a.Result, l) {
			t.Errorf("no %q in\n%s", l, a.Result)
		}
	}
	open := func() bool {
		o, err := checks.Open(x)
		if err != nil {
			t.Fatal(err)
		}
		return slices.ContainsFunc(o.Findings, func(f checks.Finding) bool { return f.Rule == "chk-027" })
	}
	if !open() {
		t.Error("no open finding chk-027")
	}
	x.Clock.(*clock.Fake).Advance(time.Minute)
	Test(x, []string{"--all"}, nil)
	if got := reqStates(t, x); got != "R1 suspect, R2 fine" {
		t.Errorf("one more run changes the state: %s", got)
	}
	write("tests/test_fee.py", strings.Replace(feeTests, "== 15", "== 20", 1))
	x.Clock.(*clock.Fake).Advance(time.Minute)
	Test(x, []string{"--all"}, nil)
	if got := reqStates(t, x); got != "R1 fine, R2 fine" || open() {
		t.Errorf("after the test changed: %s, open %v", got, open())
	}
}

// A result holds for the code it ran on: a change of a page leaves it, a change of the code ends it, and a failed test
// stays failed. What pytest leaves behind is no change.
func TestResultsHoldForTheCode(t *testing.T) {
	x, write, out := feeWorld(t)
	if got := reqStates(t, x); got != "R1 not run, R2 not run" {
		t.Errorf("before any run: %s", got)
	}
	Test(x, []string{"--all"}, nil)
	write("README.md", "# Fees\n")
	write("tests/__pycache__/x.pyc", "x")
	write(".testmondata", "x")
	if got := reqStates(t, x); got != "R1 fine, R2 fine" {
		t.Errorf("a page changed: %s", got)
	}
	write("fee.py", "def fee(h): return 20\n")
	if got := reqStates(t, x); got != "R1 not run, R2 not run" {
		t.Errorf("the code changed: %s", got)
	}
	*out = "PASSED tests/test_fee.py::test_free\nFAILED tests/test_fee.py::test_max - assert 20 == 15\n1 failed, 1 passed in 0.01s\n"
	Test(x, []string{"--all"}, nil)
	if got := reqStates(t, x); got != "R1 test failed, R2 fine" {
		t.Errorf("a test failed: %s", got)
	}
	// pytest-testmon leaves out the tests that the change does not touch: their pass holds
	write("fee.py", "def fee(h): return 15\n\n")
	*out = "PASSED tests/test_fee.py::test_max\n1 passed, 1 deselected in 0.01s\n"
	Test(x, nil, nil)
	if got := reqStates(t, x); got != "R1 fine, R2 fine" {
		t.Errorf("a selected run: %s", got)
	}
}

// Go: a pass for the inputs of the test holds, whatever else changed.
func TestGoResultsHoldForTheInputs(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	x.Calls = doorset.Calls{"E7.holds": HoldsCall}
	_ = tree.Seed("reqs.md", []byte("- R1: a\n- R2: b\n"))
	_ = tree.Seed("a/a_test.go", []byte("package a\n\nimport \"testing\"\n\n// serves: R1\nfunc TestA(t *testing.T) {}\n\nfunc TestA2(t *testing.T) {}\n"))
	_ = tree.Seed("b/b_test.go", []byte("package b_test\n\nimport \"testing\"\n\n// serves: R2\nfunc TestB(t *testing.T) {}\n"))
	p.Teach("go test -json -count=1 -run ^(TestA2|TestB)$ m/a m/b", sio.Result{Stdout: `{"Action":"pass","Package":"m/a","Test":"TestA2"}
{"Action":"pass","Package":"m/a"}
{"Action":"pass","Package":"m/b","Test":"TestB"}
{"Action":"pass","Package":"m/b"}
`})
	p.Teach("go test -json -count=1 -run ^(TestA|TestA2|TestB)$ m/a m/b", sio.Result{Stdout: `{"Action":"pass","Package":"m/a","Test":"TestA"}
{"Action":"pass","Package":"m/a","Test":"TestA2"}
{"Action":"pass","Package":"m/a"}
{"Action":"pass","Package":"m/b","Test":"TestB"}
{"Action":"pass","Package":"m/b"}
`})
	Test(x, []string{"--all"}, nil)
	if got := reqStates(t, x); got != "R1 fine, R2 fine" {
		t.Fatalf("after the run: %s", got)
	}
	_ = tree.Seed("c/c.go", []byte("package c\n\n// C changed.\n")) // b builds from c
	if got := reqStates(t, x); got != "R1 fine, R2 not run" {
		t.Errorf("after a change of c: %s", got)
	}
	x.Clock.(*clock.Fake).Advance(time.Minute)
	Test(x, []string{"a/a_test.go::TestA2", "b"}, nil) // on the new code, and not TestA
	if got := reqStates(t, x); got != "R1 fine, R2 fine" {
		t.Errorf("after a run of its neighbour: %s", got)
	}
}

// se test --all runs the test command of the project too, so the push of the same code does not. A bare call of a runner
// that SE has is that run itself.
func TestEveryTestRunsTheTestCommand(t *testing.T) {
	x, write, _ := feeWorld(t)
	runs, exit := 0, 0
	x.Programs.(*programs.Fake).TeachProgram("sh", func([]string, string) sio.Result {
		runs++
		return sio.Result{Exit: exit, Stdout: "done\n"}
	})
	for _, c := range []struct {
		command string
		exit    int
		runs    int
		tells   string
	}{
		{"", 0, 0, ""},
		{"pytest -q", 0, 0, ""},
		{"make check", 1, 1, ""},
		{"make check", 0, 1, "the project's tests pass: make check"},
	} {
		write("se.yaml", "components: {se: {config: {sentinel: {tests.command: \""+c.command+"\"}}}}\n")
		runs, exit = 0, c.exit
		a := Test(x, []string{"--all"}, nil)
		red := slices.ContainsFunc(a.Warnings, func(n cli.Note) bool { return strings.Contains(n.Cause, "the project's tests fail: make check") })
		if runs != c.runs || red != (c.exit != 0) || !strings.Contains(a.Result, c.tells) {
			t.Errorf("%q with exit %d: %d runs, %+v", c.command, c.exit, runs, a)
		}
		if ran, _, no, err := RunCommand(x, c.command); c.command != "" && c.exit == 0 && (ran || no != nil || err != nil) {
			t.Errorf("%q: the push runs it again: %v %v %v", c.command, ran, no, err)
		}
	}
}

// The test command of the project passed: each test that serves a requirement counts as passed on this code. A test that se
// test saw fail on the same code stays failed, also when a page changed since.
// serves: F31.b
func TestAKeptFailStays(t *testing.T) {
	x, write, out := feeWorld(t)
	*out = "PASSED tests/test_fee.py::test_free\nFAILED tests/test_fee.py::test_max - assert 20 == 15\n1 failed, 1 passed in 0.01s\n"
	Test(x, []string{"--all"}, nil)
	for _, page := range []string{"", "a page\n"} {
		if page != "" {
			write("README.md", page)
		}
		x.Clock.(*clock.Fake).Advance(time.Minute)
		commandPasses(t, x)
		if got := reqStates(t, x); got != "R1 test failed, R2 fine" {
			t.Errorf("with the page %q: %s", page, got)
		}
	}
	write("fee.py", "def fee(h): return 15\n\n")
	if got := reqStates(t, x); got != "R1 not run, R2 not run" {
		t.Errorf("the code changed: %s", got)
	}
	x.Clock.(*clock.Fake).Advance(time.Minute)
	commandPasses(t, x)
	if got := reqStates(t, x); got != "R1 fine, R2 fine" {
		t.Errorf("the command passed on the new code: %s", got)
	}
}

// commandPasses says to SE that the test command of the project passed on the code as it is.
func commandPasses(t *testing.T, x doorset.IO) {
	t.Helper()
	code, err := Code(x)
	if err != nil {
		t.Fatal(err)
	}
	if no, err := AllPass(x, code); no != nil || err != nil {
		t.Fatal(no, err)
	}
}

// A test that se test saw skip itself on this code did not run, whatever the test command of the project says after it.
// serves: F31.b
func TestASkippedTestIsNotPassedByTheCommand(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	x.Calls = doorset.Calls{"E7.holds": HoldsCall}
	_ = tree.Seed("reqs.md", []byte("- R1: a\n- R2: b\n"))
	_ = tree.Seed("a/a_test.go", []byte("package a\n\nimport \"testing\"\n\n// serves: R1\nfunc TestA(t *testing.T) {}\n"))
	_ = tree.Seed("b/b_test.go", []byte("package b_test\n\nimport \"testing\"\n\n// serves: R2\nfunc TestB(t *testing.T) {}\n"))
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		if args[0] == "list" {
			return sio.Result{Stdout: goList}
		}
		return sio.Result{Stdout: `{"Action":"output","Package":"m/a","Test":"TestA","Output":"    a_test.go:5: needs the pump\n"}
{"Action":"skip","Package":"m/a","Test":"TestA"}
{"Action":"pass","Package":"m/a"}
{"Action":"pass","Package":"m/b","Test":"TestB"}
{"Action":"pass","Package":"m/b"}
`}
	})
	Test(x, []string{"--all"}, nil)
	for _, page := range []string{"", "a page\n"} { // a page is no code, and another tree
		if page != "" {
			_ = tree.Seed("README.md", []byte(page))
		}
		x.Clock.(*clock.Fake).Advance(time.Minute)
		commandPasses(t, x)
		if got := reqStates(t, x); got != "R1 not run, R2 fine" {
			t.Errorf("the command passed after a skip, with the page %q: %s", page, got)
		}
	}
}

// Where the person edits the code while the tests run, nobody knows which code passed: SE keeps no pass, says so, and a push runs
// the command again.
// serves: F31.b
func TestAnEditDuringTheTestsKeepsNoPass(t *testing.T) {
	x, write, _ := feeWorld(t)
	write("se.yaml", "components: {se: {config: {sentinel: {tests.command: \"make check\"}}}}\n")
	edit := true
	p := programs.NewFake()
	p.Missing("pytest")
	p.TeachProgram("sh", func([]string, string) sio.Result {
		if edit {
			write("fee.py", "def fee(h): return 99\n")
		}
		return sio.Result{Stdout: "done\n"}
	})
	x.Programs = p
	a := Test(x, []string{"--all"}, nil)
	if !slices.ContainsFunc(a.Warnings, func(n cli.Note) bool { return strings.Contains(n.Cause, "changed while the project's tests ran") }) {
		t.Errorf("no word of the edit: %+v", a)
	}
	if got := reqStates(t, x); got != "R1 not run, R2 not run" {
		t.Errorf("after an edit during the command: %s", got)
	}
	edit = false
	if ran, _, no, err := RunCommand(x, "make check"); !ran || no != nil || err != nil {
		t.Errorf("the next run: %v %v %v; want the command to run again", ran, no, err)
	}

	x, write, _ = feeWorld(t) // the same with a runner of SE
	p = programs.NewFake()
	p.TeachProgram("pytest", func([]string, string) sio.Result {
		write("fee.py", "def fee(h): return 99\n")
		return sio.Result{Stdout: feeRun}
	})
	x.Programs = p
	Test(x, []string{"--all"}, nil)
	if got := reqStates(t, x); got != "R1 not run, R2 not run" {
		t.Errorf("after an edit during pytest: %s", got)
	}
}

// In a project whose tests SE cannot run, se test --all counts the pass of the project's test command, at once and in its answer.
// serves: F31.b
func TestTheCommandStandsForAMissingRunner(t *testing.T) {
	x, write, _ := feeWorld(t)
	write("se.yaml", "components: {se: {config: {sentinel: {tests.command: \"make check\"}}}}\n")
	p, exit := programs.NewFake(), 1
	p.Missing("pytest")
	p.TeachProgram("sh", func([]string, string) sio.Result { return sio.Result{Exit: exit, Stdout: "done\n"} })
	x.Programs = p
	Test(x, []string{"--all"}, nil)
	if got := reqStates(t, x); got != "R1 not run, R2 not run" {
		t.Errorf("the command failed: %s", got)
	}
	exit = 0
	x.Clock.(*clock.Fake).Advance(time.Minute)
	a := Test(x, []string{"--all"}, nil)
	if got := reqStates(t, x); got != "R1 fine, R2 fine" || !strings.Contains(a.Result, "requirements fine: 2 requirements") {
		t.Errorf("the command passed: %s\n%s", got, a.Result)
	}
}

// counted counts the reads of each file.
type counted struct {
	sio.Files
	reads map[string]int
}

func (c counted) Read(p string) ([]byte, error) {
	c.reads[p]++
	return c.Files.Read(p)
}

// A slow disk pays for each read: to keep the pass of the command, SE reads a file of the code once for its hash and once for the
// tests in it.
func TestAPassReadsTheCodeOnce(t *testing.T) {
	x, _, _ := feeWorld(t)
	code, err := Code(x)
	if err != nil {
		t.Fatal(err)
	}
	c := counted{x.Files, map[string]int{}}
	x.Files = c
	if _, err := AllPass(x, code); err != nil {
		t.Fatal(err)
	}
	if n := c.reads["fee.py"]; n > 2 {
		t.Errorf("fee.py was read %d times; want 2 at most", n)
	}
}

// The same with Go alone: a test whose files changed while it ran has no pass, neither for the code of now nor for that of before.
// serves: F31.b
func TestAnEditDuringAGoRunKeepsNoPass(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	x.Calls = doorset.Calls{"E7.holds": HoldsCall}
	_ = tree.Seed("reqs.md", []byte("- R1: a\n- R2: b\n"))
	_ = tree.Seed("a/a_test.go", []byte("package a\n\nimport \"testing\"\n\n// serves: R1\nfunc TestA(t *testing.T) {}\n"))
	_ = tree.Seed("b/b_test.go", []byte("package b_test\n\nimport \"testing\"\n\n// serves: R2\nfunc TestB(t *testing.T) {}\n"))
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		if args[0] == "list" {
			return sio.Result{Stdout: goList}
		}
		_ = tree.Seed("a/a.go", []byte("package a\n\n// by the person\n"))
		return sio.Result{Stdout: `{"Action":"pass","Package":"m/a","Test":"TestA"}
{"Action":"pass","Package":"m/a"}
{"Action":"pass","Package":"m/b","Test":"TestB"}
{"Action":"pass","Package":"m/b"}
`}
	})
	Test(x, []string{"--all"}, nil)
	if got := reqStates(t, x); got != "R1 not run, R2 fine" {
		t.Errorf("the code of now: %s", got)
	}
	_ = tree.Seed("a/a.go", []byte("package a\n"))
	if got := reqStates(t, x); got != "R1 not run, R2 fine" {
		t.Errorf("the code of before: %s", got)
	}
}
