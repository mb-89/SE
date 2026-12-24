package vcs

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"se/internal/io/port"
)

// SE_REAL=1: a shallow clone says at which commits it cuts the history of a join, and Deepen brings only what is missing until the
// place where the sides went apart is there.
func TestRealAJoinInAShallowClone(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real git: SE_REAL=1")
	}
	top := t.TempDir()
	far, near := filepath.Join(top, "far"), filepath.Join(top, "near")
	git := func(dir string, args ...string) string {
		t.Helper()
		c := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
		c.Dir = dir
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git(top, "init", "-q", "-b", "main", far)
	commits := func(n int, name string) {
		for i := range n {
			git(far, "commit", "-q", "--allow-empty", "-m", name+strconv.Itoa(i))
		}
	}
	commits(30, "old")
	git(far, "checkout", "-q", "-b", "side")
	commits(8, "side")
	git(far, "checkout", "-q", "main")
	commits(8, "main")
	git(top, "clone", "-q", "--depth", "3", "--no-single-branch", "file://"+filepath.ToSlash(far), near)
	git(near, "merge", "-q", "--allow-unrelated-histories", "-m", "join", "origin/side")
	r := real(t, &Real{Dir: near, Env: author})
	if id, err := r.Meet("refs/remotes/origin/main", "refs/remotes/origin/side"); !errors.Is(err, port.ErrNotFound) {
		t.Errorf("they meet at %s %v; the clone does not have that commit", id, err)
	}
	js, err := r.Joins("origin/main", "HEAD", "", line)
	if err != nil || len(js) != 1 || len(js[0].Cut) != 2 {
		t.Fatalf("%+v %v; want one join, cut on both sides", js, err)
	}
	cut := func() (n int) {
		log, err := r.LogSince("HEAD", time.Time{})
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range log {
			if c.Cut {
				n++
			}
		}
		return n
	}
	if n := cut(); n != 2 {
		t.Errorf("%d commits of the log are cut; want one on each side", n)
	}
	if err := r.Deepen("origin", 10, js[0].Cut); err != nil {
		t.Fatal(err)
	}
	if n := cut(); n != 1 {
		t.Errorf("%d commits of the log are cut; want one, before the place where the sides went apart", n)
	}
	js, err = r.Joins("origin/main", "HEAD", "", line)
	if err != nil || len(js) != 1 || len(js[0].Cut) != 0 {
		t.Errorf("%+v %v; want the whole join", js, err)
	}
	if on, err := r.Shallow(); !on || err != nil {
		t.Errorf("shallow %v %v; the rest of the history stays away", on, err)
	}
}

// line takes each line for a definition of itself.
func line(_, l string) (name, words string) { return l, l }

// SE_REAL=1: Git shows what a hand took out of a join. A line that moved, that one side took away or that is back later is no loss.
func TestRealAHandTakesOutOfAJoin(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real git: SE_REAL=1")
	}
	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		c := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
		c.Dir = dir
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	write := func(p, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, p), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		git("add", p)
	}
	git("init", "-q", "-b", "main")
	write("ä b.txt", "old\nboth\nstays\n")
	git("commit", "-q", "-m", "base")
	base := git("rev-parse", "HEAD")
	git("checkout", "-q", "-b", "side")
	write("ä b.txt", "both\nstays\nlost\nmoved\nback\n")
	git("commit", "-q", "-m", "side")
	side := git("rev-parse", "HEAD")
	git("checkout", "-q", "main")
	write("c.txt", "ours\n")
	git("commit", "-q", "-m", "ours")
	git("merge", "-q", "--no-commit", "side")
	write("ä b.txt", "stays\n")
	write("c.txt", "ours\nmoved\n")
	git("commit", "-q", "-m", "join")
	join := git("rev-parse", "HEAD")
	write("d.txt", "back\n")
	git("commit", "-q", "-m", "later")
	r := real(t, &Real{Dir: dir, Env: author})
	js, err := r.Joins(base, "HEAD", "", line)
	if err != nil || len(js) != 1 || js[0].ID != join || js[0].Message != "join" {
		t.Fatalf("%+v %v", js, err)
	}
	var got []string
	for _, l := range js[0].Lost {
		if l.Path != "ä b.txt" || l.Name == "lost" && l.Parent != side {
			t.Errorf("%+v", l)
		}
		got = append(got, l.Name)
	}
	if strings.Join(got, " ") != "both lost" {
		t.Errorf("lost %q; want both, which each side had, and lost, which one side added", got)
	}
}
