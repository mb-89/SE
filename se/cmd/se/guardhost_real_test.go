//go:build linux

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"time"

	"se/internal/testkit/real"
)

// The guard and its door run in a process of their own: a crash loop and a hang of the program that runs every other part let
// no tool call pass. What it did not see is a call that ran with no check (DEC-U84).
func TestRealTheGuardOutlivesTheOtherParts(t *testing.T) {
	r := newFaultRig(t)
	open, calls := 0, 0
	guarded := func(what string, d time.Duration) {
		t.Helper()
		slow := time.Duration(0)
		for end := time.Now().Add(d); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
			from := time.Now()
			calls++
			if got := r.hook(); got != "deny" {
				open++
			}
			slow = max(slow, time.Since(from))
		}
		if open > 0 {
			t.Errorf("%s: %d of %d calls passed with no verdict", what, open, calls)
		}
		t.Logf("%s: %d calls, the slowest took %s", what, calls, slow)
		open, calls = 0, 0
	}
	others := func() int { return real.ChildWith(r.pid(), "se", "checks") }
	guard := func() int { return real.ChildWith(r.pid(), "se", "process") }
	if others() == 0 || others() == guard() {
		t.Fatalf("the guard runs in the process %d, and the other parts in %d; want two", guard(), others())
	}
	for range 4 { // more than the hub starts again within a minute
		if p := others(); p != 0 {
			kill(t, p)
		}
		guarded("a crash of the other parts", 700*time.Millisecond)
	}
	r = newFaultRig(t)
	p := others()
	if err := syscall.Kill(p, syscall.SIGSTOP); err != nil {
		t.Fatal(err)
	}
	guarded("a hang of the other parts", 8*time.Second)
	_ = syscall.Kill(p, syscall.SIGCONT)
	for range 5 { // the guard itself is never left down
		kill(t, guard())
		from := time.Now()
		r.until("the guard comes back", 5*time.Second, func() bool { return r.hook() == "deny" })
		t.Logf("the guard came back after %s", time.Since(from))
	}
}

// The guard comes back as fast with many projects as with one, and a call that comes meanwhile waits for its verdict.
func TestRealTheGuardComesBackWithManyProjects(t *testing.T) {
	r := newFaultRig(t)
	guard := func() int { return real.ChildWith(r.pid(), "se", "process") }
	tops := []string{r.proj}
	for _, n := range []int{1, 4, 8, 16} {
		for len(tops) < n {
			top := filepath.Join(filepath.Dir(r.proj), "p"+strconv.Itoa(len(tops)))
			if out, err := exec.Command("git", "init", "-q", top).CombinedOutput(); err != nil {
				t.Fatalf("git init: %v %s", err, out)
			}
			if err := os.WriteFile(filepath.Join(top, "se.yaml"), []byte("project:\n  name: p\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			tops = append(tops, top)
			r.until("the project is guarded", 20*time.Second, func() bool {
				return r.post(top, "PreToolUse", "Bash", map[string]any{"command": "git push --force origin main"}) == "deny"
			})
		}
		open, slowest := 0, time.Duration(0)
		for range 3 {
			kill(t, guard())
			for _, i := range []int{n - 1, 0, n / 2} {
				from := time.Now()
				if r.post(tops[i], "PreToolUse", "Bash", map[string]any{"command": "git push --force origin main"}) != "deny" {
					open++
				}
				slowest = max(slowest, time.Since(from))
			}
			time.Sleep(300 * time.Millisecond)
		}
		t.Logf("%d projects: %d of 9 calls passed with no verdict, the slowest took %s", n, open, slowest)
		if open > 0 {
			t.Errorf("%d projects: %d calls passed after the guard crashed", n, open)
		}
	}
}
