package testsel

import (
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
)

// C32 use 4 (F15): a second release suite on the same inputs runs no test again: the passed results are reused.
// A test that failed, or whose inputs changed, runs again.
func TestAllReusesPassed(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		runs = append(runs, strings.Join(args, " "))
		out := `{"Action":"pass","Package":"m/a","Test":"TestA"}
{"Action":"pass","Package":"m/a","Test":"TestA2"}
{"Action":"pass","Package":"m/b","Test":"TestB"}
`
		return sio.Result{Stdout: out}
	})
	files, _ := x.VCS.Files("HEAD")
	o, err := All(x, files, "t1")
	if err != nil || o.Selected != 3 || o.Reused != 0 {
		t.Fatalf("first: %+v %v", o, err)
	}
	o, err = All(x, files, "t1")
	if err != nil || o.Selected != 3 || o.Passed != 3 || o.Reused != 3 || len(runs) != 1 {
		t.Fatalf("second: %+v %v %q", o, err, runs)
	}
	_ = tree.Seed("a/a.go", []byte("package a\n\nfunc F() int { return len(\"A changed.\") }\n"))
	o, err = All(x, files, "t2")
	if err != nil || o.Reused != 1 || runs[len(runs)-1] != "test -json -count=1 m/a" {
		t.Fatalf("changed: %+v %v %q", o, err, runs)
	}
}

// C32 use 5 (F15, Q2): a test in a file whose first line is "// se: suite-only" runs only in the release suite;
// the release suite names it.
func TestSuiteOnly(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	_ = tree.Seed("a/a_test.go", []byte("// se: suite-only\npackage a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { F() }\n"))
	var runs []string
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		if slices.Contains(args, "-export") { // a is compiled, for no test of it runs
			return sio.Result{}
		}
		runs = append(runs, strings.Join(args, " "))
		return sio.Result{Exit: 1, Stdout: `{"Action":"fail","Package":"m/a","Test":"TestA"}` + "\n" + `{"Action":"pass","Package":"m/b","Test":"TestB"}` + "\n"}
	})
	_ = tree.Seed("c/c.go", []byte("package c\n\nfunc F() int { return len(\"changed\") }\n"))
	_ = tree.Seed("a/a.go", []byte("package a\n\nfunc F() int { return len(\"changed\") }\n"))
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
