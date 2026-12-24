package testsel

import (
	"slices"
	"strings"
	"testing"

	"se/internal/checks/store"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
)

// se test says what ran, what did not and why: a check that did not run never looks like one that passed.

// seTest gives the go runs that `se test args` starts on a tree with no change, and its answer.
func seTest(t *testing.T, args ...string) ([]string, cli.Answer) {
	t.Helper()
	x, _, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", goPasses(&runs, nil))
	a := Test(x, args, nil)
	return runs, a
}

// --all on a tree with no change runs every test. Asked again, it runs none and says that each passed.
func TestAllRunsAll(t *testing.T) {
	x, _, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", goPasses(&runs, nil))
	a := Test(x, []string{"--all"}, nil)
	if !slices.Equal(runs, []string{"test -json -count=1 -run ^(TestA|TestA2|TestB)$ m/a m/b"}) || !strings.HasPrefix(a.Result, "3 selected of 3 ") {
		t.Fatalf("%q %+v", runs, a)
	}
	for range 2 { // a run that selects nothing keeps the passes of its tree
		a = Test(x, []string{"--all"}, nil)
		if len(runs) != 1 || !strings.Contains(a.Result, "3 not run: "+ReasonPassed) {
			t.Fatalf("again: %q %+v", runs, a)
		}
	}
}

// A named folder runs with no change, and each time it is asked for. A name that no test has is refused.
func TestNamedRunsUnchanged(t *testing.T) {
	x, _, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", goPasses(&runs, nil))
	for n := 1; n <= 2; n++ {
		a := Test(x, []string{"b"}, nil)
		if len(runs) != n || runs[n-1] != "test -json -count=1 -run ^(TestB)$ m/b" || !strings.Contains(a.Result, "1 passed") {
			t.Fatalf("%q %+v", runs, a)
		}
	}
	if runs, a := seTest(t, "nowhere"); len(runs) != 0 || a.Kind != cli.Refusal || a.Note.Cause != "no test matches nowhere" {
		t.Errorf("%q %+v", runs, a)
	}
	if _, a := seTest(t, "b", "nowhere"); a.Kind != cli.Done || len(a.Warnings) != 1 || a.Warnings[0].Cause != "not run: no test matches nowhere" {
		t.Errorf("%+v", a)
	}
}

// With no change and no argument nothing runs, and the answer says so.
func TestNoChangeSaysNotRun(t *testing.T) {
	if runs, a := seTest(t); len(runs) != 0 || !strings.HasPrefix(a.Result, "NO TEST RAN: no file changed since HEAD") {
		t.Errorf("%q %+v", runs, a)
	}
}

// goSays is a world where go test prints the events, and the answer to `se test --all`.
func goSays(t *testing.T, events string) (*files.Fake, cli.Answer) {
	t.Helper()
	x, tree, p, _ := goWorld(t)
	p.TeachProgram("go", func([]string, string) sio.Result { return sio.Result{Exit: 1, Stdout: events} })
	return tree, Test(x, []string{"--all"}, nil)
}

// A failed test shows the last lines it printed, cases included; the file named in the warning holds all.
func TestFailureShowsItsReason(t *testing.T) {
	events := `{"Action":"output","Package":"m/a","Test":"TestA","Output":"=== RUN   TestA\n"}` + "\n"
	for range 40 {
		events += `{"Action":"output","Package":"m/a","Test":"TestA/sub","Output":"    noise\n"}` + "\n"
	}
	events += `{"Action":"output","Package":"m/a","Test":"TestA/sub","Output":"    a_test.go:5: got 1, want 2\n"}
{"Action":"fail","Package":"m/a","Test":"TestA/sub"}
{"Action":"fail","Package":"m/a","Test":"TestA"}
{"Action":"pass","Package":"m/a","Test":"TestA2"}
{"Action":"fail","Package":"m/a"}
{"ImportPath":"m/b [m/b.test]","Action":"build-output","Output":"b/b_test.go:9:2: undefined: Gone\n"}
{"Action":"fail","Package":"m/b","FailedBuild":"m/b [m/b.test]"}
`
	tree, a := goSays(t, events)
	for _, want := range []string{"a/a_test.go::TestA: fail\n        noise\n", "a_test.go:5: got 1, want 2\n", "TestB: fail\n    b/b_test.go:9:2: undefined: Gone"} {
		if !strings.Contains(a.Result, want) {
			t.Errorf("no %q in\n%s", want, a.Result)
		}
	}
	if n := strings.Count(a.Result, "noise"); n != shownLines-1 {
		t.Errorf("%d lines of noise", n)
	}
	remedy := a.Warnings[len(a.Warnings)-1].Remedy
	p, _, _ := strings.Cut(strings.TrimPrefix(remedy, "read "), ",")
	if full, err := tree.Read(p); err != nil || !strings.HasPrefix(p, ".se/") || strings.Count(string(full), "noise") != 40 {
		t.Errorf("%q: %v %s", remedy, err, full)
	}
}

