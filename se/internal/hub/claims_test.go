package hub

import (
	"encoding/json"
	"os"
	"sync"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/msg"
)

// claimsMachine gives connections to one hub: dial(ws) is a new connection in the account of workspace ws.
type claimsMachine struct {
	dial    func(t *testing.T, ws string) Conn
	restart func(t *testing.T) // stops the hub and starts a new one
}

// The claims suite (HUB1.7), on the fake machine and the static router always, on the real machine with SE_REAL=1.
func claimsSuite(t *testing.T, newMachine func(t *testing.T) claimsMachine) {
	const res = "module:log:1.2.0"
	count := func(t *testing.T, c *Claims, want int) {
		t.Helper()
		if n, err := c.Count(res); err != nil || n != want {
			t.Fatalf("Count: %d %v; want %d", n, err, want)
		}
	}
	t.Run("C-T1 a killed claimer frees its claim", func(t *testing.T) {
		x := newMachine(t)
		a, b := x.dial(t, "ws-one"), x.dial(t, "ws-one")
		ca, cb := NewClaims(a, "log", 0), NewClaims(b, "log", 0)
		mustClaim(t, ca, res, 1)
		mustClaim(t, cb, res, 2)
		a.Close() // as a killed process: its connection ends
		if err := waitFor(func() bool { n, _ := cb.Count(res); return n == 1 }); err != nil {
			n, _ := cb.Count(res)
			t.Fatalf("after A's end the count is %d; want 1", n)
		}
		if n, err := cb.Release(res); err != nil || n != 0 {
			t.Fatalf("Release: %d %v; want 0, free", n, err)
		}
	})
	t.Run("C-T2 a claim never refuses", func(t *testing.T) {
		x := newMachine(t)
		for i := 1; i <= 3; i++ {
			mustClaim(t, NewClaims(x.dial(t, "ws-one"), "log", 0), res, i)
		}
	})
	t.Run("C-T3 a claim is idempotent for its holder", func(t *testing.T) {
		x := newMachine(t)
		c := NewClaims(x.dial(t, "ws-one"), "log", 0)
		mustClaim(t, c, res, 1)
		mustClaim(t, c, res, 1)
		count(t, c, 1)
	})
	t.Run("C-T4 two workspaces count together", func(t *testing.T) {
		x := newMachine(t)
		mustClaim(t, NewClaims(x.dial(t, "ws-one"), "log", 0), res, 1)
		two := NewClaims(x.dial(t, "ws-two"), "log", 0)
		mustClaim(t, two, res, 2)
		count(t, two, 2)
	})
	t.Run("C-T7 a client cannot claim for another", func(t *testing.T) {
		x := newMachine(t)
		a, b := x.dial(t, "ws-one"), x.dial(t, "ws-one")
		mustClaim(t, NewClaims(a, "log", 0), res, 1)
		// b sends a forged ask that names a's instance; the holder is still b's connection
		data, err := b.Request(claimSubject, mustJSON(claimAsk{Resource: res, By: "log"}), time.Second)
		if err != nil {
			t.Fatal(err)
		}
		var r msg.Reply
		_ = json.Unmarshal(data, &r)
		a.Close()
		cb := NewClaims(b, "other", 0)
		if err := waitFor(func() bool { n, _ := cb.Count(res); return n == 1 }); err != nil {
			n, _ := cb.Count(res)
			t.Fatalf("after a's end the count is %d; want 1, b's own claim", n)
		}
	})
	t.Run("C-T8 a watcher sees a resource go free", func(t *testing.T) {
		x := newMachine(t)
		a := NewClaims(x.dial(t, "ws-one"), "log", 0)
		w := NewClaims(x.dial(t, "ws-two"), "hub", 0)
		var mu sync.Mutex
		var seen []int
		stop, err := w.Watch(res, func(n int) { mu.Lock(); seen = append(seen, n); mu.Unlock() })
		if err != nil {
			t.Fatal(err)
		}
		defer stop()
		mustClaim(t, a, res, 1)
		if _, err := a.Release(res); err != nil {
			t.Fatal(err)
		}
		if err := waitFor(func() bool { mu.Lock(); defer mu.Unlock(); return len(seen) == 2 }); err != nil {
			t.Fatalf("the watcher saw %v; want [1 0]", seen)
		}
		if seen[0] != 1 || seen[1] != 0 {
			t.Fatalf("the watcher saw %v; want [1 0]", seen)
		}
	})
	t.Run("C-T6 a hub stop frees every claim", func(t *testing.T) {
		x := newMachine(t)
		if x.restart == nil {
			t.Skip("the static router has no hub to stop")
		}
		mustClaim(t, NewClaims(x.dial(t, "ws-one"), "log", 0), res, 1)
		x.restart(t)
		count(t, NewClaims(x.dial(t, "ws-one"), "log", 0), 0)
	})
}

