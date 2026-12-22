package hub

import (
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/module"
	"se/internal/msg"
	"se/internal/msg/kit"
)

// box is a machine in memory: its folders, its lock and its ports. Its programs are residents in goroutines.
type box struct {
	mu     sync.Mutex
	disk   map[string]*files.Fake
	locked bool
	doors  map[int]*memDoor // port -> the door that listens there; nil: a socket that no one serves now
	ports  int
	pids   int
	spawns int
	stamp  string // the stamp of the program file
	bad    bool   // the new build does not get ready
	parts  []NamedPart
	idle   time.Duration
	ends   chan error
	stop   chan struct{}
}

func newBox(t *testing.T, parts ...NamedPart) *box {
	b := &box{disk: map[string]*files.Fake{}, doors: map[int]*memDoor{}, stamp: "1", idle: time.Hour, parts: parts,
		ends: make(chan error, 8), stop: make(chan struct{})}
	t.Cleanup(func() { close(b.stop) })
	return b
}

// memFiles is a folder of the box; one use at a time.
type memFiles struct {
	sio.Files
	mu *sync.Mutex
}

func (f memFiles) Read(p string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Files.Read(p)
}

func (f memFiles) Write(p string, b []byte, by string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Files.Write(p, b, by)
}

func (f memFiles) Remove(p, by string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Files.Remove(p, by)
}

func (f memFiles) Head(p, first, by string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Files.Head(p, first, by)
}

// proc is one process of the box (sio.Process).
type proc struct {
	b   *box
	pid int
}

func (proc) Exe() (string, error) { return "/bin/se", nil }
func (p proc) Pid() int           { return p.pid }
func (p proc) Detached(string, []string, []string) error {
	p.b.mu.Lock()
	p.b.spawns++
	p.b.mu.Unlock()
	p.b.run(nil)
	return nil
}

// memDoor is the local door in memory. A post on a paused door waits for the next door on its port, as at a socket.
type memDoor struct {
	b     *box
	port  int
	token string
	bus   func(string, []byte) []byte
	runs  sync.WaitGroup
}

func (d *memDoor) At() (int, string) { return d.port, d.token }

func (d *memDoor) Pause(time.Duration) error {
	d.b.put(d.port, nil)
	d.runs.Wait()
	return nil
}

func (d *memDoor) Close() {
	d.b.mu.Lock()
	defer d.b.mu.Unlock()
	if d.b.doors[d.port] == d {
		delete(d.b.doors, d.port)
	}
}

func (b *box) put(port int, d *memDoor) {
	b.mu.Lock()
	b.doors[port] = d
	b.mu.Unlock()
}

// memNext is a successor in memory.
type memNext struct{ state, serving chan []byte }

func (n memNext) Give(s []byte) error {
	n.state <- s
	<-n.serving
	return nil
}

// folder gives the files of the folder dir.
func (b *box) folder(dir string) memFiles {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.disk[dir] == nil {
		b.disk[dir] = files.NewFake(files.Rules{Owners: files.Owners{standingFile: owner, claimFile: owner, madeFile: owner}})
	}
	return memFiles{b.disk[dir], &b.mu}
}

// lock is the machine's TryLock.
func (b *box) lock(string) (func(), bool, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.locked {
		return nil, true, nil
	}
	b.locked = true
	return func() { b.mu.Lock(); b.locked = false; b.mu.Unlock() }, false, nil
}

// post is a client's post on the door at port.
func (b *box) post(port int, token, route string, body []byte, wait time.Duration) ([]byte, error) {
	for end := time.Now().Add(wait); time.Now().Before(end); time.Sleep(time.Millisecond) {
		b.mu.Lock()
		d, bound := b.doors[port]
		if d != nil {
			d.runs.Add(1)
		}
		b.mu.Unlock()
		if !bound {
			return nil, ErrDown
		}
		if d != nil {
			defer d.runs.Done()
			if d.token != token {
				return nil, ErrDown
			}
			return d.bus(strings.TrimPrefix(route, Route+"/"), body), nil
		}
	}
	return nil, errors.New("no answer")
}

