package testsel

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/io/vcs"
)

// red gives what a release reads of a suite: why it stops, by the causes and the findings, and "" when all is green.
func red(o Outcome, err error) string {
	if err != nil {
		return err.Error()
	}
	var out []string
	for _, n := range o.Unknown {
		out = append(out, n.Cause)
	}
	for _, f := range o.Found {
		out = append(out, f.Path+": "+f.Cause)
	}
	return strings.Join(append(out, o.FailedIDs()...), "; ")
}

// committed puts the files into the tree and commits them, and gives every file of HEAD.
func committed(t *testing.T, x sio.IO, tree *files.Fake, texts map[string]string) []string {
	t.Helper()
	for p, text := range texts {
		_ = tree.Seed(p, []byte(text))
	}
	if len(texts) > 0 {
		if _, err := x.VCS.(*vcs.Fake).CommitAll("x", false); err != nil {
			t.Fatal(err)
		}
	}
	fs, err := x.VCS.Files("HEAD")
	if err != nil {
		t.Fatal(err)
	}
	return fs
}

// What the environment can leave out stops the suite of a release, before a test runs. A flag that changes no result does not.
//
// serves: F15.b
func TestAFilterInTheEnvironmentStopsARelease(t *testing.T) {
	const goEnv = "env -json GOFLAGS GOOS GOARCH GOHOSTOS GOHOSTARCH"
	for says, c := range map[string]struct{ flags, system, pytest string }{
		"-run=^$ in GOFLAGS can leave tests out": {flags: "-mod=mod -run=^$"},
		"-skip=TestA in GOFLAGS":                 {flags: "-skip=TestA"},
		"-short in GOFLAGS":                      {flags: "-short"},
		"-tags=x in GOFLAGS":                     {flags: "-tags=x"},
		"-exec=true in GOFLAGS":                  {flags: "-exec=true"},
		"-modfile=/x/go.mod in GOFLAGS":          {flags: "-modfile=/x/go.mod"},
		"go builds for windows/amd64":            {system: "windows"},
		"PYTEST_ADDOPTS=-k ok can leave":         {pytest: "-k ok"},
		"":                                       {flags: "-timeout=60m -mod=mod -p=2 -race -ldflags=-s -vet=off -shuffle=on -parallel=2", pytest: "--color=yes --tb short -q"},
	} {
		x, tree, p, _ := goWorld(t)
		var runs []string
		p.TeachProgram("go", goPasses(&runs, nil))
		p.TeachProgram("pytest", func([]string, string) sio.Result {
			return sio.Result{Stdout: "PASSED tests/test_x.py::test_x\n1 passed in 0.01s\n"}
		})
		system := c.system
		if system == "" {
			system = "linux"
		}
		p.Teach(programs.Line("go", strings.Fields(goEnv)), sio.Result{Stdout: `{"GOFLAGS": "` + c.flags + `", "GOOS": "` + system + `", "GOARCH": "amd64", "GOHOSTOS": "linux", "GOHOSTARCH": "amd64"}`})
		x.Env = map[string]string{"PYTEST_ADDOPTS": c.pytest}
		var texts map[string]string
		if c.pytest != "" {
			texts = map[string]string{"tests/test_x.py": "def test_x():\n    pass\n"}
		}
		got := red(All(x, committed(t, x, tree, texts), "t1"))
		if (says == "") != (got == "") || !strings.Contains(got, says) || says != "" && len(runs) > 0 {
			t.Errorf("%+v: %q, %d runs; want %q", c, got, len(runs), says)
		}
	}
}

// The test command of the project runs in the suite of a release, also when it passed on the same code before; green, it stands for what
// SE has no runner for.
//
// serves: F15.b
func TestTheCommandOfTheProjectRunsInARelease(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", goPasses(&runs, nil))
	exit, ran := 0, 0
	p.TeachProgram("sh", func([]string, string) sio.Result { ran++; return sio.Result{Exit: exit, Stdout: "it says no\n"} })
	fs := committed(t, x, tree, map[string]string{"lib.rs": "fn f() {}\n"})
	if got := red(All(x, fs, "t1")); !strings.Contains(got, "tests not run: SE has no test runner for rust") {
		t.Errorf("without a command: %q", got)
	}
	fs = committed(t, x, tree, map[string]string{"se.yaml": "components: {se: {config: {checks: {tests.command: \"sh check.sh\"}}}}\n"})
	for n := range 2 {
		o, err := All(x, fs, "t2")
		if got := red(o, err); got != "" || o.Command != "sh check.sh" || !slices.Equal(o.NotRun, []string{"rust"}) || ran != n+1 {
			t.Errorf("the command is green: %q, %+v, %d runs", got, o.NotRun, ran)
		}
	}
	exit = 1
	if o, err := All(x, fs, "t2"); red(o, err) != "the project's tests fail: sh check.sh ended with exit 1: it says no" || !o.RedCommand { // and no word to name a command
		t.Errorf("the command is red: %+v, %v", o, err)
	}
}