// mustClaim claims res and checks the count after it.
func mustClaim(t *testing.T, c *Claims, res string, want int) {
	t.Helper()
	if n, err := c.Claim(res); err != nil || n != want {
		t.Fatalf("Claim: %d %v; want %d", n, err, want)
	}
}

// follower is a connection that tells its client of each new hub, as Real with Follow does.
type follower struct {
	Conn
	tell *func()
}

func (f follower) onReconnect(fn func()) { *f.tell = fn }

// C10: after a restart of the hub, a client claims again what it holds, and not what it released. A lost claim would let
// a module be stopped while it is in use; a claim too many would keep an old one for ever.
func TestClaimsAgainAfterANewHub(t *testing.T) {
	old, next := NewStatic(clock.Real{}), NewStatic(clock.Real{})
	var tell func()
	at := &struct{ Conn }{old.Conn()}
	c := NewClaims(follower{at, &tell}, "log", 0)
	mustClaim(t, c, "module:kept", 1)
	mustClaim(t, c, "module:left", 1)
	if _, err := c.Release("module:left"); err != nil {
		t.Fatal(err)
	}
	at.Conn = next.Conn()
	tell()
	w := NewClaims(next.Conn(), "hub", 0)
	for res, want := range map[string]int{"module:kept": 1, "module:left": 0} {
		if n, err := w.Count(res); err != nil || n != want {
			t.Errorf("%s on the new hub: %d %v; want %d", res, n, err, want)
		}
	}
}

func TestClaimsFake(t *testing.T) {
	claimsSuite(t, func(t *testing.T) claimsMachine {
		f := NewFake(clock.NewFake(time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)))
		return claimsMachine{
			dial: func(t *testing.T, ws string) Conn {
				c, _, err := Start(f, f.clock, ws)
				if err != nil {
					t.Fatal(err)
				}
				return c
			},
			restart: func(*testing.T) { f.Kill() },
		}
	})
}

func TestClaimsStatic(t *testing.T) {
	claimsSuite(t, func(t *testing.T) claimsMachine {
		r := NewStatic(clock.Real{})
		return claimsMachine{dial: func(*testing.T, string) Conn { return r.Conn() }}
	})
}

func TestClaimsReal(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	claimsSuite(t, func(t *testing.T) claimsMachine {
		x := realMachine(t)
		var conns []Conn
		t.Cleanup(func() {
			for _, c := range conns {
				c.Close()
			}
		})
		return claimsMachine{
			dial: func(t *testing.T, ws string) Conn {
				c, _, err := Start(x.m, x.c, ws)
				if err != nil {
					t.Fatal(err)
				}
				conns = append(conns, c)
				return c
			},
			restart: func(t *testing.T) { restartReal(t, x) },
		}
	})
}

// restartReal kills the real hub and waits until a new one could start: the standing file names a dead process.
func restartReal(t *testing.T, x machine) {
	t.Helper()
	x.kill()
	if err := waitFor(func() bool {
		st, err := x.m.Standing()
		if err != nil {
			return true
		}
		c, derr := x.m.Dial(st.URL, st.Admin)
		if derr == nil {
			c.Close()
		}
		return derr != nil
	}); err != nil {
		t.Fatal("the killed hub still answers")
	}
}

// C-T5 (card): a client with Follow follows a restarted hub to its new port, and its claims count again (C10).
func TestRealClientFollowsARestartedHub(t *testing.T) {
	x := realMachine(t)
	r := x.m.(Real)
	r.Follow = true
	conn, _, err := Start(r, x.c, "ws-one")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	c := NewClaims(conn, "log", 0)
	mustClaim(t, c, "module:log:1.2.0", 1)
	first, _ := r.Standing()
	restartReal(t, x)
	other, _, err := Start(Real{Dir: r.Dir, Exe: r.Exe, Env: r.Env, Doors: r.Doors}, x.c, "ws-two") // a new hub on a new port
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if second, _ := r.Standing(); second.URL == first.URL {
		t.Fatalf("the new hub has the old address %s", first.URL)
	}
	o := NewClaims(other, "hub", 0)
	if err := waitFor(func() bool { n, _ := o.Count("module:log:1.2.0"); return n == 1 }); err != nil {
		n, _ := o.Count("module:log:1.2.0")
		t.Fatalf("on the new hub the count is %d; want 1: the client followed and claimed again", n)
	}
	if err := conn.Flush(); err != nil {
		t.Fatalf("the following client: %v", err)
	}
}
