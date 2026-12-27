package testsel

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"se/internal/api"
	"se/internal/checks"
	"se/internal/cli"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/testkit/cost"
	"se/internal/work/state"
)

// The remedy of a finding of a test is "se test", with nothing named: it closes the finding when the test is right again.

// openTests gives the open errors of tests, "<file>: <cause>" each.
func openTests(t *testing.T, x sio.IO) string {
	t.Helper()
	open, err := checks.Open(x)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, f := range open.Findings {
		if Waits(f.Rule) {
			out = append(out, f.Path+": "+f.Cause)
		}
	}
	return strings.Join(out, "\n")
}

// broken is goWorld with TestA2 failed once, on a changed a.go. fail names the tests that fail from now on.
func broken(t *testing.T) (x sio.IO, tree *files.Fake, runs *[]string, fail map[string]bool) {
	t.Helper()
	x, tree, p, _ := goWorld(t)
	runs, fail = &[]string{}, map[string]bool{}
	p.TeachProgram("go", goPasses(runs, fail))
	_ = tree.Seed("a/a.go", []byte("package a\n\nfunc F() int { return len(\"right\") }\n"))
	Test(x, nil, nil)
	fail["m/a.TestA2"] = true
	_ = tree.Seed("a/a.go", []byte("package a\n\nfunc F() int { return len(\"wrong\") }\n"))
	Test(x, nil, nil)
	if got := openTests(t, x); got != "a/a_test.go: TestA2 failed" {
		t.Fatalf("open: %q", got)
	}
	return x, tree, runs, fail
}

func commitAll(t *testing.T, x sio.IO, msg string) {
	t.Helper()
	if _, err := x.VCS.(*vcs.Fake).CommitAll(msg, false); err != nil {
		t.Fatal(err)
	}
}

