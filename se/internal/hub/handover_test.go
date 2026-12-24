package hub

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/module"
	"se/internal/msg"
	"se/internal/msg/contract"
)

// The values of a workspace come over to the daemon that takes the place of the old one. What wins there is what wins
// for any other build that opens the bucket (HUB1.5 V6): the values, while the defaults are the same, also when the
// contracts changed; the defaults of the new build, when they changed. A part of the values counts as nothing.
func TestValuesComeOver(t *testing.T) {
	c := clock.NewFake(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	old := openOn(t, machine{m: newLocal(t, c), c: c}, "a", embedded(t))
	if err := portOf(t, old, "clock").Write(clock.Name, clock.Message(c.Now())); err != nil {
		t.Fatal(err)
	}
	if err := portOf(t, old, "sentinel").Write(findingsSet, found("a.md", 1, "error")); err != nil {
		t.Fatal(err)
	}
	all, err := bucketOf(t, old).All()
	if err != nil {
		t.Fatal(err)
	}
	part := maps.Clone(all)
	delete(part, seedKey)
	for _, x := range []struct {
		what   string
		build  Contracts
		left   map[string][]byte
		values bool
	}{{"the same build", embedded(t), all, true}, {"other contracts, the same defaults", otherShape(t), all, true},
		{"other defaults", otherDefaults(t), all, false}, {"a part of the values", embedded(t), part, false}} {
		f := newLocal(t, c)
		next := machine{m: f, c: c}
		if err := f.Spawn(); err != nil {
			t.Fatal(err)
		}
		Left{Values: map[string]map[string][]byte{"a": x.left}}.take(func(ws string) (Conn, error) {
			conn, _, err := Start(f, c, ws)
			return conn, err
		})
		b := openOn(t, next, "a", x.build)
		if v, err := portOf(t, b, "sentinel").Read(clock.Name); err != nil || v.Provided != x.values {
			t.Errorf("%s: clock/minute %+v %v; want the old value %v", x.what, v, err, x.values)
		}
		n := 0
		if x.values {
			n = 1
		}
		if v, err := portOf(t, b, "sentinel").Read(findingsSet); err != nil || len(v.Messages) != n {
			t.Errorf("%s: %s %+v %v; want %d findings", x.what, findingsSet, v, err, n)
		}
	}
}

// otherShape gives contracts that differ from the embedded ones in a text, not in a default.
func otherShape(t *testing.T) Contracts {
	t.Helper()
	c := embedded(t)
	ck, err := contract.Compile(msg.ContractsCUE + "\n#OnlyInThisBuild: string\n")
	if err != nil {
		t.Fatal(err)
	}
	if ck.Hash() == c.Checker.Hash() {
		t.Fatal("the two builds have the same contracts")
	}
	c.Checker = ck
	return c
}

// A part that does not come back from its stop does not hold the daemon: another one waits for its place.
func TestAStuckStopDoesNotHoldTheDaemon(t *testing.T) {
	r := newMachineRig(t)
	never := make(chan struct{})
	defer close(never)
	r.ph.starts.each(func(string, sio.Hub) func() { return func() { <-never } })
	r.findings(t, "/w/a")
	done := make(chan struct{})
	go func() { r.ph.close(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Error("the daemon still waits for the stop of a part")
	}
}

// The hub starts again by itself at most three times within a minute: a fault at every start ends the tries.
func TestTheHubStartsAgainThreeTimesAMinute(t *testing.T) {
	now := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	env := []string{"HOME=/h", WhyEnv + "=an old reason"}
	for i := range maxFaults {
		var ok bool
		if env, ok = AgainEnv(env, "it crashed", now.Add(time.Duration(i)*time.Second)); !ok {
			t.Fatalf("start %d refused; want three", i+1)
		}
	}
	if !slices.Contains(env, "HOME=/h") || !slices.Contains(env, WhyEnv+"=it crashed") || len(env) != 3 {
		t.Errorf("the environment is %v; want the old one, one reason and the times", env)
	}
	if _, ok := AgainEnv(env, "it crashed", now.Add(10*time.Second)); ok {
		t.Error("a fourth start within a minute; want none")
	}
	if _, ok := AgainEnv(env, "it crashed", now.Add(2*time.Minute)); !ok {
		t.Error("no start after a quiet minute")
	}
	if _, ok := AgainEnv(env, "it crashed", now.Add(-time.Hour)); !ok {
		t.Error("no start after the clock went back by an hour: the hub would stay away for that hour")
	}
}

// A stuck part of the daemon asks for a new daemon; a stuck part of the module host ends that process only. Both
// are critical findings, and a panic that cost one ask is a warning.
func TestAStuckPartIsEnded(t *testing.T) {
	r := newMachineRig(t)
	var ended []string
	r.ph.hosted = func(_, name string) string { return map[string]string{"doc/get": "modules"}[name] }
	r.ph.endHost = func(program string, _ time.Time, first func()) { first(); ended = append(ended, program) }
	r.ph.again = make(chan stuck, 1)
	r.findings(t, "/w/a")
	ws := Workspace("/w/a")
	r.ph.fault(ws)(Fault{Name: "doc/get", Stuck: true, Cause: "late"})
	if len(ended) != 1 || len(r.ph.again) != 0 {
		t.Errorf("a stuck part of the module host: ended %v, a new daemon %v; want its process ended", ended, len(r.ph.again) > 0)
	}
	r.ph.fault(ws)(Fault{Name: "sentinel/check", Stuck: true, Cause: "late"})
	r.stuck(t, ws)
	r.ph.fault(ws)(Fault{Name: "vc/read", Cause: "panic: planted"})
	var got []string
	for _, f := range r.ph.machine.list {
		got = append(got, f.ID+" "+f.Severity)
	}
	slices.Sort(got)
	want := []string{"hub-001@vc/read@" + ws + " warning", "hub-002@doc/get@" + ws + " critical", "hub-002@sentinel/check@" + ws + " critical"}
	if !slices.Equal(got, want) {
		t.Errorf("findings %v; want %v", got, want)
	}
}

// What the last hub had open comes over in a variable too, for a hub that gets no input: all but the values. The input
// wins where there is one, and a part of it counts as nothing.
func TestWhatIsOpenComesOverInAVariable(t *testing.T) {
	at := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	k := Left{Handed: true, Sessions: map[string]time.Time{"s-1": at}, Open: []string{"/w/a"},
		Values: map[string]map[string][]byte{"a": {"clock/minute": []byte("x")}}}
	env := k.InEnv([]string{"HOME=/h"})
	name, text, _ := strings.Cut(env[len(env)-1], "=")
	if len(env) != 2 || name != LeftEnv {
		t.Fatalf("the environment is %v", env)
	}
	vars := map[string]string{LeftEnv: text}
	if got := LeftOf(nil, vars); !got.Handed || !got.Sessions["s-1"].Equal(at) || !slices.Equal(got.Open, k.Open) || got.Values != nil {
		t.Errorf("from the variable: %+v; want what is open", *got)
	}
	if got := LeftOf([]byte(`{"open":["/w/b"]}`), vars); !slices.Equal(got.Open, []string{"/w/b"}) {
		t.Errorf("with an input: %+v; want the input", *got)
	}
	if got := LeftOf([]byte(`{"handed":true,"op`), nil); got.Handed || got.Open != nil {
		t.Errorf("from a part of the input: %+v; want nothing", *got)
	}
	if got := LeftOf([]byte(`{"handed":true,"op`), vars); !slices.Equal(got.Open, k.Open) {
		t.Errorf("from a part of the input, and the variable: %+v; want the variable", *got)
	}
}

// A variable that is too long keeps every program from its start, so a hub that had very much open leaves out the
// folders first: a hook or a command opens each one again.
func TestAHubWithManyProjectsStillStartsTheNext(t *testing.T) {
	k := Left{Handed: true, Sessions: map[string]time.Time{"s-1": time.Unix(0, 0)}}
	for i := range 5000 {
		k.Open = append(k.Open, fmt.Sprintf("/home/me/projects/number-%d", i))
	}
	_, text, _ := strings.Cut(k.InEnv(nil)[0], "=")
	if got := LeftOf(nil, map[string]string{LeftEnv: text}); len(text) > maxVar || !got.Handed || len(got.Sessions) != 1 {
		t.Errorf("%d bytes, handed %v, %d sessions; want %d bytes at most, with the session", len(text), got.Handed, len(got.Sessions), maxVar)
	}
	for i := range 5000 {
		k.Sessions[fmt.Sprintf("session-%d", i)] = time.Unix(0, 0)
	}
	_, text, _ = strings.Cut(k.InEnv(nil)[0], "=")
	if got := LeftOf(nil, map[string]string{LeftEnv: text}); len(text) > maxVar || !got.Handed {
		t.Errorf("%d bytes, handed %v; want %d bytes at most", len(text), got.Handed, maxVar)
	}
}

// stuck takes the next stuck parts that the daemon hears of: one in each of wss.
func (r *machineRig) stuck(t *testing.T, wss ...string) {
	t.Helper()
	var got []string
	for range wss {
		select {
		case s := <-r.ph.again:
			got = append(got, s.workspace)
		case <-time.After(5 * time.Second): // a hang guard only
		}
	}
	slices.Sort(got)
	slices.Sort(wss)
	if !slices.Equal(got, wss) {
		t.Errorf("the daemon hears of parts stuck in %v; want %v", got, wss)
	}
}

// Parts stuck in two projects at the same moment: the daemon hears of both, and each project has a finding of its own.
// The part that comes back leaves the finding of the other one critical.
func TestTwoProjectsStuckAtOnce(t *testing.T) {
	r := newMachineRig(t)
	r.ph.again = make(chan stuck, 1)
	back := make(chan struct{})
	a, b := Workspace("/w/a"), Workspace("/w/b")
	r.ph.fault(a)(Fault{Name: "sentinel/check", Stuck: true, Cause: "late", Back: back})
	r.ph.fault(b)(Fault{Name: "sentinel/check", Stuck: true, Cause: "late"})
	r.stuck(t, a, b)
	close(back)
	want := []string{"critical", "warning"}
	var got []string
	if err := waitFor(func() bool {
		got = nil
		r.ph.machine.mu.Lock()
		defer r.ph.machine.mu.Unlock()
		for _, f := range r.ph.machine.list {
			got = append(got, f.Severity)
		}
		slices.Sort(got)
		return slices.Equal(got, want)
	}); err != nil {
		t.Errorf("the findings are %v; want %v", got, want)
	}
}

// Only an end while somebody needs a hub hands over to another daemon.
func TestWhoHandsOver(t *testing.T) {
	for _, err := range []error{ErrReplaced, ErrStuck, ErrWoken} {
		if !HandsOver(err) {
			t.Errorf("%v: no handover", err)
		}
	}
	for _, err := range []error{nil, errors.New("x"), error(&msg.Refusal{})} {
		if HandsOver(err) {
			t.Errorf("%v: a handover", err)
		}
	}
}

// What the hub had open outlives a crash of it in the module host, and the next hub opens it: the workspaces whose
// folder is still there, so that their writers start. A hub that ends in order leaves no module host behind.
func TestAFreshHubOpensWhatTheCrashedOneHad(t *testing.T) {
	h := newHostRig(t)
	h.part()
	old := newMachineRig(t).ph
	old.setTell(func(l Left) { // a request, so that the module host has it before the crash
		if _, err := h.fwd.conn.Request(module.StandSubject, mustJSON(l), 5*time.Second); err != nil {
			t.Error(err)
		}
	})
	for _, top := range []string{"/w/a", "/w/gone", "/w/b"} {
		if _, ok := old.workspace(top); !ok {
			t.Fatal(top)
		}
	}
	now := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
	old.session("s-1", true, now)
	h.f.Kill()
	var left Left
	select {
	case b := <-h.orphan:
		if err := json.Unmarshal(b, &left); err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second): // a hang guard only
		t.Fatal("the module host did not see the crash")
	}
	r := newMachineRig(t)
	r.ph.sessions.take(left.Sessions)
	r.ph.reopen(left.Open, func(top string) bool { return top != "/w/gone" })
	if r.started["/w/a"] != 1 || r.started["/w/b"] != 1 || r.started["/w/gone"] != 0 {
		t.Errorf("the writers started: %v; want those of a and b once", r.started)
	}
	if !r.ph.sessions.live(now) {
		t.Error("the open session is not known: the hub would stop idle under it")
	}
}

// A project whose start never ends, as on a disk that does not answer, holds no other project and not the end of the
// daemon.
func TestAHungProjectHoldsNoOther(t *testing.T) {
	r := newMachineRig(t)
	never := make(chan struct{})
	defer close(never)
	r.ph.starts.each(func(top string, _ sio.Hub) func() {
		if top == "/w/hung" {
			<-never
		}
		return nil
	})
	within := func(what string, fn func()) {
		t.Helper()
		done := make(chan struct{})
		go func() { defer close(done); fn() }()
		select {
		case <-done:
		case <-time.After(5 * time.Second): // a hang guard only
			t.Fatalf("%s hangs", what)
		}
	}
	within("the hung project", func() {
		if _, ok := r.ph.workspace("/w/hung"); ok {
			t.Error("the hung project is given out before its starters ran")
		}
	})
	within("another project", func() {
		if _, ok := r.ph.workspace("/w/b"); !ok {
			t.Error("another project does not open")
		}
	})
	within("a new part", func() {
		n := 0
		r.ph.starts.each(func(string, sio.Hub) func() { n++; return nil })
		if n == 0 {
			t.Error("the new part did not start in the other project")
		}
	})
	within("a finding", func() { r.ph.finding(portTaken) })
	within("the end of the daemon", r.ph.close)
}

// An open project whose folder does not answer any more is given out no more, and holds no other and no new part.
func TestAFolderThatStopsToAnswerHoldsNoOther(t *testing.T) {
	r := newMachineRig(t)
	never := make(chan struct{})
	defer close(never)
	var hangs atomic.Bool
	r.ph.starts.folder = func(top string) string {
		if top == "/w/hung" && hangs.Load() {
			<-never
		}
		return "project"
	}
	for _, top := range []string{"/w/hung", "/w/b"} {
		if _, ok := r.ph.workspace(top); !ok {
			t.Fatalf("%s does not open", top)
		}
	}
	hangs.Store(true)
	done := make(chan struct{})
	go func() {
		defer close(done)
		r.ph.starts.renewAll()
		if _, ok := r.ph.workspace("/w/b"); !ok {
			t.Error("the other project is not given out")
		}
		if _, ok := r.ph.workspace("/w/hung"); ok {
			t.Error("the hung project is given out: its parts would wait for the disk")
		}
		r.ph.close()
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second): // a hang guard only
		t.Error("the hung project holds the daemon")
	}
}

