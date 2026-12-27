package testsel

import (
	"errors"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/testkit/faults"
)

// A test passed before a change and fails since. Whatever fails while se test runs, a door or the go command, the answer
// does not call it green: it names the failed test, or the fault.
func TestNoFalseGreenWithAFault(t *testing.T) {
	const failed = "b/b_test.go::TestB: fail"
	for _, args := range [][]string{nil, {"--all"}, {"b"}} {
		faults.Command(t, func() (sio.IO, func(cli.Answer) error) {
			x, tree, p, _ := goWorld(t)
			var runs []string
			fail := map[string]bool{}
			p.TeachProgram("go", goPasses(&runs, fail))
			touchAll(t, x)
			if a := Test(x, []string{"--all"}, nil); a.Kind != cli.Done || !strings.Contains(a.Result, "3 passed") {
				t.Fatalf("before the change: %+v", a)
			}
			_ = tree.Seed("c/c.go", []byte("package c\n\nfunc F() int { return len(\"C changed.\") }\n"))
			fail["m/b.TestB"] = true
			return x, func(a cli.Answer) error {
				if !strings.Contains(a.Result, failed) {
					return errors.New("the failed test is not named")
				}
				return nil
			}
		}, func(x sio.IO) cli.Answer {
			a := Test(x, args, nil)
			if a.Kind == cli.Done && !strings.Contains(a.Result, failed) && !strings.Contains(warned(a), faults.Err.Error()) {
				t.Errorf("se test %v: no failed test and no fault: %+v", args, a)
			}
			return a
		})
	}
}

func warned(a cli.Answer) string {
	var s strings.Builder
	for _, w := range a.Warnings {
		s.WriteString(w.Cause)
	}
	return s.String() + a.Result
}