// doorsOf gives the doors of the process pid of the box.
func (b *box) doorsOf(pid int) Doors {
	return Doors{Clock: clock.Real{}, Process: proc{b, pid}, Lock: b.lock, Post: b.post,
		Files:   func(dir string, _ map[string]string) sio.Files { return b.folder(dir) },
		Program: func() string { b.mu.Lock(); defer b.mu.Unlock(); return b.stamp },
		Door: func(_ module.Host, bus func(string, []byte) []byte, from *State) (Door, error) {
			d := &memDoor{b: b, bus: bus}
			if from != nil {
				d.port, d.token = from.Port, from.Token
			} else {
				b.mu.Lock()
				b.ports++
				d.port, d.token = 40000+b.ports, newToken()
				b.mu.Unlock()
			}
			b.put(d.port, d)
			return d, nil
		},
		Succeed: func(Door) (Successor, error) {
			if b.bad {
				return nil, errors.New("it ended before it was warm")
			}
			n := memNext{make(chan []byte), make(chan []byte)}
			b.run(&Take{State: func() ([]byte, error) { return <-n.state, nil }, Serving: func() { close(n.serving) }})
			return n, nil
		}}
}

// run runs a resident in a goroutine.
func (b *box) run(take *Take) {
	b.mu.Lock()
	b.pids++
	pid := 1000 + b.pids
	b.mu.Unlock()
	go func() { b.ends <- Serve("/run", b.idle, b.stop, b.doorsOf(pid), b.parts, take) }()
}

// client gives the client of a short se process in the project at top.
func (b *box) client(top string, env map[string]string) *Client {
	return NewClient(b.machine(), clock.Real{}, env, top)
}

func (b *box) machine() Real {
	return Real{Dir: "/run", Exe: "/bin/se", Args: []string{"hub"}, Doors: b.doorsOf(1)}
}

func (b *box) count() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.spawns
}

func (b *box) standing() Standing {
	st, _ := b.machine().Standing()
	return st
}

// install replaces the program file.
func (b *box) install() {
	b.mu.Lock()
	b.stamp = "2"
	b.mu.Unlock()
}

// guardPart answers guard/check by check: a part of the resident.
func guardPart(check func(h sio.Hub, a *msg.Action) ([]msg.Message, error)) NamedPart {
	return NamedPart{"guard", func(h module.Host) (func(), error) {
		h.Each(func(_ string, hb sio.Hub) func() {
			p, err := hb.Port("process")
			if err != nil {
				panic(err)
			}
			stop, err := p.Answer("guard/check", func(m msg.Message) ([]msg.Message, error) { return check(hb, m.(*msg.Action)) })
			if err != nil {
				panic(err)
			}
			return stop
		})
		return nil, nil
	}}
}

// action asks the guard about the tool, as the agent.
func action(t *testing.T, h sio.Hub, tool string) error {
	t.Helper()
	a := one(t, "action/a-force-push-by-the-agent.yaml").(*msg.Action)
	a.Tool = tool
	_, err := portOf(t, h, "agent").Call("guard/check", a)
	return err
}

