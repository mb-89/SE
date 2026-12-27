package testsel

import (
	"encoding/json"
	"errors"
	"se/internal/resolve"
	"se/internal/testkit/fakehub"
	"strings"
	"testing"
	"time"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
)

// goList is what `go list -deps -test -json` gives for a module m in /r with the packages a (an internal test),
// b (an external test that imports c) and c (no test).
const goList = `{"ImportPath": "testing", "Dir": "/usr/lib/go/src/testing", "Standard": true}
{"ImportPath": "m/c", "Dir": "/r/c", "GoFiles": ["c.go"]}
{"ImportPath": "m/a", "Dir": "/r/a", "GoFiles": ["a.go"], "TestGoFiles": ["a_test.go"]}
{"ImportPath": "m/b", "Dir": "/r/b", "GoFiles": ["b.go"], "XTestGoFiles": ["b_test.go"]}
{"ImportPath": "m/a [m/a.test]", "Dir": "/r/a", "ForTest": "m/a", "GoFiles": ["a.go", "a_test.go"]}
{"ImportPath": "m/a.test", "Dir": "/tmp/go-build", "Deps": ["m/a [m/a.test]", "testing"]}
{"ImportPath": "m/b_test [m/b.test]", "Dir": "/r/b", "ForTest": "m/b", "Deps": ["m/c"]}
{"ImportPath": "m/b.test", "Dir": "/tmp/go-build", "Deps": ["m/b", "m/b_test [m/b.test]", "m/c", "testing"]}
`

// goWorld is an SE project with that module committed and the programs fake taught `go list`.
func goWorld(t *testing.T) (sio.IO, *files.Fake, *programs.Fake, *clock.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/r"})
	for p, s := range map[string]string{
		"se.yaml": "{}\n", "go.mod": "module m\n\ngo 1.24\n",
		"a/a.go": "package a\n\nfunc F() int { return 0 }\n", "a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { F() }\n\nfunc TestA2(t *testing.T) { F() }\n\nfunc Testhelper(t *testing.T) {}\n",
		"b/b.go": "package b\n\nfunc F() int { return 0 }\n", "b/b_test.go": "package b_test\n\nimport (\n\t\"testing\"\n\n\t\"m/b\"\n\t\"m/c\"\n)\n\nfunc TestB(t *testing.T) { t.Log(b.F(), c.F()) }\n",
		"c/c.go": "package c\n\nfunc F() int { return 0 }\n",
	} {
		if err := tree.Seed(p, []byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	g := vcs.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	p := programs.NewFake()
	p.Teach(programs.Line("go", goListArgs()), sio.Result{Stdout: goList})
	p.Teach(programs.Line("go", goBuildArgs([]string{"m/c"})), sio.Result{Stdout: `{"ImportPath": "m/c"}`}) // no test compiles c
	c := clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))
	m := hub.NewFake(c) // the open findings live in the hub (CK1.5)
	h := hub.NewLazy(func() (*hub.Bus, error) { return hub.Open(m, c, "test", fakehub.Contracts(t), hub.Options{}) })
	t.Cleanup(h.Close)
	return sio.IO{Files: tree, VCS: g, Programs: p, Clock: c, Harness: harness.NewFake(nil), Hub: h}, tree, p, c
}

// C19 use 1: a change in c affects b's test (b's test binary builds from c), not a's; the run keeps one result per
// test with the hash of its inputs (C10).
func TestGoSelect(t *testing.T) {
	x, tree, p, c := goWorld(t)
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		if strings.Join(args, " ") != "test -json -count=1 -run ^(TestB)$ m/b" {
			return sio.Result{Exit: 2, Stderr: "unexpected: go " + strings.Join(args, " ")}
		}
		c.Advance(9 * time.Second)
		return sio.Result{Exit: 1, Stdout: `{"Action":"run","Package":"m/b","Test":"TestB"}
{"Action":"fail","Package":"m/b","Test":"TestB/sub"}
{"Action":"pass","Package":"m/b","Test":"TestB"}
not an event
{"Action":"pass","Package":"m/b"}
`}
	})
	_ = tree.Seed("c/c.go", []byte("package c\n\nfunc F() int { return len(\"C changed.\") }\n"))
	a := Test(x, nil, nil)
	if a.Kind != cli.Done || a.Result != "1 selected of 3 (changed: 1 file); 1 passed in 9 s\nb/b_test.go::TestB: pass\n"+
		"2 not run: not touched by the change" {
		t.Fatalf("got %+v", a)
	}
	l, _ := x.VCS.Log("HEAD")
	tree2, _ := treeOf(x, []string{"c/c.go"})
	if !strings.HasPrefix(tree2, l[0].ID+"-") {
		t.Fatalf("tree %q", tree2)
	}
	r, err := ResultsFor(x.Files, tree2)
	if err != nil || r.Selected != 1 || r.SkippedUnaffected != 2 || len(r.Tests) != 1 || r.Tests[0].ID != "b/b_test.go::TestB" ||
		r.Tests[0].Result != "pass" || len(r.Tests[0].Inputs) != 64 {
		t.Fatalf("%+v %v", r, err)
	}
	// The inputs of a test are the files it builds from: a change to them changes the hash.
	before := r.Tests[0].Inputs
	_ = tree.Seed("c/c.go", []byte("package c\n\nfunc F() int { return len(\"C changed again.\") }\n"))
	if a := Test(x, nil, nil); a.Kind != cli.Done {
		t.Fatalf("got %+v", a)
	}
	tree3, _ := treeOf(x, []string{"c/c.go"})
	if r, _ := ResultsFor(x.Files, tree3); tree3 == tree2 || r.Tests[0].Inputs == before {
		t.Fatalf("same tree or inputs: %s %+v", tree3, r)
	}
}