// A project whose folder does not answer after a crash holds none of the others that were open.
func TestAHungProjectHoldsNoOtherAfterACrash(t *testing.T) {
	r := newMachineRig(t)
	never := make(chan struct{})
	defer close(never)
	go r.ph.reopen([]string{"/w/hung", "/w/b"}, func(top string) bool {
		if top == "/w/hung" {
			<-never
			return false
		}
		return true
	})
	if err := waitFor(func() bool { return slices.Equal(r.ph.starts.tops(), []string{"/w/b"}) }); err != nil {
		t.Errorf("open are %v; want /w/b", r.ph.starts.tops())
	}
}

// After a crash the projects open a few at a time, so that the one with a call has the machine.
func TestAfterACrashTheProjectsComeAFewAtATime(t *testing.T) {
	r := newMachineRig(t)
	came, next := make(chan string, 9), make(chan struct{})
	var tops []string
	for i := range 9 {
		tops = append(tops, fmt.Sprintf("/w/p%d", i))
	}
	go r.ph.reopen(tops, func(top string) bool { came <- top; <-next; return true })
	if err := waitFor(func() bool { return len(came) == reopenAtOnce }); err != nil {
		t.Errorf("%d projects open at once; want %d", len(came), reopenAtOnce)
	}
	time.Sleep(20 * time.Millisecond)
	if n := len(came); n != reopenAtOnce {
		t.Errorf("%d projects open at once; want %d", n, reopenAtOnce)
	}
	close(next)
	if err := waitFor(func() bool { return len(r.ph.starts.tops()) == len(tops) }); err != nil {
		t.Errorf("open are %v; want all nine", r.ph.starts.tops())
	}
}

