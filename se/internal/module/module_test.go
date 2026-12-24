package module

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
)

// ends is Endpoints in memory: it keeps the endpoints and the publishes.
type ends struct {
	mu     sync.Mutex
	added  map[string]string // endpoint name -> subject
	fns    map[string]func(string, []byte) []byte
	pubs   map[string][][]byte
	closed chan struct{}
}

func newEnds() *ends {
	return &ends{added: map[string]string{}, fns: map[string]func(string, []byte) []byte{},
		pubs: map[string][][]byte{}, closed: make(chan struct{})}
}

func (e *ends) Add(name, subject string, fn func(string, []byte) []byte) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.added[name], e.fns[subject] = subject, fn
	return nil
}

func (e *ends) Publish(subject string, data []byte) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.pubs[subject] = append(e.pubs[subject], data)
	return nil
}

func (e *ends) Closed() <-chan struct{} { return e.closed }

func (e *ends) Close() {}

func echo(workspace, name string, ask []byte) []byte {
	return []byte(`{"answer":"` + workspace + " " + name + " " + string(ask) + `"}`)
}

// The module serves each name as an endpoint mod.*.<name> and then says hello with protocol, module, version,
// names and pid (S9, S10).
func TestServeSaysHello(t *testing.T) {
	e := newEnds()
	h := Hello{Protocol: Protocol, Module: "echo", Version: "1.0.0+aaaaaaaa", Names: []string{"echo/ask", "echo/twice"}, Pid: 7}
	if err := Serve(e, h, echo); err != nil {
		t.Fatal(err)
	}
	if e.added["echo-ask"] != "mod.*.echo.ask" || e.added["echo-twice"] != "mod.*.echo.twice" {
		t.Errorf("endpoints %v; want echo-ask on mod.*.echo.ask and echo-twice on mod.*.echo.twice", e.added)
	}
	if len(e.pubs[HelloSubject]) != 1 {
		t.Fatalf("hello published %d times; want once", len(e.pubs[HelloSubject]))
	}
	var got Hello
	if err := json.Unmarshal(e.pubs[HelloSubject][0], &got); err != nil || got.Module != "echo" || got.Pid != 7 ||
		got.Protocol != Protocol || len(got.Names) != 2 {
		t.Errorf("hello %s (%v)", e.pubs[HelloSubject][0], err)
	}
	fn := e.fns["mod.*.echo.ask"]
	if fn == nil {
		t.Fatal("no handler on mod.*.echo.ask")
	}
	if r := string(fn("mod.ws-a.echo.ask", []byte("hi"))); !strings.Contains(r, "ws-a echo/ask hi") {
		t.Errorf("the handler got %q; want workspace ws-a and name echo/ask", r)
	}
}

// A copy whose lock another copy holds exits with ExitHeld and does not join (T5, S10).
func TestRunExitsWhenLockHeld(t *testing.T) {
	dialed := false
	s := Sys{Env: map[string]string{NameEnv: "echo", VersionEnv: "1.0.0+aaaaaaaa", LocksEnv: "/run"},
		TryLock: func(string) (func(), bool, error) { return nil, true, nil },
		Dial:    func(string, string, string, string) (Endpoints, error) { dialed = true; return newEnds(), nil }}
	if code := Run(s, []string{"echo/ask"}, echo); code != ExitHeld {
		t.Errorf("exit %d; want %d", code, ExitHeld)
	}
	if dialed {
		t.Error("a held copy joined the hub")
	}
}

// A copy that holds the lock joins, says hello, and exits 0 when its connection closes; its lock is free then.
func TestRunEndsWithItsConnection(t *testing.T) {
	e := newEnds()
	var locked string
	unlocked := false
	s := Sys{Env: map[string]string{NameEnv: "echo", VersionEnv: "1.0.0+aaaaaaaa", LocksEnv: "/run", TokenEnv: "t", URLEnv: "u"},
		TryLock: func(p string) (func(), bool, error) { locked = p; return func() { unlocked = true }, false, nil },
		Dial:    func(string, string, string, string) (Endpoints, error) { close(e.closed); return e, nil }, Pid: 9}
	if code := Run(s, []string{"echo/ask"}, echo); code != 0 {
		t.Errorf("exit %d; want 0", code)
	}
	if !strings.HasSuffix(locked, "echo@1.0.0+aaaaaaaa.lock") || !unlocked {
		t.Errorf("lock %q, unlocked %v; want echo@1.0.0+aaaaaaaa.lock, freed at the end", locked, unlocked)
	}
	if len(e.pubs[HelloSubject]) != 1 {
		t.Error("no hello")
	}
}

// link is Link in memory: it keeps what is served, and answers the list of the open workspaces.
type link struct {
	served map[string]func([]byte) []byte
	open   []Opened
}

func (link) Publish(string, []byte) error { return nil }

func (l link) Subscribe(subject string, fn func([]byte) []byte) (func(), error) {
	l.served[subject] = fn
	return func() {}, nil
}

func (l link) Request(string, []byte, time.Duration) ([]byte, error) { return json.Marshal(l.open) }

// A project whose starters do not come back, as on a disk that does not answer, holds no other project.
func TestAHungProjectHoldsNoOtherInTheModuleHost(t *testing.T) {
	never := make(chan struct{})
	defer close(never)
	l := link{served: map[string]func([]byte) []byte{}, open: []Opened{{Top: "/w/hung", Workspace: "hung"}}}
	started := make(chan string, 2)
	go func() {
		Remote(l, nil).Each(func(top string, _ sio.Hub) func() {
			if top == "/w/hung" {
				<-never
			}
			started <- top
			return nil
		})
		b, _ := json.Marshal(Opened{Top: "/w/b", Workspace: "b"})
		l.served[WorkspacesSubject](b)
	}()
	select {
	case <-started:
	case <-time.After(3 * HostWait): // a hang guard only
		t.Error("the starter did not run for the other project")
	}
}