// C19 use 2: --all runs every touched test with no pass kept for its inputs (CK3.1: the ask "all" AND the touched
// set; a go.mod change touches all); a test that fails is named and is the error finding chk-034 (F27); a package
// that does not build fails its tests; each test runs once (CR-13 #827).
func TestGoAll(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	_ = tree.Seed("go.mod", []byte("module m\n\ngo 1.24\n\n// changed\n"))
	p.Teach("go test -json -count=1 -run ^(TestA|TestA2|TestB)$ m/a m/b", sio.Result{Exit: 1, Stdout: `{"Action":"pass","Package":"m/a","Test":"TestA"}
{"Action":"fail","Package":"m/a","Test":"TestA2"}
{"Action":"fail","Package":"m/a"}
{"Action":"fail","Package":"m/b"}
`})
	a := Test(x, []string{"--all"}, nil)
	if a.Kind != cli.Done || !strings.HasPrefix(a.Result, "3 selected of 3 (changed: 1 file); 1 passed, 2 failed in 0 s\na/a_test.go::TestA: pass\n") {
		t.Fatalf("got %+v", a)
	}
	if len(a.Warnings) != 1 || a.Exit != 1 || a.Warnings[0].Cause != "2 tests failed: a/a_test.go::TestA2, b/b_test.go::TestB" {
		t.Fatalf("warnings %+v", a.Warnings)
	}
	o, _ := checks.Open(x)
	b, _ := json.Marshal(o.Findings)
	if !strings.Contains(string(b), "TestA2 failed") || !strings.Contains(string(b), `"line":7`) || !strings.Contains(string(b), "TestB failed") {
		t.Fatalf("findings %s", b)
	}
	p.Teach("go test -json -count=1 -run ^(TestA2|TestB)$ m/a m/b", sio.Result{Stdout: `{"Action":"pass","Package":"m/a","Test":"TestA2"}
{"Action":"pass","Package":"m/b","Test":"TestB"}
`})
	if a := Test(x, []string{"--all"}, nil); a.Exit != 0 || !strings.HasPrefix(a.Result, "2 selected of 3 (changed: 1 file); 2 passed") {
		t.Fatalf("again: %+v", a)
	}
	// the errors close; both tests failed and then passed on the same files, so each has a note (CK3.4)
	if o, _ := checks.Open(x); len(o.Findings) != 2 || o.Findings[0].Rule != FlakyRule || o.Findings[1].Rule != FlakyRule || o.Findings[0].Severity != "info" {
		t.Fatalf("closed: %+v", o)
	}
}

// A change to go.mod affects every Go test; no Go change affects none and runs nothing.
func TestGoModAffectsAll(t *testing.T) {
	x, _, _, _ := goWorld(t)
	r, err := goTests(x, selection{changed: []string{"go.mod"}})
	if !errors.Is(err, sio.ErrNotImplemented) || r.total != 0 { // go test is not taught: it was asked to run
		t.Fatalf("%+v %v", r, err)
	}
	r, err = goTests(x, selection{changed: []string{"README.md"}})
	if err != nil || r.total != 3 || len(r.tests) != 0 {
		t.Fatalf("%+v %v", r, err)
	}
}

// C19 error 1, and a tool that does not run: the language is named in a warning, none of its tests is affected.
func TestNotes(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	p.Missing("go")
	_ = tree.Seed("a/a.go", []byte("package a\n\nfunc F() int { return len(\"A.\") }\n"))
	_ = tree.Seed("src/lib.rs", []byte("pub fn a() {}\n"))
	a := Test(x, nil, nil)
	if a.Kind != cli.Done || a.Result != "0 selected (changed: 2 files); go and rust tests not run" || len(a.Warnings) != 2 ||
		a.Warnings[0].Cause != "go tests not run: go is not installed" ||
		a.Warnings[1].Cause != "rust tests not run: SE has no test runner for rust" {
		t.Fatalf("got %+v", a)
	}
	a = Test(x, []string{"--all"}, nil)
	if len(a.Warnings) != 2 || a.Warnings[1].Cause != "rust tests not run: SE has no test runner for rust" {
		t.Fatalf("got %+v", a)
	}
}

