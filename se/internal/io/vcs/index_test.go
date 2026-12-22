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

// git diff starts git status in a submodule, which reads the index of the submodule itself: it must not write it.
func TestChangedLeavesTheIndexOfASubmodule(t *testing.T) {
	r, dir := indexRepo(t)
	_, sub := indexRepo(t)
	for _, args := range [][]string{{"-c", "protocol.file.allow=always", "submodule", "--quiet", "add", sub, "sub"},
		{"commit", "-q", "-m", "sub"}} {
		if err := r.run("", args...); err != nil {
			t.Fatal(err)
		}
	}
	index := filepath.Join(dir, ".git", "modules", "sub", "index")
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(filepath.Join(dir, "sub", "a"), later, later); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := r.Changed("HEAD"); err != nil || len(got) != 0 {
		t.Fatalf("Changed: %v, %v; want none", got, err)
	}
	if after, err := os.ReadFile(index); err != nil || !slices.Equal(before, after) {
		t.Errorf("Changed wrote the index of the submodule (%v)", err)
	}
}

// A program that ends during a comparison leaves its copy of the index: Sweep takes the old ones, not one in use.
func TestSweep(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	t.Setenv("TMP", tmp)
	now := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	for name, age := range map[string]time.Duration{indexTemp + "1": 2 * time.Hour, showTemp + "1": 2 * time.Hour, indexTemp + "2": 0,
		"other": 2 * time.Hour} {
		dir := filepath.Join(tmp, name)
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		put(t, dir, "index", "x")
		if err := os.Chtimes(dir, now.Add(-age), now.Add(-age)); err != nil {
			t.Fatal(err)
		}
	}
	Sweep(now)
	left, _ := filepath.Glob(filepath.Join(tmp, "*"))
	if want := []string{filepath.Join(tmp, "other"), filepath.Join(tmp, indexTemp+"2")}; !slices.Equal(left, want) {
		t.Errorf("left %v; want %v", left, want)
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
