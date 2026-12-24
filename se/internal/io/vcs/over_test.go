package vcs

import (
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	sio "se/internal/io"
)

// The shortcut makes the merge that git makes: the same files, parents and message. The histories are those of a team: some
// work goes on from the last push, some was made from an older commit, and the dev branch has work of others, or none.
// Where the shortcut declines, nothing moved.
func TestRealMergeOverIsTheMergeOfGit(t *testing.T) {
	rnd, taken, declined := rand.New(rand.NewPCG(3, 4)), 0, 0
	r := keptRepo(t)
	trailers := sio.Trailers{{Key: "SE-Push-Dev", Value: "1"}}
	run(t, r.Dir, "checkout", "-q", "-b", "work")
	for round := range 14 {
		put(t, r.Dir, []string{"a.md", "b.md", "c.md"}[rnd.IntN(3)], strings.Repeat("x\n", round+2))
		run(t, r.Dir, "add", "-A")
		run(t, r.Dir, "commit", "-q", "-m", "work")
		switch rnd.IntN(4) {
		case 0: // another person pushed
			run(t, r.Dir, "checkout", "-q", "main")
			put(t, r.Dir, "other.md", strings.Repeat("y\n", round+1))
			run(t, r.Dir, "add", "-A")
			run(t, r.Dir, "commit", "-q", "-m", "other")
			run(t, r.Dir, "checkout", "-q", "work")
		case 1: // the work takes the dev branch in
			run(t, r.Dir, "merge", "-q", "--no-edit", "main")
		}
		q := real(t, &Real{Dir: r.Dir, Env: r.Env})
		base, err := q.id("refs/heads/main")
		if err != nil {
			t.Fatal(err)
		}
		tip, _ := q.id("refs/heads/work")
		id, done, err := q.MergeOver(base, "work", "push work to dev", trailers)
		if err != nil {
			t.Fatal(err)
		}
		if head, _ := q.id("HEAD"); !done && head != tip {
			t.Fatalf("round %d: it declined and moved HEAD to %s", round, head)
		}
		run(t, r.Dir, "checkout", "-q", "--detach", base)
		want, conflicts, err := q.Merge("work", "push work to dev", trailers)
		if err != nil || len(conflicts) > 0 {
			t.Fatal(err, conflicts)
		}
		if done {
			taken++
			for _, f := range []string{"%T", "%P", "%B", "%an <%ae>"} {
				a, aerr := q.git("", "log", "-1", "--format="+f, id)
				b, berr := q.git("", "log", "-1", "--format="+f, want)
				if a != b || aerr != nil || berr != nil {
					t.Errorf("round %d: %s of the shortcut %q; of git merge %q", round, f, a, b)
				}
			}
		} else {
			declined++
		}
		run(t, r.Dir, "branch", "-f", "main", want)
		run(t, r.Dir, "checkout", "-q", "work")
	}
	if taken == 0 || declined == 0 {
		t.Errorf("taken %d times and declined %d times; want both", taken, declined)
	}
	put(t, r.Dir, "a.md", "last\n")
	run(t, r.Dir, "commit", "-qam", "last")
	hook := filepath.Join(r.Dir, ".git", "hooks", "commit-msg")
	if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		hook  string
		quick bool
	}{{"#!/bin/sh\nexit 0\n", false}, {"#!/bin/sh\n" + mark + "\nexit 1\n", true}} {
		if err := os.WriteFile(hook, []byte(c.hook), 0o755); err != nil {
			t.Fatal(err)
		}
		q := real(t, &Real{Dir: r.Dir, Env: r.Env})
		base, _ := q.id("refs/heads/main")
		if _, done, err := q.MergeOver(base, "work", "m", nil); done != c.quick || err != nil {
			t.Errorf("the hook %q: done %v, %v; want %v: the merge of git runs a hook of the person, and SE's own is not for it", c.hook, done, err, c.quick)
		}
	}
}
