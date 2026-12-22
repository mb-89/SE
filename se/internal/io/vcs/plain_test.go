package vcs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// answers gives what the hooks of a session ask of r, one line each: the top folder, the branch, the commits, the default
// branch, the remotes and the cut.
func answers(r *Real) string {
	var out []string
	add := func(name, got string, err error) {
		if err != nil {
			got = "error"
		}
		out = append(out, name+" "+got)
	}
	h, err := r.where()
	add("top", h.top, err)
	b, err := r.Branch()
	add("branch", b, err)
	for _, ref := range []string{"HEAD", "refs/heads/main", "refs/heads/not/there", "refs/remotes/origin/main"} {
		c, err := r.Head(ref)
		add(ref, c.ID, err)
	}
	b, far, err := r.DefaultBranch()
	add("default", b+" at "+far, err)
	rs, err := r.Remotes()
	for _, x := range rs {
		add("remote", x.Name+" "+x.URL, err)
	}
	cut, err := r.Cut()
	add("cut", cut, err)
	return strings.Join(out, "\n")
}

// asGit gives the same lines from the git program, one start for each answer.
func asGit(t *testing.T, r *Real, remote string, far string) string {
	t.Helper()
	out := []string{"top " + filepath.FromSlash(strings.TrimSpace(gitOut(t, r.Dir, "rev-parse", "--show-toplevel")))}
	b, err := r.git("", "symbolic-ref", "--short", "HEAD")
	if out = append(out, "branch "+strings.TrimSpace(b)); err != nil {
		out[1] = "branch error"
	}
	for _, ref := range []string{"HEAD", "refs/heads/main", "refs/heads/not/there", "refs/remotes/origin/main"} {
		id, err := r.git("", "rev-parse", "--verify", "-q", ref+"^{commit}")
		if err != nil {
			id = "error"
		}
		out = append(out, ref+" "+strings.TrimSpace(id))
	}
	out = append(out, "default main at "+far)
	if remote != "" {
		out = append(out, "remote "+remote)
	}
	return strings.Join(append(out, "cut "), "\n")
}

// In a quiet repository SE starts no git for what each hook asks: with no git to start it gives the same answers. It sees
// at once what another program changes: a commit, a branch, the settings, and refs that git packs. The answers are those
// of git, also from a folder below, in a linked working tree, and on no branch.
func TestPlainAnswersStartNoGit(t *testing.T) {
	r := keptRepo(t)
	path := os.Getenv("PATH")
	check := func(what string, r *Real, remote, far string) {
		t.Helper()
		t.Setenv("PATH", path)
		want := asGit(t, r, remote, far)
		if got := answers(r); got != want {
			t.Errorf("%s: SE says\n%s\nwant as git\n%s", what, got, want)
		}
		t.Setenv("PATH", "")
		if got := answers(r); got != want {
			t.Errorf("%s, with no git to start: SE says\n%s\nwant\n%s", what, got, want)
		}
		t.Setenv("PATH", path)
	}
	check("a repository with no remote", r, "", "")
	below := filepath.Join(r.Dir, "a", "b")
	if err := os.MkdirAll(below, 0o755); err != nil {
		t.Fatal(err)
	}
	check("a folder below", real(t, &Real{Dir: below, Env: author}), "", "")
	run(t, r.Dir, "commit", "-q", "--allow-empty", "-m", "second")
	check("a commit", r, "", "")
	far := filepath.ToSlash(filepath.Join(t.TempDir(), "far.git"))
	run(t, r.Dir, "init", "-q", "--bare", "-b", "main", far)
	run(t, r.Dir, "remote", "add", "origin", far)
	run(t, r.Dir, "push", "-q", "-u", "origin", "main")
	check("a remote", r, "origin "+far, "origin")
	run(t, r.Dir, "checkout", "-q", "-b", "deep/work")
	run(t, r.Dir, "commit", "-q", "--allow-empty", "-m", "third")
	check("another branch", r, "origin "+far, "origin")
	run(t, r.Dir, "pack-refs", "--all")
	check("packed refs", r, "origin "+far, "origin")
	run(t, r.Dir, "remote", "set-head", "origin", "main")
	check("a default branch of the remote", r, "origin "+far, "origin")
	tree := filepath.Join(t.TempDir(), "tree")
	run(t, r.Dir, "worktree", "add", "-q", "-b", "side", tree, "main")
	check("a linked working tree", real(t, &Real{Dir: tree, Env: author}), "origin "+far, "origin")
	run(t, r.Dir, "checkout", "-q", "--detach")
	check("no branch", r, "origin "+far, "origin")
	more := filepath.Join(t.TempDir(), "more")
	run(t, r.Dir, "config", "include.path", filepath.ToSlash(more))
	check("a file of settings that is not there", r, "origin "+far, "origin")
	put(t, filepath.Dir(more), "more", "[remote \"next\"]\n\turl = /next\n")
	check("the file is there", r, "next /next\nremote origin "+far, "origin")
	run(t, r.Dir, "config", "url./other/.insteadOf", filepath.ToSlash(filepath.Dir(far))+"/")
	if rs, err := r.Remotes(); err != nil || len(rs) != 2 || rs[1].URL != "/other/far.git" {
		t.Errorf("a URL that the settings change: %v %v", rs, err)
	}
}
