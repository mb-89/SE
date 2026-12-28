package testsel

import (
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/vcs"
	"se/internal/testkit/faults"
)

// brokenBy are worlds in which one change breaks one test, each with the file that changed and the name of the test. The choice of tests
// finds the test by another way in each.
func brokenBy(t *testing.T) map[string]func() (x sio.IO, file, test string) {
	fails := func(x sio.IO, id string) sio.IO { // the go of the world, whose run of the test ends red
		pkg, name, _ := strings.Cut(id, " ")
		x.Programs = red{x.Programs, pkg, name}
		return x
	}
	return map[string]func() (sio.IO, string, string){
		"a change of code": func() (sio.IO, string, string) {
			x, tree := codeWorld(t, map[string]string{"a/a.go": "package a\n\nfunc F() int { return 1 }\n", "a/a_test.go": "package a\n\n" + testOf + "F(t *testing.T) { F() }\n"})
			_ = tree.Seed("a/a.go", []byte("package a\n\nfunc F() int { return 2 }\n"))
			x.Programs = &exact{Programs: x.Programs, tree: x.Files, exports: new(atomic.Int32)}
			return fails(x, "m/a TestF"), "a/a.go", "TestF"
		},
		"a file of another folder that a test reads": func() (sio.IO, string, string) {
			x, tree, p, _ := goWorld(t)
			for _, f := range []string{"go.mod", "a/a.go", "a/a_test.go", "b/b.go", "b/b_test.go", "c/c.go"} {
				tree.Delete(f)
			}
			_ = tree.Seed("se/go.mod", []byte("module m\n\ngo 1.24\n"))
			_ = tree.Seed("se/a/a_test.go", []byte("package a\n\nimport \"testing\"\n\n// se: reads ../docs/flow.yaml\n\nfunc TestFlow(t *testing.T) {}\n"))
			_ = tree.Seed("se/docs/flow.yaml", []byte("a: 1\n"))
			if _, err := x.VCS.(*vcs.Fake).CommitAll("base", false); err != nil {
				t.Fatal(err)
			}
			_ = tree.Seed("se/docs/flow.yaml", []byte("a: 2\n"))
			p.TeachProgram("go", func([]string, string) sio.Result {
				return sio.Result{Stdout: `{"ImportPath": "m/a", "Dir": "/r/se/a", "TestGoFiles": ["a_test.go"]}
{"ImportPath": "m/a.test", "Dir": "/tmp/go-build", "Deps": ["m/a"]}`}
			})
			return fails(x, "m/a TestFlow"), "se/docs/flow.yaml", "TestFlow"
		},
	}
}

// red is a go whose run of one test ends red.
type red struct {
	sio.Programs
	pkg, test string
}

func (r red) Sealed(program string, args []string, in string) (sio.Result, error) {
	if slices.Contains(args, "test") {
		return sio.Result{Exit: 1, Stdout: `{"Action":"fail","Package":"` + r.pkg + `","Test":"` + r.test + `"}`}, nil
	}
	return r.Programs.Sealed(program, args, in)
}

// No fault hides a test that the change breaks: whatever call of a door fails, once, the answer names the test or the fault. So it is with se
// test, with the tests of a push, and with the hook after an edit, where the word can be a warning. An answer that calls it green, or says
// nothing, looks like a change that touches no test.
func TestNoFaultHidesABrokenTest(t *testing.T) {
	for name, world := range brokenBy(t) {
		told := func(d *faults.Doors, way, test, said string) {
			if !strings.Contains(said, test) && (d.At == 0 || !strings.Contains(said, faults.Err.Error())) { // 0: with no fault
				t.Errorf("%s, %s: %s fails, and nothing tells the test or the fault: %s", name, way, d.Last, said)
			}
		}
		for _, args := range [][]string{nil, {"--all"}} {
			faults.All(t, func(d *faults.Doors) {
				x, _, test := world()
				a := Test(d.Wrap(x), args, nil)
				told(d, "se test", test+": fail", fmt.Sprintf("%+v", a))
				if a.Kind == cli.Done && a.Exit == 0 && !strings.Contains(a.Result, test+": fail") && len(a.Warnings) == 0 {
					t.Errorf("%s: %s fails, and se test %v is green: %+v", name, d.Last, args, a)
				}
			})
		}
		faults.All(t, func(d *faults.Doors) {
			x, file, test := world()
			o, err := Select(d.Wrap(x), "HEAD", []string{file}, "tree")
			told(d, "a push", test, fmt.Sprintf("%v %v %q", err, o.FailedIDs(), o.Stopped))
		})
	}
}

// The hook after an edit: a hook that knows nothing yet, and one that remembers the edits before. After the fault the next edit finds the test.
func TestNoFaultHidesATestFromTheHook(t *testing.T) {
	for _, warm := range []bool{false, true} {
		faults.All(t, func(d *faults.Doors) {
			r := newRow(t, map[string]string{"a/a.go": "package a\n\nfunc F() int { return 1 }\n", "a/a_test.go": "package a\n\n" + testOf + "F(t *testing.T) { F() }\n"})
			edit := func(x sio.IO, body string) ([]api.Finding, string) {
				r.seed("a/a.go", "package a\n\nfunc F() int { return "+body+" }\n")
				return r.kept.AfterChange(x, "", "a/a.go")
			}
			if warm {
				edit(r.x, "2")
			}
			fs, line := edit(d.Wrap(r.x), "3")
			if said := fmt.Sprintf("%+v %s", fs, line); !strings.Contains(said, "TestF") && !strings.Contains(said, faults.Err.Error()) {
				t.Errorf("%s fails, and the hook (warm: %v) tells neither the test nor the fault: %s", d.Last, warm, said)
			}
			if fs, line := edit(r.x, "4"); len(fs) != 1 {
				t.Errorf("%s failed once, and the next edit finds %+v %s", d.Last, fs, line)
			}
		})
	}
}