func TestTheRepairOfATestClosesItsFinding(t *testing.T) {
	t.Run("undone: it passed before on the same files", func(t *testing.T) {
		x, tree, runs, fail := broken(t)
		delete(fail, "m/a.TestA2")
		_ = tree.Seed("a/a.go", []byte("package a\n\nfunc F() int { return len(\"right\") }\n"))
		n := len(*runs)
		if a := Test(x, nil, nil); a.Kind != cli.Done || len(*runs) != n || openTests(t, x) != "" {
			t.Errorf("%+v, %d runs, open: %s", a, len(*runs)-n, openTests(t, x))
		}
	})
	t.Run("committed: nothing is changed", func(t *testing.T) {
		x, tree, runs, fail := broken(t)
		commitAll(t, x, "still wrong")
		if a := Test(x, nil, nil); !strings.Contains(a.Result, "a/a_test.go::TestA2: fail") || openTests(t, x) == "" {
			t.Errorf("still wrong: %+v, open: %q", a, openTests(t, x))
		}
		delete(fail, "m/a.TestA2")
		_ = tree.Seed("a/a.go", []byte("package a\n\nfunc F() int { return len(\"repaired\") }\n"))
		commitAll(t, x, "repaired")
		a := Test(x, nil, nil)
		if last := (*runs)[len(*runs)-1]; !strings.HasPrefix(a.Result, "1 selected of 3 (changed: 0 files); 1 passed") ||
			!strings.Contains(last, "^(TestA2)$ m/a") || openTests(t, x) != "" {
			t.Errorf("%+v\n%s\nopen: %q", a, last, openTests(t, x))
		}
		if a := Test(x, nil, nil); !strings.Contains(a.Result, "0 selected") {
			t.Errorf("nothing is open, and it ran again: %+v", a)
		}
	})
	t.Run("beside another test of the file", func(t *testing.T) {
		x, _, _, fail := broken(t)
		fail["m/a.TestA"] = true
		Test(x, []string{"a/a_test.go::TestA"}, nil)
		if got := openTests(t, x); !strings.Contains(got, "TestA failed") || !strings.Contains(got, "TestA2 failed") {
			t.Fatalf("a finding that no pass closed is gone: %q", got)
		}
		clear(fail)
		commitAll(t, x, "both")
		Test(x, []string{"a/a_test.go::TestA"}, nil)
		if got := openTests(t, x); got != "a/a_test.go: TestA2 failed" {
			t.Errorf("open: %q", got)
		}
		if Test(x, nil, nil); openTests(t, x) != "" {
			t.Errorf("open: %q", openTests(t, x))
		}
	})
	t.Run("the test is gone, or its file", func(t *testing.T) {
		x, tree, _, _ := broken(t)
		_ = tree.Seed("a/a_test.go", []byte("package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { F() }\n"))
		commitAll(t, x, "no TestA2")
		if a := Test(x, nil, nil); a.Kind != cli.Done || openTests(t, x) != "" {
			t.Errorf("%+v, open: %q", a, openTests(t, x))
		}
		if err := checks.Apply(x, []api.Finding{{Rule: TestRule, Path: "gone/g_test.go", Severity: "error", Cause: "TestG failed", Remedy: "fix it, then se test"}}); err != nil {
			t.Fatal(err)
		}
		if a := Test(x, nil, nil); a.Kind != cli.Done || openTests(t, x) != "" {
			t.Errorf("%+v, open: %q", a, openTests(t, x))
		}
	})
	t.Run("a change that no run saw", func(t *testing.T) { // the hook of an edit names the open tests
		x, tree, _, fail := broken(t)
		clear(fail)
		_ = tree.Seed("b/b.go", []byte("package b\n\nfunc F() int { return len(\"changed\") }\n"))
		if err := checks.Apply(x, pending(new(Kept), x, "b/b.go")); err != nil {
			t.Fatal(err)
		}
		if got := openTests(t, x); !strings.Contains(got, "TestB has no pass") {
			t.Fatalf("open: %q", got)
		}
		commitAll(t, x, "all")
		if Test(x, nil, nil); openTests(t, x) != "" {
			t.Errorf("open: %q", openTests(t, x))
		}
	})
	t.Run("a tool that does not run closes nothing", func(t *testing.T) {
		x, _, _, _ := broken(t)
		commitAll(t, x, "wrong")
		x.Programs = missing{x.Programs}
		if a := Test(x, nil, nil); !strings.Contains(a.Result, "go tests not run") || openTests(t, x) != "a/a_test.go: TestA2 failed" {
			t.Errorf("%+v, open: %q", a, openTests(t, x))
		}
	})
}

// missing is a machine with no program.
type missing struct{ sio.Programs }

func (missing) Run(name string, _ []string, _ string) (sio.Result, error) {
	return sio.Result{}, fmt.Errorf("%s %w", name, sio.ErrNotInstalled)
}

// A package that did not build and builds again closes its finding, also after the commit, and with tests of its own.
func TestTheRepairOfABuildClosesItsFinding(t *testing.T) {
	for _, file := range []string{"c/c.go", "a/a.go"} {
		x, _, p, _ := goWorld(t)
		var runs []string
		p.TeachProgram("go", goPasses(&runs, nil))
		dir := "m/" + file[:1]
		p.Teach("go "+strings.Join(goBuildArgs([]string{dir}), " "), sio.Result{Stdout: `{"ImportPath": "` + dir + `"}`})
		if err := checks.Apply(x, []api.Finding{{Rule: TestRule, Path: file, Line: 3, Severity: "error", Cause: "build failed", Remedy: "fix it, then se test"}}); err != nil {
			t.Fatal(err)
		}
		if a := Test(x, nil, nil); a.Kind != cli.Done || openTests(t, x) != "" {
			t.Errorf("%s: %+v, open: %q", file, a, openTests(t, x))
		}
	}
}

