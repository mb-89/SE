package template

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"kern/v4/git"
	"kern/v4/git/gitfake"
)

// The files changed since a base are read with what kern's git door answers, its fake as real
// git: the commits since the base, the tracked files the working tree changes and the untracked
// ones, each once, only those under the root asked about, a deleted one not among them.
func TestTheChangedFilesAreReadThroughKernsGitDoor(t *testing.T) {
	t.Cleanup(git.Use(gitfake.New()))
	ctx := context.Background()
	top := t.TempDir()
	run := func(args ...string) string {
		t.Helper()
		out, err := git.Run(ctx, top, args...)
		if err != nil {
			t.Fatalf("git %s: %v", strings.Join(args, " "), err)
		}
		return strings.TrimSpace(out)
	}
	run("init", "-q", "-b", "main")
	run("config", "user.name", "alice")
	run("config", "user.email", "alice@example.com")
	writeFile(t, filepath.Join(top, "kept.md"), "kept\n")
	writeFile(t, filepath.Join(top, "edited.md"), "first\n")
	writeFile(t, filepath.Join(top, "gone.md"), "gone\n")
	run("add", "kept.md", "edited.md", "gone.md")
	run("commit", "-q", "-m", "base")
	base := run("rev-parse", "HEAD")
	writeFile(t, filepath.Join(top, "sub", "committed.md"), "committed\n")
	run("add", "sub/committed.md")
	run("commit", "-q", "-m", "since")
	writeFile(t, filepath.Join(top, "edited.md"), "second\n")
	writeFile(t, filepath.Join(top, "new.md"), "untracked\n")
	writeFile(t, filepath.Join(top, "sub", "new.md"), "untracked\n")
	if err := os.Remove(filepath.Join(top, "gone.md")); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		root string
		want []string
	}{
		{top, []string{"edited.md", "new.md", "sub/committed.md", "sub/new.md"}},
		{filepath.Join(top, "sub"), []string{"sub/committed.md", "sub/new.md"}},
	} {
		found, err := changedFiles(ctx, c.root, base)
		if err != nil {
			t.Fatalf("changedFiles(%s): %v", c.root, err)
		}
		var names []string
		for _, path := range found {
			rel, err := filepath.Rel(top, path)
			if err != nil {
				t.Fatal(err)
			}
			names = append(names, filepath.ToSlash(rel))
		}
		slices.Sort(names)
		if !slices.Equal(names, c.want) {
			t.Errorf("changedFiles(%s) = %v, want %v", c.root, names, c.want)
		}
	}
}
