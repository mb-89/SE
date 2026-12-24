package testsel

import (
	"strings"
	"testing"

	sio "se/internal/io"
)

// C32 use 4 (F15): a second release suite on the same files takes the passes of the first. It takes none of another run, or of another
// environment: what a test reads there no hash of its files says.
//
// serves: F15.b
func TestAllReusesPassed(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", goPasses(&runs, nil))
	ranNow(x, &runs, "--all")
	files, _ := x.VCS.Files("HEAD")
	x.Env = map[string]string{"DB": "1"}
	for _, c := range []struct {
		what   string
		change func()
		reused int
	}{
		{"after se test", func() {}, 0},
		{"a second one", func() {}, 3},
		{"with no database", func() { x.Env = map[string]string{} }, 0},
		{"with it again", func() { x.Env = map[string]string{"DB": "1"} }, 0}, // the last run on a tree is the one that is kept
		{"after a change", func() { _ = tree.Seed("a/a.go", []byte("package a\n\n// A changed.\n")) }, 1},
	} {
		c.change()
		if o, err := All(x, files, "t1"); err != nil || o.Passed != 3 || o.Reused != c.reused {
			t.Errorf("%s: %d reused of %d, %v; want %d", c.what, o.Reused, o.Passed, err, c.reused)
		}
	}
}

// C32 use 5 (F15, Q2): a test in a file whose first line is "// se: suite-only" runs only in the release suite;
// the release suite names it.
func TestSuiteOnly(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	_ = tree.Seed("a/a_test.go", []byte("// se: suite-only\npackage a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n"))
	var runs []string
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		runs = append(runs, strings.Join(args, " "))
		return sio.Result{Exit: 1, Stdout: `{"Action":"fail","Package":"m/a","Test":"TestA"}` + "\n" + `{"Action":"pass","Package":"m/b","Test":"TestB"}` + "\n"}
	})
	o, err := Select(x, "HEAD", []string{"a/a.go", "c/c.go"}, "t1")
	if err != nil || o.Selected != 1 || runs[0] != "test -json -count=1 -run ^(TestB)$ m/b" {
		t.Fatalf("select: %+v %v %q", o, err, runs)
	}
	files, _ := x.VCS.Files("HEAD")
	o, err = All(x, files, "t2")
	if err != nil || len(o.SuiteOnly) != 1 || o.SuiteOnly[0] != "a/a_test.go::TestA" || o.FailedIDs()[0] != "a/a_test.go::TestA" {
		t.Fatalf("all: %+v %v", o, err)
	}
}

// For the release of an agent no pass counts that was kept before: it could have written one.
func TestAllAnewTakesNoKeptPass(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", goPasses(&runs, nil))
	fs := committed(t, x, tree, nil)
	for i, run := range []func(sio.IO, []string, string) (Outcome, error){All, All, AllAnew} {
		o, err := run(x, fs, "t1")
		if want := []int{0, 3, 0}[i]; err != nil || o.Passed != 3 || o.Reused != want {
			t.Errorf("run %d: %d passed, %d of them kept, %v; want 3 and %d", i, o.Passed, o.Reused, err, want)
		}
	}
}
