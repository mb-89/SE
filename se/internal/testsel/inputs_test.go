package testsel

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"se/internal/checks"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/programs"
	"se/internal/io/vcs"
)

// A pass stands only while nothing that the test can read changed, and a package that no test compiles still has to
// build.

// ranNow gives the go runs that `se test args` started.
func ranNow(x sio.IO, runs *[]string, args ...string) []string {
	n := len(*runs)
	Test(x, args, nil)
	return slices.Clone((*runs)[n:])
}

// --all runs a test again when a file changed that it can read: a file of the tree that is not Go's, or one in its
// testdata that Git does not know. Go code that it does not build from changes nothing, but for a test that names a
// place outside its folder.
func TestAllSeesWhatATestReads(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", goPasses(&runs, nil))
	every := []string{"test -json -count=1 -run ^(TestA|TestA2|TestB)$ m/a m/b"}
	for _, file := range []string{"go.mod", "docs/x.md", "b/data.txt"} {
		_ = tree.Seed(file, []byte("module m\n\ngo 1.24\n\n// "+file+"\n"))
		if got := ranNow(x, &runs, "--all"); !slices.Equal(got, every) {
			t.Errorf("%s changed: %q", file, got)
		}
		if got := ranNow(x, &runs, "--all"); len(got) != 0 {
			t.Errorf("%s did not change: %q", file, got)
		}
	}
	_ = tree.Seed("lost/l.go", []byte("package lost\n"))
	if got := ranNow(x, &runs, "--all"); len(got) != 0 {
		t.Errorf("other code: %q", got)
	}
	_ = tree.Seed("a/a_test.go", []byte("package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { walk(\"../..\") }\n"))
	a := []string{"test -json -count=1 -run ^(TestA)$ m/a"}
	if got := ranNow(x, &runs, "--all"); !slices.Equal(got, a) {
		t.Fatalf("%q", got)
	}
	_ = tree.Seed("lost/l.go", []byte("package lost\n\n// changed\n"))
	if got := ranNow(x, &runs, "--all"); !slices.Equal(got, a) {
		t.Errorf("a test of the whole tree: %q", got)
	}
	files, _ := x.VCS.Files("HEAD")
	if o, err := All(x, files, "t0"); err != nil || o.Reused != 0 { // the passes of se test are no word for a release
		t.Errorf("the release suite: %+v %v", o, err)
	}
	if _, err := x.VCS.(*vcs.Fake).CommitAll("the same files", false); err != nil {
		t.Fatal(err)
	}
	if o, err := All(x, files, "t1"); err != nil || o.Reused != 2 {
		t.Errorf("the release suite after the commit: %+v %v", o, err)
	}
}

// --all runs a test again when any Go code changed that its helper package, or a program that it starts, can reach.
func TestAllSeesWhatAHelperReads(t *testing.T) {
	for file, text := range map[string]string{
		"c/c.go":      "package c\n\nconst Top = \"../..\"\n", // only the test of b builds from c
		"b/b_test.go": "package b_test\n\nimport \"os/exec\"\n\nfunc TestB(t *testing.T) { exec.Command(\"go\", \"run\", \"m/cmd/x\") }\n",
	} {
		x, tree, p, _ := goWorld(t)
		var runs []string
		p.TeachProgram("go", goPasses(&runs, nil))
		_ = tree.Seed(file, []byte(text))
		ranNow(x, &runs, "--all")
		_ = tree.Seed("cmd/x/main.go", []byte("package main\n"))
		if got := ranNow(x, &runs, "--all"); !slices.Equal(got, []string{"test -json -count=1 -run ^(TestB)$ m/b"}) {
			t.Errorf("%s: %q", file, got)
		}
	}
}

// A file that changes while the tests run takes their pass away: nobody knows which content they read. One that they
// do not build from takes only what --all needs.
func TestEditDuringTheRun(t *testing.T) {
	for file, want := range map[string]string{"b/testdata/in.txt": "0 passed, 1 not run", "docs/x.md": "1 passed"} {
		x, tree, p, _ := goWorld(t)
		_ = tree.Seed(file, []byte("bad"))
		if _, err := x.VCS.(*vcs.Fake).CommitAll("in", false); err != nil {
			t.Fatal(err)
		}
		var runs []string
		pass := goPasses(&runs, nil)
		p.TeachProgram("go", func(args []string, in string) sio.Result {
			_ = tree.Seed(file, []byte("good"))
			return pass(args, in)
		})
		if a := Test(x, []string{"b"}, nil); !strings.Contains(a.Result, want) {
			t.Errorf("%s: %+v", file, a)
		}
		_ = tree.Seed(file, []byte("bad"))
		if got := ranNow(x, &runs, "--all"); !slices.Equal(got, []string{"test -json -count=1 -run ^(TestA|TestA2|TestB)$ m/a m/b"}) {
			t.Errorf("%s: the old content again: %q", file, got)
		}
	}
}

