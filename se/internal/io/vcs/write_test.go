package vcs

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/port"
	"se/internal/io/vcs/gitwords"
)

// The writes of the real module where a second working tree of the repository is there. Real only: the fake has no files in
// its other working trees.

// trees gives a repository on the branch work, and a second working tree of it on main, in the second folder.
func trees(t *testing.T) (r *Real, other string, git func(dir string, args ...string) string) {
	t.Helper()
	r = keptRepo(t)
	git = func(dir string, args ...string) string {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir, c.Env = dir, append(os.Environ(), author...)
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git(r.Dir, "checkout", "-q", "-b", "work")
	other = filepath.Join(t.TempDir(), "other")
	git(r.Dir, "worktree", "add", "-q", other, "main")
	return r, Top(other), git // as Git writes the path: Windows has a short form (RUNNER~1) too
}

func write(t *testing.T, dir, p, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, p), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A branch moves together with the files of the working tree that has it checked out. When that tree has changes that
// are not committed, nothing moves, and the refusal names the folder.
func TestFastForwardOfACheckedOutBranch(t *testing.T) {
	r, other, git := trees(t)
	write(t, r.Dir, "b.md", "b\n")
	id, err := r.Commit("work: b", nil, []string{"b.md"})
	if err != nil {
		t.Fatal(err)
	}
	write(t, other, "a.md", "mine\n")
	was := git(r.Dir, "rev-parse", "main")
	for _, to := range []string{was, id} { // also when there is nothing to move: a caller asks so before its work
		var no *sio.Refused
		if err := r.FastForward("main", to); !errors.As(err, &no) || !strings.Contains(err.Error(), filepath.Base(other)) {
			t.Errorf("a changed file in the other tree: %v; want a refusal that names the folder", err)
		}
	}
	if now := git(r.Dir, "rev-parse", "main"); now != was {
		t.Fatalf("main moved to %s", now)
	}
	write(t, other, "a.md", "a\n")
	write(t, other, "b.md", "an untracked file in the way\n")
	var no *sio.Refused
	if err := r.FastForward("main", id); !errors.As(err, &no) || !strings.Contains(err.Error(), other) || !strings.Contains(err.Error(), "b.md") {
		t.Errorf("an untracked file in the way: %v; want a refusal that names the folder and the file", err)
	}
	if err := os.Remove(filepath.Join(other, "b.md")); err != nil {
		t.Fatal(err)
	}
	write(t, other, "new.md", "an untracked file stays\n")
	if err := r.FastForward("main", id); err != nil {
		t.Fatal(err)
	}
	if st := git(other, "status", "--porcelain"); st != "?? new.md" || git(other, "rev-parse", "HEAD") != id {
		t.Errorf("the other tree is at %s with %q; want %s with its own file alone", git(other, "rev-parse", "HEAD"), st, id)
	}
	// the folder of a working tree is gone: it holds nothing back
	write(t, r.Dir, "c.md", "c\n")
	if id, err = r.Commit("work: c", nil, []string{"c.md"}); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(other); err != nil {
		t.Fatal(err)
	}
	if err := r.FastForward("main", id); err != nil || git(r.Dir, "rev-parse", "main") != id {
		t.Errorf("with the folder gone: %v, main at %s", err, git(r.Dir, "rev-parse", "main"))
	}
}

// The working trees of a repository share one list of stashes: each takes back only what it put aside itself.
func TestUnstashTakesItsOwn(t *testing.T) {
	r, other, git := trees(t)
	o := real(t, &Real{Dir: other, Env: author})
	write(t, r.Dir, "a.md", "from work\n")
	write(t, other, "a.md", "from main\n")
	for _, g := range []*Real{r, o} {
		if err := g.Stash(); err != nil {
			t.Fatal(err)
		}
	}
	if err := r.Unstash(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(r.Dir, "a.md")); string(b) != "from work\n" {
		t.Errorf("the work tree has %q", b)
	}
	if err := r.Unstash(); !errors.Is(err, port.ErrNotFound) {
		t.Errorf("nothing of its own is left: %v", err)
	}
	// a change in the way: the refusal names the entry, which stays
	write(t, other, "a.md", "newer\n")
	if err := o.Unstash(); err == nil || !strings.Contains(gitwords.Line(err), "stash@{0}") {
		t.Errorf("a file in the way: %v; want the name of the entry", err)
	}
	git(other, "checkout", "-q", "--", "a.md")
	if err := o.Unstash(); err != nil || git(other, "stash", "list") != "" {
		t.Errorf("%v, left: %q", err, git(other, "stash", "list"))
	}
	if b, _ := os.ReadFile(filepath.Join(other, "a.md")); string(b) != "from main\n" {
		t.Errorf("the other tree has %q", b)
	}
}

// With a removal that is staged alone, git add has no path left, and git add -A with no path would take the whole tree.
func TestCommitOfAStagedRemovalStagesNothingElse(t *testing.T) {
	r, _, git := trees(t)
	write(t, r.Dir, "b.md", "b\n")
	if _, err := r.Commit("b", nil, []string{"b.md"}); err != nil {
		t.Fatal(err)
	}
	git(r.Dir, "rm", "-q", "b.md")
	write(t, r.Dir, "a.md", "changed\n")
	write(t, r.Dir, "new.md", "new\n")
	if _, err := r.Commit("no b", nil, []string{"b.md"}); err != nil {
		t.Fatal(err)
	}
	if st := git(r.Dir, "status", "--porcelain"); st != "M a.md\n?? new.md" { // git gives " M", and the test trims it
		t.Errorf("the other files are %q; want them as they were, not staged", st)
	}
}
