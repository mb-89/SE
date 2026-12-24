package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"se/internal/io/programs"
	"se/internal/testkit/real"
)

// slowGit puts a git first on the PATH, which waits for the time before it works while the switch is on.
func slowGit(t *testing.T, wait time.Duration) (on func(bool)) {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real daemon: SE_REAL=1")
	}
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("no git here")
	}
	self, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, programs.Real{}.File("git")), self, 0o700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "slow")
	t.Setenv(startsReal+"git", git)
	t.Setenv(startsLog, filepath.Join(dir, "log"))
	t.Setenv(startsSlow, file)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func(on bool) {
		if !on {
			_ = os.Remove(file)
		} else if err := os.WriteFile(file, []byte(wait.String()), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// serves: Q17.g
// Each git takes 4 s, as on a disk that sleeps, and a tool call waits 1.8 s. The call passes and says that nobody checked it. The program of the
// sentinel stays: a new one would know nothing, and wait as long. What needs no git is judged all the time.
func TestRealASlowGitEndsNoSentinel(t *testing.T) {
	slow := slowGit(t, 4*time.Second)
	r := newFaultRig(t)
	r.commit()
	judge := func() int { return real.ChildWith(r.pid(), "se", "judge") }
	was := judge()
	if was == 0 {
		t.Skip("this system does not tell two programs of se apart")
	}
	slow(true)
	unchecked := 0
	for range 6 {
		from := time.Now()
		got := r.post(r.proj, "PreToolUse", "Bash", map[string]any{"command": "git push origin work"})
		t.Logf("after %s: %.300s", time.Since(from).Round(10*time.Millisecond), got)
		if strings.Contains(got, "[SE] not checked") {
			unchecked++
		}
	}
	if !r.force(r.proj) {
		t.Error("a force push passed while git was slow")
	}
	slow(false)
	if unchecked == 0 {
		t.Error("no call says that nobody checked it; want it while git is slow")
	}
	if is := judge(); is != was {
		t.Errorf("the sentinel is the program %d and was %d; want that a slow git ends none", is, was)
	}
	r.until("the calls are judged again", 10*time.Second, func() bool {
		return !strings.Contains(r.post(r.proj, "PreToolUse", "Bash", map[string]any{"command": "git push origin work"}), "not checked")
	})
}
