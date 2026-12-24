package hub

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/atwork"
	"se/internal/io/clock"
	"se/internal/module"
	"se/internal/msg"
)

// hostBin is the program of the module host in the tests.
const hostBin = "/se/se"

// hostRig is a hub with the module host of the module probe, whose part hands the test each workspace's hub, and
// the bus of the workspace at top.
type hostRig struct {
	*rig
	top    string
	work   atwork.Work // of the module host
	bus    *Bus
	got    chan sio.Hub
	fwd    *forward
	stop   func()      // of the workspace at top
	orphan chan []byte // the last stand, when the hub ended and left the module host
	// stopped gets a value at each stop of the part in a workspace.
	stopped chan struct{}
	order   chan string      // the starts and stops of the part and its door
	found   chan msg.Finding // of the machine
}

// newHostRig starts the module host through the supervisor, as Serve does (H3), and opens the workspace at top.
func newHostRig(t *testing.T) *hostRig {
	rec := Record{Components: []Component{{Name: module.HostName, Version: hostVersion, Program: hostBin,
		Args: []string{"modules", "probe"}, Hub: true, Enabled: true}}}
	h := &hostRig{rig: newRig(t, rec, nil), top: "/work/a", got: make(chan sio.Hub, 4),
		orphan: make(chan []byte, 1), stopped: make(chan struct{}, 4), order: make(chan string, 8), found: make(chan msg.Finding, 8)}
	parts := map[string]module.Part{"probe": func(host module.Host) (func(), error) {
		host.AtWork(h.work.In)
		host.Each(func(_ string, hb sio.Hub) func() { h.got <- hb; return func() { h.stopped <- struct{}{} } })
		host.Last(func() (func(), error) { h.order <- "door opens"; return func() { h.order <- "door closes" }, nil })
		h.order <- "part starts"
		return func() { h.order <- "part stops" }, nil
	}}
	h.procs.Program(hostBin, func(p *FakeProc) int {
		return module.RunHost(p.Sys(), parts, p.Args[1:],
			func(stand []byte) { h.orphan <- stand })
	})
	h.start()
	h.bus = ownBus(t, machine{m: h.f, c: h.c}, Workspace(h.top), embedded(t), Options{Wait: time.Second})
	conn, err := h.sup.c.Dial(ModuleAccount(module.HostName, hostVersion))
	if err != nil {
		t.Fatal(err)
	}
	f, err := newForward(conn, Host{Workspace: func(string) (sio.Hub, bool) { return keptBus{h.bus}, true },
		Touch: func() {}, Finding: func(f msg.Finding) { h.found <- f }, Clear: func(string) {}, Session: func(string, bool) {}}, []string{"probe", "clock", "sentinel", "vc", "agent"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(f.close)
	h.fwd = f
	h.stop = f.starter(h.top, keptBus{h.bus})
	t.Cleanup(func() { h.stop() })
	return h
}

// part gives the workspace's hub as the part in the module host got it.
func (h *hostRig) part() sio.Hub {
	h.t.Helper()
	select {
	case hb := <-h.got:
		return hb
	case <-time.After(5 * time.Second): // a hang guard only
		h.t.Fatal("the module host's part got no workspace")
		return nil
	}
}

// port gives the port of instance on the bus.
func (h *hostRig) port(instance string) sio.HubPort {
	h.t.Helper()
	p, err := h.bus.Port(instance)
	if err != nil {
		h.t.Fatal(err)
	}
	return p
}

// MOD1.12: a door of a part opens when every part has started, and closes before any part stops. The hub that ends waits for
// both, once.
func TestTheDoorOfThePartsOpensLastAndClosesFirst(t *testing.T) {
	h := newHostRig(t)
	h.part()
	for i, want := range []string{"part starts", "door opens", "door closes", "part stops"} {
		if i == 2 {
			h.fwd.stopParts(5 * time.Second)
			if len(h.order) != 2 {
				t.Error("the hub did not wait for the parts to stop")
			}
		}
		select {
		case got := <-h.order:
			if got != want {
				t.Errorf("%s; want %s", got, want)
			}
		case <-time.After(5 * time.Second): // a hang guard only
			t.Fatalf("not: %s", want)
		}
	}
	h.fwd.stopParts(5 * time.Second)
	if len(h.order) > 0 {
		t.Errorf("the parts stopped twice: %s", <-h.order)
	}
}

// The daemon starts the parts of a workspace again when its values or its folder are new: those of the module host too.
func TestThePartsOfTheModuleHostStartAgain(t *testing.T) {
	h := newHostRig(t)
	h.part()
	h.fwd.starter(h.top, keptBus{h.bus})
	h.part()
	select {
	case <-h.stopped:
	case <-time.After(5 * time.Second): // a hang guard only
		t.Error("the parts started again and the first ones were not stopped")
	}
}

// When the folder of a project goes, as a worktree does after its work, its parts in the module host stop too: each would keep what it
// knows of the project for as long as the machine runs. They start again when the folder is back.
func TestThePartsOfAProjectThatIsGoneStop(t *testing.T) {
	h := newHostRig(t)
	h.part()
	h.stop()
	select {
	case <-h.stopped:
	case <-time.After(5 * time.Second): // a hang guard only
		t.Fatal("the parts of the project did not stop")
	}
	h.stop = h.fwd.starter(h.top, keptBus{h.bus})
	h.part()
}

// T1 (MOD1.9.2): through the forwarded subjects, the part in the module host writes its value, reads, watches,
// calls and answers in a workspace as its instance, and is refused a name its ports do not bind, as on the bus.
func TestForwardedPortActsAsTheInstance(t *testing.T) {
	h := newHostRig(t)
	hb := h.part()
	at := time.Date(2026, 1, 1, 9, 30, 0, 0, time.UTC)
	writer, _ := hb.Port("clock")
	if err := writer.Write(clock.Name, clock.Message(at)); err != nil {
		t.Fatalf("write as clock: %v", err)
	}
	if v, err := h.port("sentinel").Read(clock.Name); err != nil || !v.Provided {
		t.Fatalf("the bus did not get the write: %+v %v", v, err)
	}
	reader, _ := hb.Port("sentinel")
	v, err := reader.Read(clock.Name)
	if err != nil || !v.Provided || v.Messages[0].(*msg.State).Values["minute"] != "2026-01-01T09:30Z" {
		t.Fatalf("read as checks: %+v %v", v, err)
	}
	seen := make(chan string, 4)
	stop, err := reader.Watch(clock.Name, func(v sio.Value) {
		m, _ := v.Messages[0].(*msg.State).Values["minute"].(string)
		seen <- m
	})
	if err != nil {
		t.Fatalf("watch as checks: %v", err)
	}
	if err := h.port("clock").Write(clock.Name, clock.Message(at.Add(time.Minute))); err != nil {
		t.Fatal(err)
	}
	select {
	case m := <-seen:
		if m != "2026-01-01T09:31Z" {
			t.Errorf("the watch got %q; want 2026-01-01T09:31Z", m)
		}
	case <-time.After(5 * time.Second): // a hang guard only
		t.Error("the watch got no write")
	}
	stop()
	if err := reader.Write(findingsSet, found("a.md", 1, "error"), found("b.md", 1, "warning")); err != nil {
		t.Fatal(err)
	}
	err = reader.Change(findingsSet, []string{"a.md"}, func(now []msg.Message) ([]msg.Message, error) {
		if len(now) != 1 {
			t.Errorf("the change got %d members; want the 1 of a.md", len(now))
		}
		return nil, nil
	})
	if v, cerr := reader.Count(findingsSet); err != nil || cerr != nil || v.Counts["error"] != 0 || v.Counts["warning"] != 1 {
		t.Errorf("the counts after a change of a.md: %v %v %v; want 1 warning", v.Counts, err, cerr)
	}
	vc, _ := hb.Port("vc")
	stopAnswer, err := vc.Answer("ids/take", func(msg.Message) ([]msg.Message, error) {
		return []msg.Message{&msg.Answer{Lines: []string{"REQ-7K3MQ"}}}, nil
	})
	if err != nil {
		t.Fatalf("answer as vc: %v", err)
	}
	defer stopAnswer()
	ask := &msg.Request{Kind: "ids/take", Args: map[string]any{"prefix": "REQ"}, Actor: "agent", Session: "s-41"}
	ms, err := h.port("agent").Call("ids/take", ask)
	if err != nil || len(ms) != 1 || ms[0].(*msg.Answer).Lines[0] != "REQ-7K3MQ" {
		t.Fatalf("a call on the bus to the part's responder: %v %v", ms, err)
	}
	caller, _ := hb.Port("agent")
	ms, err = caller.Call("ids/take", ask)
	if err != nil || len(ms) != 1 || ms[0].(*msg.Answer).Lines[0] != "REQ-7K3MQ" {
		t.Fatalf("a call as agent through the subjects: %v %v", ms, err)
	}
	var r *msg.Refusal
	if err := reader.Write("work/packages"); !errors.As(err, &r) {
		t.Errorf("checks wrote work/packages: %v; want a refusal", err)
	}
}

// A part that stops its responder, and a module host that goes, leave nothing behind on the workspace's bus: a call finds
// no responder at once. Else it would wait for a module that is gone.
func TestForwardedStopLeavesNoResponder(t *testing.T) {
	h := newHostRig(t)
	hb, end, err := newLocal(t, h.c).Forwarded(h.top, keptBus{h.bus}, "vc")
	if err != nil {
		t.Fatal(err)
	}
	vc, _ := hb.Port("vc")
	answer := func() func() {
		t.Helper()
		stop, err := vc.Answer("ids/take", func(msg.Message) ([]msg.Message, error) {
			return []msg.Message{&msg.Answer{Lines: []string{"REQ-1"}}}, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return stop
	}
	call := func(when string, answered bool) {
		t.Helper()
		_, err := h.port("agent").Call("ids/take", &msg.Request{Kind: "ids/take", Args: map[string]any{"prefix": "REQ"}, Actor: "agent", Session: "s-1"})
		var r *msg.Refusal
		if answered && err != nil || !answered && (!errors.As(err, &r) || !strings.Contains(r.Cause, "no responder answers ids/take")) {
			t.Errorf("%s: %v; want answered %v", when, err, answered)
		}
	}
	stop := answer()
	call("while it answers", true)
	stop()
	call("after its stop", false)
	answer()
	call("answered again", true)
	end()
	call("after the module host went", false)
}

// The integrator's test of MOD1.9.2: the module host's account reads and writes no workspace subject directly.
// Its token connects it to its own account only: a workspace's responder and values are out of its reach, and
// only the hub's host subjects answer it.
func TestHostReachesNoWorkspace(t *testing.T) {
	h := newHostRig(t)
	h.part()
	vc := h.port("vc")
	stop, err := vc.Answer("ids/take", func(msg.Message) ([]msg.Message, error) {
		return []msg.Message{&msg.Answer{Lines: []string{"REQ-7K3MQ"}}}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	if err := h.port("clock").Write(clock.Name, clock.Message(time.Date(2026, 1, 1, 9, 30, 0, 0, time.UTC))); err != nil {
		t.Fatal(err)
	}
	p := h.procs.Last(hostBin)
	if p == nil {
		t.Fatal("no module host started")
	}
	conn, err := h.f.Dial(p.Env[module.URLEnv], p.Env[module.TokenEnv])
	if err != nil {
		t.Fatalf("the module host's token: %v", err)
	}
	defer conn.Close()
	_, up := h.f.running()
	if in := users(up.srv); !slices.Contains(in, moduleUser+ModuleAccount(module.HostName, hostVersion)) {
		t.Fatalf("the module host's token connects to one of %q; want its own module account", in)
	}
	ws := Workspace(h.top)
	subject, _ := Subject(ws, "ids/take")
	if _, err := conn.Request(subject, []byte(`{}`), time.Second); !errors.Is(err, ErrNoResponders) {
		t.Errorf("the module host reached %s: %v", subject, err)
	}
	if _, err := conn.Bucket(BucketName(ws), Memory); err == nil {
		t.Error("the module host opens a bucket: its account keeps no values")
	}
	if _, err := conn.Request(module.ListSubject, nil, time.Second); err != nil {
		t.Errorf("the hub's host subjects do not answer the module host: %v", err)
	}
}

// The module host's version is a semantic version: the module SDK serves its names as a micro service, which
// refuses any other version, and the module host would then never start (MOD1.9.2, the first real run).
func TestHostVersionIsSemantic(t *testing.T) {
	if !regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$`).MatchString(hostVersion) {
		t.Errorf("the module host's version %q is no semantic version", hostVersion)
	}
}

// T1 (MOD1.9.3): a forwarded operation acts only as a module that the module host runs. Else a part, or what runs in
// its process, could write and answer as any module of SE.
func TestForwardRefusesAnotherInstance(t *testing.T) {
	h := newHostRig(t)
	hb, end, err := newLocal(t, h.c).Forwarded(h.top, keptBus{h.bus}, "clock", "vc")
	if err != nil {
		t.Fatal(err)
	}
	defer end()
	other, _ := hb.Port("sentinel") // a right instance of the wiring, and none of the module host
	watch := func(p sio.HubPort) error { _, err := p.Watch(clock.Name, func(sio.Value) {}); return err }
	answer := func(p sio.HubPort, name string) error {
		_, err := p.Answer(name, func(msg.Message) ([]msg.Message, error) {
			return []msg.Message{&msg.Answer{Lines: []string{"REQ-1"}}}, nil
		})
		return err
	}
	at := clock.Message(time.Date(2026, 1, 1, 9, 30, 0, 0, time.UTC))
	read := func(p sio.HubPort, name string) error { _, err := p.Read(name); return err }
	count := func(p sio.HubPort, name string) error { _, err := p.Count(name); return err }
	agent, _ := hb.Port("agent")
	for op, err := range map[string]error{
		"read":   read(other, clock.Name),
		"count":  count(other, findingsSet),
		"write":  other.Write(findingsSet, found("a.md", 1, "error")),
		"change": other.Change(findingsSet, []string{"a.md"}, func(now []msg.Message) ([]msg.Message, error) { return now, nil }),
		"watch":  watch(other),
		"answer": answer(other, "checks/run"),
		"call":   func() error { _, err := agent.Call("ids/take", takeID()); return err }(),
	} {
		var r *msg.Refusal
		if !errors.As(err, &r) || r.ID != errid.HubModuleOther || !strings.Contains(r.Cause, "the module host runs no module") || !strings.Contains(r.Expectation, "clock, vc") || r.Remedy == "" {
			t.Errorf("%s as another module: %v; want the refusal that names the modules of the module host", op, err)
		}
	}
	own, _ := hb.Port("clock")
	if err := own.Write(clock.Name, at); err != nil {
		t.Errorf("write as clock, which the module host runs: %v", err)
	}
	vc, _ := hb.Port("vc")
	if err := answer(vc, "ids/take"); err != nil {
		t.Errorf("answer as vc, which the module host runs: %v", err)
	}
	if v, err := h.port("sentinel").Count(findingsSet); err != nil || v.Counts["error"] != 0 {
		t.Errorf("the refused write came through: %+v %v", v.Counts, err)
	}
}

// A client that comes while the module host still starts, as the first command after the hub ended, reads what its parts
// write at their start: the hub gives it the workspace only then. A call waits for the parts by itself, and a read does not.
func TestTheFirstReadAfterAStartFindsTheParts(t *testing.T) {
	r := newRig(t, Record{}, nil)
	r.f.ModuleHost = []string{hostBin, module.HostName, "clock"}
	at := time.Date(2026, 1, 1, 9, 30, 0, 0, time.UTC)
	parts := map[string]module.Part{"clock": func(host module.Host) (func(), error) {
		host.Each(func(_ string, h sio.Hub) func() {
			if p, err := h.Port("clock"); err != nil || p.Write(clock.Name, clock.Message(at)) != nil {
				t.Error("the part cannot write its value")
			}
			return func() {}
		})
		return func() {}, nil
	}}
	gate, asked := make(chan struct{}), make(chan struct{})
	r.procs.Program(hostBin, func(p *FakeProc) int {
		<-gate
		return module.RunHost(p.Sys(), parts, p.Args[1:], nil)
	})
	go func() { // the program is there only when the client has asked for its workspace
		<-asked
		time.Sleep(50 * time.Millisecond)
		close(gate)
	}()
	r.start()
	close(asked)
	b, err := open(r.f, r.c, Workspace("/work/a"), "/work/a", embedded(t), Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	hub, _ := r.f.running()
	defer func() { // the end in order: a hub that is killed waits for its parts
		b.Close()
		hub.killing.Do(func() { close(hub.done) })
		<-hub.ended
	}()
	if v, err := portOf(t, b, "sentinel").Read(clock.Name); err != nil || !v.Provided {
		t.Errorf("the first read: %+v %v; want the value that the part wrote at its start", v, err)
	}
}

// A module host that hangs at its start holds the first clients for a while. A client that must answer soon, as a hook, says how long it
// can wait, and once the host had its time nobody waits for it.
func TestAModuleHostThatHangsHoldsNoClientForEver(t *testing.T) {
	r := newRig(t, testRecord(), nil)
	r.gate = make(chan struct{})
	r.start()
	wait := func(name string, most time.Duration) time.Duration {
		from, waited := r.c.Now(), make(chan time.Duration, 1)
		go func() { r.sup.Await(name, hostUpWait, most); waited <- r.c.Now().Sub(from) }()
		for {
			select {
			case took := <-waited:
				return took
			case <-time.After(time.Millisecond): // the wait may not have begun yet
				r.c.Advance(100 * time.Millisecond)
			}
		}
	}
	if took := wait("nobody", hostUpWait); took >= time.Second { // the clock moves by itself while the machine is busy
		t.Errorf("a name that nobody starts: %v", took)
	}
	if took := wait("echo", time.Second); took < time.Second || took >= hostUpWait-time.Second {
		t.Errorf("a client with one second waited %v", took)
	}
	if took := wait("echo", hostUpWait); took < 2*time.Second || took > hostUpWait {
		t.Errorf("a client with time waited %v; want what is left of %v", took, hostUpWait)
	}
	if took := wait("echo", hostUpWait); took >= time.Second {
		t.Errorf("a client after that time waited %v", took)
	}
}

// The register says how long the client can wait: half of the time that it has left.
func TestTheRegisterSaysHowLongTheClientCanWait(t *testing.T) {
	for ask, want := range map[string]time.Duration{`{}`: hostUpWait, `{"wait":"800ms"}`: 800 * time.Millisecond, `{"wait":"soon"}`: hostUpWait, `{"wait":"0s"}`: 0} {
		if got := waitIn([]byte(ask)); got != want {
			t.Errorf("%s: %v; want %v", ask, got, want)
		}
	}
}

// A panic of a watcher in the module host ends neither the process nor the watch: the next value comes, and a finding of the machine tells it.
func TestAPanicOfAWatcherInTheModuleHostIsTold(t *testing.T) {
	h := newHostRig(t)
	p, err := h.part().Port("sentinel")
	if err != nil {
		t.Fatal(err)
	}
	got := make(chan int, 2)
	n := 0
	if _, err := p.Watch(clock.Name, func(sio.Value) {
		n++
		got <- n
		if n == 1 {
			panic("planted")
		}
	}); err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 1, 1, 9, 30, 0, 0, time.UTC)
	for i := range 2 {
		if err := h.port("clock").Write(clock.Name, clock.Message(at.Add(time.Duration(i)*time.Minute))); err != nil {
			t.Fatal(err)
		}
		select {
		case <-got:
		case <-time.After(5 * time.Second): // a hang guard only
			t.Fatalf("the value %d did not come", i+1)
		}
	}
	select {
	case f := <-h.found:
		if f.Rule != string(errid.HubPartPanic) || !strings.Contains(f.Cause, "planted") {
			t.Errorf("the finding %+v; want the panic", f)
		}
	case <-time.After(5 * time.Second): // a hang guard only
		t.Error("nobody told of the panic")
	}
}
