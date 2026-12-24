package vcs

import (
	"errors"
	"os"
	"path/filepath"
	"se/internal/io/files"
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

// serves: Q17.g
// While git works for a part, the part shows a sign of life in its project, so that the hub does not end it: a read of a big history takes
// longer than the hub waits. What git keeps open between two reads is no work.
func TestAGitThatWorksIsASignOfLife(t *testing.T) {
	r := keptRepo(t)
	dir, _ := testGit(t)
	mem := files.NewMemory()
	for command, ask := range map[string]func(r *Real) error{
		"log":      func(r *Real) error { _, err := r.Log("HEAD"); return err },
		"cat-file": func(r *Real) error { _, err := r.Show("HEAD", "a.md"); return err },
	} {
		q := real(t, &Real{Dir: r.Dir, Env: r.Env, Memory: mem, limit: 2 * time.Second})
		if err := os.WriteFile(filepath.Join(dir, "hang"), []byte(" "+command+" "), 0o600); err != nil {
			t.Fatal(err)
		}
		over := make(chan error, 1)
		go func() { over <- ask(q) }()
		time.Sleep(time.Second) // git hangs, for the rest of its limit
		if !mem.AtWork().In(r.Dir, 0) {
			t.Errorf("no sign of life while git %s works", command)
		}
		if err := <-over; !errors.Is(err, ErrLate) {
			t.Errorf("git %s: %v; want it ended", command, err)
		}
		if err := ask(q); err != nil || mem.AtWork().In(r.Dir, 0) {
			t.Errorf("after git %s (%v) the sign of life stays", command, err)
		}
	}
}
