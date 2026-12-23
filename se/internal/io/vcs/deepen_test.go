package vcs

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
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
	base := git(far, "rev-parse", "HEAD")
	git(far, "checkout", "-q", "-b", "side")
	commits(8, "side")
	git(far, "checkout", "-q", "main")
	commits(8, "main")
	git(top, "clone", "-q", "--depth", "3", "--no-single-branch", "file://"+filepath.ToSlash(far), near)
	git(near, "merge", "-q", "--allow-unrelated-histories", "-m", "join", "origin/side")
	r := real(t, &Real{Dir: near, Env: author})
	if id, err := r.Meet("refs/remotes/origin/main", "refs/remotes/origin/side"); !errors.Is(err, sio.ErrNotFound) {
		t.Errorf("they meet at %s %v; the clone does not have that commit", id, err)
	}
	js, err := r.Joins("origin/main..HEAD", "")
	if err != nil || len(js) != 1 || len(js[0].Cut) != 2 || len(js[0].Bases) != 0 {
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
	js, err = r.Joins("origin/main..HEAD", "")
	if err != nil || len(js) != 1 || len(js[0].Cut) != 0 || !slices.Equal(js[0].Bases, []string{base}) {
		t.Errorf("%+v %v; want the join from %s", js, err, base)
	}
	if on, err := r.Shallow(); !on || err != nil {
		t.Errorf("shallow %v %v; the rest of the history stays away", on, err)
	}
}