// A test file that no runner takes is named, whatever its language, and the release stops. What only looks like one does not stop it, and code of
// a language with no test that ran has a line in the report.
//
// serves: F15.b
func TestATestThatNobodyRunsIsNamed(t *testing.T) {
	for _, c := range []struct{ file, text, stops, untested string }{
		{"test/lib.js", "const test = require('node:test');\ntest('a', () => {});\n", "test/lib.js", "javascript"},
		{"src/lib.mjs", "import t from \"node:test\";\nt(\"a\", () => {});\n", "src/lib.mjs", ""},
		{"src/lib.test.mjs", "import { expect } from 'x';\nit('a', () => {});\n", "src/lib.test.mjs", ""},
		{"app/tests.py", "class TestA(TestCase):\n    def test_a(self): pass\n", "app/tests.py", "python"},
		{"src/lib_test.cc", "TEST(A, B) {}\n", "src/lib_test.cc", ""},
		{"src/FeeSpec.scala", "class FeeSpec\n", "src/FeeSpec.scala", ""},
		{"tests/git.bats", "@test \"a\" {\n}\n", "tests/git.bats", ""},
		{"tool.py", "print(1)\n", "", "python (tool.py)"},
		{"tests/conftest.py", "import pytest\n@pytest.fixture\ndef test_client():\n    pass\n", "", "python"},
		{"tests/helpers.py", "class BaseTest:\n    pass\n", "", "python"},
		{"tests/data.py", "def testdata_path():\n    pass\n", "", "python"},
		{"docs/page.js", "test('a')\n", "", ""},
		{"testdata/x/b.js", "test('a')\n", "", ""},
		{"notes/test_plan.md", "a plan\n", "", ""},
		{"a/a_windows_test.go", "package a\n\nimport \"testing\"\n\nfunc TestW(t *testing.T) {}\n", "", ""},
	} {
		x, tree, prog, _ := goWorld(t)
		var runs []string
		prog.TeachProgram("go", goPasses(&runs, nil))
		prog.TeachProgram("pytest", func([]string, string) sio.Result { return sio.Result{Exit: 5} })
		prog.TeachProgram("jest", func([]string, string) sio.Result {
			return sio.Result{Stdout: `{"numTotalTests": 0, "testResults": []}`}
		})
		o, err := All(x, committed(t, x, tree, map[string]string{c.file: c.text}), "t1")
		want := ""
		if c.stops != "" {
			want = c.stops + ": tests not run: no runner of SE takes " + c.stops
		}
		if got := red(o, err); got != want {
			t.Errorf("%s: %q; want %q", c.file, got, want)
		}
		if got := strings.Join(o.Untested, ", "); !strings.Contains(got, c.untested) || (got == "") != (c.untested == "") {
			t.Errorf("%s: the languages without a test are %q; want %q", c.file, got, c.untested)
		}
		if elsewhere := c.file == "a/a_windows_test.go"; elsewhere != slices.Contains(o.Elsewhere, c.file) {
			t.Errorf("%s: for another system: %q", c.file, o.Elsewhere)
		}
	}
}

// A test that was to run and gave no result stops a release: nobody knows whether it passes. The project settles it with its own command, as
// where a test needs cgo.
func TestATestWithNoResultStopsARelease(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	p.TeachProgram("go", func([]string, string) sio.Result {
		return sio.Result{Stdout: `{"Action":"pass","Package":"m/a","Test":"TestA"}` + "\n" + `{"Action":"pass","Package":"m/a"}` + "\n" + `{"Action":"pass","Package":"m/b"}` + "\n"}
	})
	if got := red(All(x, committed(t, x, tree, nil), "t1")); !strings.Contains(got, "a/a_test.go: tests not run: go gave no result for TestA2") || !strings.Contains(got, "b/b_test.go: tests not run: go gave no result for TestB") {
		t.Error(got)
	}
	p.TeachProgram("sh", func([]string, string) sio.Result { return sio.Result{} })
	fs := committed(t, x, tree, map[string]string{"se.yaml": "components: {se: {config: {checks: {tests.command: \"go test ./...\"}}}}\n"})
	if o, err := All(x, fs, "t2"); red(o, err) != "" || !slices.Contains(o.NotRun, "a/a_test.go") {
		t.Errorf("with the command of the project: %q, %q", red(o, err), o.NotRun)
	}
}

