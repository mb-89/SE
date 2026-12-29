package vcs

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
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
	dir := t.TempDir()
	hang := filepath.Join(dir, "hang") // the next start of the command that it names hangs
	script := "#!/bin/sh\nif [ -e " + hang + " ]; then case \"$*\" in *\"$(cat " + hang + ")\"*) rm " + hang + "; exec sleep 30;; esac; fi\nexec " + git + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	if err := r.run("", "remote", "add", "self", r.Dir); err != nil {
		t.Fatal(err)
	}
	here := func(err error) error { // the repository has no such branch: that is an answer
		if errors.Is(err, sio.ErrNotFound) {
			return nil
		}
		return err
	}
	for command, ask := range map[string]func(r *Real) error{
		"rev-parse": func(r *Real) error { _, err := r.where(); return err },
		"config":    func(r *Real) error { _, err := r.Remotes(); return err },
		"cat-file":  func(r *Real) error { _, err := r.Show("HEAD", "a.md"); return err },
		"status":    func(r *Real) error { _, err := r.Changed("HEAD"); return err },
		"diff":      func(r *Real) error { _, err := r.Changed("HEAD^{commit}"); return err }, // git alone reads this name
		"ls-files":  func(r *Real) error { _, err := r.Changed("HEAD^{commit}"); return err },
		"log":       func(r *Real) error { _, err := r.Log("HEAD"); return err },
		"fetch":     func(r *Real) error { return here(r.Fetch("self", "main")) },
		"push":      func(r *Real) error { return here(r.Push(r.Dir, "HEAD:refs/heads/copy")) },
		"ls-remote": func(r *Real) error { _, err := r.RemoteTags(r.Dir); return err },
	} {
		q := real(t, &Real{Dir: r.Dir, Env: r.Env, limit: 500 * time.Millisecond})
		if err := os.WriteFile(hang, []byte(" "+command+" "), 0o600); err != nil {
			t.Fatal(err)
		}
		want := ErrLate
		if slices.Contains([]string{"fetch", "push", "ls-remote"}, command) {
			want = ErrSilent
		}
		if err := ask(q); !errors.Is(err, want) || !strings.Contains(err.Error(), command) {
			t.Errorf("a %s that hangs: %v; want it ended and named", command, err)
		}
		if command == "push" { // a hook of the project runs in it, and can be what took so long
			if err := os.WriteFile(hang, []byte(" push "), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := ask(q); err == nil || !strings.Contains(err.Error(), "or a hook of the project takes longer than that") {
				t.Errorf("a push that takes too long: %v", err)
			}
		}
		if err := ask(q); err != nil {
			t.Errorf("the ask after a %s that hung: %v; want an answer", command, err)
		}
	}
}

// A remote that takes the call and never answers costs a minute, and not the time that a big fetch may take: Git itself gives up when nothing
// moves, and SE says that the remote is silent.
func TestARemoteThatNeverAnswersIsSilent(t *testing.T) {
	r := keptRepo(t)
	stop := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-stop }))
	t.Cleanup(func() { close(stop); srv.Close() })
	if err := r.run("", "remote", "add", "far", srv.URL+"/a.git"); err != nil {
		t.Fatal(err)
	}
	q := real(t, &Real{Dir: r.Dir, Env: append(slices.Clone(r.Env), "NO_PROXY=127.0.0.1", "no_proxy=127.0.0.1"), silence: time.Second})
	for name, ask := range map[string]func() error{
		"fetch":     func() error { return q.Fetch("far", "main") },
		"push":      func() error { return q.Push(srv.URL+"/a.git", "HEAD:refs/heads/main") },
		"ls-remote": func() error { _, err := q.RemoteTags(srv.URL + "/a.git"); return err },
	} {
		if err := ask(); !errors.Is(err, ErrSilent) || !strings.Contains(err.Error(), "git "+name+": the remote does not answer") {
			t.Errorf("%s: %v; want the remote named as silent", name, err)
		}
	}
}