// A file that .gitignore names is in no list of Git; the folder testdata shows it.
func TestIgnoredTestdataCounts(t *testing.T) {
	x, tree, _, _ := goWorld(t)
	_ = tree.Seed("a/testdata/deep/x.dat", []byte("x"))
	if d, err := testdata(x, selection{}, map[string]string{"m/a": "a", "m/b": "b"}); err != nil || !slices.Equal(d["m/a"], []string{"a/testdata/deep/x.dat"}) || len(d["m/b"]) != 0 {
		t.Errorf("%q", d)
	}
}

// A fail on the same files ends a pass kept for them: another input decides, such as a variable.
func TestAFailEndsTheKeptPass(t *testing.T) {
	x, _, p, _ := goWorld(t)
	var runs []string
	fail := map[string]bool{}
	p.TeachProgram("go", goPasses(&runs, fail))
	files, _ := x.VCS.Files("HEAD")
	if _, err := All(x, files, "t1"); err != nil {
		t.Fatal(err)
	}
	fail["m/b.TestB"] = true
	if o, err := selectTests(x, Ask{Names: []string{"b"}}, "HEAD", nil, nil, "another tree", nil, extra{}); err != nil || o.Failed != 1 {
		t.Fatalf("%+v %v", o, err)
	}
	if o, err := All(x, files, "t2"); err != nil || o.Failed != 1 || o.Reused != 2 {
		t.Errorf("%+v %v", o, err)
	}
}

// A package with no test, or behind a passing contract, that does not build is a failed result and an error finding,
// in a run of the changed files, by its name, with --all and in the release suite. It closes when the package builds.
func TestBrokenPackageFails(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", goPasses(&runs, nil))
	build := programs.Line("go", goBuildArgs([]string{"m/c"}))
	broken := sio.Result{Stdout: `{"ImportPath": "m/c", "Error": {"Err": "# m/c\nc/c.go:3:9: undefined: gone\n"}}`}
	_ = tree.Seed("c/c.go", []byte("package c\n\nvar C = gone\n"))
	open := func() (out []checks.Finding) {
		o, err := checks.Open(x)
		if err != nil {
			t.Fatal(err)
		}
		return o.Findings
	}
	for _, args := range [][]string{nil, {"c"}, {"--all"}} {
		p.Teach(build, broken)
		a := Test(x, args, nil)
		if a.Kind != cli.Done || !strings.Contains(a.Result, "c/c.go::build: fail\n    # m/c\n    c/c.go:3:9: undefined: gone") || !strings.Contains(a.Result, "1 failed") {
			t.Errorf("%q: %+v", args, a)
		}
		if f := open(); len(f) != 1 || f[0].Path != "c/c.go" || f[0].Line != 3 || f[0].Cause != "build failed" {
			t.Errorf("%q: %+v", args, f)
		}
		p.Teach(build, sio.Result{Stdout: `{"ImportPath": "m/c"}`})
		if Test(x, nil, nil); len(open()) != 0 {
			t.Errorf("%q: it builds again: %+v", args, open())
		}
	}
	p.Teach(build, broken)
	files, _ := x.VCS.Files("HEAD")
	if o, err := All(x, files, "t1"); err != nil || !slices.Equal(o.FailedIDs(), []string{"c/c.go::build"}) {
		t.Errorf("release: %+v %v", o, err)
	}
}

// Code that is named is at least built, also where its package has tests and none of them is named: SE never answers a name with nothing.
//
// serves: F29.a
func TestNamedCodeIsBuilt(t *testing.T) {
	for _, args := range [][]string{{"a/a.go"}, {"c/c.go"}} {
		x, _, p, _ := goWorld(t)
		pkg := "m/" + args[0][:1]
		p.Teach(programs.Line("go", goBuildArgs([]string{pkg})), sio.Result{Stdout: `{"ImportPath": "` + pkg + `", "Error": {"Err": "# ` + pkg + `\n` + args[0] + `:3:9: undefined: gone\n"}}`})
		if a := Test(x, args, nil); !strings.Contains(a.Result, args[0]+"::build: fail") || !strings.Contains(a.Result, "1 failed") {
			t.Errorf("%q does not build: %+v", args, a)
		}
	}
}

// A contract stands for what a module does, not for its names and types.
func TestUserOfAContractBuilds(t *testing.T) {
	x, tree, p := contractWorld(t)
	p.TeachProgram("go", func([]string, string) sio.Result {
		return sio.Result{Stdout: `{"Action":"pass","Package":"m/c","Test":"TestContract"}` + "\n" + `{"Action":"pass","Package":"m/b","Test":"TestB"}`}
	})
	if o, err := selectTests(x, Ask{Every: true}, "HEAD", nil, nil, "t1", nil, extra{}); err != nil || o.Passed != 2 {
		t.Fatalf("%+v %v", o, err)
	}
	_ = tree.Seed("c/c.go", []byte("package c\n\n// Max is gone.\n"))
	p.Teach(programs.Line("go", goBuildArgs([]string{"m/b"})), sio.Result{Stdout: `{"ImportPath": "m/b", "ForTest": "m/b", "Error": {"Err": "# m/b [m/b.test]\nb/b.go:5:27: undefined: c.Max\n"}}`})
	if o, err := SelectAsk(x, AskAll(), "HEAD", []string{"c/c.go"}, "t3"); err != nil || !slices.Equal(o.FailedIDs(), []string{"b/b.go::build"}) {
		t.Errorf("a change: %+v %v", o, err)
	}
}

