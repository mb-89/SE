package vcs

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// indexRepo makes a repository with three committed files whose index is up to date.
func indexRepo(t *testing.T) (*Real, string) {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	dir := t.TempDir()
	r := &Real{Dir: dir, Env: []string{"GIT_AUTHOR_NAME=a", "GIT_AUTHOR_EMAIL=a@example.invalid", "GIT_COMMITTER_NAME=a",
		"GIT_COMMITTER_EMAIL=a@example.invalid", "GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_SYSTEM=" + os.DevNull}}
	t.Cleanup(func() { _ = r.Close() })
	put(t, dir, "a", "one")
	put(t, dir, "b", "two")
	put(t, dir, "c", "six")
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"commit", "-q", "-m", "first"}} {
		if err := r.run("", args...); err != nil {
			t.Fatal(err)
		}
	}
	return r, dir
}

func put(t *testing.T, dir, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

// SE compares the tree in the background, after each edit. git writes the index again then, and a git add at the same
// moment fails: "Unable to create .git/index.lock". So a comparison leaves the index as it is.
func TestChangedLeavesTheIndex(t *testing.T) {
	r, dir := indexRepo(t)
	index := filepath.Join(dir, ".git", "index")
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(filepath.Join(dir, "a"), later, later); err != nil { // the same text with a new time
		t.Fatal(err)
	}
	put(t, dir, "b", "new")
	before, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	got, err := r.Changed("HEAD")
	if err != nil || !slices.Equal(got, []string{"b"}) {
		t.Fatalf("Changed: %v, %v; want b alone", got, err)
	}
	after, err := os.ReadFile(index)
	if err != nil || !slices.Equal(before, after) {
		t.Errorf("Changed wrote the index (%v)", err)
	}
}

// An edit in the same moment as the commit, of the same length: only the time of the index tells git to read the file.
func TestChangedSeesAnEditAtTheCommit(t *testing.T) {
	r, dir := indexRepo(t)
	index := filepath.Join(dir, ".git", "index")
	at := time.Now().Add(-time.Minute).Truncate(time.Second)
	for _, p := range []string{filepath.Join(dir, "c"), index} {
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
	}
	if err := r.run("", "update-index", "--refresh"); err != nil { // the entry of c takes the time at
		t.Fatal(err)
	}
	put(t, dir, "c", "ten")
	for _, p := range []string{filepath.Join(dir, "c"), index} {
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := r.Changed("HEAD"); err != nil || !slices.Equal(got, []string{"c"}) {
		t.Fatalf("Changed: %v, %v; want c", got, err)
	}
}
