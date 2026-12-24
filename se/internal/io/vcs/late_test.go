package vcs

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A git that never ends costs one answer: SE ends it, says so, and the next ask starts another one. So nothing in the
// daemon that waits for the same answer waits for ever.
func TestAGitThatHangsIsEnded(t *testing.T) {
	r := keptRepo(t)
	run(t, r.Dir, "commit", "-q", "--allow-empty", "-m", "second")
	put(t, r.Dir, "new.md", "new\n") // the tree is not as in HEAD, so git compares it with an older commit
	dir, _ := testGit(t)
	hang := filepath.Join(dir, "hang") // the next start of the command that it names hangs
	for command, ask := range map[string]func(r *Real) error{
		"rev-parse": func(r *Real) error { _, err := r.where(); return err },
		"config":    func(r *Real) error { _, err := r.Remotes(); return err },
		"cat-file":  func(r *Real) error { _, err := r.Show("HEAD", "a.md"); return err },
		"status":    func(r *Real) error { _, err := r.Changed("HEAD"); return err },
		"diff":      func(r *Real) error { _, err := r.Changed("HEAD~1"); return err },
		"ls-files":  func(r *Real) error { _, err := r.Untracked(); return err },
		"log":       func(r *Real) error { _, err := r.Log("HEAD"); return err },
	} {
		q := real(t, &Real{Dir: r.Dir, Env: r.Env, limit: 500 * time.Millisecond})
		if err := os.WriteFile(hang, []byte(" "+command+" "), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := ask(q); !errors.Is(err, ErrLate) || !strings.Contains(err.Error(), command) {
			t.Errorf("a %s that hangs: %v; want it ended and named", command, err)
		}
		if err := ask(q); err != nil {
			t.Errorf("the ask after a %s that hung: %v; want an answer", command, err)
		}
	}
}

// Git's files do not tell the commit of a tag. The process that knows it can be late: then git log tells it, as for a push or a release that
// asks once.
func TestATagIsReadWhereTheKeptProcessIsLate(t *testing.T) {
	r := keptRepo(t)
	run(t, r.Dir, "tag", "-am", "one", "v1")
	want, err := r.Head("HEAD")
	if err != nil {
		t.Fatal(err)
	}
	dir, _ := testGit(t)
	put(t, dir, "hang", " cat-file ")
	q := real(t, &Real{Dir: r.Dir, Env: r.Env, limit: time.Second})
	if c, err := q.Head("v1"); err != nil || c.ID != want.ID || c.Message != want.Message {
		t.Errorf("%+v %v; want %s", c, err, want.ID)
	}
	put(t, dir, "hang", " cat-file ")
	q = real(t, &Real{Dir: r.Dir, Env: r.Env, limit: time.Second})
	if same, err := q.SameContent("v1", "HEAD"); err != nil || !same {
		t.Errorf("the content of the tag: %v %v; want the same", same, err)
	}
}