// go runs an Example with an output and the seeds of a Fuzz function too: each is a test with its own result.
func TestExamplesAndFuzzCount(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	_ = tree.Seed("a/a_test.go", []byte("package a\n\nfunc TestA(t *testing.T) {}\n\nfunc ExampleOne() {\n\tprintln(1)\n\t// Output: 7\n}\n\nfunc Example_text() {}\n\nfunc FuzzOne(f *testing.F) {}\n\nfunc Fuzzy(f *testing.F) {}\n"))
	var runs []string
	p.TeachProgram("go", goPasses(&runs, map[string]bool{"m/a.ExampleOne": true, "m/a.FuzzOne": true}))
	a := Test(x, []string{"a"}, nil)
	if !slices.Equal(runs, []string{"test -json -count=1 -run ^(ExampleOne|FuzzOne|TestA)$ m/a"}) || !strings.Contains(a.Result, "1 passed, 2 failed") {
		t.Errorf("%q %+v", runs, a)
	}
}

// A test that nobody asked for, and that ran because another package has a test of its name, still shows its fail; the
// package's other tests keep their own results.
func TestUnaskedFailIsNamed(t *testing.T) {
	x, _, p, _ := goWorld(t)
	p.TeachProgram("go", func([]string, string) sio.Result {
		return sio.Result{Exit: 1, Stdout: `{"Action":"pass","Package":"m/a","Test":"TestA"}
{"Action":"fail","Package":"m/a","Test":"TestA2"}
{"Action":"fail","Package":"m/a"}
`}
	})
	o, err := SelectAsk(x, Ask{Names: []string{"a/a_test.go::TestA"}}, "HEAD", nil, "t1")
	if err != nil || o.Passed != 1 || !slices.Equal(o.FailedIDs(), []string{"a/a_test.go::TestA2"}) {
		t.Errorf("%+v %v", o, err)
	}
}

// A Jest file that does not run has no test in its report: the file is the failed result. A runner that failed and
// names no failed test did not run.
func TestRunnerFailsWithNoTest(t *testing.T) {
	x, _, p, _ := goWorld(t)
	line := "jest --ci --json --passWithNoTests"
	p.Teach(line, sio.Result{Exit: 1, Stdout: `{"numTotalTests": 1, "testResults": [
 {"name": "/r/bad.test.js", "status": "failed", "message": "SyntaxError: Unexpected token (3:1)", "assertionResults": []},
 {"name": "/r/ok.test.js", "status": "passed", "assertionResults": [{"fullName": "adds", "status": "passed"}]}]}`})
	r, err := jestTests(x, selection{all: true})
	if err != nil || len(r.tests) != 2 || !reflect.DeepEqual(r.tests[0], Result{ID: "bad.test.js::build", Result: "fail", out: "SyntaxError: Unexpected token (3:1)"}) {
		t.Errorf("%+v %v", r, err)
	}
	p.Teach(line, sio.Result{Exit: 1, Stdout: `{"numTotalTests": 0, "testResults": []}`, Stderr: "Jest: coverage threshold not met\n"})
	if _, err := jestTests(x, selection{all: true}); err == nil || !strings.HasSuffix(err.Error(), "coverage threshold not met") {
		t.Errorf("jest: %v", err)
	}
	p.Teach("pytest -q -rA", sio.Result{Exit: 1, Stdout: "PASSED t/test_p.py::test_p\nFAIL Required test coverage of 90% not reached\n"})
	if _, err := pyTests(x, selection{all: true}); err == nil || !strings.HasSuffix(err.Error(), "coverage of 90% not reached") {
		t.Errorf("pytest: %v", err)
	}
}

// A module changes, and the suite of its contract stays green: a release runs the tests of its users all the same, for the contract does not
// say all that they rest on.
//
// serves: F15.b
func TestAReleaseTakesNoContractForTheCode(t *testing.T) {
	x, tree, p := contractWorld(t)
	b := "pass"
	p.TeachProgram("go", func([]string, string) sio.Result {
		return sio.Result{Stdout: `{"Action":"pass","Package":"m/c","Test":"TestContract"}` + "\n" + `{"Action":"` + b + `","Package":"m/b","Test":"TestB"}`}
	})
	files, _ := x.VCS.Files("HEAD")
	if o, err := All(x, files, "t1"); err != nil || o.Passed != 2 {
		t.Fatalf("%+v %v", o, err)
	}
	if o, err := All(x, files, "t1"); err != nil || o.Reused != 2 {
		t.Errorf("a second release of the same tree reuses %d results, %v; want 2", o.Reused, err)
	}
	_ = tree.Seed("c/c.go", []byte("package c\n\n// It does another thing.\n"))
	b = "fail"
	if o, err := All(x, files, "t2"); err != nil || !slices.Equal(o.FailedIDs(), []string{"b/b_test.go::TestB"}) {
		t.Errorf("the failed tests are %q, %v; want the one of the user", o.FailedIDs(), err)
	}
}
