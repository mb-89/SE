package hub

import (
	"os"
	"slices"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/msg/kit"
)

// The service suite of HUB1.6: every responder is an endpoint of its element instance's micro service. It runs on
// the fake machine and the static router always, and on the real machine with SE_REAL=1.

// verdict answers guard/check with a verdict, and refuses an ask for the tool rm.
func verdict(t *testing.T) func(msg.Message) ([]msg.Message, error) {
	return func(ask msg.Message) ([]msg.Message, error) {
		if ask.(*msg.Action).Tool == "rm" {
			return nil, &msg.Refusal{Cause: "rm is not allowed", Expectation: "no rm", Remedy: "do not rm"}
		}
		return kit.Load(t, "verdict/a-force-push-refused.yaml"), nil
	}
}

// answer makes instance on b the responder of name, and stops it at the end.
func answer(t *testing.T, b *Bus, instance, name string) func() {
	t.Helper()
	stop, err := portOf(t, b, instance).Answer(name, verdict(t))
	if err != nil {
		t.Fatalf("Answer %s: %v", name, err)
	}
	t.Cleanup(stop)
	return stop
}

func serviceSuite(t *testing.T, newMachine func(t *testing.T) machine) {
	t.Run("S1 a second responder of one name in another process is refused", func(t *testing.T) {
		x := newMachine(t)
		first := openOn(t, x, "ws-one", Embedded())
		second := openOn(t, x, "ws-one", Embedded()) // another connection: another process
		answer(t, first, "process", "guard/check")
		if _, err := portOf(t, second, "process").Answer("guard/check", verdict(t)); err == nil {
			t.Fatal("a second process answers guard/check")
		} else {
			refusal(t, err, "guard/check", "answers it already")
		}
		if _, err := portOf(t, second, "agent").Call("guard/check", one(t, "action/a-force-push-by-the-agent.yaml")); err != nil {
			t.Errorf("the first responder no longer answers: %v", err)
		}
	})
	t.Run("S2 a second responder in one process is refused", func(t *testing.T) {
		b := openOn(t, newMachine(t), "ws-one", Embedded())
		answer(t, b, "process", "guard/check")
		_, err := portOf(t, b, "process").Answer("guard/check", verdict(t))
		refusal(t, err, "guard/check", "answers it already")
	})
	t.Run("S3 a stopped responder frees the name", func(t *testing.T) {
		x := newMachine(t)
		first := openOn(t, x, "ws-one", Embedded())
		second := openOn(t, x, "ws-one", Embedded())
		stop := answer(t, first, "process", "guard/check")
		stop()
		answer(t, second, "process", "guard/check")
		if _, err := portOf(t, first, "agent").Call("guard/check", one(t, "action/a-force-push-by-the-agent.yaml")); err != nil {
			t.Errorf("the new responder does not answer: %v", err)
		}
	})
	t.Run("S4 stats show each request", func(t *testing.T) {
		b := openOn(t, newMachine(t), "ws-one", Embedded())
		answer(t, b, "process", "guard/check")
		agent := portOf(t, b, "agent")
		for _, tool := range []string{"git", "git", "rm"} {
			ask := one(t, "action/a-force-push-by-the-agent.yaml").(*msg.Action)
			ask.Tool = tool
			_, _ = agent.Call("guard/check", ask)
		}
		st, err := b.Stats()
		if err != nil {
			t.Fatal(err)
		}
		i := slices.IndexFunc(st, func(s EndpointStats) bool { return s.Endpoint == "guard/check" })
		if i < 0 || st[i].Service != "process" || st[i].Requests != 3 || st[i].Errors != 1 || st[i].Average < 0 ||
			st[i].Total < st[i].Average {
			t.Fatalf("stats %+v; want guard/check of process with 3 requests and 1 error", st)
		}
	})
	t.Run("S5 the handshake refuses other contracts", func(t *testing.T) {
		x := newMachine(t)
		b := openOn(t, x, "ws-one", Embedded())
		other := openOn(t, x, "ws-one", otherDefaults(t))
		answer(t, other, "process", "guard/check")
		_, err := b.Services()
		refusal(t, err, "process", "other contracts")
	})
	t.Run("S6 services list each endpoint", func(t *testing.T) {
		b := openOn(t, newMachine(t), "ws-one", Embedded())
		answer(t, b, "process", "guard/check")
		stop, err := portOf(t, b, "items").Answer("items/get", func(msg.Message) ([]msg.Message, error) { return nil, nil })
		if err != nil {
			t.Fatal(err)
		}
		defer stop()
		svcs, err := b.Services()
		if err != nil {
			t.Fatal(err)
		}
		i := slices.IndexFunc(svcs, func(s Service) bool { return s.Instance == "process" })
		if i < 0 || svcs[i].Name != "process" || svcs[i].Version == "" || svcs[i].Protocol == "" ||
			!slices.Equal(svcs[i].Endpoints, []string{"guard/check"}) {
			t.Fatalf("services %+v; want process with the endpoint guard/check", svcs)
		}
	})
	t.Run("S6b one instance with two endpoints is one service", func(t *testing.T) {
		b := openOn(t, newMachine(t), "ws-one", Embedded())
		p := portOf(t, b, "items")
		for _, name := range []string{"items/get", "items/query"} {
			stop, err := p.Answer(name, func(msg.Message) ([]msg.Message, error) { return nil, nil })
			if err != nil {
				t.Fatalf("Answer %s: %v", name, err)
			}
			defer stop()
		}
		svcs, err := b.Services()
		if err != nil {
			t.Fatal(err)
		}
		if len(svcs) != 1 || svcs[0].Instance != "items" || !slices.Equal(svcs[0].Endpoints, []string{"items/get", "items/query"}) {
			t.Fatalf("services %+v; want one service items with two endpoints", svcs)
		}
	})
	t.Run("S7 workspaces do not see each other's services", func(t *testing.T) {
		x := newMachine(t)
		one := openOn(t, x, "ws-one", Embedded())
		two := openOn(t, x, "ws-two", Embedded())
		answer(t, one, "process", "guard/check")
		answer(t, two, "process", "guard/check")
	})
}

// A closed bus ends its services, as a process that ends: the name is free again.
func TestServiceEndsWithItsBus(t *testing.T) {
	f := NewFake(clock.NewFake(time.Date(2026, 12, 13, 22, 0, 0, 0, time.UTC)))
	x := machine{m: f, c: f.clock, kill: f.Kill}
	first := openOn(t, x, "ws-one", Embedded())
	answer(t, first, "process", "guard/check")
	first.Close()
	second := openOn(t, x, "ws-one", Embedded())
	if _, err := portOf(t, second, "process").Answer("guard/check", verdict(t)); err != nil {
		t.Fatalf("the name stays taken after the bus closed: %v", err)
	}
}

func TestServicesFake(t *testing.T) {
	serviceSuite(t, func(t *testing.T) machine {
		f := NewFake(clock.NewFake(time.Date(2026, 12, 13, 22, 0, 0, 0, time.UTC)))
		return machine{m: f, c: f.clock, kill: f.Kill}
	})
}

func TestServicesStatic(t *testing.T) {
	serviceSuite(t, func(t *testing.T) machine {
		return machine{c: clock.NewFake(time.Date(2026, 12, 13, 22, 0, 0, 0, time.UTC)), static: NewStatic()}
	})
}

func TestServicesReal(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	serviceSuite(t, func(t *testing.T) machine { return realMachine(t) })
}
