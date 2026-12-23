package vcs

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A git that never ends costs one answer: SE ends it, says so, and the next ask starts another one. So nothing in the
// daemon that waits for the same answer waits for ever.
func TestAGitThatHangsIsEnded(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil || os.PathListSeparator != ':' {
		t.Skip("the git of this test is a shell script")
	}
	r := keptRepo(t)
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	run(t, r.Dir, "commit", "-q", "--allow-empty", "-m", "second")
	put(t, r.Dir, "new.md", "new\n") // the tree is not as in HEAD, so git compares it with an older commit
	dir := t.TempDir()
	hang := filepath.Join(dir, "hang") // the next start of the command that it names hangs
	script := "#!/bin/sh\nif [ -e " + hang + " ]; then case \"$*\" in *\"$(cat " + hang + ")\"*) rm " + hang + "; exec sleep 30;; esac; fi\nexec " + git + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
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