// pytest-testmon: the short summary of -rA gives each test; the last line the deselected ones.
func TestPytest(t *testing.T) {
	r := pytestRan(`F.
=================================== FAILURES ===================================
=========================== short test summary info ============================
PASSED tests/test_y.py::test_f
FAILED tests/test_z.py::test_z - assert 0
SKIPPED [1] tests/test_s.py:3: no db
1 failed, 1 passed, 1 skipped, 2 deselected in 0.03s
`)
	if r.total != 5 || len(r.tests) != 2 || r.tests[0] != (Result{ID: "tests/test_y.py::test_f", Result: "pass"}) ||
		r.tests[1] != (Result{ID: "tests/test_z.py::test_z", Result: "fail", out: "assert 0"}) ||
		r.skipped["tests/test_s.py:3"] != "no db" {
		t.Fatalf("%+v", r)
	}
}

// Jest --changedSince: the JSON report gives each test of each file.
func TestJest(t *testing.T) {
	x, _, p, _ := goWorld(t)
	p.Teach("jest --ci --json --passWithNoTests --changedSince=HEAD", sio.Result{Exit: 1, Stdout: `{"numTotalTests": 3,
 "testResults": [{"name": "/r/src/a.test.js", "assertionResults": [
  {"fullName": "a adds", "status": "passed"}, {"fullName": "a subtracts", "status": "failed"},
  {"fullName": "a later", "status": "todo"}]}]}`})
	r, err := jestTests(x, selection{base: "HEAD"})
	if err != nil || r.total != 3 || len(r.tests) != 3 || r.tests[1] != (Result{ID: "src/a.test.js::a subtracts", Result: "fail"}) ||
		r.tests[2].Result != "skip" || r.skipped["src/a.test.js::a later"] != "todo in its file" {
		t.Fatalf("%+v %v", r, err)
	}
}

// Jest of the project runs through node: npm puts it on no PATH, and what it puts there on Windows is a batch file. With
// no node, the jest of the PATH runs.
func TestJestOfTheProject(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	_ = tree.Seed("node_modules/jest/bin/jest.js", []byte("#!/usr/bin/env node\n"))
	const report = `{"numTotalTests": 1, "testResults": [{"name": "/r/a.test.js", "assertionResults": [{"fullName": "a", "status": "passed"}]}]}`
	const args = " --ci --json --passWithNoTests --changedSince=HEAD"
	p.Missing("jest")
	p.Teach("node node_modules/jest/bin/jest.js"+args, sio.Result{Stdout: report})
	if r, err := jestTests(x, selection{base: "HEAD"}); err != nil || len(r.tests) != 1 {
		t.Errorf("through node: %+v %v", r, err)
	}
	p = programs.NewFake()
	p.Missing("node")
	p.Teach("jest"+args, sio.Result{Stdout: report})
	x.Programs = p
	if r, err := jestTests(x, selection{base: "HEAD"}); err != nil || len(r.tests) != 1 {
		t.Errorf("with no node: %+v %v", r, err)
	}
}

// Finding 23 of the wave 3 review (C19): a Go module in a subfolder (se/ in SE's own repository) is listed and
// tested in its folder; its go.mod affects its own packages.
func TestGoModuleInASubfolder(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/r"})
	for p, s := range map[string]string{"se.yaml": "{}\n", "se/go.mod": "module m\n\ngo 1.24\n",
		"se/a/a.go": "package a\n", "se/a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { F() }\n"} {
		_ = tree.Seed(p, []byte(s))
	}
	g := vcs.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	p := programs.NewFake()
	p.Teach(programs.Line("go", append([]string{"-C", "se"}, goListArgs()...)), sio.Result{Stdout: `{"ImportPath": "m/a", "Dir": "/r/se/a", "GoFiles": ["a.go"], "TestGoFiles": ["a_test.go"]}
{"ImportPath": "m/a.test", "Dir": "/tmp/go-build", "Deps": ["m/a [m/a.test]", "testing"]}
`})
	p.Teach("go -C se test -json -count=1 m/a", sio.Result{Stdout: `{"Action":"pass","Package":"m/a","Test":"TestA"}` + "\n"})
	x := sio.IO{Files: tree, VCS: g, Programs: p, Clock: clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))}
	r, err := goTests(x, selection{changed: []string{"se/go.mod"}})
	if err != nil || r.total != 1 || len(r.tests) != 1 || r.tests[0].ID != "se/a/a_test.go::TestA" || r.tests[0].Result != "pass" {
		t.Fatalf("%+v %v", r, err)
	}
	if r, err := goTests(x, selection{changed: []string{"go.mod"}}); err != nil || len(r.tests) != 0 {
		t.Fatalf("a go.mod of no module: %+v %v", r, err)
	}
}

