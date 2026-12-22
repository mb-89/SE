package stories

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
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

// setups lets one setup run at a time.
var setups sync.Mutex

// installed gives a machine on which the person ran the line of the README and gave Git a name and an email.
func installed(t *testing.T) *Machine {
	t.Helper()
	m := NewMachine(t)
	setups.Lock() // the machines share the ports of this computer: a setup takes a free one, and the hub then holds it
	defer setups.Unlock()
	defer func() { m.Run(t, m.Home, "", "se", "status") }()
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

// Story 1: a person who has nothing yet copies the line of the README. The agent is always the stand-in: the showcase
// gives the real one the terminal, and a test has none.
func TestStory1FirstRun(t *testing.T) {
	t.Parallel()
	m := machine(t, false)
	for _, c := range [][2]string{{"user.name", "Test Person"}, {"user.email", "person@example.com"}} {
		if out, code := m.Run(t, m.Home, "", "git", "config", "--global", c[0], c[1]); code != 0 {
			t.Fatal(out)
		}
	}
	setups.Lock()
	defer setups.Unlock()
	a := Walk(t, m, m.Home, "story-01-first-run")
	if p := showcase.FindStringSubmatch(a.Log()[0].Text); p != nil && strings.Contains(p[1], "se-showcase-") {
		_ = os.RemoveAll(strings.TrimSpace(p[1]))
	}
}

// Story 3: the project comes from another machine, one step done.
func TestStory3ContinueAProject(t *testing.T) {
	t.Parallel()
	m := installed(t)
	first := folder(t, m, "first")
	need, err := os.ReadFile("testdata/need.md")
	if err != nil {
		t.Fatal(err)
	}
	run := func(dir string, args ...string) {
		t.Helper()
		if out, code := m.Run(t, dir, "", args...); code != 0 {
			t.Fatalf("%v: %d\n%s", args, code, out)
		}
	}
	remote := filepath.Join(m.Home, "remote.git")
	run(first, "se", "new", "brake-test-rig")
	if err := errors.Join(os.Mkdir(filepath.Join(first, "docs"), 0o755), os.WriteFile(filepath.Join(first, "docs", "need.md"), need, 0o644)); err != nil {
		t.Fatal(err)
	}
	run(first, "se", "need")
	run(first, "git", "init", "-q", "-b", "main", "--bare", remote)
	run(first, "git", "remote", "add", "origin", remote)
	run(first, "se", "push")
	run(m.Home, "git", "clone", "-q", remote, "brake-test-rig")
	Walk(t, m, filepath.Join(m.Home, "brake-test-rig"), "story-03-continue-a-project")
}
