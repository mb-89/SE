package origin_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"kern/v4/git"
	"kern/v4/git/gitfake"
	"se/components/origin"
)

// Every test reaches git through kern's git door, on its fake.
func TestMain(m *testing.M) {
	git.Use(gitfake.New())
	os.Exit(m.Run())
}

// Read answers origin's branches with the committer time of each tip, and
// leaves out origin's HEAD.
func TestReadAnswersOriginsBranches(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		env := []string{"GIT_COMMITTER_DATE=2026-11-13T09:00:00Z", "GIT_AUTHOR_DATE=2026-11-13T09:00:00Z",
			"GIT_AUTHOR_NAME=alice", "GIT_AUTHOR_EMAIL=alice@example.com", "GIT_COMMITTER_NAME=alice", "GIT_COMMITTER_EMAIL=alice@example.com"}
		if _, err := git.RunEnv(context.Background(), dir, env, args...); err != nil {
			t.Fatal(err)
		}
	}
	run("init", "-q")
	run("commit", "-q", "--allow-empty", "-m", "one")
	run("update-ref", "refs/remotes/origin/feat/x", "HEAD")
	run("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/feat/x")
	got, err := origin.Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 11, 13, 9, 0, 0, 0, time.UTC)
	if len(got) != 1 || !got["feat/x"].Equal(want) {
		t.Fatalf("origin's branches are %v, and want feat/x at 09:00 alone", got)
	}
}

// Tracker answers <owner>/<repository> of the home origin names, and ""
// where origin names none, so no wiring names it.
func TestTrackerIsTheHomeOriginNames(t *testing.T) {
	dir := t.TempDir()
	if _, err := git.Run(context.Background(), dir, "init", "-q"); err != nil {
		t.Fatal(err)
	}
	if got := origin.Tracker(dir); got != "" {
		t.Fatalf("without origin the tracker is %q", got)
	}
	if _, err := git.Run(context.Background(), dir, "config", "remote.origin.url", "https://example.com/alice/project.git"); err != nil {
		t.Fatal(err)
	}
	if got := origin.Tracker(dir); got != "alice/project" {
		t.Fatalf("the tracker is %q", got)
	}
}

// `se origin branches` fetches where asked and answers what Read answers; a request without its
// checkout is refused.
func TestTheVerbFetchesWhereAskedAndReads(t *testing.T) {
	fetched := ""
	old := origin.Fetch
	origin.Fetch = func(dir string) error { fetched = dir; return nil }
	defer func() { origin.Fetch = old }()
	dir := t.TempDir()
	if _, err := git.Run(context.Background(), dir, "init", "-q"); err != nil {
		t.Fatal(err)
	}
	got, err := origin.Branches(strings.NewReader(`{"dir": "` + filepath.ToSlash(dir) + `", "fetch": true}`))
	if err != nil || fetched != filepath.ToSlash(dir) || len(got) != 0 {
		t.Fatalf("branches %v, fetched %q, %v", got, fetched, err)
	}
	if _, err := origin.Branches(strings.NewReader(`{}`)); err == nil {
		t.Fatal("a request without its dir answers")
	}
}