// A panic is shown from its first line, not from the end of the stack.
func TestPanicShowsItsCause(t *testing.T) {
	if ls := tail("x\npanic: boom\n" + strings.Repeat("stack\n", 50)); len(ls) != shownLines || ls[0] != "    panic: boom" {
		t.Errorf("%q", ls)
	}
}

// A package that fails with no failed test (its TestMain) fails its tests.
func TestPackageFailsAlone(t *testing.T) {
	_, a := goSays(t, `{"Action":"pass","Package":"m/a","Test":"TestA"}
{"Action":"pass","Package":"m/a","Test":"TestA2"}
{"Action":"output","Package":"m/a","Output":"a server still runs\n"}
{"Action":"fail","Package":"m/a"}
{"Action":"pass","Package":"m/b","Test":"TestB"}
`)
	if !strings.Contains(a.Result, "1 passed, 2 failed") || !strings.Contains(a.Result, "TestA: fail\n    a server still runs\n") {
		t.Errorf("%+v", a)
	}
}

// A test that go does not report is not run, also when its package passes (a TestMain that runs no test).
func TestNoResultIsNotRun(t *testing.T) {
	_, a := goSays(t, `{"Action":"pass","Package":"m/a"}
{"Action":"pass","Package":"m/b","Test":"TestB"}
{"Action":"pass","Package":"m/b"}
`)
	if len(a.Warnings) != 1 || a.Warnings[0].Cause != "2 tests not run: go gave no result for it (2)" || !strings.Contains(a.Result, "1 passed, 2 not run") {
		t.Errorf("%+v", a)
	}
}

// A test or a case that skips itself is not run, with its reason, in one line.
func TestSkippedIsNotRun(t *testing.T) {
	_, a := goSays(t, `{"Action":"output","Package":"m/a","Test":"TestA","Output":"    a_test.go:5: real git: set SE_REAL=1\n"}
{"Action":"skip","Package":"m/a","Test":"TestA"}
{"Action":"output","Package":"m/a","Test":"TestA2/real","Output":"    a_test.go:9: real git: set SE_REAL=1\n"}
{"Action":"skip","Package":"m/a","Test":"TestA2/real"}
{"Action":"pass","Package":"m/a","Test":"TestA2"}
{"Action":"pass","Package":"m/b","Test":"TestB"}
`)
	if len(a.Warnings) != 1 || a.Warnings[0].Cause != "1 test not run, 1 case of other tests not run: real git: set SE_REAL=1 (2)" || !strings.Contains(a.Result, "2 passed, 1 not run") {
		t.Errorf("%+v", a)
	}
}

// With SE_REAL=1 the tests reach git, and a pass kept without it does not count.
func TestRealRunsUnsealed(t *testing.T) {
	x, _, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", goPasses(&runs, nil))
	Test(x, []string{"--all"}, nil)
	sealed := slices.Clone(p.SealedLines)
	x.Env = map[string]string{RealVar: "1"}
	if a := Test(x, []string{"--all"}, nil); len(runs) != 2 || !slices.Contains(sealed, "go "+runs[0]) || slices.Contains(p.SealedLines[len(sealed):], "go "+runs[1]) {
		t.Errorf("%q, sealed %q, %+v", runs, p.SealedLines, a)
	}
}