// Two Go modules joined by a go.work: `go list -deps` of the second also gives the packages of the first that it builds
// from. Each test runs once, in its own module.
func TestEachTestRunsInItsOwnModule(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/r"})
	test := "\n\nimport \"testing\"\n\n"
	for p, s := range map[string]string{"se.yaml": "{}\n", "se/go.mod": "module m\n\ngo 1.24\n", "se/inst/go.mod": "module m/inst\n\ngo 1.24\n",
		"se/a/a.go": "package a\n\nfunc F() int { return 1 }\n", "se/a/a_test.go": "package a" + test + "func TestA(t *testing.T) { F() }\n",
		"se/inst/i.go": "package inst\n\nimport \"m/a\"\n\nfunc G() int { return a.F() }\n", "se/inst/i_test.go": "package inst" + test + "func TestI(t *testing.T) { G() }\n"} {
		_ = tree.Seed(p, []byte(s))
	}
	g := vcs.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	a := `{"ImportPath": "m/a", "Dir": "/r/se/a", "GoFiles": ["a.go"], "TestGoFiles": ["a_test.go"]}` + "\n"
	p := programs.NewFake()
	p.Teach(programs.Line("go", append([]string{"-C", "se"}, goListArgs()...)), sio.Result{Stdout: a +
		`{"ImportPath": "m/a.test", "Dir": "/tmp/go-build", "Deps": ["m/a [m/a.test]", "testing"]}` + "\n"})
	p.Teach(programs.Line("go", append([]string{"-C", "se/inst"}, goListArgs()...)), sio.Result{Stdout: a +
		`{"ImportPath": "m/inst", "Dir": "/r/se/inst", "GoFiles": ["i.go"], "TestGoFiles": ["i_test.go"]}` + "\n" +
		`{"ImportPath": "m/inst.test", "Dir": "/tmp/go-build", "Deps": ["m/a", "m/inst [m/inst.test]", "testing"]}` + "\n"})
	p.Teach("go -C se test -json -count=1 m/a", sio.Result{Stdout: `{"Action":"pass","Package":"m/a","Test":"TestA"}` + "\n"})
	p.Teach("go -C se/inst test -json -count=1 m/inst", sio.Result{Stdout: `{"Action":"pass","Package":"m/inst","Test":"TestI"}` + "\n"})
	_ = tree.Seed("se/a/a.go", []byte("package a\n\nfunc F() int { return 2 }\n"))
	x := sio.IO{Files: tree, VCS: g, Programs: p, Clock: clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))}
	r, err := goTests(x, selection{changed: []string{"se/a/a.go"}}) // the second module builds from the changed file
	if err != nil || r.total != 2 || len(r.tests) != 2 || r.tests[0].ID != "se/a/a_test.go::TestA" ||
		r.tests[1].ID != "se/inst/i_test.go::TestI" || r.tests[1].Result != "pass" {
		t.Fatalf("%+v %v; want TestA and TestI once each", r, err)
	}
}

// C43 use 8, Q15 (CR-13 #825): a run longer than 1 s prints a progress line on stderr at least once a minute.
func TestProgress(t *testing.T) {
	x, tree, p, c := goWorld(t)
	_ = tree.Seed("a/a.go", []byte("package a\n\nfunc F() int { return len(\"A changed.\") }\n"))
	calls := 0
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		calls++
		c.Advance(65 * time.Second)
		return sio.Result{Stdout: `{"Action":"pass","Package":"m/a","Test":"TestA"}` + "\n"}
	})
	var progress strings.Builder
	if a := Test(x, []string{"--all"}, &progress); a.Kind != cli.Done {
		t.Fatalf("got %+v", a)
	}
	if got := progress.String(); got != "se: progress: go tests, 60 s\n" || calls != 1 {
		t.Fatalf("progress %q, %d runs of go test (each test runs once)", got, calls)
	}
}

// The compiler names a place with backslashes on Windows; se test names it as every path of SE, so the finding, the
// test's ID and the text agree on each system.
func TestPlacesHaveSlashes(t *testing.T) {
	in := "# m/c\nc\\d\\c.go:3:13: cannot use \"a\\b\"\n    b\\b_test.go:5:28: undefined: gone\n..\\x\\x.go:1: no\nno\\place here\n"
	want := "# m/c\nc/d/c.go:3:13: cannot use \"a\\b\"\n    b/b_test.go:5:28: undefined: gone\n../x/x.go:1: no\nno\\place here\n"
	if got := slashed(in); got != want {
		t.Errorf("%q; want %q", got, want)
	}
}
