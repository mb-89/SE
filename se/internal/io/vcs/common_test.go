package vcs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"se/internal/io/vcs/gitwords"
)

// Common gives the folder that git itself names (git rev-parse --git-common-dir), in the main work tree and in linked ones,
// and says which are linked (door, SE_REAL=1).
func TestCommonIsWhatGitSays(t *testing.T) {
	r := keptRepo(t)
	if _, err := r.CommitEmpty("first", nil); err != nil {
		t.Fatal(err)
	}
	beside, inside, bare := filepath.Join(t.TempDir(), "lane"), filepath.Join(r.Dir, "in", "lane"), filepath.Join(t.TempDir(), "app.git")
	ofBare, submodule := filepath.Join(t.TempDir(), "main"), filepath.Join(r.Dir, "part")
	for _, args := range [][]string{
		{"worktree", "add", "-q", "-b", "a", beside},
		{"worktree", "add", "-q", "-b", "b", inside},
		{"clone", "-q", "--bare", r.Dir, bare},
		{"--git-dir=" + bare, "worktree", "add", "-q", "-b", "c", ofBare},
		{"-c", "protocol.file.allow=always", "submodule", "--quiet", "add", bare, "part"},
	} {
		if err := r.run("", args...); err != nil {
			t.Fatal(err)
		}
	}
	real := func(p string) string {
		p, err := filepath.EvalSymlinks(p)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	for _, c := range []struct {
		top    string
		linked bool
	}{{r.Dir, false}, {beside, true}, {inside, true}, {ofBare, true}, {submodule, false}} {
		out, err := (&Real{Dir: c.top}).git("", "rev-parse", "--git-common-dir")
		if err != nil {
			t.Fatal(err)
		}
		got, linked := gitwords.Common(c.top, os.ReadFile)
		want := strings.TrimSpace(out)
		if !filepath.IsAbs(want) {
			want = filepath.Join(c.top, want)
		}
		if real(got) != real(want) || linked != c.linked {
			t.Errorf("%s: %s, linked %v; want %s, %v", c.top, got, linked, want, c.linked)
		}
	}
}
