package hub

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/io/localdoor"
	"se/internal/msg"
)

func localMachine(t *testing.T) (*Local, *clock.Fake) {
	c := clock.NewFake(time.Date(2026, 12, 13, 22, 0, 0, 0, time.UTC))
	return newLocal(t, c), c
}

func TestClaimHeldWaits(t *testing.T) {
	t.Run("a fresh claim of another caller: wait, then join its hub", func(t *testing.T) {
		f, c := localMachine(t)
		f.HoldClaim(c.Now())
		looks := 0
		f.Other = func(f *Local) { // the other caller's hub comes up after 5 looks
			if looks++; looks == 5 {
				f.Other = nil
				_ = f.Spawn()
				f.Release()
			}
		}
		conn, _, err := Start(f, c, "ws-one")
		if err != nil {
			t.Fatalf("Start: %v", err)
		}
		conn.Close()
		if f.Spawns() != 1 {
			t.Errorf("%d spawns: the waiting caller spawned too", f.Spawns())
		}
	})
	t.Run("a fresh claim that never ends: no spawn, a refusal", func(t *testing.T) {
		f, c := localMachine(t)
		f.HoldClaim(c.Now())
		f.Other = func(f *Local) { f.HoldClaim(c.Now()) } // the other caller keeps its claim fresh
		_, _, err := Start(f, c, "ws-one")
		var r *msg.Refusal
		if !errors.As(err, &r) {
			t.Fatalf("want a refusal, got %v", err)
		}
		if f.Spawns() != 0 {
			t.Errorf("%d spawns under another caller's claim", f.Spawns())
		}
	})
	t.Run("a stale claim is taken", func(t *testing.T) {
		f, c := localMachine(t)
		f.HoldClaim(c.Now().Add(-claimStale - time.Second))
		conn, _, err := Start(f, c, "ws-one")
		if err != nil {
			t.Fatalf("Start: %v", err)
		}
		conn.Close()
		if f.Spawns() != 1 {
			t.Errorf("%d spawns, want 1", f.Spawns())
		}
	})
}

// A hook gives up at its own time over all its calls, also when the hub takes longer. The hub that it started may still
// come: the claim stays, and the calls after it start no other one.
func TestAHookGivesUpAtItsOwnTime(t *testing.T) {
	f, c := localMachine(t)
	f.Silent = true
	begin := c.Now()
	until := begin.Add(localdoor.HookWait)
	for range 3 {
		var r *msg.Refusal
		if _, _, err := startAt(f, c, "ws-one", "", "", until); !errors.As(err, &r) || r.Remedy == "" {
			t.Fatalf("want a refusal, got %v", err)
		}
	}
	if waited := c.Now().Sub(begin); waited > localdoor.HookWait+10*time.Millisecond {
		t.Errorf("three calls of a hook waited %v, want %v", waited, localdoor.HookWait)
	}
	if ok, _ := f.Claim(); ok || f.Spawns() != 1 {
		t.Errorf("%d spawns, and the claim is free: %v; want one, and the claim kept for the hub that comes", f.Spawns(), ok)
	}
}

func TestStartGivesUp(t *testing.T) {
	f, c := localMachine(t)
	f.Silent = true
	start := c.Now()
	_, _, err := Start(f, c, "ws-one")
	var r *msg.Refusal
	if !errors.As(err, &r) || !strings.Contains(r.Cause, startWait.String()+": not found") || r.Remedy == "" {
		t.Fatalf("want a refusal that names the wait and what was missing, got %v", err)
	}
	if waited := c.Now().Sub(start); waited < startWait || waited > startWait+10*time.Millisecond {
		t.Errorf("waited %v, want %v", waited, startWait)
	}
	if f.Spawns() != 1 {
		t.Errorf("%d spawns, want 1", f.Spawns())
	}
	if ok, _ := f.Claim(); !ok {
		t.Error("the claim was not given back")
	}
}

func TestBook(t *testing.T) {
	k := book{}
	n := 0
	next := func() string { n++; return strings.Repeat(string(rune('a'+n)), 64) }
	ask := []byte(`{"workspace":"/home/u/proj"}`)
	tokenOf := func(reply []byte) string {
		var r msg.Reply
		if err := json.Unmarshal(reply, &r); err != nil || r.Refused != nil {
			t.Fatalf("reply %s: %v", reply, err)
		}
		s, _ := r.Answer.(string)
		return s
	}
	r1, changed := k.register(ask, next)
	if !changed || tokenOf(r1) == "" {
		t.Fatalf("first ask: %s, changed %v", r1, changed)
	}
	r2, changed := k.register(ask, next)
	if changed || tokenOf(r2) != tokenOf(r1) {
		t.Errorf("second ask: %s, changed %v; want the same token", r2, changed)
	}
	acc, ok := k.account(tokenOf(r1))
	if !ok || !strings.HasPrefix(acc, "ws-") || strings.ContainsAny(acc, "/ .") {
		t.Errorf("account %q, %v", acc, ok)
	}
	if _, ok := k.account(""); ok {
		t.Error("an empty token has an account")
	}
	if again := loadBook(k.bytes()); again["/home/u/proj"] != tokenOf(r1) {
		t.Errorf("the book did not survive a write and a read: %v", again)
	}
	for _, broken := range []string{"null", "{", ""} { // null leaves no map, and a write into none ended each hub that started
		if b, ok := loadBook([]byte(broken)).register([]byte(`{"workspace":"/w/a"}`), newToken); !ok || tokenOf(b) == "" {
			t.Errorf("the book %q takes no workspace: %s", broken, b)
		}
	}
	if len(loadBook([]byte("broken"))) != 0 {
		t.Error("a broken book is not empty")
	}
	for _, bad := range []string{`{}`, `not json`, `{"workspace":""}`} {
		r, changed := k.register([]byte(bad), next)
		var rep msg.Reply
		if json.Unmarshal(r, &rep) != nil || rep.Refused == nil || rep.Refused.Remedy == "" || changed {
			t.Errorf("ask %s: reply %s, changed %v; want a refusal", bad, r, changed)
		}
	}
}
