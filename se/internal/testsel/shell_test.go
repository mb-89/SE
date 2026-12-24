package testsel

import (
	"strings"
	"testing"

	sio "se/internal/io"
)

// A command of the project that ends with 126 or 127 and says nothing did not run: no check and no test command is green for it.
func TestACommandThatEndsInSilenceIsNoPass(t *testing.T) {
	for _, exit := range []int{1, 126, 127} {
		x, tree, p, _ := goWorld(t)
		p.TeachProgram("sh", func([]string, string) sio.Result { return sio.Result{Exit: exit} })
		if _, _, why := InShell(x, "lint"); why == "" {
			t.Errorf("exit %d: no reason", exit)
		}
		if _, _, no, err := RunCommand(x, "make test"); no == nil || err != nil {
			t.Errorf("exit %d: the test command passed, %v", exit, err)
		}
		_ = tree.Seed(ListPath, []byte("format: checks/1\nchecks:\n  - {name: lint, run: lint}\n  - {name: odd, run: odd, can: \"have odd\", with: change}\n"))
		if a := Test(x, []string{"--checks", "lint"}, nil); a.Exit != 1 || !strings.Contains(a.Result, "lint: red") {
			t.Errorf("exit %d: %+v", exit, a)
		}
		if c, err := Checks(x, []string{"a/a.go"}, WithChange); err != nil || len(c.Passed) != 0 || len(c.Left) != 2 {
			t.Errorf("exit %d: %+v, %v", exit, c, err)
		}
	}
}