// A project that does not open is a critical finding until it opens.
func TestAProjectThatDoesNotOpenIsTold(t *testing.T) {
	r := newMachineRig(t)
	ready, limit := make(chan struct{}), make(chan time.Time)
	done := make(chan struct{})
	go func() { r.ph.late("/w/hung", ready, limit); close(done) }()
	limit <- time.Time{}
	if err := waitFor(func() bool { return len(r.findings(t, "/w/b")) == 1 }); err != nil {
		t.Error("nobody told of the project that does not open")
	}
	close(ready)
	<-done
	if got := r.findings(t, "/w/b"); len(got) != 0 {
		t.Errorf("the project opened, and the findings are %v", got)
	}
}

// A lock that a hub holds while it ends is taken once it is free; a hub that stands is left alone.
func TestAStartWaitsForAHubThatEnds(t *testing.T) {
	c := &tickClock{Fake: clock.NewFake(time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC))}
	f := newLocal(t, c)
	unlock, err := lockHub(f.tryLock, "/run")
	if err != nil {
		t.Fatal(err)
	}
	stands := true
	if _, err := waitLock(f.tryLock, "/run", c, func() bool { return stands }); !HubRuns(err) || c.slept != 0 {
		t.Errorf("a hub that stands: %v after %d waits; want the refusal at once", err, c.slept)
	}
	stands = false
	c.at = func() {
		if c.slept == 3 {
			unlock()
		}
	}
	if _, err := waitLock(f.tryLock, "/run", c, func() bool { return stands }); err != nil {
		t.Errorf("a hub that ends: %v; want its lock", err)
	}
	if _, err := waitLock(f.tryLock, "/run", c, func() bool { return stands }); !HubRuns(err) {
		t.Errorf("a hub that does not end: %v; want the refusal", err)
	}
}

