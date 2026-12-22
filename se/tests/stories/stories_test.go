package stories

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// folder gives a new empty folder with a short name, as a person makes one for their idea.
func folder(t *testing.T, m *Machine, name string) string {
	t.Helper()
	dir := filepath.Join(m.Home, name)
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// installed gives a machine on which the person ran the line of the README and gave Git a name and an email.
func installed(t *testing.T) *Machine {
	t.Helper()
	m := NewMachine(t)
	out, code := m.Setup(t, "install", "--git-name", "Test Person", "--git-email", "person@example.com")
	if code != 0 || !strings.Contains(out, "installed for claude") {
		t.Fatalf("RUNME setup install: %d\n%s", code, out)
	}
	return m
}

// Story 2: a new user, an empty folder, a small working tool.
func TestStory2StartAProject(t *testing.T) {
	t.Parallel()
	m := installed(t)
	dir := folder(t, m, "my-rig")
	a := Walk(t, m, dir, "story-02-start-a-project")
	// The tool works: that is what the person came for.
	if Name(a.Log()) == "" {
		t.Error("the agent made no project")
	}
	if out, code := m.Run(t, dir, "", "se", "state"); code != 0 || !strings.Contains(out, "green: shape, red, build, acceptance") && !strings.Contains(out, "need") {
		t.Errorf("se state: %d %s", code, out)
	}
}
