package testsel

import (
	"strings"
	"testing"

	sio "se/internal/io"
)

// A second release suite on the same files runs each test again: what a test rests on can be out of sight, as a variable.
//
// serves: F15.b
func TestAReleaseRunsEachTest(t *testing.T) {
	x, _, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", goPasses(&runs, nil))
	files, _ := x.VCS.Files("HEAD")
	for n := range 2 {
		if o, err := All(x, files, "t1"); err != nil || o.Passed != 3 || o.Reused != 0 || len(runs) != n+1 || runs[n] != "test -json -count=1 m/a m/b" {
			t.Fatalf("run %d: %+v %v %q", n, o, err, runs)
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