// A case that skipped itself can have a reason of this machine, so its test runs again in the next release, and the report names it again.
//
// serves: F15.b
func TestAPassWithACaseLeftOutRunsAgain(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	runs := 0
	p.TeachProgram("go", func([]string, string) sio.Result {
		runs++
		return sio.Result{Stdout: `{"Action":"output","Package":"m/a","Test":"TestA/x","Output":"    a_test.go:1: no database\\n"}
{"Action":"skip","Package":"m/a","Test":"TestA/x"}
{"Action":"pass","Package":"m/a","Test":"TestA"}
{"Action":"pass","Package":"m/a","Test":"TestA2"}
{"Action":"pass","Package":"m/b","Test":"TestB"}
`}
	})
	files := committed(t, x, tree, nil)
	for n, reused := range []int{0, 2} {
		if o, err := All(x, files, "t1"); err != nil || o.Reused != reused || runs != n+1 || !strings.Contains(o.Skips, "1 case") {
			t.Errorf("run %d: %d reused, %q, %v; want %d", n+1, o.Reused, o.Skips, err, reused)
		}
	}
}

// The suite of an I/O module needs Git and the network, so also in a release it does not run cut off from them.
func TestAReleaseRunsTheSuiteOfAnIOModuleOutside(t *testing.T) {
	x, tree, p := contractWorld(t)
	fs := committed(t, x, tree, map[string]string{"modules.yaml": "format: modules/1\nmodule:\n  - {name: c, folder: c/, suite: c/contract_test.go, io: true}\n"})
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		if p.InSealed() && strings.Contains(strings.Join(args, " "), "m/c") {
			return sio.Result{Exit: 1, Stdout: `{"Action":"fail","Package":"m/c","Test":"TestContract"}`}
		}
		return sio.Result{Stdout: `{"Action":"pass","Package":"m/c","Test":"TestContract"}` + "\n" + `{"Action":"pass","Package":"m/b","Test":"TestB"}`}
	})
	if o, err := All(x, fs, "t1"); red(o, err) != "" || o.Passed != 2 {
		t.Errorf("%q, %d passed", red(o, err), o.Passed)
	}
}

// What the settings of pytest leave out has a line.
func TestDeselectedTestsAreCounted(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", goPasses(&runs, nil))
	p.TeachProgram("pytest", func([]string, string) sio.Result {
		return sio.Result{Stdout: "PASSED tests/test_x.py::test_x\n1 passed, 2 deselected in 0.01s\n"}
	})
	if o, err := All(x, committed(t, x, tree, map[string]string{"tests/test_x.py": "def test_x():\n    pass\n"}), "t1"); red(o, err) != "" || o.Deselected != 2 {
		t.Errorf("%q, %d", red(o, err), o.Deselected)
	}
}

// limited is a machine whose programs hang: with a limit, each is ended after it.
type limited struct {
	*programs.Fake
	at time.Duration
}

func (l limited) Within(limit time.Duration) sio.Programs { l.at = limit; return l }

func (l limited) Run(name string, args []string, stdin string) (sio.Result, error) {
	if name != "sh" {
		return l.Fake.Run(name, args, stdin)
	}
	if l.at == 0 {
		return sio.Result{}, errors.New("it hangs for ever")
	}
	return sio.Result{Stdout: "at test 7\n"}, &sio.Late{Limit: l.at}
}

// A test command that hangs is ended at the limit of the tests of a package, or at the one that GOFLAGS gives them, and is no pass.
func TestATestCommandThatHangsIsEnded(t *testing.T) {
	for flags, says := range map[string]string{"": "did not end within " + realLimit + "0s: make check", "-v -timeout=2h": "did not end within 2h0m0s: make check", "-timeout=0": "it hangs for ever"} {
		x, _, p, _ := goWorld(t)
		x.Programs, x.Env = limited{Fake: p}, map[string]string{"GOFLAGS": flags}
		_, no, err := RunCommand(x, "make check", true)
		if err != nil || no == nil || !strings.HasSuffix(no.Cause, says) {
			t.Errorf("GOFLAGS=%s: %+v, %v; want %q", flags, no, err, says)
		}
		if b, _ := x.Files.Read(commandOutput); flags != "-timeout=0" && string(b) != "at test 7\n" {
			t.Errorf("GOFLAGS=%s: what it said is kept as %q", flags, b)
		}
	}
}
