package testsel

import (
	"strings"
	"testing"

	sio "se/internal/io"
)

// A command of the project that ends in silence, but not with 0, is no pass: not for the test command, not for a check by hand, and not
// for the checks of a change or a push.
func TestACommandThatEndsInSilenceIsNoPass(t *testing.T) {
	for _, exit := range []int{1, 126, 127} {
		x, tree, p, _ := goWorld(t)
		p.TeachProgram("sh", func([]string, string) sio.Result { return sio.Result{Exit: exit} })
		if _, _, no, err := RunCommand(x, "make test"); no == nil || err != nil {
			t.Errorf("exit %d: the test command passed, %v", exit, err)
		}
		_ = tree.Seed(ListPath, []byte("format: checks/1\nchecks:\n  - {name: lint, run: lint, with: change}\n  - {name: walk, run: walk, with: push}\n  - {name: odd, run: odd, can: have odd, with: push}\n"))
		if a := Test(x, []string{"--checks", "lint"}, nil); a.Exit != 1 || !strings.Contains(a.Result, "lint: red") {
			t.Errorf("exit %d: %+v", exit, a)
		}
		if c, err := Checks(x, []string{"a/a.go"}, WithChange, WithPush); err != nil || len(c.Passed) != 0 || len(c.Red) != 2 || len(c.Left) != 1 {
			t.Errorf("exit %d: %+v, %v", exit, c, err)
		}
	}
}

// What a tool prints on several lines is one line of a warning.
func TestAWarningIsOneLine(t *testing.T) {
	x, _, p, _ := goWorld(t)
	p.TeachProgram("go", func([]string, string) sio.Result {
		return sio.Result{Exit: 1, Stderr: "go: a.go:1:1: first\n\tsecond\n\tthird\n"}
	})
	p.Teach("go "+strings.Join(goListArgs(), " "), sio.Result{Exit: 1, Stderr: "go: a.go:1:1: first\n\tsecond\n\tthird\n"})
	a := Test(x, []string{"--all"}, nil)
	if len(a.Warnings) == 0 {
		t.Fatalf("no warning: %+v", a)
	}
	for _, w := range a.Warnings {
		if strings.Contains(w.Cause+w.Remedy, "\n") || strings.Contains(w.Cause, "go list") && !strings.Contains(w.Cause, "first") {
			t.Errorf("%q", w)
		}
	}
}

// A TestMain whose parameter stands on a line of its own is no test, as any other TestMain.
func TestATestMainOnSeveralLinesIsNoTest(t *testing.T) {
	x, tree, _, _ := goWorld(t)
	_ = tree.Seed("a/a_test.go", []byte("package a\n\nimport \"testing\"\n\nfunc TestMain(\n\tm *testing.M,\n) {\n}\n\nfunc TestA(\n\tt *testing.T,\n) {\n}\n"))
	got, _, err := goTestNames(x, "m/a", "a", []string{"a_test.go"})
	if err != nil || len(got) != 1 || got[0].name != "TestA" {
		t.Errorf("%+v, %v; want TestA alone", got, err)
	}
}

// A check of a push that changes the code while it runs is kept for no code: the next push runs it again.
func TestACheckThatChangesTheCodeIsNotKept(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	runs := 0
	p.TeachProgram("sh", func([]string, string) sio.Result {
		if runs++; runs == 1 {
			_ = tree.Seed("a/a.go", []byte("package a\n\n// formatted\n"))
		}
		return sio.Result{}
	})
	_ = tree.Seed(ListPath, []byte("format: checks/1\nchecks:\n  - {name: walk, run: walk, with: push}\n"))
	for i, want := range []int{1, 2, 2} { // it changes a file, it runs on the new code, it passed on this code before
		if c, err := Checks(x, []string{"a/a.go"}, WithPush); err != nil || len(c.Passed) != 1 || runs != want {
			t.Errorf("push %d: %+v, %v, %d runs; want %d", i+1, c, err, runs, want)
		}
		if i == 0 { // back to the code that the pass was of: nobody looked at the whole of it
			_ = tree.Seed("a/a.go", []byte("package a\n"))
		}
	}
}