// The first client starts the resident, a second one joins it. A client reads the default, writes, reads the write of
// another client and calls a part; another workspace sees none of it.
func TestClientsShareTheResident(t *testing.T) {
	b := newBox(t, guardPart(func(sio.Hub, *msg.Action) ([]msg.Message, error) {
		return kit.Load(t, "verdict/a-force-push-refused.yaml"), nil
	}))
	first, second := b.client("/work/a", nil), b.client("/work/a", nil)
	if v, err := portOf(t, first, "agent").Read("work/state"); err != nil || v.Provided || len(v.Messages) != 1 {
		t.Fatalf("the default through the door: %+v %v", v, err)
	}
	if err := portOf(t, first, "work").Write("work/state", one(t, "state/se-status.yaml")); err != nil {
		t.Fatal(err)
	}
	v, err := portOf(t, second, "agent").Read("work/state")
	if err != nil || !v.Provided || msg.StampOf(v.Messages[0]).Source != "work" {
		t.Errorf("another client reads: %+v %v; want the write with its stamp", v, err)
	}
	a, err := portOf(t, second, "agent").Call("guard/check", one(t, "action/a-force-push-by-the-agent.yaml"))
	if err != nil || len(a) != 1 || a[0].(*msg.Verdict).Allow {
		t.Errorf("a call of a part: %+v %v", a, err)
	}
	if v, err := portOf(t, b.client("/work/b", nil), "agent").Read("work/state"); err != nil || v.Provided {
		t.Errorf("another workspace reads the value: %+v %v", v, err)
	}
	checks := portOf(t, first, "checks") // a set in groups: a change of one, and the counts, which hold no member
	if err := checks.Write(findingsSet, found("a.md", 1, "error"), found("b.md", 1, "warning")); err != nil {
		t.Fatal(err)
	}
	err = checks.Change(findingsSet, []string{"a.md"}, func(now []msg.Message) ([]msg.Message, error) {
		if len(now) != 1 {
			t.Errorf("the change got %d members; want the 1 of a.md", len(now))
		}
		return nil, nil
	})
	if v, cerr := portOf(t, second, "pages").Count(findingsSet); err != nil || cerr != nil || len(v.Messages) != 0 ||
		v.Counts["error"] != 0 || v.Counts["warning"] != 1 {
		t.Errorf("the counts after a change of a.md: %+v %v %v; want 1 warning", v, err, cerr)
	}
	if v, err := portOf(t, second, "pages").Read(findingsSet, "b.md"); err != nil || len(v.Messages) != 1 {
		t.Errorf("the group b.md: %+v %v; want 1 member", v, err)
	}
	child := b.client("/tmp/worktree", first.ChildEnv())
	if v, err := portOf(t, child, "agent").Read("work/state"); err != nil || !v.Provided {
		t.Errorf("a program of the first se, in another folder: %+v %v; want its workspace", v, err)
	}
	if n := b.count(); n != 1 {
		t.Errorf("%d residents started; want 1", n)
	}
}

// The resident keeps a client to the wiring and the contracts, as a bus does. A client neither watches nor answers.
func TestClientIsChecked(t *testing.T) {
	c := newBox(t).client("/work/a", nil)
	agent := portOf(t, c, "agent")
	refusal(t, agent.Write("work/state", one(t, "state/se-status.yaml")), "work/state", "work")
	_, err := portOf(t, c, "robot").Read("work/state")
	refusal(t, err, "robot")
	_, err = agent.Call("guard/check", one(t, "action/a-force-push-by-the-agent.yaml"))
	refusal(t, err, "guard/check", "process")
	_, err = agent.Watch("work/state", func(sio.Value) {})
	refusal(t, err, "work/state")
	_, err = agent.Answer("guard/check", nil)
	refusal(t, err, "guard/check")
}

