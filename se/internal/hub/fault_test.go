package hub

import (
	"strings"
	"testing"
	"time"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/module"
	"se/internal/module/host"
	"se/internal/msg"
)

// takeID is an ask of ids/take, which the instance agent calls and vc answers.
func takeID() msg.Message {
	return &msg.Request{Kind: "ids/take", Args: map[string]any{"prefix": "REQ"}, Actor: "agent", Session: "s-41"}
}

// getDoc is an ask of doc/get, which the instance agent calls and sedoc answers. Its contract gives no wait of its own.
func getDoc() msg.Message {
	return &msg.Request{Kind: "doc/get", Args: map[string]any{"path": "docs/a.md"}, Actor: "agent", Session: "s-41"}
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

// waits comes back when the watch over a part waits.
func waits(t *testing.T, c waitClock) {
	t.Helper()
	select {
	case <-c.made:
	case <-time.After(5 * time.Second): // a hang guard only
		t.Fatal("nothing watches the responder")
	}
}

// A responder that does not come back is told as stuck once its limit is over, and not before: the guard after 3 s,
// for a hook waits 2 s, any other name after 30 s more than its callers wait.
func TestAStuckResponderIsTold(t *testing.T) {
	names, err := embedded(t).Checker.Names()
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]time.Duration{"sentinel/check": 3 * time.Second, "doc/get": 30 * time.Second,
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
	if _, err := portOf(t, b, "sedoc").Answer("doc/get", func(msg.Message) ([]msg.Message, error) { <-never; return nil, nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := portOf(t, b, "agent").Call("doc/get", getDoc()); err == nil {
		t.Error("a stuck responder answered")
	}
	waits(t, c)
	c.Advance(time.Hour) // the machine slept: that is one of the waits, and the part did not run
	waits(t, c)          // the watch goes on after the sleep, however many waits there are
	if len(told) != 0 {
		t.Error("told as stuck after a sleep alone")
	}
	c.Advance(30 * time.Second / pauses)
	for range pauses - 2 {
		waits(t, c)
		if len(told) != 0 {
			t.Error("told as stuck before its limit")
		}
		c.Advance(30 * time.Second / pauses)
	}
	if f := fault(t, told); f.Name != "doc/get" || !f.Stuck {
		t.Errorf("told %+v; want doc/get stuck", f)
	}
}

// Slow is not dead. A part that works gets its time again and again: it is told once that it takes long, and it is not stuck. Once
// it does nothing any more it is stuck, and so is one that works for ever. The sentinel has the time of its contract and no more, for a tool call
// waits for it. Before, each part that took 30 s longer than its callers wait was ended, and began again from nothing.
//
// serves: Q17.g
func TestAPartThatWorksIsNotStuck(t *testing.T) {
	works := func(t *testing.T, name string, m msg.Message, instance, asks string) (waitClock, chan Fault, chan bool) {
		c := waitClock{Fake: clock.NewFake(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)), made: make(chan time.Duration, 8)}
		told, say := make(chan Fault, 4), make(chan bool, 1) // what the part says when the hub asks
		b, err := OpenStatic(NewStatic(clock.Real{}), c, "test", embedded(t), Options{Wait: 50 * time.Millisecond, Fault: func(f Fault) { told <- f },
			Works: func(of string, within time.Duration) bool { return <-say && of == name && within == stuckWait }})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(b.Close)
		never := make(chan struct{})
		t.Cleanup(func() { close(never) })
		if _, err := portOf(t, b, instance).Answer(name, func(msg.Message) ([]msg.Message, error) { <-never; return nil, nil }); err != nil {
			t.Fatal(err)
		}
		if _, err := portOf(t, b, asks).Call(name, m); err == nil || !strings.Contains(err.Error(), "no answer within") {
			t.Fatalf("the ask: %v", err)
		}
		return c, told, say
	}
	next := func(t *testing.T, c waitClock, limit time.Duration) { // the whole limit, in its parts
		t.Helper()
		for left := pauses; left > 0; {
			select {
			case d := <-c.made:
				if d == limit/pauses { // else it is a wait of the bus
					c.Advance(d)
					left--
				}
			case <-time.After(5 * time.Second): // a hang guard only
				t.Fatal("nothing watches the responder")
			}
		}
	}
	t.Run("it works, and then not", func(t *testing.T) {
		c, told, say := works(t, "doc/get", getDoc(), "sedoc", "agent")
		next(t, c, stuckWait)
		say <- true
		if f := fault(t, told); !f.Slow || f.Stuck || !strings.Contains(f.Cause, "still works after 30s") {
			t.Errorf("told %+v; want that it takes long", f)
		}
		for i := range 21 {
			next(t, c, stuckWait)
			say <- i < 20
		}
		if f := fault(t, told); !f.Stuck || f.Cause != "it did not come back within 11m0s" {
			t.Errorf("told %+v; want it stuck after its last work", f)
		}
	})
	t.Run("it works for ever", func(t *testing.T) {
		c, told, say := works(t, "doc/get", getDoc(), "sedoc", "agent")
		for i := range slowMost / stuckWait {
			next(t, c, stuckWait)
			if i < slowMost/stuckWait-1 { // it is not asked the last time
				say <- true
			}
		}
		if a, b := fault(t, told), fault(t, told); !a.Slow || !b.Stuck || !strings.Contains(b.Cause, slowMost.String()) {
			t.Errorf("told %+v and %+v; want it slow, and stuck after %s", a, b, slowMost)
		}
	})
	t.Run("the sentinel", func(t *testing.T) {
		a := &msg.Action{Actor: "agent", Via: "hook", Tool: "Bash", Args: []string{}, Paths: []string{}, Session: "s-41"}
		c, told, _ := works(t, "sentinel/check", a, "sentinel", "agent")
		next(t, c, 3*time.Second)
		if f := fault(t, told); !f.Stuck || !strings.Contains(f.Cause, "3s") {
			t.Errorf("told %+v; want it stuck after its 3 s", f)
		}
	})
}

// The hub asks the program of a part whether it works in the project: it does while a program of it runs there. A program that does not
// answer works no more, and a slow part is a warning that goes when it comes back.
//
// serves: Q17.g
func TestTheHubAsksWhetherAPartWorks(t *testing.T) {
	h := newHostRig(t)
	var s forwards
	s.add(module.HostName, h.fwd)
	h.part()
	is := func(name, top string) bool { return s.works(name, module.Works{Top: top, Within: time.Nanosecond}) }
	if is(module.HostName, h.top) {
		t.Error("nothing runs, and the module host works")
	}
	ended := h.work.Program(h.top)
	if !is(module.HostName, h.top) || is(module.HostName, "/work/b") || is("other", h.top) {
		t.Error("a program runs in one project of one component; the answers say something else")
	}
	ended()

	m := newMachineRig(t)
	m.ph.hosted = func(_, name string) string { return map[string]string{"doc/get": "modules"}[name] }
	var asked []string
	m.ph.asked = func(program string, w module.Works) bool { asked = append(asked, program+" "+w.Top); return true }
	of := m.ph.works("a", "/w/a")
	if !of("doc/get", time.Second) || of("vc/read", time.Second) || len(asked) != 1 || asked[0] != "modules /w/a" {
		t.Errorf("asked %v; want the program of the part, and this daemon for its own", asked)
	}
	back, id := make(chan struct{}), string(errid.HubPartSlow)+"@doc/get@a"
	m.ph.fault("a")(Fault{Name: "doc/get", Slow: true, Back: back, Cause: "it still works after 30s"})
	m.ph.machine.mu.Lock()
	f := m.ph.machine.list[id]
	m.ph.machine.mu.Unlock()
	if f.Severity != "warning" || !strings.Contains(f.Cause, "takes long") {
		t.Errorf("a slow part: %+v", f)
	}
	close(back)
	for end := time.Now().Add(5 * time.Second); ; time.Sleep(time.Millisecond) {
		m.ph.machine.mu.Lock()
		_, there := m.ph.machine.list[id]
		m.ph.machine.mu.Unlock()
		if !there {
			break
		}
		if time.Now().After(end) { // a hang guard only
			t.Fatal("the part came back, and SE still says that it takes long")
		}
	}
}

// A panic of a watcher does not end the watch: the fault is told, and the next write is delivered.
func TestAPanicOfAWatcherIsTold(t *testing.T) {
	b, _, told := faultBus(t)
	n := 0
	if _, err := portOf(t, b, "sentinel").Watch(clock.Name, func(sio.Value) {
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
	if err := host.Caught(func() { _, err = h.port("agent").Call("ids/take", takeID()) }); err != nil {
		t.Fatalf("the panic reached the process: %v", err)
	}
	if err == nil || !strings.Contains(err.Error(), "planted") {
		t.Errorf("the ask that panics: %v; want a refusal with the panic", err)
	}
}

// A module that cannot start, or whose hello does not fit, is told too: it stays down until the installer repairs it.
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
	m.ph.endHost = func(_ string, _ time.Time, first func()) { first() }
	m.ph.down("modules", "panic: planted", true)
	m.ph.fault("a")(Fault{Name: "doc/get", Stuck: true, Cause: "late"})
	m.ph.fault("a")(Fault{Name: "sentinel/check", Stuck: true, Cause: "late"})
	m.ph.up("echo") // another program
	m.ph.up("modules")
	for id, want := range map[string]string{"hub-003@modules": "warning", "hub-002@doc/get@a": "warning",
		"hub-002@sentinel/check@a": "critical"} {
		if got := m.ph.machine.list[id].Severity; got != want {
			t.Errorf("%s is %q after the module host came back; want %s", id, got, want)
		}
	}
}

// serves: Q17.f
// A module that hangs is stuck in each project that asks it. The first fault ends it; the others got their ask before the next process
// started, so they leave that one alone. Else three projects would take the module away for a minute.
func TestOneHangIsOneFault(t *testing.T) {
	r := newRig(t, testRecord(), nil)
	const name = "echo"
	up := make(chan string, 4)
	said := make(chan string, 4)
	r.tune = func(c *SuperviseConfig) {
		c.Down = func(_, text string, _ bool) { said <- text }
		c.Up = func(n string) {
			if n == name { // the record holds another module too
				up <- n
			}
		}
	}
	r.start()
	<-up
	held, told := r.c.Now(), 0
	r.sup.End(name, held, func() { told++ })
	<-up
	r.c.Advance(time.Second)
	r.sup.End(name, held.Add(-time.Second), func() { told++ })
	if n := r.sup.Faults(name, testRecord().Components[0].Version); told != 1 || n != 1 {
		t.Errorf("told %d times, %d faults; want one of each", told, n)
	}
	if got := <-said; got != "SE ended it, for a part of it did not come back" {
		t.Errorf("the end says %q; want that SE did it", got)
	}
}
