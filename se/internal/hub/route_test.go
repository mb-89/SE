package hub

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/module"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/resolve"
)

// openBus gives a bus of workspace "ws-one" on a new machine, with the embedded wiring, as a command has it: it reads,
// writes and asks. It closes the bus at the end. With the hub off a command has the static router's own bus.
func openBus(t *testing.T, newMachine func(t *testing.T) machine, o Options) (*Bus, machine) {
	t.Helper()
	x := newMachine(t)
	var b *Bus
	var err error
	if x.static != nil {
		b, err = OpenStatic(x.static, x.c, "ws-one", embedded(t), o)
	} else {
		b, err = Open(x.m, x.c, "ws-one", embedded(t), o)
	}
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(b.Close)
	return b, x
}

// openOwn is openBus for a case that answers requests: the bus as the parts of the daemon have it (M10 of HUB1.6).
func openOwn(t *testing.T, newMachine func(t *testing.T) machine, o Options) (*Bus, machine) {
	t.Helper()
	x := newMachine(t)
	return ownBus(t, x, "ws-one", embedded(t), o), x
}

// portOf gives the port of instance, or fails the test.
func portOf(t *testing.T, b *Bus, instance string) sio.HubPort {
	t.Helper()
	p, err := b.Port(instance)
	if err != nil {
		t.Fatalf("Port(%s): %v", instance, err)
	}
	return p
}

// one gives the first message of a fixture.
func one(t *testing.T, fixture string) msg.Message { return kit.Load(t, fixture)[0] }

// refusal checks that err is a *msg.Refusal in the Q5 form whose words hold each of want.
func refusal(t *testing.T, err error, want ...string) *msg.Refusal {
	t.Helper()
	var r *msg.Refusal
	if !errors.As(err, &r) {
		t.Fatalf("want a *msg.Refusal, got %T %v", err, err)
	}
	if r.Cause == "" || r.Expectation == "" || r.Remedy == "" {
		t.Errorf("a refusal without cause, expectation or remedy: %+v", r)
	}
	for _, w := range want {
		if !strings.Contains(r.Error(), w) {
			t.Errorf("the refusal %q does not name %q", r.Error(), w)
		}
	}
	return r
}

// silent is the connection of a stopped process: the hub delivers to it, and nothing comes back.
type silent struct{ Conn }

func (s silent) AddService(e Endpoint, _ func([]byte) []byte) (func(), error) {
	return s.Conn.AddService(e, func([]byte) []byte { return nil })
}

