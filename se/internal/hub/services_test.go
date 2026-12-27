package hub

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/micro"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/msg/kit"
)

// The services of HUB1.6: which module answers each request, how often it was asked, how long it took and how often it
// refused (Q17.e). S1 to S9 are the tests of the card.

// clientBus gives a bus of workspace "ws-one" as a command has it, and its connection.
func clientBus(t *testing.T, x machine) (*Bus, Conn) {
	t.Helper()
	var conn Conn
	if x.static != nil {
		c := x.static.Conn().(*memConn)
		c.client = true
		conn = c
	} else {
		c, _, err := Start(x.m, x.c, "ws-one")
		if err != nil {
			t.Fatal(err)
		}
		conn = c
	}
	b, err := NewBus(conn, x.c, "ws-one", embedded(t), Options{Wait: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	return b, conn
}

// only makes the plan of b the requests names, all of which answer in a test.
func only(b *Bus, names ...string) {
	kept := msg.Names{}
	for _, n := range names {
		kept[n] = b.names[n]
	}
	b.names = kept
}

// takes answers ids/take on b with text.
func takes(t *testing.T, b *Bus, text string) (stop func()) {
	t.Helper()
	stop, err := portOf(t, b, "vc").Answer("ids/take", func(msg.Message) ([]msg.Message, error) { return line(text) })
	if err != nil {
		t.Fatal(err)
	}
	return stop
}

// statsOf gives what b says of the request name.
func statsOf(t *testing.T, b *Bus, name string) EndpointStats {
	t.Helper()
	ss, err := b.Stats()
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(ss, func(s EndpointStats) bool { return s.Endpoint == name })
	if i < 0 {
		t.Fatalf("no service answers %s: %+v", name, ss)
	}
	return ss[i]
}

func servicesSuite(t *testing.T, newMachine func(t *testing.T) machine) {
	t.Run("S1 a second responder of one name in another process is refused", func(t *testing.T) {
		x := newMachine(t)
		takes(t, ownBus(t, x, "ws-one", embedded(t), Options{}), "REQ-7K3MQ")
		client, conn := clientBus(t, x)
		_, err := portOf(t, client, "vc").Answer("ids/take", func(msg.Message) ([]msg.Message, error) { return line("REQ-FALSE") })
		if r := refusal(t, err, "the hub does not let this connection answer ids/take"); r.ID.String() != "hub-081" {
			t.Errorf("the refusal has the ID %s", r.ID)
		}
		var heard atomic.Int32 // a client that goes around the bus hears no request either (M10)
		subjects := []string{"se.ws-one.ids.take"}
		if _, real := conn.(natsConn); real { // the routers in memory take no wildcard
			subjects = append(subjects, "se.>", ">")
		}
		for _, s := range subjects {
			if _, err := conn.Subscribe(s, func(b []byte) []byte {
				if bytes.Contains(b, []byte(`"type":"request"`)) { // it does hear the answers of its workspace
					heard.Add(1)
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
		}
		if err := conn.Flush(); err != nil {
			t.Fatal(err)
		}
		for range 5 {
			ms, err := portOf(t, client, "agent").Call("ids/take", takeID())
			if err != nil || ms[0].(*msg.Answer).Lines[0] != "REQ-7K3MQ" {
				t.Fatalf("an ask: %v %v; want the answer of the first responder", ms, err)
			}
		}
		if err := conn.Flush(); err != nil {
			t.Fatal(err)
		}
		if n := heard.Load(); n != 0 {
			t.Errorf("a client heard %d requests", n)
		}
	})
	t.Run("S2 a second responder in one process is refused, S9 with no lookup", func(t *testing.T) {
		x := newMachine(t)
		b := ownBus(t, x, "ws-one", embedded(t), Options{})
		spy := &spyConn{Conn: b.conn}
		b.conn = spy
		takes(t, b, "REQ-1")
		_, err := portOf(t, b, "vc").Answer("ids/take", func(msg.Message) ([]msg.Message, error) { return nil, nil })
		refusal(t, err, "vc answers ids/take twice")
		if len(spy.sent) != 0 {
			t.Errorf("an answer sent %v", spy.sent)
		}
	})
	t.Run("S3 a stopped responder frees the name, S4 stats show each request", func(t *testing.T) {
		x := newMachine(t)
		b := ownBus(t, x, "ws-one", embedded(t), Options{})
		only(b, "guard/check")
		client, _ := clientBus(t, x)
		const took = 20 * time.Millisecond
		answer := func(ask msg.Message) ([]msg.Message, error) {
			x.c.Sleep(took)
			if ask.(*msg.Action).Tool == "rm" {
				return nil, errors.New("disk full")
			}
			return kit.Load(t, "verdict/a-force-push-refused.yaml"), nil
		}
		stop, err := portOf(t, b, "process").Answer("guard/check", answer)
		if err != nil {
			t.Fatal(err)
		}
		if s := statsOf(t, b, "guard/check"); s != (EndpointStats{Service: "process", Endpoint: "guard/check"}) {
			t.Errorf("before an ask: %+v", s)
		}
		good, bad := one(t, "action/a-force-push-by-the-agent.yaml"), one(t, "action/a-force-push-by-the-agent.yaml").(*msg.Action)
		bad.Tool = "rm"
		for _, asker := range []*Bus{b, client} { // the hub's own ask takes no way over the server, and counts too
			if _, err := portOf(t, asker, "agent").Call("guard/check", good); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := portOf(t, client, "agent").Call("guard/check", bad); err == nil {
			t.Error("the bad ask was not refused")
		}
		check := func(when string, stopped bool) {
			t.Helper()
			s := statsOf(t, b, "guard/check")
			if s.Service != "process" || s.Requests != 3 || s.Errors != 1 || s.Total < 3*took || s.Average != s.Total/3 || s.Stopped != stopped {
				t.Errorf("%s: %+v; want 3 asks of 20ms or more, 1 refused, stopped %v", when, s, stopped)
			}
		}
		check("after three asks", false)
		stop()
		check("after the stop", true)
		if _, err := portOf(t, b, "agent").Call("guard/check", good); err == nil || !strings.Contains(err.Error(), "no responder answers") {
			t.Errorf("an ask that nobody answers: %v", err)
		}
		if stop, err = portOf(t, b, "process").Answer("guard/check", answer); err != nil {
			t.Fatalf("a new responder after the stop: %v", err)
		}
		defer stop()
		check("with a new responder", false)
		if _, err := portOf(t, client, "agent").Call("guard/check", good); err != nil {
			t.Errorf("an ask to the new responder: %v", err)
		}
	})
	t.Run("S4 an ask with no answer yet is in the list", func(t *testing.T) {
		x := newMachine(t)
		b := ownBus(t, x, "ws-one", embedded(t), Options{})
		only(b, "ids/take")
		held, free := make(chan struct{}), make(chan struct{})
		if _, err := portOf(t, b, "vc").Answer("ids/take", func(msg.Message) ([]msg.Message, error) {
			close(held)
			<-free
			return line("REQ-1")
		}); err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		asker := portOf(t, b, "agent")
		go func() { _, err := asker.Call("ids/take", takeID()); done <- err }()
		<-held
		if s := statsOf(t, b, "ids/take"); s.Open != 1 || s.Requests != 0 {
			t.Errorf("while the module hangs: %+v; want one open ask", s)
		}
		close(free)
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		if s := statsOf(t, b, "ids/take"); s.Open != 0 || s.Requests != 1 {
			t.Errorf("after the answer: %+v; want one ask and none open", s)
		}
	})
	t.Run("S3 a new responder answers while the stopped one is still busy", func(t *testing.T) {
		x := newMachine(t)
		b := ownBus(t, x, "ws-one", embedded(t), Options{})
		client, _ := clientBus(t, x)
		held, free := make(chan struct{}), make(chan struct{})
		stop, err := portOf(t, b, "vc").Answer("ids/take", func(msg.Message) ([]msg.Message, error) {
			close(held)
			<-free
			return line("REQ-OLD")
		})
		if err != nil {
			t.Fatal(err)
		}
		type result struct {
			ms  []msg.Message
			err error
		}
		asker := portOf(t, client, "agent")
		ask := func() chan result {
			c := make(chan result, 1)
			go func() { ms, err := asker.Call("ids/take", takeID()); c <- result{ms, err} }()
			return c
		}
		first := ask()
		<-held
		stop()
		takes(t, b, "REQ-NEW")
		select {
		case got := <-ask():
			if got.err != nil || got.ms[0].(*msg.Answer).Lines[0] != "REQ-NEW" {
				t.Errorf("the new responder: %v %v", got.ms, got.err)
			}
		case <-time.After(2 * time.Second):
			t.Error("the new responder gets no ask while the old one is busy")
		}
		close(free)
		if got := <-first; got.err != nil || got.ms[0].(*msg.Answer).Lines[0] != "REQ-OLD" {
			t.Errorf("the ask that the stopped responder had taken: %v %v", got.ms, got.err)
		}
	})
	t.Run("S5 the handshake refuses other contracts", func(t *testing.T) {
		x := newMachine(t)
		b := ownBus(t, x, "ws-one", embedded(t), Options{})
		takes(t, b, "REQ-1")
		only(b, "ids/take", "log/read")
		other := ownBus(t, x, "ws-one", otherShape(t), Options{Version: "6.0.0"})
		if _, err := portOf(t, other, "log").Answer("log/read", func(msg.Message) ([]msg.Message, error) { return nil, nil }); err != nil {
			t.Fatal(err)
		}
		_, err := b.Services()
		if r := refusal(t, err, "module built for other contracts: log 6.0.0"); r.ID.String() != "hub-082" {
			t.Errorf("the refusal has the ID %s", r.ID)
		}
	})
	t.Run("S6 services list each endpoint, S7 not those of another workspace", func(t *testing.T) {
		x := newMachine(t)
		b := ownBus(t, x, "ws-one", embedded(t), Options{Version: "7.3.0"})
		only(b, "ids/take", "log/read", "log/append")
		takes(t, b, "REQ-1")
		for _, name := range []string{"log/read", "log/append"} {
			if _, err := portOf(t, b, "log").Answer(name, func(msg.Message) ([]msg.Message, error) { return nil, nil }); err != nil {
				t.Fatal(err)
			}
		}
		if x.static == nil { // the static router is one process with one workspace
			other := ownBus(t, x, "ws-two", embedded(t), Options{})
			if _, err := portOf(t, other, "process").Answer("guard/check", func(msg.Message) ([]msg.Message, error) { return nil, nil }); err != nil {
				t.Fatal(err)
			}
		}
		got, err := b.Services()
		if err != nil {
			t.Fatal(err)
		}
		hash := b.checker.Hash()
		want := []Service{{"log", "7.3.0", hash, "log", []string{"log/append", "log/read"}}, {"vc", "7.3.0", hash, "vc", []string{"ids/take"}}}
		if !slices.EqualFunc(got, want, func(a, b Service) bool {
			return a.Name == b.Name && a.Version == b.Version && a.Protocol == b.Protocol && a.Instance == b.Instance && slices.Equal(a.Endpoints, b.Endpoints)
		}) {
			t.Errorf("got %+v; want %+v", got, want)
		}
	})
	t.Run("the list names a module of the plan that did not start", func(t *testing.T) {
		x := newMachine(t)
		b := ownBus(t, x, "ws-one", embedded(t), Options{Unbuilt: []string{"process"}})
		only(b, "ids/take", "log/read", "guard/check", ServicesName)
		b.clock = clock.Real{} // the wait for the module that is not there
		const missing = "\nstill to come: process\nno answer from: log (it did not start, it stopped, or it runs only in an SE project)"
		takes(t, b, "REQ-1")
		stop, err := ServeServices(b)
		if err != nil {
			t.Fatal(err)
		}
		defer stop()
		ms, err := portOf(t, b, "shell").Call(ServicesName, &msg.Request{Kind: ServicesName, Args: map[string]any{}, Actor: "person"})
		if err != nil {
			t.Fatal(err)
		}
		if text := ms[0].(*msg.Answer).Text; !strings.HasSuffix(text, missing) {
			t.Errorf("the list does not name log:\n%s", text)
		}
		end, err := portOf(t, b, "log").Answer("log/read", func(msg.Message) ([]msg.Message, error) { return nil, nil })
		if err != nil {
			t.Fatal(err)
		}
		end() // as when the program of the module crashed
		ms, err = portOf(t, b, "shell").Call(ServicesName, &msg.Request{Kind: ServicesName, Args: map[string]any{}, Actor: "person"})
		if err != nil {
			t.Fatal(err)
		}
		if text := ms[0].(*msg.Answer).Text; !strings.HasPrefix(text, "2 modules answer 2 requests") || !strings.HasSuffix(text, missing) {
			t.Errorf("a module that stopped counts as one that answers:\n%s", text)
		}
	})
	t.Run("S8 Services waits for the plan, not for silence", func(t *testing.T) {
		x := newMachine(t)
		b := ownBus(t, x, "ws-one", embedded(t), Options{})
		only(b, "ids/take", "log/read", "guard/check") // a plan of three modules
		takes(t, b, "REQ-1")
		none := func(msg.Message) ([]msg.Message, error) { return nil, nil }
		if _, err := portOf(t, b, "log").Answer("log/read", none); err != nil {
			t.Fatal(err)
		}
		fake, _ := x.c.(*clock.Fake)
		wc := waitClock{fake, make(chan time.Duration, 1)}
		if fake != nil {
			b.clock = wc
		}
		type result struct {
			ss  []Service
			err error
		}
		done := make(chan result, 1)
		begin := time.Now()
		go func() { ss, err := b.Services(); done <- result{ss, err} }()
		if fake != nil {
			<-wc.made
			fake.Advance(gatherMost - time.Millisecond)
			select {
			case r := <-done:
				t.Fatalf("with one module missing it came back before %s: %+v", gatherMost, r)
			case <-time.After(20 * time.Millisecond):
			}
			fake.Advance(time.Millisecond)
		}
		r := <-done
		if r.err != nil || len(r.ss) != 2 {
			t.Errorf("with one module missing: %+v, %v; want the two that answered", r.ss, r.err)
		}
		if took := time.Since(begin); fake == nil && took < gatherMost {
			t.Errorf("with one module missing it came back after %s; want %s", took, gatherMost)
		}
		if _, err := portOf(t, b, "process").Answer("guard/check", none); err != nil {
			t.Fatal(err)
		}
		begin = time.Now()
		ss, err := b.Services() // the fake clock stands still: only the third answer ends the wait
		if err != nil || len(ss) != 3 {
			t.Errorf("with the whole plan: %+v, %v; want three", ss, err)
		}
		if took := time.Since(begin); fake == nil && took >= gatherMost {
			t.Errorf("with the whole plan it took %s; want less than the cap", took)
		}
	})
}

// commandSuite is S1 on the bus that a command really has (Open): its connection goes on with the next hub (lasting), and
// the refusal comes through it.
func commandSuite(t *testing.T, newMachine func(t *testing.T) machine) {
	x := newMachine(t)
	takes(t, ownBus(t, x, "ws-one", embedded(t), Options{}), "REQ-7K3MQ")
	command, err := Open(x.m, x.c, "ws-one", embedded(t), Options{Wait: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(command.Close)
	last, ok := command.conn.(*lasting)
	if !ok {
		t.Fatalf("a command has the connection %T; want the lasting one", command.conn)
	}
	for _, name := range []string{"ids/take", "ids/take", "guard/check"} { // one twice, and one that nobody answers
		module := map[string]string{"ids/take": "vc", "guard/check": "process"}[name]
		_, err := portOf(t, command, module).Answer(name, func(msg.Message) ([]msg.Message, error) {
			t.Errorf("the command was asked %s", name)
			return line("REQ-FALSE")
		})
		if r := refusal(t, err, "the hub does not let this connection answer "+name); r.ID.String() != "hub-081" {
			t.Errorf("the refusal has the ID %s", r.ID)
		}
	}
	if _, epoch := last.now(); epoch != 0 || len(last.subs) != 0 {
		t.Errorf("after the refusal the command is at hub %d and keeps %d responders; want the same hub and none", epoch, len(last.subs))
	}
	for range 5 {
		ms, err := portOf(t, command, "agent").Call("ids/take", takeID())
		if err != nil || ms[0].(*msg.Answer).Lines[0] != "REQ-7K3MQ" {
			t.Fatalf("an ask of the command: %v %v; want the answer of the hub's part", ms, err)
		}
	}
}

func TestACommandAnswersNothingFake(t *testing.T) {
	commandSuite(t, func(t *testing.T) machine {
		f, c := fakeMachine()
		return machine{m: f, c: c, kill: f.Kill}
	})
}

func TestACommandAnswersNothingReal(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	commandSuite(t, func(t *testing.T) machine { return realMachine(t) })
}

func TestServicesFake(t *testing.T) {
	servicesSuite(t, func(t *testing.T) machine {
		f, c := fakeMachine()
		return machine{m: f, c: c, kill: f.Kill}
	})
}

func TestServicesStatic(t *testing.T) {
	servicesSuite(t, func(t *testing.T) machine {
		return machine{c: clock.NewFake(time.Date(2026, 12, 13, 22, 0, 0, 0, time.UTC)), static: NewStatic(clock.Real{})}
	})
}

func TestServicesReal(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	servicesSuite(t, func(t *testing.T) machine { return realMachine(t) })
}

// S9 on the real server: another client of the workspace hears no lookup while a module starts to answer. M7: any client
// of NATS sees a refusal in the header.
func TestRealAnswerSendsNothing(t *testing.T) {
	x := realMachine(t)
	b := ownBus(t, x, "ws-one", embedded(t), Options{})
	_, conn := clientBus(t, x)
	nc := conn.(natsConn).nc
	var lookups atomic.Int32
	if _, err := nc.Subscribe("$SRV.>", func(*nats.Msg) { lookups.Add(1) }); err != nil {
		t.Fatal(err)
	}
	if err := nc.Flush(); err != nil {
		t.Fatal(err)
	}
	if _, err := portOf(t, b, "vc").Answer("ids/take", func(msg.Message) ([]msg.Message, error) { return nil, errors.New("disk full") }); err != nil {
		t.Fatal(err)
	}
	ask, err := msg.Encode(takeID())
	if err != nil {
		t.Fatal(err)
	}
	m, err := nc.Request("se.ws-one.ids.take", ask, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if m.Header.Get(micro.ErrorCodeHeader) == "" || !isRefusal(m.Data) {
		t.Errorf("a refusal has the header %v and the body %s", m.Header, m.Data)
	}
	if err := nc.Flush(); err != nil {
		t.Fatal(err)
	}
	if n := lookups.Load(); n != 0 {
		t.Errorf("an answer asked the services %d times", n)
	}
}

// A responder that is too slow loses messages, and its module still answers once it goes on.
func TestRealAServiceOutlivesASlowResponder(t *testing.T) {
	b := ownBus(t, realMachine(t), "ws-one", embedded(t), Options{})
	conn := b.conn.(natsConn)
	free, held := make(chan struct{}), make(chan struct{}, 1000)
	const subject = "se.ws-one.test.slow"
	if _, err := conn.AddService(Endpoint{Service: "vc", Name: "ids/take", Subject: subject}, func([]byte) []byte {
		held <- struct{}{}
		<-free
		return []byte("yes")
	}); err != nil {
		t.Fatal(err)
	}
	lost := make(chan struct{}, 1000)
	before := conn.nc.ErrorHandler()
	conn.nc.SetErrorHandler(func(nc *nats.Conn, s *nats.Subscription, err error) {
		if before != nil {
			before(nc, s, err)
		}
		lost <- struct{}{}
	})
	if err := conn.nc.Publish(subject, nil); err != nil {
		t.Fatal(err)
	}
	<-held
	big := make([]byte, 1<<20) // the client keeps 64 MB for a subscription, and drops what comes then
	for range 70 {
		if err := conn.nc.Publish(subject, big); err != nil {
			t.Fatal(err)
		}
	}
	<-lost
	close(free)
	var got []byte
	var err error
	for range 50 { // an ask that comes before the responder worked off its 64 MB is lost too
		if got, err = conn.Request(subject, nil, 100*time.Millisecond); !errors.Is(err, nats.ErrTimeout) {
			break
		}
	}
	if err != nil || string(got) != "yes" {
		t.Errorf("an ask after the loss: %q, %v", got, err)
	}
}

// The daemon answers hub/services in each workspace, for a client of it.
func TestRealTheHubListsItsServices(t *testing.T) {
	d := realDoors()
	d.Version = "7.3.0"
	r, done, end := served(t, filepath.Join(t.TempDir(), "run"), 10*time.Second, d, func(h Host) (func(), error) {
		h.Each(func(_ string, hb sio.Hub) func() {
			p, err := hb.Port("vc")
			if err != nil {
				t.Error(err)
				return nil
			}
			stop, err := p.Answer("ids/take", func(msg.Message) ([]msg.Message, error) { return line("REQ-1") })
			if err != nil {
				t.Error(err)
			}
			return stop
		})
		return func() {}, nil
	})
	defer func() { close(done); _ = ended(t, end) }()
	top := "/w/a"
	b, err := open(r, clock.Real{}, Workspace(top), top, embedded(t), Options{Wait: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if _, err := portOf(t, b, "agent").Call("ids/take", takeID()); err != nil {
		t.Fatal(err)
	}
	ms, err := portOf(t, b, "shell").Call(ServicesName, &msg.Request{Kind: ServicesName, Args: map[string]any{}, Actor: "person"})
	if err != nil {
		t.Fatal(err)
	}
	text := ms[0].(*msg.Answer).Text
	for _, want := range []string{"2 modules of SE 7.3.0 answer 2 requests", "\nvc\n", "ids/take", "1 ask, under 1ms", "hub/services       not asked yet"} { // its own ask is no news
		if !strings.Contains(text, want) {
			t.Errorf("the list lacks %q:\n%s", want, text)
		}
	}
}

func TestTheListOfTheServices(t *testing.T) {
	got := servicesText([]EndpointStats{
		{Service: "log", Endpoint: "log/append", Requests: 1, Average: 300 * time.Microsecond},
		{Service: "log", Endpoint: "log/read"},
		{Service: "work", Endpoint: "next/get", Requests: 40, Errors: 2, Average: 1250 * time.Millisecond, Stopped: true},
		{Service: "work", Endpoint: "work/ask", Open: 1},
		{Service: "work", Endpoint: "work/get", Requests: 1, Average: 2 * time.Second, Open: 3},
	}, "7.3.0")
	want := `2 modules of SE 7.3.0 answer 4 requests, since the hub started:
log
  log/append         1 ask, under 1ms
  log/read           not asked yet
work
  next/get           40 asks, 1.3s on average, 2 refused; nobody answers it now
  work/ask           1 taken and not answered yet
  work/get           1 ask, 2s, 3 taken and not answered yet`
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// Micro refuses a version that it does not take, and the module then answers nothing: one that is not known is 0.0.0.
func TestTheVersionOfAService(t *testing.T) {
	for v, want := range map[string]string{"7.4.0": "7.4.0", "7.5.0-dev": "7.5.0-dev", echoV: echoV, "": "0.0.0", "next": "0.0.0", "1.02.3": "0.0.0"} {
		if got := semantic(v); got != want {
			t.Errorf("semantic(%q) = %q; want %q", v, got, want)
		}
	}
}

// The hub answers for a module program: it is a service of the workspace too, with its asks and its refusals.
func TestAModuleProgramIsAService(t *testing.T) {
	r := newRig(t, testRecord(), nil)
	r.sup.Start()
	conn := r.client("ws-a", "")
	answered(t, conn, "ws-a", "echo/ask", `"hi"`)
	ask(t, conn, "ws-a", "echo/ask", `"crash"`)
	b := ownBus(t, machine{m: r.f, c: r.c}, "ws-a", embedded(t), Options{Programs: func() []string { return r.sup.Answering("ws-a") }})
	only(b) // of the plan nobody answers here
	if got := r.sup.Answering("ws-a"); !slices.Equal(got, []string{"echo", "twin", "off"}) {
		t.Errorf("the programs that answer: %v", got)
	}
	if s := statsOf(t, b, "echo/ask"); s.Service != "echo" || s.Requests != 2 || s.Errors != 1 {
		t.Errorf("%+v; want echo with 2 asks and 1 refused", s)
	}
	ss, err := b.Services()
	if err != nil || len(ss) != 3 || ss[0].Version != echoV {
		t.Errorf("%+v, %v; want three programs with their versions", ss, err)
	}
}

// unheardConn is a connection whose server knows a subscription only at the next Flush.
type unheardConn struct {
	Conn
	late *[]func()
}

func (c unheardConn) Subscribe(subject string, fn func([]byte) []byte) (func(), error) {
	*c.late = append(*c.late, func() { _, _ = c.Conn.Subscribe(subject, fn) })
	return func() {}, nil
}

func (c unheardConn) Flush() error {
	for _, f := range *c.late {
		f()
	}
	*c.late = nil
	return c.Conn.Flush()
}

// The hub hears the hello of a module that starts at once: the server knows the subscription before the module starts.
func TestNoHelloIsLost(t *testing.T) {
	r := newRig(t, testRecord(), nil)
	dial := r.sup.c.Dial
	r.sup.c.Dial = func(account string) (Conn, error) {
		c, err := dial(account)
		return unheardConn{c, new([]func())}, err
	}
	r.sup.Start()
	answered(t, r.client("ws-a", ""), "ws-a", "echo/ask", `"hi"`)
}

// writes is a request that notes an answer over micro, whose own code reads the request as soon as Handle returned.
type writes struct {
	micro.Request
	used chan string
}

func (w writes) Data() []byte  { return nil }
func (w writes) Reply() string { return "" }
func (w writes) Respond([]byte, ...micro.RespondOpt) error {
	w.used <- "Respond"
	return nil
}
func (w writes) Error(string, string, []byte, ...micro.RespondOpt) error {
	w.used <- "Error"
	return nil
}

// An answer that comes after Handle returned does not touch the request of micro: that is a data race.
func TestALateAnswerLeavesTheRequestAlone(t *testing.T) {
	sent := make(chan *nats.Msg, 1)
	e := &endpoint{Endpoint: Endpoint{Each: true}, send: func(m *nats.Msg) error { sent <- m; return nil }}
	e.on.Store(&responder{fn: func([]byte) []byte { return []byte(`{"refused":{}}`) }, stopped: make(chan struct{})})
	w := writes{used: make(chan string, 1)}
	e.Handle(w)
	select {
	case how := <-w.used:
		t.Errorf("the late answer went over %s of the request", how)
	case m := <-sent:
		if m.Header.Get(micro.ErrorCodeHeader) == "" || !isRefusal(m.Data) {
			t.Errorf("the refusal has the header %v and the body %s", m.Header, m.Data)
		}
	case <-time.After(5 * time.Second):
		t.Error("no answer")
	}
}
