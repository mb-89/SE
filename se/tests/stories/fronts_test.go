package stories

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Story 11: the cockpit is the page of the flow tool, and SE shows how much waits there. The walk asks the commands of the tool,
// against the stand-in for GitHub: the queue of the status bar, a find that goes to a later part, and five designs that
// become outputs. The bless of the five is a state of the stand-in: no test presses it.
func TestStory11BuildOnTwoFronts(t *testing.T) {
	t.Parallel()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("the flow tool needs node")
	}
	m, dir := project(t)
	b, err := os.ReadFile("../../../.flow/flow.html")
	if err := errors.Join(err, os.MkdirAll(filepath.Join(dir, ".flow"), 0o755), os.WriteFile(filepath.Join(dir, ".flow", "flow.html"), b, 0o644)); err != nil {
		t.Fatal(err)
	}
	m.github(t, node, dir)
	fronts, err := filepath.Abs("testdata/flow/fronts.js")
	if err != nil {
		t.Fatal(err)
	}
	// Git reaches no net: a claim that does not go through the stand-in fails here.
	m.Env = append(m.Env, "FRONTS_JS="+filepath.ToSlash(fronts), "GIT_ALLOW_PROTOCOL=file")
	if out, code := m.Run(t, dir, "", "git", "remote", "set-url", "origin", "https://github.com/mb-89/rig.git"); code != 0 {
		t.Fatalf("git remote: %d\n%s", code, out)
	}
	m.stopHub() // the next one sees the origin at once
	Walk(t, m, dir, "story-11-build-your-product-on-two-fronts")
}