// With no place to keep the findings the report of a long run still comes out, and says that they are not kept.
func TestTheReportStaysWithNoHub(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	p.TeachProgram("go", goPasses(&[]string{}, map[string]bool{"m/a.TestA": true}))
	_ = tree.Seed("a/a.go", []byte("package a\n\nfunc F() int { return len(\"changed\") }\n"))
	x.Hub = hub.NewLazy(func() (*hub.Bus, error) { return nil, errors.New("no hub starts here") })
	a := Test(x, nil, nil)
	if a.Kind != cli.Done || !strings.Contains(a.Result, "a/a_test.go::TestA: fail") || !strings.Contains(fmt.Sprint(a.Warnings), "no hub starts here") {
		t.Errorf("%+v", a)
	}
}

// A repository inside this one is one path that ends in "/", with no bytes to read.
func TestARepositoryInside(t *testing.T) {
	x, _, _, _ := goWorld(t)
	x.Files = folders{x.Files}
	x.VCS = inside{x.VCS}
	if a := Test(x, nil, nil); a.Kind != cli.Done {
		t.Errorf("%+v", a)
	}
}

type folders struct{ sio.Files }

func (f folders) Read(p string) ([]byte, error) {
	if strings.HasSuffix(p, "/") {
		return nil, errors.New("read " + p + ": is a directory")
	}
	return f.Files.Read(p)
}

type inside struct{ sio.VersionControl }

func (inside) Changed(string) ([]string, error) { return []string{"other/"}, nil }

// notRun gives the open findings of the rule chk-042, "<file>: <cause>; <remedy>" each.
func notRun(t *testing.T, x sio.IO) string {
	t.Helper()
	open, err := checks.Open(x)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, f := range open.Findings {
		if f.Rule == NotRunRule {
			out = append(out, f.Path+": "+f.Cause+"; "+f.Remedy)
		}
	}
	return strings.Join(out, "\n")
}

// F10.a: a case of a test that measured nothing here is kept as the warning chk-042 on the file of the test, though the
// test itself passed. It stays open until the test ran and measured. A release runs the test again: its pass is no proof.
func TestAMeasurementThatDidNotRunIsKept(t *testing.T) {
	if notMeasured != cost.NotMeasured {
		t.Fatalf("the reason starts with %q here and %q in the cost kit", notMeasured, cost.NotMeasured)
	}
	x, tree, p, _ := goWorld(t)
	measures, runs := false, []string{}
	pass := goPasses(&runs, nil)
	p.TeachProgram("go", func(args []string, stdin string) sio.Result {
		if args[0] == "test" && !slices.Contains(args, "-run") { // a release names no test
			args = append([]string{"test", "-json", "-count=1", "-run", "^(TestA|TestA2|TestB)$"}, args[3:]...)
		}
		r := pass(args, stdin)
		if !measures && args[0] == "test" && strings.Contains(r.Stdout, `"Test":"TestA"`) {
			r.Stdout = `{"Action":"output","Package":"m/a","Test":"TestA/within","Output":"    a_test.go:9: not measured: valgrind is missing; remedy: install valgrind\n"}
{"Action":"skip","Package":"m/a","Test":"TestA/within"}
{"Action":"output","Package":"m/a","Test":"TestA/again","Output":"    a_test.go:10: not measured: valgrind is missing; remedy: install valgrind\n"}
{"Action":"skip","Package":"m/a","Test":"TestA/again"}
{"Action":"output","Package":"m/a","Test":"TestA/real","Output":"    a_test.go:11: real git: set SE_REAL=1\n"}
{"Action":"skip","Package":"m/a","Test":"TestA/real"}
` + r.Stdout
		}
		return r
	})
	const want = "a/a_test.go: TestA not measured: valgrind is missing; install valgrind, then se test a/a_test.go::TestA"
	_ = tree.Seed("a/a.go", []byte("package a\n\n// changed\n"))
	a := Test(x, nil, nil)
	if got := notRun(t, x); a.Kind != cli.Done || got != want {
		t.Fatalf("open: %q\nwant: %q\n%+v", got, want, a)
	}
	open, _ := checks.Open(x)
	if got := open.Findings[0]; got.Severity != "warning" || got.Line != 5 {
		t.Errorf("%+v; want a warning on the line of the test", got)
	}
	port, err := x.Hub.Port("work")
	if err != nil {
		t.Fatal(err)
	}
	if n, err := state.ReadCounts(port); err != nil || n["W"] != 1 {
		t.Errorf("se status counts %v %v; want 1 warning", n, err)
	}
	_ = tree.Seed("b/b.go", []byte("package b\n\n// changed\n"))
	Test(x, []string{"b/b_test.go"}, nil)
	Test(x, []string{"a/a_test.go::TestA2"}, nil)
	n := len(runs)
	Test(x, nil, nil) // a work run takes the pass that it has: it runs nothing again for the measurement
	if got := notRun(t, x); got != want || len(runs) != n {
		t.Errorf("after a run that did not measure: %d runs, open: %q", len(runs)-n, got)
	}
	commitAll(t, x, "all")
	files, _ := x.VCS.Files("HEAD")
	release := func() string {
		o, err := All(x, files, "release")
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, f := range o.Found {
			out = append(out, f.Rule+" "+f.Severity+" "+f.Path+": "+f.Cause)
		}
		return strings.Join(out, "\n")
	}
	for range 2 { // each release runs it again
		if got := release(); got != "chk-042 warning a/a_test.go: TestA not measured: valgrind is missing" || !strings.Contains(runs[len(runs)-1], "m/a") {
			t.Errorf("a release found %q, and ran %q", got, runs[len(runs)-1])
		}
	}
	measures = true
	if got := release(); got != "" {
		t.Errorf("a release that measured found %q", got)
	}
	if Test(x, []string{"a/a_test.go::TestA"}, nil); notRun(t, x) != "" {
		t.Errorf("measured, and open: %q", notRun(t, x))
	}
}

