package hub

import (
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/module"
	"se/internal/msg"
)

// takeID is an ask of ids/take, which the instance agent calls and vc answers.
func takeID() msg.Message {
	return &msg.Request{Kind: "ids/take", Args: map[string]any{"prefix": "REQ"}, Actor: "agent", Session: "s-41"}
}

// line is the answer of a responder that works.
func line(s string) ([]msg.Message, error) {
	return []msg.Message{&msg.Answer{Lines: []string{s}}}, nil
}

// A part of the module host answers again once a crashed process was started again: what the dead process served
// ends with it, so the new one is not refused as a second responder. The crash is told, with its text.
func TestPartsAnswerAfterACrash(t *testing.T) {
	h := newHostRig(t)
	var down []string
	h.sup.c.Gone = func(string) { h.fwd.reset() }
	h.sup.c.Down = func(name, text string, broken bool) { down = append(down, name+": "+text) }
	serve := func() {
		p, err := h.part().Port("vc")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := p.Answer("ids/take", func(msg.Message) ([]msg.Message, error) { return line("REQ-7K3MQ") }); err != nil {
			t.Fatalf("the part does not answer: %v", err)
		}
	}
	serve()
	h.procs.Last(hostBin).Crash(2, "panic: planted")
	serve()
	if ms, err := h.port("agent").Call("ids/take", takeID()); err != nil || len(ms) != 1 {
		t.Errorf("after the crash: %v %v; want the answer of the new process", ms, err)
	}
	if len(down) != 1 || down[0] != "modules: panic: planted" {
		t.Errorf("told %v; want the one crash with its text", down)
	}
}

// An ask that a part held when its process ended is refused at once: it does not wait for its time.
func TestACrashAnswersTheAskItHeld(t *testing.T) {
	h := newHostRig(t)
	h.sup.c.Gone = func(string) { h.fwd.reset() }
	p, err := h.part().Port("vc")
	if err != nil {
		t.Fatal(err)
	}
	took, never := make(chan struct{}), make(chan struct{})
	defer close(never)
	if _, err := p.Answer("ids/take", func(msg.Message) ([]msg.Message, error) { close(took); <-never; return line("late") }); err != nil {
		t.Fatal(err)
	}
	got := make(chan error, 1)
	go func() { _, err := h.port("agent").Call("ids/take", takeID()); got <- err }()
	<-took
	h.procs.Last(hostBin).Crash(2, "panic: planted")
	select {
	case err := <-got:
		if err == nil || !strings.Contains(err.Error(), "stopped while it answered") {
			t.Errorf("the ask in the crash: %v; want a refusal that says the part stopped", err)
		}
	case <-time.After(5 * time.Second): // a hang guard only
		t.Error("the ask in the crash still waits")
	}
}

