package git

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
)

// rig is one git module on a repository with one commit ("start") on main, and the ways a test changes the world.
type rig struct {
	g      sio.Git
	write  func(path, text string)
	branch func(name string)          // a new branch at HEAD, checked out
	remote func(name string)          // a bare remote that takes pushes
	refuse func(name, reason string)  // a bare remote whose pre-receive hook refuses
	norepo func(t *testing.T) sio.Git // the module on a folder that is not a repository
}

// The contract suite of C37, run against the fake always and against the real module when SE_REAL=1 (the real
// suite pushes to a local bare repository, never to a service).
func suite(t *testing.T, make func(t *testing.T) rig) {
	t.Run("commit with trailers, then log", func(t *testing.T) {
		r := make(t)
		r.write("ch6/contracts.py", "x = 1\n")
		id, err := r.g.Commit("step 6.1", map[string]string{"SE-Step": "6.1"})
		if err != nil || id == "" {
			t.Fatalf("%q %v", id, err)
		}
		l, err := r.g.Log("HEAD")
		if err != nil || len(l) != 2 {
			t.Fatalf("%+v %v", l, err)
		}
		c := l[0]
		if c.ID != id || c.Message != "step 6.1\n\nSE-Step: 6.1" || c.Trailers["SE-Step"] != "6.1" ||
			len(c.Files) != 1 || c.Files[0] != "ch6/contracts.py" || l[1].Message != "start" {
			t.Fatalf("%+v", l)
		}
	})
	t.Run("commit with nothing changed fails", func(t *testing.T) {
		r := make(t)
		if _, err := r.g.Commit("empty", nil); err == nil || !strings.Contains(err.Error(), "nothing to commit") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("changed since a base", func(t *testing.T) {
		r := make(t)
		r.write("a.md", "a\n")
		if _, err := r.g.Commit("a", nil); err != nil {
			t.Fatal(err)
		}
		r.write("b.md", "b\n")
		ch, err := r.g.Changed("main")
		if err != nil || len(ch) != 1 || ch[0] != "b.md" {
			t.Fatalf("%v %v", ch, err)
		}
	})
	t.Run("untracked files; the local paths of C41 count as ignored with no .gitignore", func(t *testing.T) {
		r := make(t)
		r.write("a.md", "a\n")
		if _, err := r.g.Commit("a", nil); err != nil {
			t.Fatal(err)
		}
		for _, p := range []string{"a.md", "b.md", ".se/op.log", ".se/sessions/c1.toml", ".se/findings.json"} {
			r.write(p, "x\n")
		}
		u, err := r.g.Untracked()
		if err != nil || strings.Join(u, " ") != "b.md" {
			t.Fatalf("untracked %v %v", u, err)
		}
		if ch, err := r.g.Changed("HEAD"); err != nil || strings.Join(ch, " ") != "a.md b.md" {
			t.Fatalf("changed %v %v", ch, err)
		}
		if _, err := r.g.Commit("b", nil); err != nil {
			t.Fatal(err)
		}
		l, _ := r.g.Log("HEAD")
		if strings.Join(l[0].Files, " ") != "a.md b.md" {
			t.Fatalf("committed %v", l[0].Files)
		}
		if _, err := r.g.Commit("local only", nil); err == nil || !strings.Contains(err.Error(), "nothing") {
			t.Fatalf("a commit of local files only: %v", err)
		}
	})
	t.Run("branch", func(t *testing.T) {
		if b, err := make(t).g.Branch(); err != nil || b != "main" {
			t.Fatalf("%q %v", b, err)
		}
	})
	t.Run("worktree on a new branch", func(t *testing.T) {
		r := make(t)
		p, err := r.g.WorktreeAdd("w1")
		if err != nil || p != ".git/se-worktrees/w1" {
			t.Fatalf("%q %v", p, err)
		}
		if _, err := r.g.WorktreeAdd("w1"); err == nil {
			t.Fatal("a second worktree of the same name passed")
		}
	})
	t.Run("push to a bare remote", func(t *testing.T) {
		r := make(t)
		r.remote("origin")
		if err := r.g.Push("origin", "main"); err != nil {
			t.Fatal(err)
		}
		far, err := r.g.Log("origin/main")
		near, _ := r.g.Log("main")
		if err != nil || len(far) == 0 || far[0].ID != near[0].ID {
			t.Fatalf("%+v %v", far, err)
		}
	})
	t.Run("a refused push gives the remote's reason", func(t *testing.T) {
		r := make(t)
		r.refuse("origin", "pushes are closed today")
		err := r.g.Push("origin", "main")
		if err == nil || !strings.Contains(err.Error(), "remote: pushes are closed today") || !strings.Contains(err.Error(), "pre-receive hook declined") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("remotes", func(t *testing.T) {
		r := make(t)
		if l, err := r.g.Remotes(); err != nil || len(l) != 0 {
			t.Fatalf("%v %v", l, err)
		}
		r.remote("origin")
		if l, err := r.g.Remotes(); err != nil || len(l) != 1 || l[0] != "origin" {
			t.Fatalf("%v %v", l, err)
		}
	})
	// diverged: main and work each have a commit after the commit "base".
	diverged := func(t *testing.T, r rig, base, work, main map[string]string) {
		commit := func(msg string, fs map[string]string) {
			for p, s := range fs {
				r.write(p, s)
			}
			if _, err := r.g.Commit(msg, nil); err != nil {
				t.Fatal(err)
			}
		}
		commit("base", base)
		r.branch("work")
		commit("work change", work)
		if err := r.g.Checkout("main"); err != nil {
			t.Fatal(err)
		}
		commit("main change", main)
	}
	t.Run("land: merge on a detached main, then fast-forward", func(t *testing.T) {
		r := make(t)
		diverged(t, r, map[string]string{"a.md": "a\n"}, map[string]string{"w.md": "w\n"}, map[string]string{"m.md": "m\n"})
		l, _ := r.g.Log("main")
		if err := r.g.Checkout(l[0].ID); err != nil {
			t.Fatal(err)
		}
		if b, err := r.g.Branch(); err == nil {
			t.Fatalf("detached HEAD on branch %q", b)
		}
		id, conflicts, err := r.g.Merge("work", "land work", map[string]string{"SE-Landing": "1"})
		if err != nil || len(conflicts) != 0 || id == "" {
			t.Fatalf("%q %v %v", id, conflicts, err)
		}
		l, err = r.g.Log("HEAD")
		if err != nil || len(l) != 5 || l[0].ID != id || l[0].Message != "land work\n\nSE-Landing: 1" || l[0].Trailers["SE-Landing"] != "1" {
			t.Fatalf("%+v %v", l, err)
		}
		if ch, err := r.g.Changed("work"); err != nil || len(ch) != 1 || ch[0] != "m.md" {
			t.Fatalf("merged tree: %v %v", ch, err)
		}
		base := l[slices.IndexFunc(l, func(c sio.Commit) bool { return c.Message == "base" })].ID
		if err := r.g.FastForward("work", base); err == nil || !strings.Contains(err.Error(), "not a fast-forward") {
			t.Fatalf("backward move: %v", err)
		}
		if err := r.g.FastForward("main", id); err != nil {
			t.Fatal(err)
		}
		if err := r.g.Checkout("main"); err != nil {
			t.Fatal(err)
		}
		if b, err := r.g.Branch(); err != nil || b != "main" {
			t.Fatalf("%q %v", b, err)
		}
		if err := r.g.FastForward("main", id); err == nil {
			t.Fatal("fast-forward of the checked-out branch passed")
		}
		if _, _, err := r.g.Merge("work", "again", nil); err == nil {
			t.Fatal("a merge with nothing to merge passed")
		}
	})
	t.Run("a merge conflict gives the conflicting paths and changes nothing", func(t *testing.T) {
		r := make(t)
		diverged(t, r, map[string]string{"a.md": "base\n", "b.md": "b\n"}, map[string]string{"a.md": "work\n", "b.md": "w\n"},
			map[string]string{"a.md": "main\n", "b.md": "m\n"})
		id, conflicts, err := r.g.Merge("work", "land work", nil)
		if err != nil || id != "" || strings.Join(conflicts, " ") != "a.md b.md" {
			t.Fatalf("%q %v %v", id, conflicts, err)
		}
		l, _ := r.g.Log("HEAD")
		ch, err := r.g.Changed("HEAD")
		if err != nil || len(ch) != 0 || l[0].Message != "main change" {
			t.Fatalf("%v %v %s", ch, err, l[0].Message)
		}
	})
	t.Run("not a repository", func(t *testing.T) {
		g := make(t).norepo(t)
		if _, err := g.Log("HEAD"); !errors.Is(err, ErrNoRepo) || err.Error() != "no git repository here" {
			t.Fatalf("got %v", err)
		}
	})
}

func TestFake(t *testing.T) {
	suite(t, func(t *testing.T) rig {
		tree := files.NewFake(files.Rules{Owners: files.Default})
		f := NewFake(tree)
		f.Init("main")
		if _, err := f.CommitAll("start", true); err != nil {
			t.Fatal(err)
		}
		bare := func(name string) *Bare {
			url := "/remotes/" + name + ".git"
			b := f.InitBare(url)
			if err := f.AddRemote(name, url); err != nil {
				t.Fatal(err)
			}
			return b
		}
		return rig{
			g:     f,
			write: func(p, s string) { _ = tree.Seed(p, []byte(s)) },
			branch: func(n string) {
				if err := f.CheckoutNew(n); err != nil {
					t.Fatal(err)
				}
			},
			remote: func(n string) { bare(n) },
			refuse: func(n, reason string) { bare(n).Refuse(reason) },
			norepo: func(*testing.T) sio.Git { return NewFake(files.NewFake(files.Rules{})) },
		}
	})
}

// author is the identity of the real suite's commits.
var author = []string{"GIT_AUTHOR_NAME=SE Test", "GIT_AUTHOR_EMAIL=test@example.invalid",
	"GIT_COMMITTER_NAME=SE Test", "GIT_COMMITTER_EMAIL=test@example.invalid"}

func TestReal(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	suite(t, func(t *testing.T) rig {
		d := t.TempDir()
		dir := filepath.Join(d, "repo")
		sh := func(dir string, args ...string) {
			c := exec.Command("git", args...)
			c.Dir, c.Env = dir, append(os.Environ(), author...)
			if out, err := c.CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v: %s", args, err, out)
			}
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		sh(dir, "init", "-q", "-b", "main")
		sh(dir, "commit", "-q", "--allow-empty", "-m", "start")
		bare := func(name string) string {
			p := filepath.Join(d, name+".git")
			sh(d, "init", "-q", "--bare", p)
			sh(dir, "remote", "add", name, p)
			return p
		}
		return rig{
			g: Real{Dir: dir, Env: author},
			write: func(p, s string) {
				full := filepath.Join(dir, filepath.FromSlash(p))
				_ = os.MkdirAll(filepath.Dir(full), 0o755)
				if err := os.WriteFile(full, []byte(s), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			branch: func(n string) { sh(dir, "checkout", "-q", "-b", n) },
			remote: func(n string) { bare(n) },
			refuse: func(n, reason string) {
				hook := filepath.Join(bare(n), "hooks", "pre-receive")
				if err := os.WriteFile(hook, []byte("#!/bin/sh\necho '"+reason+"' >&2\nexit 1\n"), 0o755); err != nil {
					t.Fatal(err)
				}
			},
			norepo: func(t *testing.T) sio.Git { return Real{Dir: t.TempDir()} },
		}
	})
}