// A program that a module starts gets neither the module's name nor its token.
func TestAModuleKeepsItsTokenToItself(t *testing.T) {
	for _, k := range []string{NameEnv, VersionEnv, TokenEnv, URLEnv, LocksEnv} {
		t.Setenv(k, "mine")
	}
	s := realSys()
	for _, k := range []string{NameEnv, VersionEnv, TokenEnv, URLEnv, LocksEnv} {
		if v, there := os.LookupEnv(k); there || s.Env[k] != "mine" {
			t.Errorf("%s: %q is still in the environment, and the module has %q", k, v, s.Env[k])
		}
	}
}

// A part has no answer that a person reads, so what the gate refuses it becomes a finding of the machine, one for each thing.
func TestARefusedPartSpeaks(t *testing.T) {
	var got []msg.Finding
	h := Host{Finding: func(f msg.Finding) { got = append(got, f) }}
	h.Refused(errors.New("no refusal"))
	h.Refused(msg.Refuse(errid.ModuleDoorUnnamed, "the module demo reads go (Run of go), and its manifest does not name it", "a name", "report it"))
	if len(got) != 1 || got[0].ID != "hub-083@the-module-demo-reads-go-(Run-of-go)" || got[0].Severity != "warning" || got[0].Remedy != "report it" {
		t.Errorf("%+v", got)
	}
	Host{}.Refused(msg.Refuse(errid.ModuleDoorUnnamed, "a", "b", "c")) // nobody keeps findings: nothing breaks
}

// told is a link that keeps the findings of the machine.
type told struct {
	link
	mu  sync.Mutex
	got []msg.Finding
}

func (l *told) Publish(subject string, data []byte) error {
	var f msg.Finding
	if subject == FindingSubject && json.Unmarshal(data, &f) == nil {
		l.mu.Lock()
		defer l.mu.Unlock()
		l.got = append(l.got, f)
	}
	return nil
}

// A starter, a stop and a watcher of a part run in no ask, so nobody above them catches a panic. It ends none of the parts of the
// other modules and projects: it is told, and the rest goes on.
func TestAPanicOfAPartEndsNoOther(t *testing.T) {
	l := &told{link: link{served: map[string]func([]byte) []byte{}}}
	h := Remote(l, nil)
	var ran []string
	h.Each(func(top string, hb sio.Hub) func() {
		ran = append(ran, "first "+top)
		if top == "/w/bad" {
			panic("planted start")
		}
		p, _ := hb.Port("vc")
		if _, err := p.Watch("clock/minute", func(sio.Value) { panic("planted watch") }); err != nil {
			t.Error(err)
		}
		return func() { panic("planted stop") }
	})
	h.Each(func(top string, _ sio.Hub) func() { ran = append(ran, "second "+top); return nil })
	open := func(o Opened) { l.served[WorkspacesSubject](mustJSON(o)) }
	open(Opened{Top: "/w/bad", Workspace: "bad", Run: 1})
	open(Opened{Top: "/w/a", Workspace: "a", Run: 1})
	for subject, fn := range l.served {
		if strings.HasPrefix(subject, EventSubject("")) {
			fn(mustJSON(OpReply{}))
		}
	}
	open(Opened{Top: "/w/a", Workspace: "a", Run: 2}) // the stop, then the starts again
	if want := []string{"first /w/bad", "second /w/bad", "first /w/a", "second /w/a", "first /w/a", "second /w/a"}; !slices.Equal(ran, want) {
		t.Errorf("the starters %q; want %q", ran, want)
	}
	var causes []string
	for _, f := range l.got {
		causes = append(causes, f.Cause)
	}
	for i, want := range []string{"planted start", "planted watch", "planted stop"} {
		if len(causes) != 3 || !strings.Contains(causes[i], want) {
			t.Fatalf("told %q; want the three panics in their order", causes)
		}
	}
}

// The door opens when each part is there, and waits for no project: with many of them, and one on a slow disk, each call would else pass with
// no check meanwhile. A call for a project waits until the parts started in that one.
//
// serves: Q17.f
func TestTheDoorWaitsForNoOtherProject(t *testing.T) {
	never, gate := make(chan struct{}), make(chan struct{})
	defer close(never)
	l := asked{link{served: map[string]func([]byte) []byte{}, open: []Opened{{Top: "/w/slow", Workspace: "slow", Run: 1}, {Top: "/w/a", Workspace: "a", Run: 1}}}}
	h := Remote(l, nil)
	var ran atomic.Bool
	opens := make(chan struct{})
	go func() {
		h.Each(func(top string, _ sio.Hub) func() {
			if top == "/w/slow" {
				<-never
			}
			<-gate
			ran.Store(true)
			return nil
		})
		close(opens)
	}()
	select {
	case <-opens:
	case <-time.After(HostWait / 2): // a hang guard only
		t.Fatal("the parts wait for a project that does not start, and the door comes after them")
	}
	got := make(chan bool, 1)
	go func() { _, ok := h.Workspace("/w/a"); got <- ok && ran.Load() }()
	time.Sleep(20 * time.Millisecond) // the ask is there first
	close(gate)
	select {
	case ok := <-got:
		if !ok {
			t.Error("a call reaches the project before its parts are there")
		}
	case <-time.After(HostWait / 2):
		t.Error("a call waits for another project")
	}
}

// asked is a link that answers the ask to open the workspace a too.
type asked struct{ link }

func (l asked) Request(subject string, b []byte, w time.Duration) ([]byte, error) {
	if subject == OpenSubject {
		return json.Marshal(l.open[1])
	}
	return l.link.Request(subject, b, w)
}
