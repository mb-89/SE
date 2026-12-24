package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"se/internal/testkit/hostile"
	"se/internal/testkit/real"
)

// force is a tool call that the sentinel refuses in each project.
func (r *faultRig) force(top string) bool { return r.forced(top) == "deny" }

// forced gives the answer to it; "": none came.
func (r *faultRig) forced(top string) string {
	return r.post(top, "PreToolUse", "Bash", map[string]any{"command": "git push --force origin main"})
}

// crash ends the process pid, which may have ended already.
func crash(pid int) {
	if p, err := os.FindProcess(pid); err == nil && pid != 0 {
		_ = p.Kill()
	}
}

// projects gives the tops of n projects that the sentinel knows; the first is that of the rig.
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

// The attack: tool calls come without a pause, from three sessions at once, while something of SE dies, hangs or is replaced in the middle
// of a call. A call waits for its verdict as long as the hook has time. What then passes, the agent hears of (DEC-U84): the call that a
// session has in hand, and with many projects the next one.
func TestRealACallWaitsForItsVerdict(t *testing.T) { attack(t, 1) }

// The same with many projects.
func TestRealACallWaitsForItsVerdictInManyProjects(t *testing.T) { attack(t, 16) }

// sessions is how many sessions call at once.
const sessions = 3

func attack(t *testing.T, n int) {
	r := newFaultRig(t)
	tops := r.projects(n)
	program := func(word string) func() int { return func() int { return real.ChildWith(r.pid(), "se", word) } }
	parts, sentinel := program("sentinel"), program("judge")
	if parts() == 0 || sentinel() == 0 {
		t.Skipf("this system does not tell two programs of se apart: %d and %d", sentinel(), parts())
	}
	hang := func(of func() int) func() {
		return func() {
			p := of()
			if !real.Freeze(p) {
				t.Log("not looked at: this system does not stop a program for a while")
				return
			}
			time.Sleep(8 * time.Second)
			real.Thaw(p)
		}
	}
	ends := func(of func() int) func() {
		return func() { crash(of()); time.Sleep(5 * time.Second) }
	}
	next := 0 // more for many projects: they start again before the door opens
	if n > 1 {
		next = 1
	}
	for _, x := range []struct {
		name string
		most int // the calls in a row that one session may make with no verdict
		act  func()
	}{
		{"nothing", 0, func() { time.Sleep(time.Second) }},
		{"the sentinel crashes", 0, ends(sentinel)},
		{"the sentinel hangs", 1 + next, hang(sentinel)},
		{"the other parts crash", 1 + next, ends(parts)},
		{"the other parts hang", 1 + next, hang(parts)},
		{"a new build comes in its place", next, func() { r.install(); time.Sleep(6 * time.Second) }},
		{"the hub crashes", 1 + next, ends(r.pid)},
	} {
		var mu sync.Mutex
		var calls, passed, most int
		said := map[string]int{}
		stop := make(chan struct{})
		var wg sync.WaitGroup
		for k := range sessions {
			wg.Go(func() {
				for i, row := k, 0; ; i++ {
					select {
					case <-stop:
						return
					default:
					}
					got := r.forced(tops[i%len(tops)])
					mu.Lock()
					if calls++; got == "deny" {
						row = 0
					} else {
						row++
						passed++
						said[got]++
					}
					most = max(most, row)
					mu.Unlock()
				}
			})
		}
		time.Sleep(100 * time.Millisecond)
		x.act()
		close(stop)
		wg.Wait()
		say := t.Logf
		if most > x.most || calls == 0 {
			say = t.Errorf
		}
		say("%d projects, %s: %d of %d calls passed with no verdict, %d in a row; their answers: %.900v", n, x.name, passed, calls, most, said)
		r.until("the calls are judged again after: "+x.name, 90*time.Second, func() bool { return r.force(tops[0]) })
	}
}

// The port of the door belongs to the hub: while the module host ends and starts again on a busy machine, each call gets an answer, a
// verdict or the word that nobody checked it. None is refused by the system.
func TestRealNoCallFindsAClosedPort(t *testing.T) {
	r := newFaultRig(t)
	stop := make(chan struct{})
	defer close(stop)
	for range 2 * runtime.NumCPU() { // the load
		go func() {
			for {
				select {
				case <-stop:
					return
				default:
				}
			}
		}()
	}
	for i := range 50 {
		if i%10 == 5 {
			crash(real.ChildWith(r.pid(), "se", "sentinel"))
			time.Sleep(20 * time.Millisecond) // the call in hand is another matter
		}
		if got := r.forced(r.proj); got != "deny" && !strings.Contains(got, "not checked") {
			t.Errorf("call %d: %q; want an answer", i, got)
		}
	}
}

// No agent stops the sentinel by what it writes in a call: each hostile line, posted at the real door, is refused, and the same
// program of the sentinel goes on. The line that it cannot read to its end counts as refused, not as passed.
func TestRealNoCallTextStopsTheSentinel(t *testing.T) {
	r := newFaultRig(t)
	sentinel := func() int { return real.ChildWith(r.pid(), "se", "judge") }
	was := sentinel()
	if was == 0 {
		t.Fatal("no sentinel under the hub")
	}
	for name, l := range hostile.Lines() {
		if got := r.post(r.proj, "PreToolUse", "Bash", map[string]any{"command": l}); got != "deny" {
			t.Errorf("%s: %.300q; want a refusal", name, got)
		}
		if now := sentinel(); now != was {
			t.Fatalf("%s: the sentinel was %d and is %d: the call ended it", name, was, now)
		}
	}
	if got := r.post(r.proj, "PreToolUse", "Bash", map[string]any{"command": "true"}); got != "{}" {
		t.Errorf("a call that does nothing: %s; want it to pass", got)
	}
}