// --update runs the named test with -update, names the files it wrote, and lets a normal run judge.
func TestUpdateRenewsGolden(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	var runs []string
	pass := goPasses(&runs, nil)
	p.TeachProgram("go", func(args []string, stdin string) sio.Result {
		if args, ok := strings.CutSuffix(strings.Join(args, " "), " -args -update"); ok {
			runs = append(runs, "update: "+args)
			_ = tree.Seed("a/testdata/x.golden", []byte("new\n"))
			return sio.Result{Exit: 1}
		}
		return pass(args, stdin)
	})
	a := Test(x, []string{"--update", "a/a_test.go::TestA"}, nil)
	run := "test -json -count=1 -run ^(TestA)$ m/a"
	if !slices.Equal(runs, []string{"update: " + run, run}) || !strings.HasPrefix(a.Result, "renewed: a/testdata/x.golden\n1 selected of 3 ") {
		t.Errorf("%q %+v", runs, a)
	}
	if a := Test(x, []string{"--update", "a/a_test.go::TestA"}, nil); a.Kind != cli.Refusal || !strings.HasPrefix(a.Note.Cause, "no golden file renewed") {
		t.Errorf("nothing to renew: %+v", a)
	}
	if a := Test(x, []string{"--update"}, nil); a.Kind != cli.Refusal || a.Note.Cause != "--update with no test named" { // else it renews every golden file
		t.Errorf("no name: %+v", a)
	}
}

// A golden file that --update puts back as it is in HEAD is renewed too.
func TestUpdateBackToHead(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	head, _ := tree.Read("a/a.go")
	_ = tree.Seed("a/a.go", []byte("by hand\n"))
	var runs []string
	pass := goPasses(&runs, nil)
	p.TeachProgram("go", func(args []string, stdin string) sio.Result {
		if slices.Contains(args, "-update") {
			_ = tree.Seed("a/a.go", head)
		}
		return pass(args, stdin)
	})
	if a := Test(x, []string{"--update", "a"}, nil); !strings.HasPrefix(a.Result, "renewed: a/a.go\n2 selected of 3 ") {
		t.Errorf("%+v", a)
	}
}

// An --update that renews nothing because the test does not build says so.
func TestUpdateShowsItsFailure(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	p.TeachProgram("go", func([]string, string) sio.Result {
		return sio.Result{Exit: 1, Stdout: `{"ImportPath":"m/b [m/b.test]","Action":"build-output","Output":"b/b_test.go:9:2: undefined: Gone\n"}
{"Action":"fail","Package":"m/b","FailedBuild":"m/b [m/b.test]"}
`}
	})
	a := Test(x, []string{"--update", "b"}, nil)
	out, _, _ := strings.Cut(strings.TrimPrefix(a.Note.Remedy, "read "), ",")
	full, err := tree.Read(out)
	if a.Kind != cli.Refusal || !strings.HasSuffix(a.Note.Cause, "1 test failed: b/b_test.go::TestB") || err != nil || !strings.Contains(string(full), "undefined: Gone") {
		t.Errorf("%+v, %v %s", a, err, full)
	}
}

// The finding of a failed test stays open when another test of its file runs alone; its own pass closes it.
// The files did not change, so that pass leaves the note of a flaky test.
func TestFindingOfATestThatDidNotRunStays(t *testing.T) {
	x, _, p, _ := goWorld(t)
	var runs []string
	fail := map[string]bool{"m/a.TestA": true}
	p.TeachProgram("go", goPasses(&runs, fail))
	causes := func(args ...string) (out []string) {
		Test(x, args, nil)
		o, err := store.Open(x)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range o.Findings {
			out = append(out, f.Cause)
		}
		return out
	}
	if got := causes("a"); !slices.Equal(got, []string{"TestA failed"}) {
		t.Fatalf("a fail: %q", got)
	}
	if got := causes("a/a_test.go::TestA2"); !slices.Equal(got, []string{"TestA failed"}) {
		t.Errorf("another test: %q", got)
	}
	delete(fail, "m/a.TestA")
	if got := causes(`a\a_test.go::TestA`); !slices.Equal(got, []string{"TestA gave a pass and a fail on the same inputs"}) { // as a Windows shell writes it
		t.Errorf("a pass: %q", got)
	}
}

