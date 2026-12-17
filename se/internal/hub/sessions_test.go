package hub

import (
	"testing"
	"time"
)

// HUB1.11 S1: an open session keeps the hub up, its end lets it go idle; a session with no hook for sessionStale (a
// crash with no SessionEnd) is dropped, so it cannot keep the hub up for ever.
func TestOpenSessionsKeepTheHubUp(t *testing.T) {
	t0 := time.Date(2026, 12, 17, 20, 0, 0, 0, time.UTC)
	var s openSessions
	if s.any(t0) {
		t.Fatal("no session: any = true")
	}
	s.mark("s-1", true, t0)
	if !s.any(t0.Add(2 * time.Hour)) {
		t.Error("an open session two hours after its last hook: any = false; want the hub kept up")
	}
	s.mark("s-1", false, t0.Add(3*time.Hour))
	if s.any(t0.Add(3 * time.Hour)) {
		t.Error("after SessionEnd: any = true; want the hub free to go idle")
	}
	s.mark("s-2", true, t0)
	if s.any(t0.Add(sessionStale + time.Minute)) {
		t.Error("a session with no hook for longer than sessionStale: any = true; want it dropped")
	}
}

// HUB1.11 S2: the idle watch of the daemon stays put while a session is open, then counts from the session's end.
func TestIdleWaitsForTheOpenSession(t *testing.T) {
	t0 := time.Date(2026, 12, 17, 20, 0, 0, 0, time.UTC)
	w := idleWatch{idle: 30 * time.Minute, last: t0}
	var s openSessions
	s.mark("s-1", true, t0)
	at := t0.Add(45 * time.Minute)
	if w.hold(at, &s); w.done(at, nil) {
		t.Error("45 minutes with no hook, a session open: done; want the hub up")
	}
	s.mark("s-1", false, at)
	if w.hold(at.Add(10*time.Minute), &s); w.done(at.Add(10*time.Minute), nil) {
		t.Error("10 minutes after SessionEnd: done; want 30 idle minutes first")
	}
	if w.hold(at.Add(31*time.Minute), &s); !w.done(at.Add(31*time.Minute), nil) {
		t.Error("31 minutes after SessionEnd: not done; want the idle stop")
	}
}