// The bus suite, run on the fake machine always and on the real one when SE_REAL=1.
func busSuite(t *testing.T, newMachine func(t *testing.T) machine) {
	// T4 of MOD1.4 (the card): a reader of findings/* gets each writer present; a watch sees each member's write.
	t.Run("a reader of a family gets each writer present", func(t *testing.T) {
		b, _ := openBus(t, newMachine, Options{})
		agent := portOf(t, b, "agent")
		var mu sync.Mutex
		var seen []int
		stop, err := agent.Watch("findings/*", func(v sio.Value) {
			mu.Lock()
			defer mu.Unlock()
			seen = append(seen, v.Counts["info"]+v.Counts["warning"]+v.Counts["error"]+v.Counts["critical"])
		})
		if err != nil {
			t.Fatalf("Watch: %v", err)
		}
		defer stop()
		write := func(inst, fixture string) {
			t.Helper()
			if err := portOf(t, b, inst).Write("findings/"+inst, one(t, fixture)); err != nil {
				t.Fatalf("%s writes findings/%s: %v", inst, inst, err)
			}
		}
		write("checks", "finding/a-link-that-names-no-item.yaml")
		write("items", "finding/bad-yaml-in-f12.yaml")
		v, err := agent.Read("findings/*")
		if err != nil || !v.Provided || v.Unknown || len(v.Messages) != 2 {
			t.Fatalf("findings/* after two writers: %+v %v; want both, provided", v, err)
		}
		write("process", "finding/an-output-of-step-6.3-is-missing.yaml")
		if v, err = agent.Read("findings/*"); err != nil || len(v.Messages) != 3 {
			t.Errorf("findings/* after a third writer: %d messages %v; want 3", len(v.Messages), err)
		}
		if err := waitFor(func() bool { mu.Lock(); defer mu.Unlock(); return len(seen) > 0 && seen[len(seen)-1] == 3 }); err != nil {
			mu.Lock()
			t.Errorf("the watch of findings/* saw %v; want the last with 3", seen)
			mu.Unlock()
		}
		if err := portOf(t, b, "checks").Write("findings/*", one(t, "finding/i2-w1.yaml")); err == nil {
			t.Error("a writer wrote the family; want a refusal")
		}
		if v, err := portOf(t, b, "agent").Read("findings/checks"); err != nil || len(v.Messages) != 1 {
			t.Errorf("a reader of the family reads one member: %+v %v", v, err)
		}
		if _, err := portOf(t, b, "log").Read("findings/checks"); err == nil {
			t.Error("log, no reader of the family, read a member; want a refusal")
		}
	})
	t.Run("a value reads its default before the first write", func(t *testing.T) {
		loaded := ""
		b, _ := openBus(t, newMachine, Options{Fixtures: func(p string) ([]msg.Message, error) {
			loaded = p
			return []msg.Message{one(t, "settings/a-session-setting.yaml")}, nil
		}})
		agent := portOf(t, b, "agent")
		v, err := agent.Read("work/state") // a literal default
		if err != nil {
			t.Fatalf("Read: %v", err)
		}
		if v.Provided || len(v.Messages) != 1 || v.Unknown {
			t.Fatalf("work/state before a write: %+v; want its default, not provided", v)
		}
		if s, ok := v.Messages[0].(*msg.State); !ok || s.Kind != "status" || s.Values["Q"] != "?" {
			t.Errorf("work/state default: %#v", v.Messages[0])
		}
		if v, err = agent.Read("findings/*"); err != nil || v.Provided || !v.Unknown || len(v.Messages) != 0 {
			t.Errorf("findings/* before a write: %+v %v; want unknown, not provided", v, err)
		}
		if v, err = portOf(t, b, "work").Read("items/changed"); err != nil || v.Provided || v.Unknown || len(v.Messages) != 0 {
			t.Errorf("items/changed before a write: %+v %v; want empty, not provided", v, err)
		}
		v, err = agent.Read("settings/effective")
		if err != nil || v.Provided || v.Fixture != "settings/all-defaults-from-manifests.yaml" || len(v.Messages) != 1 {
			t.Errorf("settings/effective before a write: %+v %v; want its fixture, not provided", v, err)
		}
		if loaded != "settings/all-defaults-from-manifests.yaml" {
			t.Errorf("the fixture loaded: %q", loaded)
		}
	})
	t.Run("a reader reads the last write", func(t *testing.T) {
		b, _ := openBus(t, newMachine, Options{})
		work, agent := portOf(t, b, "work"), portOf(t, b, "agent")
		if err := work.Write("work/state", one(t, "state/se-status.yaml")); err != nil {
			t.Fatalf("Write: %v", err)
		}
		second := one(t, "state/se-status.yaml").(*msg.State)
		second.Values["W"] = 2
		if err := work.Write("work/state", second); err != nil {
			t.Fatalf("second Write: %v", err)
		}
		v, err := agent.Read("work/state")
		if err != nil {
			t.Fatalf("Read: %v", err)
		}
		if !v.Provided || len(v.Messages) != 1 {
			t.Fatalf("after a write: %+v", v)
		}
		if s := v.Messages[0].(*msg.State); s.Values["W"] != float64(2) || s.Source != "work" || s.At == "" {
			t.Errorf("the value read: %#v", s)
		}
		f := kit.Load(t, "note/two-open-notes.yaml") // a set value: two members
		if err := portOf(t, b, "learn").Write("notes/open", f...); err != nil {
			t.Fatalf("Write a set: %v", err)
		}
		if v, err := agent.Read("notes/open"); err != nil || len(v.Messages) != 2 || !v.Provided {
			t.Errorf("a set of two: %+v %v", v, err)
		}
	})
	t.Run("a watcher gets each write", func(t *testing.T) {
		b, _ := openBus(t, newMachine, Options{})
		var mu sync.Mutex
		var got []sio.Value
		stop, err := portOf(t, b, "pages").Watch("work/state", func(v sio.Value) {
			mu.Lock()
			defer mu.Unlock()
			got = append(got, v)
		})
		if err != nil {
			t.Fatalf("Watch: %v", err)
		}
		defer stop()
		work := portOf(t, b, "work")
		for i := range 2 {
			s := one(t, "state/se-status.yaml").(*msg.State)
			s.Values["W"] = i
			if err := work.Write("work/state", s); err != nil {
				t.Fatal(err)
			}
		}
		if err := waitFor(func() bool { mu.Lock(); defer mu.Unlock(); return len(got) == 2 }); err != nil {
			t.Fatalf("the watcher got %d writes, want 2", len(got))
		}
		mu.Lock()
		defer mu.Unlock()
		if !got[0].Provided || len(got[0].Messages) != 1 || got[0].Name != "work/state" {
			t.Errorf("the watched value: %+v", got[0])
		}
	})
	t.Run("a request reaches its one responder", func(t *testing.T) {
		b, _ := openOwn(t, newMachine, Options{})
		var mu sync.Mutex
		calls := 0
		stop, err := portOf(t, b, "process").Answer("guard/check", func(ask msg.Message) ([]msg.Message, error) {
			mu.Lock()
			calls++
			mu.Unlock()
			if a := ask.(*msg.Action); a.Tool != "git" || a.Source != "agent" {
				t.Errorf("the ask the responder got: %#v", a)
			}
			return kit.Load(t, "verdict/a-force-push-refused.yaml"), nil
		})
		if err != nil {
			t.Fatalf("Answer: %v", err)
		}
		defer stop()
		if _, err := portOf(t, b, "checks").Answer("guard/check", func(msg.Message) ([]msg.Message, error) {
			t.Error("a second responder was asked")
			return nil, nil
		}); err == nil {
			t.Error("a second instance answers guard/check")
		} else {
			refusal(t, err, "guard/check", "process")
		}
		answer, err := portOf(t, b, "agent").Call("guard/check", one(t, "action/a-force-push-by-the-agent.yaml"))
		if err != nil {
			t.Fatalf("Call: %v", err)
		}
		if len(answer) != 1 {
			t.Fatalf("the answer: %d messages, want 1", len(answer))
		}
		if v, ok := answer[0].(*msg.Verdict); !ok || v.Allow || v.Guard != "guard.force-push" || v.Source != "process" {
			t.Errorf("the answer: %#v", answer[0])
		}
		mu.Lock()
		defer mu.Unlock()
		if calls != 1 {
			t.Errorf("the responder ran %d times, want 1", calls)
		}
	})
	t.Run("a request goes to the caller's own responder", func(t *testing.T) {
		wait := Options{Wait: 300 * time.Millisecond}
		stopped, x := openOwn(t, newMachine, wait) // its process is stopped: it is connected and answers nothing
		stopped.conn = silent{stopped.conn}
		again := func() *Bus { return ownBus(t, x, "ws-one", embedded(t), wait) }
		chat, shell := again(), again()
		for who, b := range map[string]*Bus{"stopped": stopped, "chat": chat, "shell": shell} {
			if _, err := portOf(t, b, "pages").Answer("pages/open", func(msg.Message) ([]msg.Message, error) {
				return []msg.Message{&msg.Answer{Link: who}}, nil
			}); err != nil {
				t.Fatal(err)
			}
			if err := b.conn.Flush(); err != nil {
				t.Fatal(err)
			}
		}
		for range 8 {
			for who, b := range map[string]*Bus{"chat": chat, "shell": shell} {
				ms, err := portOf(t, b, "agent").Call("pages/open", &msg.Request{Kind: "pages/open", Args: map[string]any{}, Actor: "agent"})
				if err != nil {
					t.Fatalf("the call of the %s: %v", who, err)
				}
				if got := ms[0].(*msg.Answer).Link; got != who {
					t.Fatalf("the call of the %s: the %s answered", who, got)
				}
			}
		}
	})
	t.Run("a call with no responder is refused", func(t *testing.T) {
		b, _ := openBus(t, newMachine, Options{Wait: 200 * time.Millisecond})
		_, err := portOf(t, b, "agent").Call("guard/check", one(t, "action/a-force-push-by-the-agent.yaml"))
		refusal(t, err, "guard/check", "process")
	})
	t.Run("a responder's refusal reaches the caller", func(t *testing.T) {
		b, _ := openOwn(t, newMachine, Options{})
		stop, err := portOf(t, b, "process").Answer("guard/check", func(ask msg.Message) ([]msg.Message, error) {
			if ask.(*msg.Action).Tool == "rm" {
				return nil, errors.New("disk full")
			}
			return nil, msg.Refuse(nil, "no proof", "a proof", "ask the person")
		})
		if err != nil {
			t.Fatal(err)
		}
		defer stop()
		agent := portOf(t, b, "agent")
		_, err = agent.Call("guard/check", one(t, "action/a-force-push-by-the-agent.yaml"))
		if r := refusal(t, err); r.Cause != "no proof" || r.Remedy != "ask the person" {
			t.Errorf("the refusal changed on its way: %+v", r)
		}
		ask := one(t, "action/a-force-push-by-the-agent.yaml").(*msg.Action)
		ask.Tool = "rm"
		_, err = agent.Call("guard/check", ask)
		refusal(t, err, "disk full")
	})
	t.Run("a newer ask is refused", func(t *testing.T) {
		b, _ := openOwn(t, newMachine, Options{})
		stop, err := portOf(t, b, "process").Answer("guard/check", func(msg.Message) ([]msg.Message, error) {
			t.Error("the responder got a newer ask")
			return kit.Load(t, "verdict/a-force-push-refused.yaml"), nil
		})
		if err != nil {
			t.Fatal(err)
		}
		defer stop()
		subject, _ := Subject("ws-one", "guard/check")
		raw, err := b.conn.Request(subject, kit.Newer(t, "action/a-force-push-by-the-agent.yaml"), time.Second)
		if err != nil {
			t.Fatalf("Request: %v", err)
		}
		if !strings.Contains(string(raw), `"refused"`) || !strings.Contains(string(raw), "update se") {
			t.Errorf("the reply to a newer ask: %s", raw)
		}
	})
	t.Run("each message is stamped", func(t *testing.T) {
		b, x := openBus(t, newMachine, Options{})
		if err := portOf(t, b, "work").Write("work/state", one(t, "state/se-status.yaml")); err != nil {
			t.Fatal(err)
		}
		v, err := portOf(t, b, "agent").Read("work/state")
		if err != nil {
			t.Fatal(err)
		}
		s := msg.StampOf(v.Messages[0])
		at, perr := time.Parse(time.RFC3339Nano, s.At)
		if s.Source != "work" || perr != nil || at.Sub(x.c.Now()).Abs() > 5*time.Second || !strings.HasSuffix(s.At, "Z") {
			t.Errorf("the stamp: %+v (%v), clock %v", s, perr, x.c.Now())
		}
		if err := portOf(t, b, "settings").Write("settings/effective", one(t, "settings/a-session-setting.yaml")); err != nil {
			t.Fatal(err)
		}
		v, err = portOf(t, b, "agent").Read("settings/effective")
		if err != nil {
			t.Fatal(err)
		}
		if st := v.Messages[0].(*msg.Settings); st.Source != "session" || st.At == "" {
			t.Errorf("a settings message keeps its origin in source and gets a time: %#v", st)
		}
	})
	t.Run("a log answer keeps the times of its lines", func(t *testing.T) {
		b, x := openOwn(t, newMachine, Options{})
		var asked *msg.Log
		stop, err := portOf(t, b, "log").Answer("log/append", func(m msg.Message) ([]msg.Message, error) {
			asked = m.(*msg.Log)
			return []msg.Message{&msg.Answer{}}, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		defer stop()
		line := &msg.Log{At: "2020-01-02T03:04:05.006Z", Source: "guard", Session: "s-41",
			Kind: "operation", Text: "push dev"}
		stopRead, err := portOf(t, b, "log").Answer("log/read", func(msg.Message) ([]msg.Message, error) {
			l := *line
			return []msg.Message{&l, &msg.Log{Session: "s-41", Kind: "note", Text: "no time"}}, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		defer stopRead()
		a, err := portOf(t, b, "learn").Call("log/read", one(t, "request/the-overrides-since-the-last-retro.yaml"))
		if err != nil || len(a) != 2 {
			t.Fatalf("log/read: %v %v", a, err)
		}
		if s := msg.StampOf(a[0]); s.At != line.At || s.Source != "guard" {
			t.Errorf("a log line in an answer: %+v; want its own time and source", s)
		}
		if s := msg.StampOf(a[1]); s.At == "" || s.Source != "log" {
			t.Errorf("a log line with no time in an answer: %+v; want the hub's stamp", s)
		}
		forged := *line
		if _, err := portOf(t, b, "learn").Call("log/append", &forged); err != nil {
			t.Fatal(err)
		}
		if asked == nil || asked.Source != "learn" || asked.At == line.At {
			t.Errorf("a log ask: %+v; want the hub's stamp, never the caller's (clock %v)", asked, x.c.Now())
		}
	})
	t.Run("Raw sends the bytes as they are", func(t *testing.T) {
		b, _ := openOwn(t, newMachine, Options{})
		var got msg.Message
		stop, err := portOf(t, b, "log").Answer("log/read", func(m msg.Message) ([]msg.Message, error) {
			got = m
			return nil, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		defer stop()
		raw, err := b.Raw("log/read", kit.Newer(t, "request/the-overrides-since-the-last-retro.yaml"))
		if err != nil || !strings.Contains(string(raw), `"refused"`) || got != nil {
			t.Errorf("Raw of a newer ask: %s %v; the responder got %v", raw, err, got)
		}
		if _, err := b.Raw("no/such", []byte("{}")); err == nil {
			t.Error("Raw on no standard name: no refusal")
		}
	})
	t.Run("the wrong type is refused", func(t *testing.T) {
		b, _ := openOwn(t, newMachine, Options{})
		refusal(t, portOf(t, b, "work").Write("work/state", one(t, "finding/a-link-that-names-no-item.yaml")), "work/state", "state")
		agent := portOf(t, b, "agent")
		_, err := agent.Call("guard/check", one(t, "state/se-status.yaml"))
		refusal(t, err, "guard/check", "action")
		stop, err := portOf(t, b, "process").Answer("guard/check", func(msg.Message) ([]msg.Message, error) {
			return kit.Load(t, "state/se-status.yaml"), nil
		})
		if err != nil {
			t.Fatal(err)
		}
		defer stop()
		_, err = agent.Call("guard/check", one(t, "action/a-force-push-by-the-agent.yaml"))
		refusal(t, err, "guard/check", "verdict")
	})
	t.Run("a port keeps to its wiring", func(t *testing.T) {
		b, _ := openBus(t, newMachine, Options{})
		agent := portOf(t, b, "agent")
		refusal(t, agent.Write("work/state", one(t, "state/se-status.yaml")), "work/state", "work")
		_, err := portOf(t, b, "clock").Read("work/state")
		refusal(t, err, "work/state")
		_, err = portOf(t, b, "clock").Call("guard/check", one(t, "action/a-force-push-by-the-agent.yaml"))
		refusal(t, err, "guard/check")
		_, err = agent.Read("no/such-name")
		refusal(t, err, "no/such-name")
		if _, err := b.Port("robot"); err == nil {
			t.Error("an instance the wiring does not load has a port")
		} else {
			refusal(t, err, "robot")
		}
	})
}

func TestBusFake(t *testing.T) {
	busSuite(t, func(t *testing.T) machine {
		f := NewFake(clock.NewFake(time.Date(2026, 12, 13, 22, 0, 0, 0, time.UTC)))
		return machine{m: f, c: f.clock, kill: f.Kill}
	})
}

func TestBusReal(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	busSuite(t, func(t *testing.T) machine { return realMachine(t) })
}

func TestSubject(t *testing.T) {
	for _, c := range []struct{ ws, name, want string }{
		{"w1", "findings/checks", "se.w1.findings.checks"},
		{"SE-1a2b3c4d", "cfg/set", "se.SE-1a2b3c4d.cfg.set"},
		{"w1", "work/send-back", "se.w1.work.send-back"},
	} {
		if got, err := Subject(c.ws, c.name); got != c.want || err != nil {
			t.Errorf("Subject(%q, %q) = %q, %v; want %q", c.ws, c.name, got, err, c.want)
		}
	}
	for _, c := range [][2]string{{"", "cfg/set"}, {"w.1", "cfg/set"}, {"w 1", "cfg/set"}, {"w1", "cfg"},
		{"w1", "cfg/*"}, {"w1", "a/b/c"}, {"w*", "cfg/set"}, {"w1", "cfg/s>t"}} {
		if got, err := Subject(c[0], c[1]); err == nil {
			t.Errorf("Subject(%q, %q) = %q; want an error", c[0], c[1], got)
		}
	}
}

func TestWorkspace(t *testing.T) {
	a, b := Workspace("/home/p/brake rig.v2"), Workspace("/srv/brake rig.v2")
	if a == b {
		t.Errorf("two projects of one folder name share the workspace %q", a)
	}
	if !strings.HasPrefix(a, "brake-rig-v2-") || len(a) != len("brake-rig-v2-")+8 {
		t.Errorf("Workspace = %q; want the folder name and 8 hex digits", a)
	}
	if a != Workspace("/home/p/brake rig.v2") {
		t.Error("the workspace of one folder changes")
	}
	if _, err := Subject(a, "cfg/set"); err != nil {
		t.Errorf("the workspace %q makes no subject: %v", a, err)
	}
	if w := Workspace("/"); w == "" || strings.ContainsAny(w, ". */>") {
		t.Errorf("the workspace of the root: %q", w)
	}
}

// T10 of MOD1.2: the wiring files are gone; the plan of the modules is the wiring.
func TestNoWiringFiles(t *testing.T) {
	for _, f := range []string{"contracts/ports.yaml", "contracts/wiring.yaml"} {
		if _, err := os.Stat(f); err == nil {
			t.Errorf("internal/hub/%s still exists; want the ports in each module's module.yaml", f)
		}
	}
	if embedded(t).Wiring == nil {
		t.Error("the embedded contracts have no wiring")
	}
}

// T4 of MOD1.4: a writer binds a member of one word; findings/x y is no member of findings/*, and a writer may
// not bind the family itself.
func TestOpenRefusesABadMember(t *testing.T) {
	for _, bad := range []string{"findings/x y", "findings/*"} {
		_, err := embedded(t).ForProject([]byte("components:\n  se:\n    connect:\n      checks.findings: \"" + bad + "\"\n"))
		var r *resolve.Refused
		if !errors.As(err, &r) || !strings.Contains(err.Error(), "checks.findings") {
			t.Errorf("a writer bound to %q: %v; want a *resolve.Refused that names checks.findings", bad, err)
		}
	}
}

// MOD1.2: a project whose wiring is refused gets no contracts, so no bus opens and no hub starts.
func TestOpenRefusesBadWiring(t *testing.T) {
	_, err := embedded(t).ForProject([]byte("components:\n  se:\n    connect:\n      process.guard: guard/nothing\n"))
	var r *resolve.Refused
	if !errors.As(err, &r) || r.Errors[0].ID != errid.ResolveNameUnknown {
		t.Fatalf("a port moved to an unknown name: %v; want a *resolve.Refused with %s", err, errid.ResolveNameUnknown)
	}
}

func TestLazyHub(t *testing.T) {
	f := NewFake(clock.NewFake(time.Date(2026, 12, 13, 22, 0, 0, 0, time.UTC)))
	opens := 0
	var bus *Bus
	l := NewLazy(func() (*Bus, error) {
		opens++
		var err error
		bus, err = Open(f, f.clock, "ws-one", embedded(t), Options{})
		return bus, err
	})
	if opens != 0 || f.Spawns() != 0 {
		t.Fatal("the lazy hub connected before its first port")
	}
	for _, inst := range []string{"agent", "work"} {
		if _, err := l.Port(inst); err != nil {
			t.Fatalf("Port(%s): %v", inst, err)
		}
	}
	if opens != 1 {
		t.Errorf("the lazy hub opened %d times, want 1", opens)
	}
	l.Close()
	if err := bus.conn.Flush(); err == nil {
		t.Error("Close left the connection open")
	}
	l.Close() // a second close does nothing
	if l2 := NewLazy(func() (*Bus, error) { return nil, errors.New("no hub") }); true {
		if _, err := l2.Port("agent"); err == nil {
			t.Error("a failed open gives a port")
		}
		l2.Close()
	}
}

func TestOpenSE(t *testing.T) {
	f := NewFake(clock.NewFake(time.Date(2026, 12, 13, 22, 0, 0, 0, time.UTC)))
	top := "/home/p/brake-rig"
	starter, err := OpenSE(f, f.clock, nil, top, embedded(t), Options{})
	if err != nil {
		t.Fatalf("OpenSE of se: %v", err)
	}
	defer starter.Close()
	if starter.Workspace() != Workspace(top) {
		t.Errorf("the workspace of se in %s: %q", top, starter.Workspace())
	}
	_, token, err := Start(f, f.clock, Workspace(top))
	if err != nil {
		t.Fatal(err)
	}
	env := map[string]string{TokenEnv: token, WorkspaceEnv: Workspace(top)}
	child, err := OpenSE(f, f.clock, env, "/tmp/worktree-of-wp-12", embedded(t), Options{})
	if err != nil {
		t.Fatalf("OpenSE of a child: %v", err)
	}
	defer child.Close()
	if child.Workspace() != Workspace(top) || f.Spawns() != 1 {
		t.Errorf("the child: workspace %q, %d spawns", child.Workspace(), f.Spawns())
	}
	if err := portOf(t, starter, "work").Write("work/state", one(t, "state/se-status.yaml")); err != nil {
		t.Fatal(err)
	}
	if v, err := portOf(t, child, "agent").Read("work/state"); err != nil || !v.Provided {
		t.Errorf("the child reads the starter's value: %+v %v", v, err)
	}
	_, err = OpenSE(f, f.clock, map[string]string{TokenEnv: "x" + token[1:], WorkspaceEnv: "a.b"}, top, embedded(t), Options{})
	refusal(t, err, WorkspaceEnv)
	_, err = OpenSE(f, f.clock, map[string]string{TokenEnv: newToken()}, top, embedded(t), Options{})
	refusal(t, err, TokenEnv)
}

// T13 of PR1: the bus gives a started program its token and workspace; a lazy hub gives none before its first port.
func TestBusChildEnv(t *testing.T) {
	f := NewFake(clock.NewFake(time.Date(2026, 12, 13, 22, 0, 0, 0, time.UTC)))
	top := "/home/p/brake-rig"
	b, err := Open(f, f.clock, Workspace(top), embedded(t), Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	env := b.ChildEnv()
	if env[TokenEnv] == "" || env[WorkspaceEnv] != Workspace(top) || len(env) != 2 {
		t.Fatalf("the starter's child env: %v", env)
	}
	child, err := OpenSE(f, f.clock, env, "/tmp/worktree-of-wp-12", embedded(t), Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer child.Close()
	if got := child.ChildEnv(); got[TokenEnv] != env[TokenEnv] || got[WorkspaceEnv] != env[WorkspaceEnv] {
		t.Errorf("a child passes on %v; want %v", got, env)
	}
	l := NewLazy(func() (*Bus, error) { return Open(f, f.clock, Workspace(top), embedded(t), Options{}) })
	defer l.Close()
	if got := l.ChildEnv(); got != nil {
		t.Errorf("a lazy hub before its first port: %v", got)
	}
	if _, err := l.Port("agent"); err != nil {
		t.Fatal(err)
	}
	if got := l.ChildEnv(); got[TokenEnv] != env[TokenEnv] {
		t.Errorf("a lazy hub after its first port: %v", got)
	}
}

// K-8 (MSG1.4): the bus checks each message it receives with the contracts: an answer and an ask that break a
// rule of their type are refused, with the rule's ID.
func TestReceiverRefusesABadMessage(t *testing.T) {
	f := NewFake(clock.NewFake(time.Date(2026, 12, 13, 22, 0, 0, 0, time.UTC)))
	b, _ := openOwn(t, func(t *testing.T) machine { return machine{m: f, c: f.clock, kill: f.Kill} }, Options{})
	stop, err := portOf(t, b, "process").Answer("guard/check", func(msg.Message) ([]msg.Message, error) {
		return []msg.Message{&msg.Verdict{Allow: false, Cause: "", Expectation: "e", Remedy: "r"}}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	_, err = portOf(t, b, "agent").Call("guard/check", one(t, "action/a-force-push-by-the-agent.yaml"))
	var r *msg.Refusal
	if !errors.As(err, &r) || r.ID != errid.MsgRuleText || !strings.Contains(r.Cause, `"cause"`) {
		t.Errorf("an answer with an empty cause: %v", err)
	}
	raw, err := b.Raw("guard/check", []byte(`{"type":"action","v":1,"actor":"agent","via":"hook","tool":"","args":[],"paths":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"refused"`) || !strings.Contains(string(raw), "hub-071") ||
		!strings.Contains(string(raw), `\"tool\"`) {
		t.Errorf("an ask with an empty tool: %s", raw)
	}
}

// spyConn records the subjects a bus sends requests and messages to.
type spyConn struct {
	Conn
	mu   sync.Mutex
	sent []string
}

func (s *spyConn) Request(subject string, data []byte, timeout time.Duration) ([]byte, error) {
	s.mu.Lock()
	s.sent = append(s.sent, subject)
	s.mu.Unlock()
	return s.Conn.Request(subject, data, timeout)
}

func (s *spyConn) Publish(subject string, data []byte) error {
	s.mu.Lock()
	s.sent = append(s.sent, subject)
	s.mu.Unlock()
	return s.Conn.Publish(subject, data)
}

func (s *spyConn) Services(kind string, got func([]byte)) (func(), error) {
	s.mu.Lock()
	s.sent = append(s.sent, "$SRV."+kind)
	s.mu.Unlock()
	return s.Conn.Services(kind, got)
}

// T8 of MOD1.2 (MOD1 D15): an answer and a call send no lookup of the service ($SRV.INFO) or of anything but the
// name's own subject. A responder of the caller's own process is asked with no message at all.
func TestNoLookup(t *testing.T) {
	c := embedded(t)
	spy := &spyConn{Conn: NewStatic(clock.NewFake(time.Date(2026, 12, 13, 22, 0, 0, 0, time.UTC))).Conn()}
	opens := func(conn Conn) *Bus {
		b, err := NewBus(conn, clock.NewFake(time.Date(2026, 12, 13, 22, 0, 0, 0, time.UTC)), "ws-one", c, Options{})
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	b := opens(spy)
	stop, err := portOf(t, b, "process").Answer("guard/check", func(msg.Message) ([]msg.Message, error) {
		return kit.Load(t, "verdict/a-force-push-refused.yaml"), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	router := spy.Conn.(*memConn).r
	router.mu.Lock()
	other := &spyConn{Conn: router.conn("")}
	router.mu.Unlock()
	for _, caller := range []*Bus{b, opens(other)} {
		if _, err := portOf(t, caller, "agent").Call("guard/check", one(t, "action/a-force-push-by-the-agent.yaml")); err != nil {
			t.Fatal(err)
		}
	}
	if len(spy.sent) != 0 {
		t.Errorf("the bus sent to %v; its own responder needs no message", spy.sent)
	}
	spy = other
	spy.mu.Lock()
	defer spy.mu.Unlock()
	want, _ := Subject("ws-one", "guard/check")
	if len(spy.sent) != 1 || spy.sent[0] != want {
		t.Errorf("the bus sent to %v; want only %s, once", spy.sent, want)
	}
}

// T3 of MOD1.10 (card): route.go holds no string literal that is a message type; the stamp rules of a type are
// in the catalog (keeps:).
func TestRouteNamesNoType(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "route.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if b, ok := n.(*ast.BasicLit); ok && b.Kind == token.STRING {
			if v, err := strconv.Unquote(b.Value); err == nil && msg.Version(v) > 0 {
				t.Errorf("%s: route.go names the message type %q", fset.Position(b.Pos()), v)
			}
		}
		return true
	})
}

// waitConn records how long each request may wait.
type waitConn struct {
	Conn
	waits map[string]time.Duration
}

func (c waitConn) Request(subject string, data []byte, timeout time.Duration) ([]byte, error) {
	c.waits[subject] = timeout
	return c.Conn.Request(subject, data, timeout)
}

// The wait that contracts.cue declares for a request holds on each way it takes: the module host asks the hub, and the
// hub asks a responder in the module host.
func TestTheModuleHostWaitsAsTheContractSays(t *testing.T) {
	b, _ := openOwn(t, func(t *testing.T) machine {
		f := NewFake(clock.NewFake(time.Date(2026, 12, 13, 22, 0, 0, 0, time.UTC)))
		return machine{m: f, c: f.clock, kill: f.Kill}
	}, Options{})
	waits := map[string]time.Duration{}
	hb, stop, err := forwarded("/work/test", keptBus{b}, func(c Conn) Conn { return waitConn{c, waits} }, []string{"learn", "agent"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	learn, _ := hb.Port("learn")
	stopAnswer, err := learn.Answer("retro/run", func(msg.Message) ([]msg.Message, error) {
		return []msg.Message{&msg.Answer{Text: "the report"}}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stopAnswer()
	agent, _ := hb.Port("agent")
	if _, err := agent.Call("retro/run", &msg.Request{Kind: "retro/run", Args: map[string]any{}, Actor: "person", Proof: "shell prompt"}); err != nil {
		t.Fatal(err)
	}
	asked := 0
	for subject, got := range waits {
		call, ask := subject == module.OpSubject(module.OpCall, Workspace("/work/test")), strings.HasPrefix(subject, module.AskSubject(""))
		if call || ask {
			asked++
			if got < 10*time.Minute {
				t.Errorf("%s waits %s; want the 10 minutes of retro/run", subject, got)
			}
		} else if got > module.HostWait {
			t.Errorf("%s waits %s; want at most %s: it is no call", subject, got, module.HostWait)
		}
	}
	if asked != 2 {
		t.Errorf("the request took %d of the 2 ways: %v", asked, waits)
	}
}

// A request that declares its own wait in contracts.cue is waited for that long; any other for the bus's wait.
func TestARequestDeclaresItsWait(t *testing.T) {
	names, err := embedded(t).Checker.Names()
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]time.Duration{"retro/run": 10 * time.Minute, "notes/add": 5 * time.Second} {
		if got := callWait(names[name], wait); got != want {
			t.Errorf("%s waits %s; want %s", name, got, want)
		}
	}
}
