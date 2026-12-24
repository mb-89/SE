package testsel

import (
	"errors"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/doorset"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/testkit/faults"
)

// A test passed before a change and fails since. Whatever fails while se test runs, a door or the go command, the answer
// does not call it green: it names the failed test, or the fault.
func TestNoFalseGreenWithAFault(t *testing.T) {
	const failed = "b/b_test.go::TestB: fail"
	for _, args := range [][]string{nil, {"--all"}, {"b"}} {
		world := func(t *testing.T) (doorset.IO, func(cli.Answer) error) {
			x, tree, p, _ := goWorld(t)
			var runs []string
			fail := map[string]bool{}
			p.TeachProgram("go", goPasses(&runs, fail))
			if a := Test(x, []string{"--all"}, nil); a.Kind != cli.Done || !strings.Contains(a.Result, "3 passed") {
				t.Fatalf("before the change: %+v", a)
			}
			_ = tree.Seed("c/c.go", []byte("package c\n\n// C changed.\n"))
			fail["m/b.TestB"] = true
			return x, func(a cli.Answer) error {
				if !strings.Contains(a.Result, failed) {
					return errors.New("the failed test is not named")
				}
				return nil
			}
		}
		run := func(x doorset.IO) cli.Answer {
			a := Test(x, args, nil)
			if a.Kind == cli.Done && !strings.Contains(a.Result, failed) && !strings.Contains(warned(a), faults.Err.Error()) {
				t.Errorf("se test %v: no failed test and no fault: %+v", args, a)
			}
			return a
		}
		faults.Command(t, world, run)
		faults.Lasting(t, func(t *testing.T, d *faults.Doors) {
			x, _ := world(t)
			run(d.Wrap(x))
		})
	}
}

// A new file lies in a folder that a test walks, and the test fails now. No build names that test, so SE has to look for it: whatever
// fails, the answer names the test or the fault.
func TestNoFaultHidesATestThatWalks(t *testing.T) {
	faults.Lasting(t, func(t *testing.T, d *faults.Doors) {
		x, tree, p, _ := goWorld(t)
		_ = tree.Seed("a/walk_test.go", []byte("package a\n\nimport \"testing\"\n\nfunc TestWalk(t *testing.T) { filepath.WalkDir(\"../data\", look) }\n"))
		_ = tree.Seed("data/old.yaml", []byte("a: 1\n"))
		if _, err := x.VCS.(*vcs.Fake).CommitAll("walk", false); err != nil {
			t.Fatal(err)
		}
		var runs []string
		p.Teach(programs.Line("go", goListArgs()), sio.Result{Stdout: strings.Replace(goList, `"a_test.go"`, `"a_test.go", "walk_test.go"`, 1)})
		p.TeachProgram("go", goPasses(&runs, map[string]bool{"m/a.TestWalk": true}))
		_ = tree.Seed("data/new.yaml", []byte("b: 1\n"))
		a := Test(d.Wrap(x), nil, nil)
		if a.Kind == cli.Done && !strings.Contains(a.Result, "a/walk_test.go::TestWalk: fail") && !strings.Contains(warned(a), faults.Err.Error()) {
			t.Errorf("%s fails, and the answer names no failed test and no fault: %+v", d.Last, a)
		}
	})
}

func warned(a cli.Answer) string {
	var s strings.Builder
	for _, w := range a.Warnings {
		s.WriteString(w.Cause)
	}
	return s.String() + a.Result
}
