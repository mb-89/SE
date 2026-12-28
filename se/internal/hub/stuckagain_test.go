package hub

import (
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"se/internal/module"
	"se/internal/msg"
)

// stuckRig is a module host with one part, whose daemon ends it when the part is stuck. Its clock is a fake one.
type stuckRig struct {
	*hostRig
	ph     *partHost
	starts int
	hang   atomic.Bool    // the process of now answers no more; the next one does
	done   chan time.Time // the answers that a process gave
}

// newStuckRig gives a rig whose process number n answers ids/take once its channel ready(n) closes; nil: never.
func newStuckRig(t *testing.T, ready func(r *stuckRig, n int) <-chan time.Time) (r *stuckRig, serve func()) {
	t.Helper()
	r = &stuckRig{hostRig: newHostRig(t), ph: newMachineRig(t).ph, done: make(chan time.Time, 1000)}
	h := r.hostRig
	r.ph.clock = h.c
	r.ph.hosted, r.ph.endHost = h.fwd.serves, func() { h.sup.End(module.HostName) }
	h.bus.o.Fault = r.ph.fault(Workspace(h.top))
	h.sup.c.Gone = func(string) { h.fwd.reset() }
	h.sup.c.Down = r.ph.down
	h.sup.c.Up = func(string) { r.ph.up() }
	return r, func() {
		r.starts++
		r.hang.Store(false)
		hb := h.part()
		work, killed := ready(r, r.starts), h.procs.Last(hostBin).Dead()
		ended := make(chan struct{})
		go func() {
			select {
			case <-work:
				close(ended)
			case <-killed: // what it did is lost
			}
		}()
		p, err := hb.Port("vc")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := p.Answer("ids/take", func(msg.Message) ([]msg.Message, error) {
			select {
			case <-ended:
			case <-killed:
				return nil, nil
			}
			if r.hang.Load() {
				<-killed
				return nil, nil
			}
			r.done <- h.c.Now()
			return line("REQ-7K3MQ")
		}); err != nil {
			t.Fatal(err)
		}
	}
}

// run lets the time pass until a process answers: true, or for the time most. Someone asks every 10 s, as a session that works does.
func (r *stuckRig) run(most time.Duration, serve func()) bool {
	r.t.Helper()
	for at := time.Duration(0); at < most; at += time.Second {
		if at%(10*time.Second) == 0 {
			go func() { _, _ = r.port("agent").Call("ids/take", takeID()) }()
		}
		time.Sleep(2 * time.Millisecond) // the other goroutines go on
		r.sup.Tick()
		r.c.Advance(time.Second)
		if len(r.got) > 0 {
			serve()
		}
		select {
		case <-r.done:
			return true
		default:
		}
	}
	return false
}

// told gives the finding of the stuck part.
func (r *stuckRig) told() msg.Finding {
	r.ph.machine.mu.Lock()
	defer r.ph.machine.mu.Unlock()
	return r.ph.machine.list["hub-002@ids/take@"+Workspace(r.top)]
}

// becomes waits until the finding of the stuck part has the severity.
func (r *stuckRig) becomes(severity string) {
	r.t.Helper()
	if waitFor(func() bool { return r.told().Severity == severity }) != nil {
		r.t.Errorf("the finding is %+v; want %s", r.told(), severity)
	}
}

// A part of the module host can have work that takes longer than its limit: 90 s against the 30 s after which it counts as stuck. The
// work is in the memory of its process, begins with it, and an ask waits for it, as the first look of the checks at a project did.
// The hub ends the process once, and the next one begins the work from its start. The work must come to its end there.
func TestWorkLongerThanItsLimitComesToItsEnd(t *testing.T) {
	r, serve := newStuckRig(t, func(r *stuckRig, _ int) <-chan time.Time { return r.c.After(90 * time.Second) })
	serve()
	if !r.run(10*time.Minute, serve) || r.starts != 2 {
		t.Errorf("work of 90 s: the process was started %d times in 10 minutes; want 2, and the end of the work", r.starts)
	}
	r.becomes("warning") // it serves now
}

// A part that is truly stuck is found and its process started again, and then it answers. The finding says so.
func TestAPartThatIsTrulyStuckIsStartedAgain(t *testing.T) {
	r, serve := newStuckRig(t, func(_ *stuckRig, n int) <-chan time.Time {
		if n == 1 {
			return nil
		}
		now := make(chan time.Time)
		close(now)
		return now
	})
	serve()
	if !r.run(time.Minute, serve) || r.starts != 2 {
		t.Errorf("a part that is stuck: the process was started %d times in a minute; want 2, and an answer", r.starts)
	}
	r.becomes("warning")
}

// A part that is stuck in each process does not keep the hub at work: the process is started again once, and then at most once
// in againAfter. Until then the finding is critical and says that SE waits.
func TestTheRepeatsOfAStuckPartEnd(t *testing.T) {
	r, serve := newStuckRig(t, func(*stuckRig, int) <-chan time.Time { return nil })
	serve()
	if r.run(5*time.Minute, serve) || r.starts != 2 {
		t.Errorf("a part that never answers: the process was started %d times in 5 minutes; want 2", r.starts)
	}
	if f := r.told(); f.Severity != "critical" || !strings.Contains(f.Cause, "so it waits") || f.Remedy == "" {
		t.Errorf("the finding is %+v; want a critical one that says that SE waits", f)
	}
	if r.run(againAfter, serve) || r.starts != 3 {
		t.Errorf("a part that never answers: the process was started %d times in 65 minutes; want 3", r.starts)
	}
	if r.ph.mayEnd("ids/take@other", againAfter) != 0 {
		t.Error("another part waits for this one")
	}
}

