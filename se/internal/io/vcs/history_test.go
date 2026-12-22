package vcs

import (
	"os"
	"testing"
	"time"
)

// What git said of the history holds until a ref names another commit: then no program starts for the same question.
func TestTheHistoryIsAskedOnce(t *testing.T) {
	r := keptRepo(t)
	path := os.Getenv("PATH")
	n := 1
	check := func(what string) {
		t.Helper()
		for _, p := range []string{path, ""} {
			t.Setenv("PATH", p)
			cs, err := r.Log("HEAD")
			if err != nil || len(cs) != n {
				t.Errorf("%s, PATH %q: %d commits, %v; want %d", what, p, len(cs), err, n)
			}
			if some, _, err := r.Trailed("refs/heads/main", "Key"); err != nil || len(some) != n-1 {
				t.Errorf("%s, PATH %q: %d commits with the trailer, %v; want %d", what, p, len(some), err, n-1)
			}
			if _, err := r.LogSince("HEAD", time.Unix(0, 0)); err != nil {
				t.Errorf("%s, PATH %q: %v", what, p, err)
			}
		}
		t.Setenv("PATH", path)
	}
	check("the first commit")
	for n < 4 {
		n++
		run(t, r.Dir, "commit", "-q", "--allow-empty", "-m", "more\n\nKey: v")
		check("one more commit")
	}
	for _, bad := range []string{"no-such-branch", "HEAD..no-such-branch"} {
		if _, err := r.Log(bad); err == nil {
			t.Errorf("%s: no error", bad)
		}
	}
}
