package testsel

import (
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	sio "se/internal/io"
)

// planted breaks what the choice of tests reads: the old text of a file, or in parallel the source of the module.
type planted struct {
	sio.VersionControl
	why string
}

func (p planted) Show(string, string) ([]byte, error) { panic(p.why) }

type plantedFiles struct {
	sio.Files
	at, why string
	armed   *atomic.Bool
}

func (p plantedFiles) Read(f string) ([]byte, error) {
	if f == p.at && p.armed.CompareAndSwap(true, false) {
		panic(p.why)
	}
	return p.Files.Read(f)
}

// brokenWorlds gives a module with a changed file, whose choice of tests breaks in the place of its name.
func brokenWorlds(t *testing.T) map[string]sio.IO {
	t.Helper()
	out := map[string]sio.IO{}
	for _, where := range []string{"the comparison", "a reader beside the others"} {
		x, tree := codeWorld(t, map[string]string{"a/a.go": "package a\n\nfunc F() int { return 1 }\n",
			"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) { F() }\n", "b/b.go": "package b\n\nfunc G() {}\n"})
		_ = tree.Seed("a/a.go", []byte("package a\n\nfunc F() int { return 2 }\n"))
		if where == "the comparison" {
			x.VCS = planted{x.VCS, "planted in " + where}
		} else {
			armed := new(atomic.Bool)
			x.Files = plantedFiles{x.Files, "b/b.go", "planted in " + where, armed}
			list := x.Programs
			x.Programs = after{list, armed}
		}
		out[where] = x
	}
	return out
}

// after arms the fault for one read each time that go listed the packages: the choice reads the source next.
type after struct {
	sio.Programs
	armed *atomic.Bool
}

func (a after) Run(program string, args []string, in string) (sio.Result, error) {
	if args[0] == "list" {
		defer a.armed.Store(true)
	}
	return a.Programs.Run(program, args, in)
}

// A break in the choice of tests never looks like nothing to test: se test ends red with the cause, and says that no test ran. A test
// that is named by its file needs no choice, so it runs: SE can be repaired with its tests.
func TestABrokenChoiceMakesTheRunRed(t *testing.T) {
	for where, x := range brokenWorlds(t) {
		a := Test(x, nil, nil)
		told := ""
		for _, w := range a.Warnings {
			told += w.Cause + "; " + w.Remedy + "\n"
		}
		if a.Exit != exitFailed || !strings.Contains(told, "planted in "+where) || !strings.Contains(told, "no go test ran") || strings.Contains(a.Result, "touches no test") {
			t.Errorf("%s: exit %d, %q, %s; want a red end with the cause", where, a.Exit, a.Result, told)
		}
		if a := Test(x, []string{"a/a_test.go"}, nil); a.Exit != 0 || !strings.Contains(a.Result, "1 passed") {
			t.Errorf("%s: a test named by its file: exit %d, %+v; want its run", where, a.Exit, a)
		}
	}
}

// The check of an edit says it too, to the agent: silence would look like an edit that touches no test.
func TestABrokenChoiceSpeaksAfterAnEdit(t *testing.T) {
	for where, x := range brokenWorlds(t) {
		found, line := new(Kept).AfterChange(indexed(t, x), "", "a/a.go")
		if len(found) != 0 || !strings.Contains(line, "cannot say which tests") || !strings.Contains(line, "planted in "+where) || !strings.Contains(line, "remedy: ") {
			t.Errorf("%s: %v, %q; want a warning with the cause", where, found, line)
		}
	}
}

// A push asks for the tests of its change here, and refuses what Stopped names (internal/land).
func TestABrokenChoiceStopsThePush(t *testing.T) {
	for where, x := range brokenWorlds(t) {
		if o, err := Select(x, "HEAD", []string{"a/a.go"}, "t"); err != nil || len(o.Stopped) != 1 || !strings.Contains(o.Stopped[0], "planted in "+where) {
			t.Errorf("%s: %v, %+v; want the cause among what stops the push", where, err, o)
		} else if q := o.Quiet(); len(q) != 1 { // the project's own command ran its tests: the push says the break all the same
			t.Errorf("%s: %+v; want the note also beside the project's own command", where, q)
		}
	}
}

// A choice that cannot read the types gives an error and breaks not: it goes by the files then, so it finds a test too many and none too
// few, in se test and after an edit.
func TestAChoiceWithNoTypesGoesByTheFiles(t *testing.T) {
	x, tree := codeWorld(t, map[string]string{"a/a.go": "package a\n\nfunc F() int { return 1 }\n\nfunc G() int { return 1 }\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) { F() }\n\nfunc TestG(t *testing.T) { G() }\n"})
	_ = tree.Seed("a/a.go", []byte("package a\n\nfunc F() int { return 2 }\n\nfunc G() int { return 1 }\n"))
	if a := Test(x, nil, nil); a.Exit != 0 || !strings.HasPrefix(a.Result, "1 selected") {
		t.Fatalf("with the types: %+v; want TestF alone", a)
	}
	x.Programs = noTypes{x.Programs}
	_ = tree.Seed("a/a.go", []byte("package a\n\nfunc F() int { return 3 }\n\nfunc G() int { return 1 }\n"))
	if found, line := new(Kept).AfterChange(indexed(t, x), "", "a/a.go"); len(found) != 2 {
		t.Errorf("after an edit: %v, %q; want both tests", found, line)
	}
	if a := Test(x, nil, nil); !strings.HasPrefix(a.Result, "2 selected") || !strings.Contains(a.Result, "2 passed") {
		t.Errorf("se test: %+v; want both tests", a)
	}
}

// noTypes is a go that lists a package outside the module and cannot say where its compiled form is.
type noTypes struct{ sio.Programs }

func (n noTypes) Run(program string, args []string, in string) (sio.Result, error) {
	if slices.Contains(args, "-export") {
		return sio.Result{Exit: 1, Stderr: "planted"}, nil
	}
	r, err := n.Programs.Run(program, args, in)
	r.Stdout = strings.Replace(r.Stdout, `"TestImports":null`, `"TestImports":["testing"]`, 1)
	return r, err
}
