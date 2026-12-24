package hub

import (
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/module"
	"se/internal/msg"
)

// stuckRig is a module host with one part, whose daemon ends it when the part is stuck. Its clock is a fake one.
type stuckRig struct {
	*hostRig
	ph     *partHost
	starts int
	done   chan time.Time // the answers that a process gave
}

// newStuckRig gives a rig whose process number n answers ids/take once its channel ready(n) closes; nil: never.
func newStuckRig(t *testing.T, ready func(r *stuckRig, n int) <-chan time.Time) (r *stuckRig, serve func()) {
	t.Helper()
	r = &stuckRig{hostRig: newHostRig(t), ph: newMachineRig(t).ph, done: make(chan time.Time, 1000)}
	h := r.hostRig
	r.ph.hosted, r.ph.endHost = h.fwd.serves, func() { h.sup.End(module.HostName) }
	h.bus.o.Fault = r.ph.fault(Workspace(h.top))
	h.sup.c.Gone = func(string) { h.fwd.reset() }
	h.sup.c.Down = r.ph.down
	h.sup.c.Up = func(string) { r.ph.up() }
	return r, func() {
		r.starts++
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

// A part that is stuck in each process does not keep the hub at work: the process is started again once, and the finding stays
// critical and says that SE waits. A day later the hub tries it once more.
func TestTheRepeatsOfAStuckPartEnd(t *testing.T) {
	r, serve := newStuckRig(t, func(*stuckRig, int) <-chan time.Time { return nil })
	serve()
	if r.run(5*time.Minute, serve) || r.starts != 2 {
		t.Errorf("a part that never answers: the process was started %d times in 5 minutes; want 2", r.starts)
	}
	if f := r.told(); f.Severity != "critical" || !strings.Contains(f.Cause, "now waits for its end") || f.Remedy == "" {
		t.Errorf("the finding is %+v; want a critical one that says that SE waits", f)
	}
	id, now := "ids/take@"+Workspace(r.top), clock.Real{}.Now()
	if r.ph.mayEnd(id, now) || !r.ph.mayEnd("ids/take@other", now) || !r.ph.mayEnd(id, now.Add(againAfter+time.Minute)) {
		t.Error("the same part ends the process again before a day is over, or another part does not, or it never does again")
	}
}

// The hub starts again for a stuck part of its own three times a day at most: each part takes its limit before it counts as
// stuck, so a count by the minute has no end.
func TestTheHubStartsAgainForAStuckPartThreeTimesADay(t *testing.T) {
	now := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	var env []string
	starts := 0
	for at := time.Duration(0); at < 23*time.Hour; at += time.Minute {
		next, ok := StuckEnv(env, "it is stuck", now.Add(at))
		if ok {
			env, starts = next, starts+1
		}
	}
	if starts != maxFaults {
		t.Errorf("%d starts in a day; want %d", starts, maxFaults)
	}
	if _, ok := AgainEnv(env, "it crashed", now.Add(time.Hour)); !ok {
		t.Error("no start after a crash: the starts for a stuck part of an hour ago do not count there")
	}
	if _, ok := StuckEnv(env, "it is stuck", now.Add(25*time.Hour)); !ok {
		t.Error("no start a day later")
	}
}