// A long list of tests runs in several go commands, each short enough for Windows; a package stays whole.
func TestLongPatternIsSplit(t *testing.T) {
	x, _, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", goPasses(&runs, nil))
	long := strings.Repeat("x", maxPattern)
	r, err := (&goModule{x: x, m: "."}).run(selection{work: true}, []goTest{{pkg: "m/a", name: long}, {pkg: "m/a", name: "TestA"}, {pkg: "m/b", name: "TestB"}})
	if err != nil || len(runs) != 2 || !strings.HasSuffix(runs[0], "|TestA)$ m/a") || !strings.HasSuffix(runs[1], "^(TestB)$ m/b") || r.At("m/b.TestB").Result != "pass" {
		t.Errorf("%d runs, %v", len(runs), err)
	}
}

// A language with no test left nothing out: no warning. With a test, the missing tool is named with its remedy.
func TestMissingToolWithNoTest(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	stop := sio.Result{Exit: 4, Stderr: "ERROR: usage: pytest\npytest: error: unrecognized arguments: --testmon\n"}
	p.Teach("pytest --testmon -q -rA", stop)
	p.Teach("pytest -q -rA", sio.Result{Stdout: "PASSED tools/test_plan.py::test_p\n1 passed in 0.01s\n"})
	_ = tree.Seed("tools/plan.py", []byte("x = 1\n"))
	if a := Test(x, nil, nil); a.Kind != cli.Done || len(a.Warnings) != 0 {
		t.Errorf("no test: %+v", a)
	}
	_ = tree.Seed("tools/test_plan.py", []byte("def test_p(): pass\n"))
	a := Test(x, nil, nil)
	if len(a.Warnings) != 1 || a.Warnings[0] != (cli.Note{Cause: "python tests not run: pytest-testmon is not installed",
		Remedy: "se test --all runs every test without it; or pip install pytest-testmon, then se test"}) {
		t.Errorf("a test: %+v", a)
	}
	r, err := pyTests(x, selection{all: true}) // every test needs no testmon
	if err != nil || len(r.Tests) != 1 {
		t.Errorf("%+v %v", r, err)
	}
}

// Reasons of one kind are one part of the line, with an example.
func TestSkipLineGroupsReasons(t *testing.T) {
	got := skipLine(map[string]string{"a": "todo: the page", "b": "todo: the band", "c": "real git: set SE_REAL=1"})
	if got != "3 tests not run: todo, such as todo: the page (2), real git: set SE_REAL=1 (1)" {
		t.Error(got)
	}
}

// Only a Go test has cases: a slash in the name of any other test is part of its name.
func TestSkipLineCountsATestWithASlash(t *testing.T) {
	got := skipLine(map[string]string{"src/a.test.js::GET /users/1 gives one": "todo in its file", "a_test.go::TestA/case": "real git: set SE_REAL=1"})
	if got != "1 test not run, 1 case of other tests not run: real git: set SE_REAL=1 (1), todo in its file (1)" {
		t.Error(got)
	}
}

// A package that reached the time limit of go: its tests that had not finished are no failed tests, and those that passed
// did pass. The run is red, and one warning names the package.
func TestAPackageOverItsTimeHasNoFailedTests(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	_ = tree.Seed("a/a_test.go", []byte("package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n\nfunc TestB(t *testing.T) {}\n\nfunc TestC(t *testing.T) {}\n"))
	p.TeachProgram("go", func([]string, string) sio.Result {
		return sio.Result{Exit: 1, Stdout: `{"Action":"pass","Package":"m/a","Test":"TestA"}
{"Action":"output","Package":"m/a","Test":"TestB/x","Output":"panic: test timed out after 10m0s\n"}
{"Action":"output","Package":"m/a","Test":"TestB/x","Output":"\trunning tests:\n"}
{"Action":"output","Package":"m/a","Test":"TestB/x","Output":"\t\tTestB (1m2s)\n"}
{"Action":"output","Package":"m/a","Test":"TestB/x","Output":"\t\tTestB/x (1m1s)\n"}
{"Action":"output","Package":"m/a","Output":"FAIL m/a 600s\n"}
{"Action":"fail","Package":"m/a"}
`}
	})
	a := Test(x, []string{"a"}, nil)
	const want = "the package a was stopped after 10m; 2 tests had not finished: TestB, TestC; then ran TestB for 1m2s"
	if a.Exit != exitFailed || len(a.Warnings) != 1 || a.Warnings[0].Cause != want {
		t.Errorf("exit %d, %+v; want %q", a.Exit, a.Warnings, want)
	}
	if !strings.Contains(a.Result, "; 1 passed, 2 not finished in ") || strings.Contains(a.Result, "fail") {
		t.Errorf("%s; want 1 passed, 2 not finished and none failed", a.Result)
	}
}

