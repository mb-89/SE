package hub

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/nats-io/nats.go/micro"

	"se/internal/io/clock"
	sio "se/internal/io/port"
	"se/internal/msg"
	"se/internal/msg/kit"
)

// The services of HUB1.6: which module answers each request, how often it was asked, how long it took and how often it
// refused (Q17.e).

// served1 is what the bus says of the request name.
func served1(t *testing.T, b *Bus, name string) Served {
	t.Helper()
	ss := b.Services()
	i := slices.IndexFunc(ss, func(s Served) bool { return s.Name == name })
	if i < 0 {
		t.Fatalf("no service answers %s: %+v", name, ss)
	}
	return ss[i]
}

// S4: the counts hold the asks over the hub and those of a part of the daemon itself, the refused ones, and the time.
func servicesSuite(t *testing.T, b, caller *Bus, c *clock.Fake) {
	stop, err := portOf(t, b, "sentinel").Answer("sentinel/check", func(ask msg.Message) ([]msg.Message, error) {
		c.Advance(20 * time.Millisecond)
		if ask.(*msg.Action).Tool == "rm" {
			return nil, errors.New("disk full")
		}
		return kit.Load(t, "verdict/a-force-push-refused.yaml"), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if s := served1(t, b, "sentinel/check"); s != (Served{Module: "sentinel", Name: "sentinel/check", Now: true}) {
		t.Errorf("before an ask: %+v", s)
	}
	bad := one(t, "action/a-force-push-by-the-agent.yaml").(*msg.Action)
	bad.Tool = "rm"
	for _, x := range []*Bus{b, caller} {
		if _, err := portOf(t, x, "agent").Call("sentinel/check", one(t, "action/a-force-push-by-the-agent.yaml")); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := portOf(t, caller, "agent").Call("sentinel/check", bad); err == nil {
		t.Error("the bad ask was not refused")
	}
	want := Served{Module: "sentinel", Name: "sentinel/check", Asks: 3, Refused: 1, Took: 60 * time.Millisecond, Now: true}
	if s := served1(t, b, "sentinel/check"); s != want {
		t.Errorf("after three asks: %+v; want %+v", s, want)
	}
	// S3: a stopped responder frees the name, and its counts stay.
	stop()
	want.Now = false
	if s := served1(t, b, "sentinel/check"); s != want {
		t.Errorf("after the stop: %+v; want %+v", s, want)
	}
	if _, err := portOf(t, caller, "agent").Call("sentinel/check", bad); err == nil || !strings.Contains(err.Error(), "no responder answers") {
		t.Errorf("an ask that nobody answers: %v", err)
	}
	if stop, err = portOf(t, b, "sentinel").Answer("sentinel/check", func(msg.Message) ([]msg.Message, error) {
		return kit.Load(t, "verdict/a-force-push-refused.yaml"), nil
	}); err != nil {
		t.Fatalf("a new responder after the stop: %v", err)
	}
	// S2: a second responder in one process is refused.
	_, err = portOf(t, b, "sentinel").Answer("sentinel/check", func(msg.Message) ([]msg.Message, error) { return nil, nil })
	refusal(t, err, "answers sentinel/check twice")
	if _, err := portOf(t, caller, "agent").Call("sentinel/check", bad); err != nil {
		t.Errorf("an ask to the new responder: %v", err)
	}
	stop()
}

func TestServicesLocal(t *testing.T) {
	f, c := localMachine(t)
	b := ownBus(t, machine{m: f, c: c}, "ws-one", embedded(t), Options{})
	client, err := Open(f, c, "ws-one", embedded(t), Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	servicesSuite(t, b, client, c)
}

func TestServicesStatic(t *testing.T) {
	r, c := NewStatic(clock.Real{}), clock.NewFake(time.Date(2026, 12, 13, 22, 0, 0, 0, time.UTC))
	open := func() *Bus {
		b, err := OpenStatic(r, c, "ws-one", embedded(t), Options{})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(b.Close)
		return b
	}
	servicesSuite(t, open(), open(), c)
}

// S6, S7, S9: any client of NATS lists the services of its own workspace, with SE's version and the counts of SE; and an
// answer asks nothing of the hub.
func TestAnyClientListsTheServices(t *testing.T) {
	f, c := localMachine(t)
	f.Version = "7.3.0"
	x := machine{m: f, c: c}
	b, other := ownBus(t, x, "ws-one", embedded(t), Options{}), ownBus(t, x, "ws-two", embedded(t), Options{})
	conn, _, err := Start(f, c, "ws-one")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	nc := conn.(natsConn).nc
	var lookups atomic.Int32
	if _, err := nc.Subscribe("$SRV.>", func(*nats.Msg) { lookups.Add(1) }); err != nil {
		t.Fatal(err)
	}
	if err := nc.Flush(); err != nil {
		t.Fatal(err)
	}
	for _, a := range []struct {
		b              *Bus
		instance, name string
	}{{b, "vc", "ids/take"}, {b, "log", "log/read"}, {b, "log", "log/append"}, {other, "sentinel", "sentinel/check"}} {
		if _, err := portOf(t, a.b, a.instance).Answer(a.name, func(msg.Message) ([]msg.Message, error) { return line("REQ-1") }); err != nil {
			t.Fatal(err)
		}
	}
	if err := b.conn.Flush(); err != nil {
		t.Fatal(err)
	}
	if _, err := portOf(t, b, "agent").Call("ids/take", takeID()); err != nil {
		t.Fatal(err)
	}
	if err := nc.Flush(); err != nil {
		t.Fatal(err)
	}
	if n := lookups.Load(); n != 0 {
		t.Errorf("an answer asked the services %d times", n)
	}
	for service, want := range map[string][]string{"vc": {"ids/take"}, "log": {"log/append", "log/read"}, "sentinel": nil} {
		m, err := nc.Request("$SRV.STATS."+service, nil, 200*time.Millisecond)
		if want == nil {
			if err == nil { // the test itself hears the ask, so nobody else says that no one answers
				t.Errorf("a service of another workspace answers: %v", err)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s: %v", service, err)
		}
		var s micro.Stats
		if err := json.Unmarshal(m.Data, &s); err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, e := range s.Endpoints {
			var d Served
			if err := json.Unmarshal(e.Data, &d); err != nil {
				t.Fatal(err)
			}
			names = append(names, d.Name)
			if d.Name == "ids/take" && d.Asks != 1 {
				t.Errorf("ids/take was asked once by a part: %+v", d)
			}
		}
		slices.Sort(names)
		if s.Version != "7.3.0" || !slices.Equal(names, want) {
			t.Errorf("%s: version %s, %v; want 7.3.0 and %v", service, s.Version, names, want)
		}
	}
}

// A responder that is too slow loses messages, and its module still answers once it goes on.
func TestAServiceOutlivesASlowResponder(t *testing.T) {
	f, c := localMachine(t)
	b := ownBus(t, machine{m: f, c: c}, "ws-one", embedded(t), Options{})
	conn := b.conn.(natsConn)
	free, held := make(chan struct{}), make(chan struct{}, 1000)
	const subject = "se.ws-one.test.slow"
	if _, err := conn.Answer(Endpoint{Service: "vc", Name: "ids/take", Subject: subject}, func([]byte) []byte {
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

// The connection ended while a line of the log waited for its answer: nobody knows if it was written, so it is not
// ErrClosed, after which it would be written again.
func TestALineThatWasSentIsNotWrittenAgain(t *testing.T) {
	f, c := localMachine(t)
	b := ownBus(t, machine{m: f, c: c}, "ws-one", embedded(t), Options{})
	nc := b.conn.(natsConn).nc
	js, err := jetstream.New(nc)
	if err != nil {
		t.Fatal(err)
	}
	const subject = "se.ws-one.test.line"
	if _, err := nc.Subscribe(subject, func(*nats.Msg) { go nc.Close() }); err != nil { // it hears the line, and answers nothing
		t.Fatal(err)
	}
	s := jsStream{js: js}
	if _, err := s.Append(subject, "x"); !errors.Is(err, errCut) {
		t.Errorf("cut while it waited: %v; want %v", err, errCut)
	}
	if _, err := s.Append(subject, "x"); !errors.Is(err, ErrClosed) {
		t.Errorf("on an ended connection: %v; want %v", err, ErrClosed)
	}
}

// The daemon answers hub/services in each workspace, for a client: S8, it waits for nobody.
func TestTheHubListsItsServices(t *testing.T) {
	f, c := localMachine(t)
	f.Version = "7.3.0"
	f.Parts = []Part{func(h Host) (func(), error) {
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
	}}
	top := "/w/a"
	b, err := open(f, c, Workspace(top), top, embedded(t), Options{Wait: 5 * time.Second})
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
	for _, want := range []string{"modules of SE 7.3.0 answer", "\nvc\n", "ids/take", "1 ask, ", " on average", "hub/services"} {
		if !strings.Contains(text, want) {
			t.Errorf("the list lacks %q:\n%s", want, text)
		}
	}
}

func TestTheListOfTheServices(t *testing.T) {
	got := servicesText([]Served{
		{Module: "log", Name: "log/append", Asks: 1, Took: 300 * time.Microsecond, Now: true},
		{Module: "log", Name: "log/read", Now: true},
		{Module: "work", Name: "next/get", Asks: 40, Refused: 2, Took: 50 * time.Second},
	}, "7.3.0")
	want := `2 modules of SE 7.3.0 answer 3 requests, since the hub started:
log
  log/append         1 ask, under 1ms on average
  log/read           not asked yet
work
  next/get           40 asks, 1.3s on average, 2 refused; nobody answers it now`
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// HUB1.6: the hub ends while a module joins it: the join fails with an error, and no process ends by a panic. Before v1.55.0 nats.go stopped a
// service with a subscription that it never had, in a goroutine of its own, where nobody can catch it.
func TestAModuleThatJoinsAHubAsItEndsGetsAnError(t *testing.T) {
	f, c := localMachine(t)
	bus := ownBus(t, machine{m: f, c: c}, "ws-one", embedded(t), Options{}).conn.(natsConn).nc
	for range 20 { // the library tells of the end at the same time
		ended := make(chan struct{})
		o := bus.Opts
		o.AllowReconnect, o.AsyncErrorCB, o.ClosedCB = false, nil, func(*nats.Conn) { close(ended) }
		nc, err := o.Connect()
		if err != nil {
			t.Fatal(err)
		}
		nc.Close()
		if srv, err := micro.AddService(nc, micro.Config{Name: "vc", Version: "7.3.0"}); srv != nil || !errors.Is(err, nats.ErrConnectionClosed) {
			t.Errorf("%v %v; want the end of the connection", srv, err)
		}
		<-ended
	}
}
