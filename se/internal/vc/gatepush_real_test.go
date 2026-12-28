package vc

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"se/internal/io/vcs"
)

// With SE_REAL=1: Git's own hooks judge the push of a gate like each other push. What a hook says stands in the finding, and nothing is on the
// remote; with the hook content the branch is there.
//
// serves: F4.b
func TestTheHooksOfGitJudgeTheGatePush(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real git: SE_REAL=1")
	}
	dir, far := t.TempDir(), filepath.Join(t.TempDir(), "far.git")
	git := func(args ...string) string {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir = dir
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q", "--bare", far)
	git("init", "-q", "-b", "main")
	git("config", "user.email", "t@example.com")
	git("config", "user.name", "t")
	git("commit", "-q", "--allow-empty", "-m", "first")
	git("remote", "add", "origin", far)
	git("push", "-q", "origin", "main")
	git("checkout", "-q", "-b", "work")
	git("commit", "-q", "--allow-empty", "-m", "gate-5: passed")
	hook := filepath.Join(dir, ".git", "hooks", "pre-push")
	if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hook, []byte("#!/bin/sh\necho 'the private check found a name in a.md' >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	p := PushGate(&vcs.Real{Dir: dir}, "gate-5")
	if p.Finding == nil || !strings.Contains(p.Finding.Cause, "the private check found a name in a.md") {
		t.Errorf("a hook that refuses: %+v", p.Finding)
	}
	if out := git("ls-remote", far, "refs/heads/work"); out != "" {
		t.Errorf("the hook refused, and the remote has %s", out)
	}
	if err := os.Remove(hook); err != nil {
		t.Fatal(err)
	}
	if p = PushGate(&vcs.Real{Dir: dir}, "gate-5"); p.Finding != nil || !strings.HasPrefix(git("ls-remote", far, "refs/heads/work"), p.ID) || p.ID == "" {
		t.Errorf("with no hook: %+v", p)
	}
}