// MOD1.2: the project's se.yaml moves ports for its clients; a wrong one refuses every ask, and a mended one serves.
func TestClientsOfAProjectWithWrongWiring(t *testing.T) {
	b := newBox(t)
	yaml := func(s string) {
		if err := b.folder("/work/a").Files.(*files.Fake).Seed("se.yaml", []byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	yaml("components:\n  se:\n    connect:\n      process.guard: guard/nothing\n")
	agent := portOf(t, b.client("/work/a", nil), "agent")
	if _, err := agent.Read("work/state"); err == nil || !strings.Contains(err.Error(), "guard/nothing") {
		t.Errorf("a wrong wiring: %v; want an error that names it", err)
	}
	yaml("project:\n  name: a\n")
	if _, err := agent.Read("work/state"); err != nil {
		t.Errorf("a mended wiring: %v", err)
	}
}

// Isolation in one process: a panic of a responder or of a goroutine of a part costs that ask only. The part starts
// again by itself, a finding names it, and the values stay.
func TestAPartThatPanicsStartsAgain(t *testing.T) {
	for _, how := range []string{"panic", "goroutine"} {
		t.Run(how, func(t *testing.T) {
			starts := make(chan struct{}, 16)
			p := guardPart(func(h sio.Hub, a *msg.Action) ([]msg.Message, error) {
				switch a.Tool {
				case "panic":
					panic("in a responder")
				case "goroutine":
					sio.Go(h, func() { panic("in a goroutine") })
				}
				return kit.Load(t, "verdict/a-force-push-refused.yaml"), nil
			})
			run := p.Run
			p.Run = func(h module.Host) (func(), error) { starts <- struct{}{}; return run(h) }
			c := newBox(t, p).client("/work/a", nil)
			if err := portOf(t, c, "work").Write("work/state", one(t, "state/se-status.yaml")); err != nil {
				t.Fatal(err)
			}
			<-starts
			if err := action(t, c, how); how == "panic" {
				refusal(t, err, "starts again")
			}
			select {
			case <-starts:
			case <-time.After(5 * time.Second):
				t.Fatal("the part did not start again")
			}
			if err := waitFor(func() bool { return action(t, c, "git") == nil }); err != nil {
				t.Error("the part does not answer after its restart")
			}
			if v, err := portOf(t, c, "agent").Read("work/state"); err != nil || !v.Provided {
				t.Errorf("the value after the fault: %+v %v", v, err)
			}
			if err := waitFor(func() bool { return hasFinding(t, c, FaultRule+".guard") }); err != nil {
				t.Error("no finding names the part")
			}
		})
	}
}

// hasFinding says whether the findings of the workspace of h hold the ID id.
func hasFinding(t *testing.T, h sio.Hub, id string) bool {
	t.Helper()
	v, _ := portOf(t, h, "agent").Read("findings/*")
	for _, m := range v.Messages {
		if m.(*msg.Finding).ID == id {
			return true
		}
	}
	return false
}

// A watcher that panics or hangs holds no writer.
func TestAWatcherHoldsNoWriter(t *testing.T) {
	x := queuedMachine(t)
	faults := make(chan string, 4)
	bad, err := OpenStatic(x.static, x.c, "ws-one", embedded(t), Options{Fault: func(c string) { faults <- c }})
	if err != nil {
		t.Fatal(err)
	}
	defer bad.Close()
	hold := make(chan struct{})
	defer close(hold)
	n := 0
	if _, err := portOf(t, bad, "pages").Watch("work/state", func(sio.Value) {
		if n++; n == 1 {
			panic("the watcher")
		}
		<-hold
	}); err != nil {
		t.Fatal(err)
	}
	b := openOn(t, x, "ws-one", embedded(t))
	for range 3 {
		if err := portOf(t, b, "work").Write("work/state", one(t, "state/se-status.yaml")); err != nil {
			t.Fatal(err)
		}
	}
	select {
	case c := <-faults:
		if !strings.Contains(c, "pages watches work/state: the watcher") {
			t.Errorf("the fault: %q", c)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no fault of the watcher")
	}
}

// partRig is a set of the one part p on a fake clock, with the findings it wrote.
func partRig(t *testing.T, p module.Part) (*partSet, *clock.Fake, *findings) {
	c, r, f := clock.NewFake(time.Date(2026, 12, 13, 22, 0, 0, 0, time.UTC)), newQueued(clock.Real{}), &findings{}
	con := embedded(t)
	s := &partSet{clock: c, bus: func(ws string, fault func(string)) (*Bus, error) {
		return OpenStatic(r, c, ws, con, Options{Fault: fault})
	}, host: module.Host{
		Finding: func(x msg.Finding) { f.change(func(l map[string]msg.Finding) { l[x.ID] = x }) },
		Clear:   func(id string) { f.change(func(l map[string]msg.Finding) { delete(l, id) }) }}}
	s.start([]NamedPart{{"one", p}})
	t.Cleanup(s.stop)
	return s, c, f
}

// severity gives the severity of the finding of the part one; "" with none.
func severity(f *findings) (s string) {
	f.change(func(l map[string]msg.Finding) { s = l[FaultRule+".one"].Severity })
	return s
}

// Three faults within a minute stop the part for a minute; then it starts again (the rule of HUB1.4 S13).
func TestAPartThatFailsThreeTimesWaits(t *testing.T) {
	var mu sync.Mutex
	starts, fail := 0, true
	s, c, f := partRig(t, func(module.Host) (func(), error) {
		mu.Lock()
		defer mu.Unlock()
		if starts++; fail {
			return nil, errors.New("disk full")
		}
		return nil, nil
	})
	count := func() int { mu.Lock(); defer mu.Unlock(); return starts }
	if err := waitFor(func() bool { return count() == 3 && severity(f) == "critical" }); err != nil {
		t.Fatalf("%d starts, finding %q; want 3 and critical", count(), severity(f))
	}
	s.tick()
	if count() != 3 {
		t.Error("the part started within its minute")
	}
	mu.Lock()
	fail = false
	mu.Unlock()
	c.Advance(time.Minute)
	s.tick()
	if count() != 4 || severity(f) != "" {
		t.Errorf("after a minute: %d starts, finding %q; want 4 and none", count(), severity(f))
	}
}

// A responder with no end is a fault of its part: the part starts again beside the lost goroutine.
func TestAPartThatHangsStartsAgain(t *testing.T) {
	var mu sync.Mutex
	starts := 0
	hold, asked := make(chan struct{}), make(chan struct{})
	defer close(hold)
	p := guardPart(func(sio.Hub, *msg.Action) ([]msg.Message, error) { close(asked); <-hold; return nil, nil })
	s, c, _ := partRig(t, func(h module.Host) (func(), error) {
		mu.Lock()
		starts++
		mu.Unlock()
		return p.Run(h)
	})
	s.open(opened{"/work/a", "ws-one"})
	b, err := s.bus("ws-one", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	go func() { _ = action(t, b, "git") }()
	<-asked
	for end := time.Now().Add(2 * time.Second); time.Now().Before(end); time.Sleep(time.Millisecond) {
		c.Advance(hangs) // the watch of the hang asks the clock in a goroutine of its own
		mu.Lock()
		again := starts > 1
		mu.Unlock()
		if again {
			return
		}
	}
	t.Error("the part that hangs did not start again")
}

// HUB1.10 in one process: a new build takes over the port, the token and the values. Asks go on all the time and none
// is lost.
func TestANewBuildTakesOver(t *testing.T) {
	b := newBox(t)
	c := b.client("/work/a", nil)
	if err := portOf(t, c, "work").Write("work/state", one(t, "state/se-status.yaml")); err != nil {
		t.Fatal(err)
	}
	old := b.standing()
	b.install()
	agent := portOf(t, c, "agent")
	for end := time.Now().Add(10 * time.Second); b.standing().Pid == old.Pid; {
		if v, err := agent.Read("work/state"); err != nil || !v.Provided {
			t.Fatalf("an ask during the handover: %+v %v", v, err)
		}
		if time.Now().After(end) {
			t.Fatal("no new resident")
		}
	}
	if v, err := agent.Read("work/state"); err != nil || !v.Provided {
		t.Errorf("the value after the handover: %+v %v", v, err)
	}
	now := b.standing()
	if now.Port != old.Port || now.Token != old.Token || b.count() != 1 {
		t.Errorf("the door moved: %+v, was %+v; %d spawns", now, old, b.count())
	}
	if err := <-b.ends; err != nil {
		t.Errorf("the old resident ended with %v", err)
	}
}

// A new build that does not get ready changes nothing but a finding.
func TestABadBuildDoesNotTakeOver(t *testing.T) {
	b := newBox(t)
	b.bad = true
	c := b.client("/work/a", nil)
	if _, err := portOf(t, c, "agent").Read("work/state"); err != nil {
		t.Fatal(err)
	}
	old := b.standing()
	b.install()
	for end := time.Now().Add(5 * time.Second); !hasFinding(t, c, ReplaceRule); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("no finding names the bad build")
		}
	}
	if b.standing() != old {
		t.Error("the old resident left")
	}
}

// The state crosses the handover as JSON with every value.
func TestStateRoundTrip(t *testing.T) {
	r, again := NewStatic(clock.Real{}), NewStatic(clock.Real{})
	r.buckets.get("values_ws").entries["a/b"] = []byte("no json \x00\xff")
	var s State
	if err := json.Unmarshal(mustJSON(State{Values: r.buckets.dump()}), &s); err != nil {
		t.Fatal(err)
	}
	again.buckets.load(s.Values)
	if got := again.buckets.get("values_ws").entries["a/b"]; string(got) != "no json \x00\xff" {
		t.Errorf("the value after the round trip: %q", got)
	}
}

// One resident per runtime folder: a second one stops at the lock.
func TestOneResident(t *testing.T) {
	b := newBox(t)
	if _, err := portOf(t, b.client("/work/a", nil), "agent").Read("work/state"); err != nil {
		t.Fatal(err)
	}
	b.run(nil)
	if err := <-b.ends; !HubRuns(err) {
		t.Errorf("a second resident ended with %v; want another hub runs", err)
	}
}

// An idle resident stops and takes its standing file with it; the next ask starts a new one, with the defaults
// (DEC-U73).
func TestIdleStop(t *testing.T) {
	b := newBox(t)
	b.idle = 200 * time.Millisecond
	c := b.client("/work/a", nil)
	if err := portOf(t, c, "work").Write("work/state", one(t, "state/se-status.yaml")); err != nil {
		t.Fatal(err)
	}
	if err := <-b.ends; err != nil {
		t.Fatalf("the idle resident ended with %v", err)
	}
	if st := b.standing(); st.Port != 0 {
		t.Errorf("the standing file stays: %+v", st)
	}
	if v, err := portOf(t, c, "agent").Read("work/state"); err != nil || v.Provided || b.count() != 2 {
		t.Errorf("after the stop: %+v %v, %d spawns", v, err, b.count())
	}
}

// T1 (HUB1.11): an open session holds the hub up; its end, or SessionLimit with no event of it, lets it go.
func TestOpenSessionHoldsTheHub(t *testing.T) {
	var s sessions
	now := time.Date(2026, 12, 13, 22, 0, 0, 0, time.UTC)
	s.seen("s-1", true, now)
	s.seen("s-2", true, now)
	s.seen("s-2", false, now)
	if !s.live(now.Add(SessionLimit - time.Second)) {
		t.Error("an open session does not hold the hub")
	}
	if s.live(now.Add(SessionLimit)) {
		t.Error("a session with no event holds the hub for ever")
	}
}

// stub is a machine whose resident comes when the test says so.
type stub struct {
	c      *clock.Fake
	claim  *time.Time
	up     bool
	silent bool
	spawns int
	other  func(s *stub) // runs on each read of the standing file: a second caller
}

func (s *stub) Standing() (Standing, error) {
	if s.other != nil {
		s.other(s)
	}
	return Standing{Port: 1}, nil
}

func (s *stub) Claim() (bool, error) {
	if s.claim != nil && s.c.Now().Sub(*s.claim) <= claimStale {
		return false, nil
	}
	s.hold(s.c.Now())
	return true, nil
}

func (s *stub) hold(at time.Time) { s.claim = &at }
func (s *stub) Release()          { s.claim = nil }
func (s *stub) Spawn() error      { s.spawns++; s.up = !s.silent; return nil }
func (s *stub) Post(Standing, string, []byte) ([]byte, error) {
	if !s.up {
		return nil, ErrDown
	}
	return []byte("{}"), nil
}

func TestStartClaim(t *testing.T) {
	now := time.Date(2026, 12, 13, 22, 0, 0, 0, time.UTC)
	for _, x := range []struct {
		name   string
		set    func(s *stub)
		spawns int
		ok     bool
	}{
		{"the first caller spawns", func(*stub) {}, 1, true},
		{"a fresh claim of another caller: wait, then join its resident", func(s *stub) {
			s.hold(now)
			looks := 0
			s.other = func(s *stub) { looks++; s.up = looks > 5 }
		}, 0, true},
		{"a fresh claim that never ends", func(s *stub) { s.other = func(s *stub) { s.hold(s.c.Now()) } }, 0, false},
		{"a stale claim is taken", func(s *stub) { s.hold(now.Add(-6 * time.Second)) }, 1, true},
		{"a resident that never answers", func(s *stub) { s.silent = true }, 1, false},
	} {
		t.Run(x.name, func(t *testing.T) {
			s := &stub{c: clock.NewFake(now)}
			x.set(s)
			_, err := ensure(s, s.c)
			var r *msg.Refusal
			if (err == nil) != x.ok || !x.ok && (!errors.As(err, &r) || r.Remedy == "") || s.spawns != x.spawns {
				t.Errorf("ensure: %v, %d spawns; want ok %v, %d spawns", err, s.spawns, x.ok, x.spawns)
			}
			if !x.ok && s.c.Now().Sub(now) < startWait {
				t.Errorf("gave up after %v", s.c.Now().Sub(now))
			}
		})
	}
}
