package hub

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nats-io/nats.go"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files/ondisk"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/msg"
)

// A machine for one case of the contract suite: the machine, its clock, and a kill of the hub that runs. A machine
// with the hub off (HUB1.3) has no Machine: its bus runs on the static router.
type machine struct {
	m      Machine
	c      sio.Clock
	kill   func()
	static *Static
}

// The contract suite of the hub door, run against the local machine always and against the real one when
// SE_REAL=1. Each case gets a new machine with no hub.
func suite(t *testing.T, newMachine func(t *testing.T) machine) {
	t.Run("first start spawns the hub", func(t *testing.T) {
		x := newMachine(t)
		conn, token, err := Start(x.m, x.c, "ws-one")
		if err != nil {
			t.Fatalf("Start: %v", err)
		}
		defer conn.Close()
		if len(token) != 64 {
			t.Errorf("token %q: want 32 bytes in hex", token)
		}
		if _, err := x.m.Standing(); err != nil {
			t.Errorf("no standing file after the start: %v", err)
		}
		if err := conn.Flush(); err != nil {
			t.Errorf("flush: %v", err)
		}
	})
	t.Run("a second se joins", func(t *testing.T) {
		x := newMachine(t)
		a, tokA, err := Start(x.m, x.c, "ws-one")
		if err != nil {
			t.Fatalf("first Start: %v", err)
		}
		defer a.Close()
		first, _ := x.m.Standing()
		b, tokB, err := Start(x.m, x.c, "ws-one")
		if err != nil {
			t.Fatalf("second Start: %v", err)
		}
		defer b.Close()
		if second, _ := x.m.Standing(); second != first {
			t.Errorf("the second se started a new hub: %+v, then %+v", first, second)
		}
		if tokA != tokB {
			t.Errorf("one workspace, two tokens: %q and %q", tokA, tokB)
		}
		exchange(t, a, b)
	})
	t.Run("a program without the workspace token is refused", func(t *testing.T) {
		x := newMachine(t)
		a, _, err := Start(x.m, x.c, "ws-one")
		if err != nil {
			t.Fatalf("Start: %v", err)
		}
		defer a.Close()
		for name, env := range map[string]map[string]string{
			"no token":      {},
			"unknown token": {TokenEnv: newToken()},
		} {
			conn, err := Join(x.m, x.c, env, time.Time{})
			if err == nil {
				conn.Close()
				t.Errorf("%s: joined", name)
				continue
			}
			var r *msg.Refusal
			if !errors.As(err, &r) || r.Cause == "" || r.Expectation == "" || r.Remedy == "" {
				t.Errorf("%s: want a refusal with cause, expectation and remedy, got %v", name, err)
			}
		}
	})
	t.Run("a child with the token joins", func(t *testing.T) {
		x := newMachine(t)
		a, token, err := Start(x.m, x.c, "ws-one")
		if err != nil {
			t.Fatalf("Start: %v", err)
		}
		defer a.Close()
		b, err := Join(x.m, x.c, map[string]string{TokenEnv: token}, time.Time{})
		if err != nil {
			t.Fatalf("Join: %v", err)
		}
		defer b.Close()
		exchange(t, a, b)
	})
	t.Run("only the hub answers a request, and only it hears one (HUB1.6 S1)", func(t *testing.T) {
		x := newMachine(t)
		b := ownBus(t, x, "ws-one", embedded(t), Options{})
		stop, err := portOf(t, b, "vc").Answer("ids/take", func(msg.Message) ([]msg.Message, error) { return line("REQ-7K3MQ") })
		if err != nil {
			t.Fatal(err)
		}
		defer stop()
		client, err := Open(x.m, x.c, "ws-one", embedded(t), Options{})
		if err != nil {
			t.Fatal(err)
		}
		defer client.Close()
		_, err = portOf(t, client, "vc").Answer("ids/take", func(msg.Message) ([]msg.Message, error) { return line("REQ-FALSE") })
		refusal(t, err, "the hub does not let this connection answer ids/take")
		spy, _, err := Start(x.m, x.c, "ws-one") // a client that goes around the bus
		if err != nil {
			t.Fatal(err)
		}
		defer spy.Close()
		var heard atomic.Int32
		for _, subject := range []string{"se.ws-one.ids.take", "se.>", ">"} {
			if _, err := spy.Subscribe(subject, func(b []byte) []byte {
				if bytes.Contains(b, []byte(`"type":"request"`)) { // it does hear the answers of its workspace
					heard.Add(1)
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
		}
		if err := spy.Flush(); err != nil {
			t.Fatal(err)
		}
		for range 5 {
			ms, err := portOf(t, client, "agent").Call("ids/take", takeID())
			if err != nil || ms[0].(*msg.Answer).Lines[0] != "REQ-7K3MQ" {
				t.Fatalf("an ask: %v %v; want the answer of the hub's module", ms, err)
			}
		}
		if err := spy.Flush(); err != nil {
			t.Fatal(err)
		}
		if n := heard.Load(); n != 0 {
			t.Errorf("a client heard %d requests", n)
		}
	})
	t.Run("workspaces do not see each other", func(t *testing.T) {
		x := newMachine(t)
		a, _, err := Start(x.m, x.c, "ws-one")
		if err != nil {
			t.Fatalf("Start one: %v", err)
		}
		defer a.Close()
		b, _, err := Start(x.m, x.c, "ws-two")
		if err != nil {
			t.Fatalf("Start two: %v", err)
		}
		defer b.Close()
		got := make(chan []byte, 1)
		stop, err := b.Subscribe("echo", func(d []byte) []byte { got <- d; return d })
		if err != nil {
			t.Fatal(err)
		}
		defer stop()
		if err := b.Flush(); err != nil {
			t.Fatal(err)
		}
		if err := a.Publish("echo", []byte("x")); err != nil {
			t.Fatal(err)
		}
		if _, err := a.Request("echo", []byte("y"), 100*time.Millisecond); err == nil {
			t.Error("workspace two answered a request of workspace one")
		}
		select {
		case d := <-got:
			t.Errorf("workspace two got %q of workspace one", d)
		default:
		}
	})
	t.Run("the hub outlives its starter", func(t *testing.T) {
		x := newMachine(t)
		a, token, err := Start(x.m, x.c, "ws-one")
		if err != nil {
			t.Fatalf("Start: %v", err)
		}
		a.Close()
		b, err := Join(x.m, x.c, map[string]string{TokenEnv: token}, time.Time{})
		if err != nil {
			t.Fatalf("Join after the starter closed: %v", err)
		}
		defer b.Close()
		if err := b.Flush(); err != nil {
			t.Error(err)
		}
	})
	t.Run("a dead hub is replaced", func(t *testing.T) {
		x := newMachine(t)
		a, token, err := Start(x.m, x.c, "ws-one")
		if err != nil {
			t.Fatalf("Start: %v", err)
		}
		before, _ := x.m.Standing()
		x.kill()
		if err := waitFor(func() bool { return a.Flush() != nil }); err != nil {
			t.Fatalf("the connection to the killed hub still works: %v", err)
		}
		a.Close()
		b, err := Join(x.m, x.c, map[string]string{TokenEnv: token}, time.Time{})
		if err != nil {
			t.Fatalf("Join with the old token after the kill: %v", err)
		}
		defer b.Close()
		if after, _ := x.m.Standing(); after.URL == before.URL {
			t.Errorf("the hub at %s was not replaced", after.URL)
		}
		c, tok2, err := Start(x.m, x.c, "ws-one")
		if err != nil {
			t.Fatalf("Start on the new hub: %v", err)
		}
		defer c.Close()
		if tok2 != token {
			t.Errorf("the workspace got a new token after the restart: %q, was %q", tok2, token)
		}
		exchange(t, b, c)
	})
}

// exchange checks that a request of a reaches b's subscriber and that the answer comes back.
func exchange(t *testing.T, a, b Conn) {
	t.Helper()
	stop, err := b.Subscribe("echo", func(d []byte) []byte { return append([]byte("re: "), d...) })
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}
	defer stop()
	if err := b.Flush(); err != nil {
		t.Fatalf("flush: %v", err)
	}
	r, err := a.Request("echo", []byte("hello"), time.Second)
	if err != nil || string(r) != "re: hello" {
		t.Fatalf("request: %q, %v", r, err)
	}
}

// waitFor polls cond for up to 2 s of wall time. A fake answers at once.
func waitFor(cond func() bool) error {
	end := time.Now().Add(2 * time.Second)
	for !cond() {
		if time.Now().After(end) {
			return errors.New("timed out")
		}
		time.Sleep(time.Millisecond)
	}
	return nil
}

// ownBus gives a bus of workspace ws as the parts of the daemon of x have it, and closes it at the end.
func ownBus(t *testing.T, x machine, ws string, k Contracts, o Options) *Bus {
	t.Helper()
	open := func() (*Bus, error) {
		if x.static != nil {
			return OpenStatic(x.static, x.c, ws, k, o)
		}
		if m, ok := x.m.(*Local); ok {
			return m.Own(x.c, ws, k, o)
		}
		client, _, err := Start(x.m, x.c, ws) // the hub makes the account at the register
		if err != nil {
			return nil, err
		}
		client.Close()
		st, err := x.m.Standing()
		if err != nil {
			return nil, err
		}
		nc, err := nats.Connect(st.URL, nats.UserInfo(hubUser+accountOf(ws), st.Admin), nats.Name(hubUser))
		if err != nil {
			return nil, err
		}
		return NewBus(natsConn{nc: nc, services: &services{}}, x.c, ws, k, o)
	}
	b, err := open()
	if err != nil {
		t.Fatalf("the hub's own bus of %s: %v", ws, err)
	}
	t.Cleanup(b.Close)
	return b
}

func TestLocal(t *testing.T) {
	suite(t, func(t *testing.T) machine {
		f := newLocal(t, clock.NewFake(time.Date(2026, 12, 13, 22, 0, 0, 0, time.UTC)))
		return machine{m: f, c: f.Clock, kill: f.Kill}
	})
}

// daemonEnv makes the test binary run as the hub daemon (TestMain), so the real suite needs no se binary.
const daemonEnv = "SE_HUB_TEST_DAEMON"

// idleEnv sets the daemon's idle time in the real suite.
const idleEnv = "SE_HUB_TEST_IDLE"

func TestMain(m *testing.M) {
	if os.Getenv(daemonEnv) == "1" {
		idle := 30 * time.Minute
		if d, err := time.ParseDuration(os.Getenv(idleEnv)); err == nil {
			idle = d
		}
		if err := Serve(os.Getenv(DirEnv), idle, nil, realDoors(), os.Getenv(RecordEnv)); err != nil {
			fmt.Fprintln(os.Stderr, err)
			if HubRuns(err) { // as se's main does
				os.Exit(ExitHubRuns)
			}
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// realDoors are the real doors of the hub, as se's main builds them.
func realDoors() Doors {
	return Doors{Files: ondisk.Private, Process: programs.Process{}, Clock: clock.Real{},
		Lock: osdoor.Real{}.TryLock, Procs: programs.Modules{}}
}

// realMachine is a real machine with its own runtime folder; the daemon is this test binary.
func realMachine(t *testing.T, extra ...string) machine {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	dir := filepath.Join(t.TempDir(), "run")
	env := append(os.Environ(), daemonEnv+"=1", DirEnv+"="+dir)
	r := Real{Dir: dir, Exe: os.Args[0], Env: append(env, extra...), Doors: realDoors()}
	kill := func() {
		if st, err := r.Standing(); err == nil {
			if p, err := os.FindProcess(st.Pid); err == nil {
				_ = p.Kill()
			}
		}
	}
	t.Cleanup(kill)
	return machine{m: r, c: clock.Real{}, kill: kill}
}

func TestReal(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	suite(t, func(t *testing.T) machine { return realMachine(t) })
}

// pidOf reads the pid of the standing file.
func pidOf(t *testing.T, m Machine) string {
	st, err := m.Standing()
	if err != nil {
		t.Fatal(err)
	}
	return strconv.Itoa(st.Pid)
}