// faultBus is a static bus on a fake clock whose faults go to the channel.
func faultBus(t *testing.T) (*Bus, waitClock, chan Fault) {
	t.Helper()
	c := waitClock{Fake: clock.NewFake(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)), made: make(chan time.Duration, 1)}
	told := make(chan Fault, 4)
	b, err := OpenStatic(NewStatic(clock.Real{}), c, "test", embedded(t), Options{Wait: 50 * time.Millisecond,
		Fault: func(f Fault) { told <- f }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	return b, c, told
}

func fault(t *testing.T, told chan Fault) Fault {
	t.Helper()
	select {
	case f := <-told:
		return f
	case <-time.After(5 * time.Second): // a hang guard only
		t.Fatal("no fault was told")
		return Fault{}
	}
}

// A panic of a responder costs the ask that caused it: the caller gets a refusal with the panic, the fault is told,
// and the next ask is answered.
func TestAPanicOfAResponderIsARefusal(t *testing.T) {
	b, _, told := faultBus(t)
	n := 0
	if _, err := portOf(t, b, "vc").Answer("ids/take", func(msg.Message) ([]msg.Message, error) {
		if n++; n == 1 {
			panic("planted")
		}
		return line("REQ-7K3MQ")
	}); err != nil {
		t.Fatal(err)
	}
	_, err := portOf(t, b, "agent").Call("ids/take", takeID())
	if err == nil || !strings.Contains(err.Error(), "planted") {
		t.Errorf("the ask that panics: %v; want a refusal with the panic", err)
	}
	if f := fault(t, told); f.Name != "ids/take" || f.Stuck || !strings.Contains(f.Cause, "planted") {
		t.Errorf("told %+v; want the panic of ids/take", f)
	}
	if _, err := portOf(t, b, "agent").Call("ids/take", takeID()); err != nil {
		t.Errorf("the next ask: %v; want its answer", err)
	}
}

// A responder that does not come back is told as stuck once its limit is over, and not before: the guard after 3 s,
// for a hook waits 2 s, any other name after 30 s more than its callers wait.
func TestAStuckResponderIsTold(t *testing.T) {
	names, err := embedded(t).Checker.Names()
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]time.Duration{"guard/check": 3 * time.Second, "ids/take": 30 * time.Second,
		"retro/run": 10*time.Minute + 30*time.Second} {
		if got := stuckAfter(names[name]); got != want {
			t.Errorf("%s is stuck after %s; want %s", name, got, want)
		}
	}
	for name, n := range names { // one source: the wait of the contract. Nothing is stuck while a caller waits
		if n.Kind == msg.KindRequest && (stuckAfter(n) <= callWait(n, PartWait) || stuckAfter(n) <= n.Wait) {
			t.Errorf("%s is stuck after %s, and its callers wait %s", name, stuckAfter(n), callWait(n, PartWait))
		}
	}
	h, _ := newMachineRig(t).ph.workspace("/w/a")
	if got, want := askLimit(h, "retro/run"), stuckAfter(names["retro/run"]); got <= want {
		t.Errorf("the hub waits %s for a retro of the module host; want more than %s, after which it is stuck", got, want)
	}
	b, c, told := faultBus(t)
	never := make(chan struct{})
	defer close(never)
	if _, err := portOf(t, b, "vc").Answer("ids/take", func(msg.Message) ([]msg.Message, error) { <-never; return nil, nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := portOf(t, b, "agent").Call("ids/take", takeID()); err == nil {
		t.Error("a stuck responder answered")
	}
	select {
	case <-c.made:
	case <-time.After(5 * time.Second): // a hang guard only
		t.Fatal("nothing watches the responder")
	}
	c.Advance(29 * time.Second)
	if len(told) != 0 {
		t.Error("told as stuck before its limit")
	}
	c.Advance(2 * time.Second)
	if f := fault(t, told); f.Name != "ids/take" || !f.Stuck {
		t.Errorf("told %+v; want ids/take stuck", f)
	}
}

// A panic of a watcher does not end the watch: the fault is told, and the next write is delivered.
func TestAPanicOfAWatcherIsTold(t *testing.T) {
	b, _, told := faultBus(t)
	n := 0
	if _, err := portOf(t, b, "checks").Watch(clock.Name, func(sio.Value) {
		if n++; n == 1 {
			panic("planted")
		}
	}); err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 1, 1, 9, 30, 0, 0, time.UTC)
	for i := range 2 {
		if err := portOf(t, b, "clock").Write(clock.Name, clock.Message(at.Add(time.Duration(i)*time.Minute))); err != nil {
			t.Fatal(err)
		}
	}
	if f := fault(t, told); f.Name != clock.Name || !strings.Contains(f.Cause, "planted") {
		t.Errorf("told %+v; want the panic of the watch of clock/minute", f)
	}
	if n != 2 {
		t.Errorf("the watcher got %d writes; want 2", n)
	}
}

// Three crashes within a minute are told as broken.
func TestABrokenModuleIsTold(t *testing.T) {
	r := newRig(t, testRecord(), nil)
	told := make(chan bool, 4)
	r.tune = func(c *SuperviseConfig) { c.Down = func(name, _ string, broken bool) { told <- broken } }
	r.start()
	for i := range maxFaults {
		p := r.procs.Last(echoBin)
		p.Crash(2, "boom")
		if got := <-told; got != (i == maxFaults-1) {
			t.Errorf("crash %d told broken %v", i+1, got)
		}
	}
}

// A panic of a part in the module host is a refusal too: one bad ask does not end the parts of every module.
func TestAPanicInTheModuleHostIsARefusal(t *testing.T) {
	h := newHostRig(t)
	p, err := h.part().Port("vc")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Answer("ids/take", func(msg.Message) ([]msg.Message, error) { panic("planted") }); err != nil {
		t.Fatal(err)
	}
	if err := module.Caught(func() { _, err = h.port("agent").Call("ids/take", takeID()) }); err != nil {
		t.Fatalf("the panic reached the process: %v", err)
	}
	if err == nil || !strings.Contains(err.Error(), "planted") {
		t.Errorf("the ask that panics: %v; want a refusal with the panic", err)
	}
}

// A module that cannot start, or whose hello does not fit, is told too.
func TestAModuleThatDoesNotStartIsTold(t *testing.T) {
	told := make(chan string, 4)
	down := func(name, text string, broken bool) {
		if broken {
			told <- name + ": " + text
		}
	}
	wantTold := func(want string) {
		t.Helper()
		select {
		case got := <-told:
			if !strings.Contains(got, want) {
				t.Errorf("told %q; want one that %s", got, want)
			}
		case <-time.After(5 * time.Second): // a hang guard only
			t.Fatalf("nobody told of a module that %s", want)
		}
	}
	missing := testRecord()
	missing.Components[0].Program = "/no/such/program"
	r := newRig(t, missing, nil)
	r.tune = func(c *SuperviseConfig) { c.Down = down }
	r.start()
	wantTold("does not start")
	wrong := newRig(t, testRecord(), nil)
	wrong.tune = func(c *SuperviseConfig) { c.Down = down }
	wrong.procs.Program(echoBin, wrong.echoMain([]string{"echo/other"}, nil))
	wrong.start()
	wantTold("said hello with")
}

// A program file can be away for a moment, as while an install writes it. The start that failed is tried again, and the module
// answers then. The guard is tried each second, however long the file is away.
func TestAStartThatFailedIsTriedAgain(t *testing.T) {
	rec := testRecord()
	rec.Components[0].Program = "/se/away"
	r := newRig(t, rec, nil)
	r.tune = vital
	r.start()
	if r.procs.Started("/se/away") != 0 {
		t.Fatal("the file is there")
	}
	for range 8 { // no try finds it
		r.c.Sleep(time.Second)
		r.sup.Tick()
	}
	r.procs.Program("/se/away", r.echoMain([]string{"echo/ask"}, nil))
	r.c.Sleep(time.Second)
	r.sup.Tick()
	if n := r.procs.Started("/se/away"); n != 1 {
		t.Fatalf("a second after the file came the program was started %d times; want 1", n)
	}
	if a := answered(t, r.client("ws-a", ""), "ws-a", "echo/ask", `"hi"`); !strings.Contains(a, `"hi"`) {
		t.Errorf("the module answers %q", a)
	}
}

// A new guard starts while the old one still ends, and finds its lock: it is tried again in a moment, not after seconds.
func TestAVitalProgramWaitsForNoLongEnd(t *testing.T) {
	r := newRig(t, testRecord(), nil)
	up := make(chan string, 8)
	r.tune = func(c *SuperviseConfig) { vital(c); c.Up = func(name string) { up <- name } }
	r.procs.Hold(module.LockPath("/run", "echo", echoV))
	r.start()
	from := r.c.Now()
	for n := 1; n <= 5; n++ {
		if err := waitFor(func() bool { r.c.Sleep(vitalWait / 5); return r.procs.Started(echoBin) > n }); err != nil {
			t.Fatalf("after %d held starts nobody tried again", n)
		}
	}
	if d := r.c.Now().Sub(from); d > time.Second {
		t.Errorf("five tries took %s; want less than a second", d)
	}
	r.procs.Free(module.LockPath("/run", "echo", echoV))
	if err := waitFor(func() bool { r.c.Sleep(vitalWait); return len(up) > 0 }); err != nil {
		t.Error("the old copy has ended, and the program does not run")
	}
}

// A guard that ends before its hello again and again does not start: SE says so, and its next try waits for longer than the socket of the
// door stays open (localdoor.Held). So a call hears at once that nobody checks it, in place of a wait of two seconds.
func TestAVitalProgramThatDoesNotStartHoldsNoCall(t *testing.T) {
	r := newRig(t, testRecord(), nil)
	told := make(chan bool, 64)
	r.tune = func(c *SuperviseConfig) { vital(c); c.Down = func(_, _ string, broken bool) { told <- broken } }
	r.procs.Program(echoBin, func(*FakeProc) int { return 3 })
	r.start()
	for range maxFaults {
		<-told
	}
	was, from := r.procs.Started(echoBin), r.c.Now()
	if err := waitFor(func() bool { r.c.Sleep(vitalWait); return r.procs.Started(echoBin) > was }); err != nil {
		t.Fatal("nobody tried again")
	}
	if d := r.c.Now().Sub(from); d < deafWait/2 {
		t.Errorf("the next try came after %s; want about %s", d, deafWait)
	}
}

// vital makes the first component of the record one that is started again at once. No record on the disk can say it.
func vital(c *SuperviseConfig) { c.Record.Components[0].vital = true }

// The guard has no pause after its third fault in a minute, as another module has.
func TestAVitalProgramHasNoPause(t *testing.T) {
	r := newRig(t, testRecord(), nil)
	r.tune = vital
	r.start()
	for n := 1; n <= 2*maxFaults; n++ {
		if err := waitFor(func() bool { return r.procs.Started(echoBin) >= n }); err != nil {
			t.Fatalf("after %d crashes in a moment nobody started the program again", n-1)
		}
		r.procs.Last(echoBin).Kill()
		if n >= maxFaults {
			from := r.c.Now()
			if err := waitFor(func() bool { r.c.Sleep(vitalWait); return r.procs.Started(echoBin) > n }); err != nil || r.c.Now().Sub(from) >= brokenFor/2 {
				t.Fatalf("after %d crashes the program waits %s; %v", n, r.c.Now().Sub(from), err)
			}
		}
	}
}

// A daemon that leaves closes the bus of a stuck part: an ask of the daemon itself that waits for the part, as each hook
// that waits for the guard, ends at once. A part that came back keeps its bus.
func TestTheAsksOfAStuckPartEndWithItsBus(t *testing.T) {
	b, err := OpenStatic(NewStatic(clock.Real{}), clock.Real{}, "test", embedded(t), Options{Wait: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	took, never := make(chan struct{}), make(chan struct{})
	defer close(never)
	if _, err := portOf(t, b, "vc").Answer("ids/take", func(msg.Message) ([]msg.Message, error) { close(took); <-never; return line("late") }); err != nil {
		t.Fatal(err)
	}
	got := make(chan error, 1)
	go func() { _, err := portOf(t, b, "agent").Call("ids/take", takeID()); got <- err }()
	<-took
	p := &partHost{buses: map[string]*Bus{"a": b}}
	back := make(chan struct{})
	close(back)
	p.drop([]stuck{{workspace: "a", back: back}})
	if p.buses["a"] == nil {
		t.Error("the bus of a part that came back is closed")
	}
	p.drop([]stuck{{workspace: "a", back: never}})
	select {
	case err := <-got:
		if err == nil {
			t.Error("the stuck part answered")
		}
	case <-time.After(5 * time.Second): // a hang guard only
		t.Error("the ask still waits for the stuck part")
	}
}

// A module that serves again is told, so its critical finding becomes a warning; what the daemon itself has stuck
// stays critical.
func TestAFindingEndsWithItsFault(t *testing.T) {
	r := newRig(t, testRecord(), nil)
	up := make(chan string, 4)
	r.tune = func(c *SuperviseConfig) { c.Up = func(name string) { up <- name } }
	r.start()
	select {
	case <-up:
	case <-time.After(5 * time.Second): // a hang guard only
		t.Fatal("nobody told that the module serves")
	}
	m := newMachineRig(t)
	m.ph.again = make(chan stuck, 1)
	m.ph.hosted = func(_, name string) string { return map[string]string{"doc/get": "modules"}[name] }
	m.ph.endHost = func(string) {}
	m.ph.down("modules", "panic: planted", true)
	m.ph.fault("a")(Fault{Name: "doc/get", Stuck: true, Cause: "late"})
	m.ph.fault("a")(Fault{Name: "guard/check", Stuck: true, Cause: "late"})
	m.ph.up("echo") // another program
	m.ph.up("modules")
	for id, want := range map[string]string{"hub-003@modules": "warning", "hub-002@doc/get@a": "warning",
		"hub-002@guard/check@a": "critical"} {
		if got := m.ph.machine.list[id].Severity; got != want {
			t.Errorf("%s is %q after the module host came back; want %s", id, got, want)
		}
	}
}
