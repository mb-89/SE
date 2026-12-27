package testsel

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"se/internal/api"
	"se/internal/checks"
	"se/internal/cli"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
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