// tickClock runs at after each sleep.
type tickClock struct {
	*clock.Fake
	slept int
	at    func()
}

func (c *tickClock) Sleep(d time.Duration) {
	c.Fake.Sleep(d)
	if c.slept++; c.at != nil {
		c.at()
	}
}

// Projects on disks that do not answer hold their places for a moment only: the others open.
func TestAProjectOnADeadDiskHoldsNoOther(t *testing.T) {
	r := newMachineRig(t)
	never := make(chan struct{})
	t.Cleanup(func() { close(never) })
	dead := []string{"/w/dead1", "/w/dead2"} // as many as open at a time
	go r.ph.reopen(append(dead, "/w/a"), func(top string) bool {
		if slices.Contains(dead, top) {
			<-never
		}
		return true
	})
	if err := waitFor(func() bool { return slices.Contains(r.ph.starts.tops(), "/w/a") }); err != nil {
		t.Errorf("open are %v; want /w/a", r.ph.starts.tops())
	}
}

// A claim counts for a while from its time on. One from the future is of a clock that went back since, and holds nobody.
func TestAClaimOfAnotherTimeHoldsNobody(t *testing.T) {
	l, c := localMachine(t)
	for ago, want := range map[time.Duration]bool{0: true, claimStale / 2: true, 2 * claimStale: false, -time.Hour: false} {
		if got := l.fresh(claimLine(c.Now().Add(-ago), "")); got != want {
			t.Errorf("a claim of %v ago counts: %v; want %v", ago, got, want)
		}
	}
}