// With SE_REAL=1 a package gets more time than go gives it, but for a limit of the person's own.
func TestRealTestsGetMoreTime(t *testing.T) {
	for _, c := range []struct{ real, flags, want string }{
		{"1", "", "-timeout=" + realLimit}, {"1", "-timeout=1h", ""}, {"", "", ""},
	} {
		x, _, p, _ := goWorld(t)
		var runs []string
		p.TeachProgram("go", goPasses(&runs, nil))
		x.Env = map[string]string{RealVar: c.real, "GOFLAGS": c.flags}
		Test(x, []string{"--all"}, nil)
		if len(runs) != 1 || c.want == "" && strings.Contains(runs[0], "-timeout") || !strings.Contains(runs[0], c.want) {
			t.Errorf("%+v: %q", c, runs)
		}
	}
}

// A test that started when its package stopped shows what it printed; the TestMain of a package is no test.
func TestStoppedTestShowsItsOutput(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	_ = tree.Seed("a/a_test.go", []byte("package a\n\nimport \"testing\"\n\nfunc TestMain(m *testing.M) {}\n\nfunc TestA(t *testing.T) {}\n"))
	p.TeachProgram("go", func([]string, string) sio.Result {
		return sio.Result{Exit: 1, Stdout: `{"Action":"output","Package":"m/a","Test":"TestA","Output":"panic: boom\n"}
{"Action":"output","Package":"m/a","Output":"FAIL m/a 600s\n"}
{"Action":"fail","Package":"m/a"}
`}
	})
	if a := Test(x, []string{"a"}, nil); !strings.HasPrefix(a.Result, "1 selected of 2 ") || !strings.Contains(a.Result, "TestA: fail\n    panic: boom\n    FAIL m/a 600s") {
		t.Errorf("%+v", a)
	}
}

// A test by its bare name runs on a tree with no change, as one by its file does, and again when it passed before. The answer
// names it, and does not say "all".
// serves: F29.a
func TestABareNameRunsOnACleanTree(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", goPasses(&runs, nil))
	for range 2 {
		if a := Test(x, []string{"TestA2"}, nil); !strings.Contains(a.Result, "1 selected") || !strings.Contains(a.Result, "asked: TestA2;") {
			t.Errorf("se test TestA2: %+v", a)
		}
	}
	if want := "test -json -count=1 -run ^(TestA2)$ m/a"; !slices.Equal(runs, []string{want, want}) {
		t.Errorf("%q; want twice %q", runs, want)
	}
	if a := Test(x, []string{"TestA2", "--dry-run"}, nil); !strings.HasPrefix(a.Result, "1 Go test would run") {
		t.Errorf("the dry run: %+v", a)
	}
	none := func(what string) {
		t.Helper()
		if a := Test(x, []string{"TestNone"}, nil); a.Kind != cli.Refusal || a.Note.Cause != "no test matches TestNone" || len(a.Warnings) > 0 {
			t.Errorf("a name that no test has, %s: %+v", what, a)
		}
	}
	none("in a project of Go alone")
	if a := Test(x, []string{"TestA2", "TestNone"}, nil); a.Kind != cli.Done || len(a.Warnings) != 1 || a.Warnings[0].Cause != "not run: no test matches TestNone" {
		t.Errorf("a name that no test has beside one: %+v", a)
	}
	_ = tree.Seed("tests/test_y.py", []byte("def test_f(): pass\n"))
	none("with a Python test beside it")
	if a := Test(x, []string{"TestA2"}, nil); a.Kind != cli.Done || len(a.Warnings) > 0 {
		t.Errorf("a right name with a Python test beside it: %+v; want no word of pytest", a)
	}
}
