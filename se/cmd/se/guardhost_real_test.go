package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"se/internal/testkit/hostile"
	"se/internal/testkit/real"
)

// force is a tool call that the guard refuses in each project.
func (r *faultRig) force(top string) bool {
	return r.post(top, "PreToolUse", "Bash", map[string]any{"command": "git push --force origin main"}) == "deny"
}

// crash ends the process pid, which may have ended already.
func crash(pid int) {
	if p, err := os.FindProcess(pid); err == nil && pid != 0 {
		_ = p.Kill()
	}
}

// projects gives the tops of n projects that the guard knows; the first is that of the rig.
func (r *faultRig) projects(n int) []string {
	r.t.Helper()
	tops := []string{r.proj}
	for len(tops) < n {
		top := filepath.Join(filepath.Dir(r.proj), "p"+strconv.Itoa(len(tops)))
		if out, err := exec.Command("git", "init", "-q", top).CombinedOutput(); err != nil {
			r.t.Fatalf("git init: %v %s", err, out)
		}
		if err := os.WriteFile(filepath.Join(top, "se.yaml"), []byte("project:\n  name: p\n"), 0o600); err != nil {
			r.t.Fatal(err)
		}
		tops = append(tops, top)
		r.until("the project is guarded", 20*time.Second, func() bool { return r.force(top) })
	}
	return tops
}

// The attack: tool calls come without a pause, from three sessions at once, while something of SE dies, hangs or goes away in the
// middle of a call. What dies or hangs beside the guard lets no call pass. When the guard or the hub itself dies, the calls that it
// has in hand end with it, and the harness lets them pass (DEC-U84): one for each session.
func TestRealNoCallPassesUnchecked(t *testing.T) { attack(t, 1) }

// The same with many projects.
func TestRealNoCallPassesUncheckedInManyProjects(t *testing.T) { attack(t, 16) }

// sessions is how many sessions call at once.
const sessions = 3

func attack(t *testing.T, n int) {
	r := newFaultRig(t)
	tops := r.projects(n)
	others := func() int { return real.ChildWith(r.pid(), "se", "checks") }
	guard := func() int { return real.Child(r.pid(), "se-guard") }
	if others() == 0 || guard() == 0 || others() == guard() {
		t.Skipf("this system does not tell two programs of se apart: %d and %d", guard(), others())
	}
	run := filepath.Dir(r.hub.Dir)
	handover := int64(0)
	if n > 1 { // the next hub takes longer than a hook waits to open so many projects
		handover = 2 * sessions
	}
	for _, x := range []struct {
		name string
		lost int64 // the most calls that may get no verdict; below 0: the time without a guard is not bounded yet
		act  func()
	}{
		{"nothing", 0, func() { time.Sleep(time.Second) }},
		{"the other parts hang", 0, func() {
			p := others()
			if !real.Freeze(p) {
				t.Log("not looked at: this system does not stop a program for a while")
				return
			}
			time.Sleep(6 * time.Second)
			real.Thaw(p)
		}},
		{"the other parts crash again and again", 0, func() {
			for range 5 {
				if p := others(); p != 0 {
					crash(p)
				}
				time.Sleep(500 * time.Millisecond)
			}
		}},
		{"the guard crashes again and again", 5 * sessions, func() {
			for range 5 {
				if p := guard(); p != 0 {
					crash(p)
				}
				time.Sleep(1500 * time.Millisecond)
			}
		}},
		{"the guard hangs", sessions, func() {
			p := guard()
			if !real.Freeze(p) {
				t.Log("not looked at: this system does not stop a program for a while")
				return
			}
			time.Sleep(8 * time.Second)
			real.Thaw(p)
		}},
		{"a new build comes in its place", handover, func() {
			r.install()
			time.Sleep(6 * time.Second)
		}},
		{"the hub crashes", -1, func() {
			crash(r.pid())
			time.Sleep(4 * time.Second)
		}},
		{"the runtime folder goes", 0, func() {
			_ = os.RemoveAll(run)
			time.Sleep(4 * time.Second)
		}},
	} {
		var calls, open atomic.Int64
		stop := make(chan struct{})
		var wg sync.WaitGroup
		for k := range sessions {
			wg.Go(func() {
				for i := k; ; i++ {
					select {
					case <-stop:
						return
					default:
					}
					if !r.force(tops[i%len(tops)]) {
						open.Add(1)
					}
					calls.Add(1)
				}
			})
		}
		time.Sleep(100 * time.Millisecond)
		x.act()
		close(stop)
		wg.Wait()
		say := t.Logf
		if x.lost >= 0 && open.Load() > x.lost || calls.Load() == 0 {
			say = t.Errorf
		}
		say("%d projects, %s: %d of %d calls got no verdict within the 2 seconds of a hook", n, x.name, open.Load(), calls.Load())
		r.until("the guard is there again after: "+x.name, 30*time.Second, func() bool { return r.force(tops[0]) })
	}
}

