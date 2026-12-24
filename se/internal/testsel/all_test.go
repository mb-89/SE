package testsel

import (
	"slices"
	"strings"
	"testing"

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
		"go builds for windows/amd64":            {system: "windows"},
		"PYTEST_ADDOPTS=-k ok can leave":         {pytest: "-k ok"},
		"":                                       {flags: "-timeout=60m -mod=mod -p=2 -race"},
	} {
		x, tree, p, _ := goWorld(t)
		var runs []string
		p.TeachProgram("go", goPasses(&runs, nil))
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
	fs = committed(t, x, tree, map[string]string{"se.yaml": "components: {se: {config: {sentinel: {tests.command: \"sh check.sh\"}}}}\n"})
	for n := range 2 {
		o, err := All(x, fs, "t2")
		if got := red(o, err); got != "" || o.Command != "sh check.sh" || !slices.Equal(o.NotRun, []string{"rust"}) || ran != n+1 {
			t.Errorf("the command is green: %q, %+v, %d runs", got, o.NotRun, ran)
		}
	}
	exit = 1
	if got := red(All(x, fs, "t2")); !strings.Contains(got, "the project's tests fail: sh check.sh ended with exit 1: it says no") {
		t.Errorf("the command is red: %q", got)
	}
}

// A test file that no runner takes, and code of a language with no test, are named; a test of Go for another system is no fault.
//
// serves: F15.b
func TestATestThatNobodyRunsIsNamed(t *testing.T) {
	for p, c := range map[string]struct{ text, says string }{
		"test/lib.js":          {"const test = require('node:test');\ntest('a', () => {});\n", "test/lib.js: tests not run: no runner of SE takes test/lib.js"},
		"src/lib.test.mjs":     {"import test from 'node:test';\ntest('a', () => {});\n", "src/lib.test.mjs: tests not run"},
		"app/tests.py":         {"class TestA(TestCase):\n    def test_a(self): pass\n", "app/tests.py: tests not run"},
		"tool.py":              {"print(1)\n", "tool.py: tests not run: the project has python code, and SE found no test of it"},
		"tests/conftest.py":    {"x = 1\n", "the project has python code"},
		"a/a_windows_test.go":  {"package a\n\nimport \"testing\"\n\nfunc TestW(t *testing.T) {}\n", ""},
		"a/testdata/b_test.go": {"package b\n\nfunc TestQ(t *testing.T) {}\n", ""},
	} {
		x, tree, prog, _ := goWorld(t)
		var runs []string
		prog.TeachProgram("go", goPasses(&runs, nil))
		prog.TeachProgram("pytest", func([]string, string) sio.Result { return sio.Result{Exit: 5} })
		prog.TeachProgram("jest", func([]string, string) sio.Result {
			return sio.Result{Stdout: `{"numTotalTests": 0, "testResults": []}`}
		})
		o, err := All(x, committed(t, x, tree, map[string]string{p: c.text}), "t1")
		if got := red(o, err); (c.says == "") != (got == "") || !strings.Contains(got, c.says) {
			t.Errorf("%s: %q; want %q", p, got, c.says)
		}
		if elsewhere := p == "a/a_windows_test.go"; elsewhere != slices.Contains(o.Elsewhere, p) {
			t.Errorf("%s: for another system: %q", p, o.Elsewhere)
		}
	}
}

// A test that was to run and gave no result is not green.
func TestATestWithNoResultStopsARelease(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	p.TeachProgram("go", func([]string, string) sio.Result {
		return sio.Result{Stdout: `{"Action":"pass","Package":"m/a","Test":"TestA"}` + "\n" + `{"Action":"pass","Package":"m/a"}` + "\n" + `{"Action":"pass","Package":"m/b"}` + "\n"}
	})
	if got := red(All(x, committed(t, x, tree, nil), "t1")); !strings.Contains(got, "a/a_test.go::TestA2 gave no result") || !strings.Contains(got, "b/b_test.go::TestB gave no result") {
		t.Error(got)
	}
}
