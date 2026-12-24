package stories

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// These stories cost no model call: the walk has the acts of the agent.

// project gives a machine with a small project in it: its need and its shape are done, and it has a remote.
func project(t *testing.T) (*Machine, string) {
	t.Helper()
	m := machine(t, false)
	setUp(t, m)
	dir := folder(t, m, "rig")
	remote := filepath.Join(m.Home, "remote.git")
	run := func(args ...string) {
		t.Helper()
		if out, code := m.Run(t, dir, "", args...); code != 0 {
			t.Fatalf("%v: %d\n%s", args, code, out)
		}
	}
	run("se", "new", "rig")
	run("git", "init", "-q", "-b", "main", "--bare", remote)
	run("git", "remote", "add", "origin", remote)
	run("git", "switch", "-q", "-c", "work")
	for _, f := range []string{"glossary", "need", "shape"} {
		b, err := os.ReadFile("testdata/" + f + ".md")
		if err := errors.Join(err, os.MkdirAll(filepath.Join(dir, "docs"), 0o755), os.WriteFile(filepath.Join(dir, "docs", f+".md"), b, 0o644)); err != nil {
			t.Fatal(err)
		}
		if f == "glossary" { // the shape has a link to it, and a release stops at a link that leads nowhere
			run("git", "add", "docs/glossary.md")
			run("git", "commit", "-q", "-m", "our words")
			continue
		}
		run("se", f, "--decided", "what it says", "--yes", "yes")
	}
	return m, dir
}

// Story 3.1: a person changes how SE behaves, for the chat; the agent cannot.
func TestStory31ChangeHowSEBehaves(t *testing.T) {
	t.Parallel()
	m, dir := project(t)
	Walk(t, m, dir, "story-03.1-change-how-se-behaves")
}

// Story 5: a release stops at what fails, asks the person, and says what the project does.
func TestStory5Deliver(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("script"); err != nil {
		t.Skip("the program script gives the walk a terminal")
	}
	m, dir := project(t)
	Walk(t, m, dir, "story-05-deliver")
}

// Story 7: a note is kept and shown, and the retro takes it.
func TestStory7SELearnsFromItsOwnWork(t *testing.T) {
	t.Parallel()
	m, dir := project(t)
	Walk(t, m, dir, "story-07-se-learns-from-its-own-work")
}

// Story 16: the flow tool is one file. A project with nothing of SE uses it, against the stand-in for GitHub.
func TestStory16UseAToolWithoutSE(t *testing.T) {
	t.Parallel()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("the flow tool needs node")
	}
	m := NewMachine(t)
	dir := folder(t, m, "side")
	b, err := os.ReadFile("../../../.flow/flow.html")
	if err := errors.Join(err, os.WriteFile(filepath.Join(dir, "flow.html"), b, 0o644)); err != nil {
		t.Fatal(err)
	}
	m.github(t, node, dir)
	m.browser(t)
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"remote", "add", "origin", "https://github.com/mb-89/rig.git"}} {
		if out, code := m.Run(t, dir, "", append([]string{"git"}, args...)...); code != 0 {
			t.Fatalf("git %v: %d\n%s", args, code, out)
		}
	}
	Walk(t, m, dir, "story-16-use-a-tool-with-or-without-se")
}

// Story 3.2: a late idea is kept at once, enters at the need, and the step after it is the next one.
func TestStory32FeedForwardALateIdea(t *testing.T) {
	t.Parallel()
	m, dir := project(t)
	Walk(t, m, dir, "story-03.2-feed-forward-a-late-idea")
}

// Story 15: a page goes to two colleagues with no SE, and both copies come back. The call is outside SE.
func TestStory15ShareForReview(t *testing.T) {
	t.Parallel()
	m, dir := project(t)
	Walk(t, m, dir, "story-15-share-for-review-and-discuss-in-a-call")
}