// No agent stops the guard by what it writes in a call: each hostile line, posted at the real door, is refused, and the same
// program of the guard goes on. The line that it cannot read to its end counts as refused, not as passed.
func TestRealNoCallTextStopsTheGuard(t *testing.T) {
	r := newFaultRig(t)
	guard := func() int { return real.Child(r.pid(), "se-guard") }
	was := guard()
	if was == 0 {
		t.Fatal("no guard under the hub")
	}
	for name, l := range hostile.Lines() {
		if got := r.post(r.proj, "PreToolUse", "Bash", map[string]any{"command": l}); got != "deny" {
			t.Errorf("%s: %.300q; want a refusal", name, got)
		}
		if now := guard(); now != was {
			t.Fatalf("%s: the guard was %d and is %d: the call ended it", name, was, now)
		}
	}
	if got := r.post(r.proj, "PreToolUse", "Bash", map[string]any{"command": "true"}); got != "{}" {
		t.Errorf("a call that does nothing: %s; want it to pass", got)
	}
}

// A guard that hangs between two calls is found by the first call after it: the hub ends it, and the new one judges that call in time.
func TestRealAGuardThatHangsBetweenTwoCalls(t *testing.T) {
	r := newFaultRig(t)
	guard := func() int { return real.Child(r.pid(), "se-guard") }
	time.Sleep(11 * time.Second) // a guard that started a moment ago has its time
	was := guard()
	if !real.Freeze(was) {
		t.Skip("this system does not stop a program for a while")
	}
	t.Cleanup(func() { real.Thaw(was) })
	if !r.force(r.proj) {
		t.Error("the call after the hang passed with no verdict")
	}
	if now := guard(); now == was || now == 0 {
		t.Errorf("the guard is %d; want a new one after %d", now, was)
	}
}

// The same six new builds while many other programs keep the machine busy (SE_BUSY=<how many>): a measurement, so it runs only when asked.
func TestRealInstallsOnABusyMachine(t *testing.T) {
	if os.Getenv("SE_BUSY_SELF") != "" { // one of the busy programs
		for {
		}
	}
	busy, _ := strconv.Atoi(os.Getenv("SE_BUSY"))
	if busy == 0 {
		t.Skip("a measurement: set SE_BUSY to the number of the busy programs")
	}
	r := newFaultRig(t)
	for range busy {
		c := exec.Command(os.Args[0], "-test.run=TestRealInstallsOnABusyMachine")
		c.Env = append(os.Environ(), "SE_BUSY_SELF=1")
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Process.Kill(); _ = c.Wait() })
	}
	for i := range 6 {
		var calls, open atomic.Int64
		var worst atomic.Int64
		stop := make(chan struct{})
		var wg sync.WaitGroup
		for range sessions {
			wg.Go(func() {
				for {
					select {
					case <-stop:
						return
					default:
					}
					from := time.Now()
					if !r.force(r.proj) {
						open.Add(1)
					}
					if d := int64(time.Since(from)); d > worst.Load() {
						worst.Store(d)
					}
					calls.Add(1)
				}
			})
		}
		time.Sleep(200 * time.Millisecond)
		old := r.pid()
		r.install()
		r.until("a new hub stands", 30*time.Second, func() bool { p := r.pid(); return p != 0 && p != old })
		time.Sleep(3 * time.Second)
		close(stop)
		wg.Wait()
		t.Logf("%d busy programs, install %d: %d of %d calls got no verdict in time, the slowest took %s", busy, i+1, open.Load(), calls.Load(), time.Duration(worst.Load()).Round(time.Millisecond))
	}
}
