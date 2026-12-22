package hub

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/io/localdoor"
	"se/internal/msg"
)

func fakeMachine() (*Fake, *clock.Fake) {
	c := clock.NewFake(time.Date(2026, 12, 13, 22, 0, 0, 0, time.UTC))
	return NewFake(c), c
}

func TestClaimHeldWaits(t *testing.T) {
	t.Run("a fresh claim of another caller: wait, then join its hub", func(t *testing.T) {
		f, c := fakeMachine()
		f.HoldClaim(c.Now())
		looks := 0
		f.Other = func(f *Fake) { // the other caller's hub comes up after 5 looks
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
		f, c := fakeMachine()
		f.HoldClaim(c.Now())
		f.Other = func(f *Fake) { f.HoldClaim(c.Now()) } // the other caller keeps its claim fresh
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
		f, c := fakeMachine()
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
	f, c := fakeMachine()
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
	f, c := fakeMachine()
	f.Silent = true
	start := c.Now()
	_, _, err := Start(f, c, "ws-one")
	var r *msg.Refusal
	if !errors.As(err, &r) || !strings.Contains(r.Cause, startWait.String()+": no standing file") || r.Remedy == "" {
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

func TestDir(t *testing.T) {
	cache := func() (string, error) { return "/home/u/.cache", nil }
	for _, c := range []struct {
		name, goos string
		env        map[string]string
		want       string
	}{
		{"set by SE_HUB_DIR", "linux", map[string]string{DirEnv: "/tmp/h", "XDG_RUNTIME_DIR": "/run/user/1"}, "/tmp/h"},
		{"Linux runtime folder", "linux", map[string]string{"XDG_RUNTIME_DIR": "/run/user/1"}, filepath.Join("/run/user/1", "se")},
		{"Linux without one", "linux", map[string]string{}, filepath.Join("/home/u/.cache", "se", "run")},
		{"Windows", "windows", map[string]string{"LOCALAPPDATA": `C:\Users\u\AppData\Local`}, filepath.Join(`C:\Users\u\AppData\Local`, "se")},
		{"LOCALAPPDATA off Windows counts for nothing", "linux", map[string]string{"LOCALAPPDATA": "/x"}, filepath.Join("/home/u/.cache", "se", "run")},
	} {
		if got := Dir(c.env, c.goos, cache, "/tmp"); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	if got := Dir(map[string]string{}, "linux", func() (string, error) { return "", errors.New("no home") }, "/tmp"); got != filepath.Join("/tmp", "se", "run") {
		t.Errorf("no cache folder: %q", got)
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