// A run that asks only for the test with an open failure says nothing of the others of its file: a missing measurement there stays open.
func TestAnotherOpenTestLeavesTheMeasurementOpen(t *testing.T) {
	x, _, _, _ := broken(t)
	commitAll(t, x, "red")
	waits := api.Finding{Rule: NotRunRule, Path: "a/a_test.go", Line: 5, Severity: "warning", Cause: "TestA not measured: valgrind is missing", Remedy: "install it"}
	if err := checks.Apply(x, []api.Finding{waits}); err != nil {
		t.Fatal(err)
	}
	if a := Test(x, nil, nil); !strings.HasPrefix(a.Result, "1 selected") || !strings.Contains(notRun(t, x), "TestA not measured") {
		t.Errorf("open: %q\n%s", notRun(t, x), a.Result)
	}
}

// A close is for a whole file: the finding of another test of the file, and one of another cause, stay.
func TestAMeasurementClosesOnlyItsOwnFinding(t *testing.T) {
	x, _, p, _ := goWorld(t)
	p.TeachProgram("go", goPasses(&[]string{}, nil))
	of := func(name string, line int) api.Finding {
		return api.Finding{Rule: NotRunRule, Path: "a/a_test.go", Line: line, Severity: "warning", Cause: name + " not measured: valgrind is missing", Remedy: "install it"}
	}
	language := api.Finding{Rule: NotRunRule, Path: "a/a_test.go", Severity: "warning", Cause: "tests not run: go is not installed", Remedy: "install go"}
	if err := checks.Apply(x, []api.Finding{of("TestA", 5), of("TestA2", 7), of("TestGone", 9), language}); err != nil {
		t.Fatal(err)
	}
	Test(x, []string{"a/a_test.go::TestA"}, nil)
	if got := notRun(t, x); strings.Contains(got, "TestA not") || strings.Contains(got, "TestGone") || !strings.Contains(got, "TestA2 not") || !strings.Contains(got, "go is not installed") {
		t.Errorf("open: %q", got)
	}
}
