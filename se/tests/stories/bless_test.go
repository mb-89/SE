package stories

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Story 10: the queue and the pages of the person are se-flow's (DEC-U90). The walk asks the commands of the flow tool, against
// the stand-in for GitHub. The bless in between is a state of the stand-in: no test presses it.
func TestStory10BlessAWorkItem(t *testing.T) {
	t.Parallel()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("the flow tool needs node")
	}
	m := NewMachine(t)
	dir := folder(t, m, "SE")
	b, err := os.ReadFile("../../../.flow/flow.html")
	if err := errors.Join(err, os.WriteFile(filepath.Join(dir, "flow.html"), b, 0o644)); err != nil {
		t.Fatal(err)
	}
	m.github(t, node, dir)
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"remote", "add", "origin", "https://github.com/mb-89/SE.git"}} {
		if out, code := m.Run(t, dir, "", append([]string{"git"}, args...)...); code != 0 {
			t.Fatalf("git %v: %d\n%s", args, code, out)
		}
	}
	Walk(t, m, dir, "story-10-bless-a-work-item")
}