// A part that serves well between two hangs is started again for the second one too: at once when the first is againAfter ago,
// else as soon as it is.
func TestAPartThatHangsTwiceServesAgain(t *testing.T) {
	for _, good := range []time.Duration{againAfter / 6, againAfter} {
		first := make(chan time.Time)
		close(first)
		r, serve := newStuckRig(t, func(_ *stuckRig, n int) <-chan time.Time {
			if n == 1 {
				return nil
			}
			return first
		})
		serve()
		if !r.run(time.Minute, serve) {
			t.Fatal("no answer after the first hang")
		}
		began := r.c.Now()
		for r.c.Now().Sub(began) < good {
			if !r.run(time.Minute, serve) {
				t.Fatal("a part that works gave no answer")
			}
		}
		r.hang.Store(true)
		for len(r.done) > 0 {
			<-r.done
		}
		left := max(againAfter-r.c.Now().Sub(began), 0) + 2*time.Minute
		if !r.run(left, serve) || r.starts != 3 {
			t.Errorf("a second hang after %s: %d starts and no answer within %s; want the third start and its answer", good, r.starts, left)
		}
		r.becomes("warning")
	}
}

// The hub starts again for the same stuck part of its own three times in againAfter at most: each part takes its limit before it
// counts as stuck, so a count by the minute has no end.
func TestTheHubStartsAgainForAStuckPartThreeTimes(t *testing.T) {
	now := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	slow := stuck{part: "vc/read@a", why: "it is stuck"}
	var env []string
	starts := 0
	for at := time.Duration(0); at < againAfter; at += time.Minute {
		next, ok := StuckEnv(env, slow, now.Add(at))
		if ok {
			env, starts = next, starts+1
		}
	}
	if starts != maxFaults {
		t.Errorf("%d starts in %s; want %d", starts, againAfter, maxFaults)
	}
	if _, ok := StuckEnv(env, slow, now.Add(againAfter+time.Minute)); !ok {
		t.Error("no start once the first is over")
	}
}

// The starts for slow reads of Git and those after crashes do not use up the starts of a guard that hangs: without it each tool
// call passes with no check. Nor do those for a stuck part use up the starts after a crash.
func TestEachStuckPartHasItsOwnStarts(t *testing.T) {
	now := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	var env []string
	for i := range maxFaults {
		at, ok, crashed := now.Add(time.Duration(i)*time.Second), false, false
		if env, ok = StuckEnv(env, stuck{part: "vc/read@a", why: "slow"}, at); ok {
			env, crashed = AgainEnv(env, "it crashed", at)
		}
		if !ok || !crashed {
			t.Fatalf("round %d: started for the stuck part %v, after the crash %v; want both", i+1, ok, crashed)
		}
	}
	guard := stuck{part: "guard/check@a", why: "the guard is stuck"}
	next, ok := StuckEnv(env, guard, now.Add(5*time.Second))
	if !ok || !slices.Contains(next, WhyEnv+"="+guard.Error()) {
		t.Errorf("the first hang of the guard: a start %v with %v; want one that says why", ok, next)
	}
	if _, ok := StuckEnv(env, stuck{part: "vc/read@a"}, now.Add(5*time.Second)); ok {
		t.Error("a fourth start for the slow part")
	}
}

// The guard begins no long work, so its hang heals within a minute each time: its starts are counted by the minute, those of a part whose work can
// be long by the hour.
func TestTheGuardGetsItsNewStartWithinAMinute(t *testing.T) {
	names, err := embedded(t).Checker.Names()
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]time.Duration{"guard/check": faultWindow, "checks/run": againAfter, "vc/read": againAfter} {
		if got := againWithin(names[name]); got != want {
			t.Errorf("%s: the starts of %s count; want %s", name, got, want)
		}
	}
	now := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	guard := stuck{part: "guard/check@a", why: "it is stuck", again: faultWindow}
	var env []string
	for at := time.Duration(0); at < againAfter; at += stuckAfter(names["guard/check"]) + time.Second { // it hangs in each hub until it counts, and a start
		next, ok := StuckEnv(env, guard, now.Add(at))
		if env = next; !ok {
			t.Fatalf("after %s: no new start of a guard that hangs at each call, so each call is refused", at)
		}
	}
	env = nil
	for at := time.Duration(0); at < againAfter; at += 4 * time.Second { // it counts as stuck much earlier
		if next, ok := StuckEnv(env, guard, now.Add(at)); ok {
			env = next
		} else if _, ok := StuckEnv(env, guard, now.Add(at+faultWindow)); !ok {
			t.Fatalf("after %s: no new start of the guard within a minute", at)
		}
	}
	ph := newMachineRig(t).ph
	if first, second := ph.mayEnd("guard/check@a", faultWindow), ph.mayEnd("guard/check@a", faultWindow); first != 0 || second > faultWindow {
		t.Errorf("in the module host it waits %s, then %s; want nothing, then a minute at most", first, second)
	}
}
