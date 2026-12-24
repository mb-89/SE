package hub

import (
	"encoding/json"
	"errors"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/module"
	"se/internal/msg"
)

// The versions and programs of the test record.
const (
	echoV   = "1.0.0+aaaaaaaa"
	ownV    = "1.0.0+cccccccc"
	echoBin = "/se/modules/echo/" + echoV + "/echo"
	twinBin = "/se/modules/twin/1.0.0+bbbbbbbb/twin"
	ownBin  = "/ws/c/build/echo"
)

// testRecord is an install record with echo and twin enabled, off disabled and a side tool.
func testRecord() Record {
	return Record{Components: []Component{
		{Name: "echo", Version: echoV, Program: echoBin, Hub: true, Names: []string{"echo/ask"}, Enabled: true},
		{Name: "twin", Version: "1.0.0+bbbbbbbb", Program: twinBin, Hub: true, Names: []string{"twin/ask"},
			Dependencies: []string{"echo"}, Enabled: true},
		{Name: "off", Version: "1.0.0+dddddddd", Program: "/se/modules/off/off", Hub: true, Names: []string{"off/ask"}},
		{Name: "page", Version: "1.0.0+eeeeeeee", Program: "/se/modules/page/page", Hub: false, Enabled: true},
	}}
}

// waitClock tells the test when a wait starts, so the test moves the fake clock only then.
type waitClock struct {
	*clock.Fake
	made chan time.Duration
	tick time.Duration // a wait of this length is not told: the tick of a daemon
}

func (w waitClock) After(d time.Duration) <-chan time.Time {
	c := w.Fake.After(d)
	if d == w.tick {
		return c
	}
	select {
	case w.made <- d:
	default:
	}
	return c
}

type rig struct {
	t     *testing.T
	f     *Local
	c     *clock.Fake
	wc    waitClock
	procs *FakeProcs
	sup   *Supervisor
	tune  func(c *SuperviseConfig) // changes what the supervisor of the daemon has, before it starts the modules
	gate  chan struct{}            // echo waits for it before it starts, when it is not nil
}

// echoMain is the test module echo: it answers with its version and process, crashes on "crash", hangs on
// "hang", and says the hello hello gives when it is set.
func (r *rig) echoMain(names []string, hello func(module.Hello) module.Hello) FakeProgram {
	return func(p *FakeProc) int {
		if r.gate != nil && p.Program == echoBin {
			<-r.gate
		}
		handle := func(ws, name string, ask []byte) []byte {
			switch string(ask) {
			case `"crash"`:
				p.Crash(2, p.Env[module.NameEnv]+" crashed on request")
				return nil
			case `"hang"`:
				<-p.Dead()
				return nil
			}
			b, _ := json.Marshal(msg.Reply{Answer: p.Env[module.NameEnv] + " " + p.Env[module.VersionEnv] + " " +
				strconv.Itoa(p.Pid) + " " + ws + " " + string(ask)})
			return b
		}
		if hello == nil {
			return module.Run(p.Sys(), names, handle)
		}
		s := p.Sys()
		e, err := s.Dial(s.Env[module.URLEnv], s.Env[module.TokenEnv], module.Service("echo"), s.Env[module.VersionEnv])
		if err != nil {
			return module.ExitNoHub
		}
		h := hello(module.Hello{Protocol: module.Protocol, Module: s.Env[module.NameEnv],
			Version: s.Env[module.VersionEnv], Names: names, Pid: p.Pid})
		if module.Serve(e, h, handle) != nil {
			return 1
		}
		<-e.Closed()
		return 0
	}
}

// newRig gives a machine whose daemon has the install record rec; own are the records of the workspaces' own builds, by
// path. r.start starts the daemon.
func newRig(t *testing.T, rec Record, own map[string]Record) *rig {
	c := clock.NewFake(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	wc := waitClock{Fake: c, made: make(chan time.Duration, 1), tick: time.Second}
	r := &rig{t: t, f: newLocal(t, wc), c: c, wc: wc}
	r.procs = NewFakeProcs(r.f)
	r.f.Procs = r.procs
	r.f.Record = filepath.Join("/se/modules", RecordFile)
	r.f.supervises = func(s *Supervisor) {
		r.sup = s
		if r.tune != nil {
			r.tune(&s.c)
		}
	}
	r.seed(r.f.Record, rec)
	for path, x := range own {
		r.seed(path, x)
	}
	r.procs.Program(echoBin, r.echoMain([]string{"echo/ask"}, nil))
	r.procs.Program(twinBin, r.echoMain([]string{"twin/ask"}, nil))
	r.procs.Program(ownBin, r.echoMain([]string{"echo/ask"}, nil))
	t.Cleanup(func() {
		if r.gate != nil {
			select {
			case <-r.gate:
			default:
				close(r.gate)
			}
		}
	})
	return r
}

// seed puts the install record x at path.
func (r *rig) seed(path string, x Record) {
	r.t.Helper()
	if err := r.f.Disk(filepath.Dir(path), nil).Seed(filepath.Base(path), mustJSON(x)); err != nil {
		r.t.Fatal(err)
	}
}

// start starts the daemon, which starts the modules of the record.
func (r *rig) start() {
	r.t.Helper()
	if err := r.f.Spawn(); err != nil {
		r.t.Fatal(err)
	}
}

// client registers workspace ws (with its own module folder modules) and connects to its account.
func (r *rig) client(ws, modules string) Conn {
	r.t.Helper()
	conn, _, err := StartModules(r.f, r.c, ws, modules)
	if err != nil {
		r.t.Fatalf("start %s: %v", ws, err)
	}
	r.t.Cleanup(conn.Close)
	return conn
}

// ask sends body on name in workspace ws and gives the answer or the refusal's cause.
func ask(t *testing.T, conn Conn, ws, name, body string) (answer string, refusal *msg.Refusal) {
	t.Helper()
	subject, err := Subject(ws, name)
	if err != nil {
		t.Fatal(err)
	}
	b, err := conn.Request(subject, []byte(body), startWait) // a hang guard only
	if err != nil {
		t.Fatalf("ask %s: %v", name, err)
	}
	var reply msg.Reply
	if err := json.Unmarshal(b, &reply); err != nil {
		t.Fatalf("reply %s: %v", b, err)
	}
	if reply.Refused != nil {
		return "", reply.Refused
	}
	s, _ := reply.Answer.(string)
	return s, nil
}

// answered asks and fails the test on a refusal.
func answered(t *testing.T, conn Conn, ws, name, body string) string {
	t.Helper()
	a, ref := ask(t, conn, ws, name, body)
	if ref != nil {
		t.Fatalf("%s refused: %s", name, ref.Cause)
	}
	return a
}

// pid gives the process field of an echo answer.
func pid(answer string) string {
	if f := strings.Fields(answer); len(f) > 2 {
		return f[2]
	}
	return ""
}

// T1: a second daemon on the same folder stops at the hub lock with "another hub runs", also when the start
// claim counts as left behind; the first hub stays the only one.
func TestOneHubLock(t *testing.T) {
	f := newLocal(t, clock.Real{})
	unlock, err := lockHub(f.tryLock, "/run")
	if err != nil {
		t.Fatalf("first lock: %v", err)
	}
	_, err = lockHub(f.tryLock, "/run")
	var ref *msg.Refusal
	if !errors.As(err, &ref) || !strings.Contains(ref.Cause, "another hub runs") {
		t.Fatalf("second lock: %v; want the refusal another hub runs", err)
	}
	unlock()
	if _, err := lockHub(f.tryLock, "/run"); err != nil {
		t.Errorf("lock after the unlock: %v", err)
	}

	c := clock.NewFake(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	m := newLocal(t, c)
	m.Silent = true // the first daemon is slow: it writes no standing file
	if _, _, err := Start(m, c, "ws-one"); err == nil {
		t.Fatal("a start with a silent daemon answered")
	}
	m.HoldClaim(c.Now().Add(-claimStale - time.Second)) // a stale claim: a second caller spawns again
	_, _, _ = Start(m, c, "ws-one")
	if m.Spawns() < 2 {
		t.Fatalf("%d spawns; want a second", m.Spawns())
	}
	if got := m.Refused(); len(got) != m.Spawns()-1 || !strings.Contains(got[0].Error(), "another hub runs") {
		t.Errorf("the later daemons gave %v; want each to stop at the lock with another hub runs", got)
	}
}

// T2: the hub starts the enabled modules of the record before any request; a disabled module and a side tool
// are not started, and a request to the disabled one gets "disabled".
func TestInstalledModulesStartWithHub(t *testing.T) {
	r := newRig(t, testRecord(), nil)
	r.start()
	if r.procs.Started(echoBin) != 1 || r.procs.Started(twinBin) != 1 || r.procs.Started("") != 2 {
		t.Fatalf("started echo %d, twin %d, all %d; want 1, 1, 2", r.procs.Started(echoBin),
			r.procs.Started(twinBin), r.procs.Started(""))
	}
	conn := r.client("ws-a", "")
	if a := answered(t, conn, "ws-a", "echo/ask", `"hi"`); !strings.HasPrefix(a, "echo "+echoV) ||
		!strings.HasSuffix(a, `ws-a "hi"`) {
		t.Errorf("echo answered %q", a)
	}
	_, ref := ask(t, conn, "ws-a", "off/ask", `"hi"`)
	if ref == nil || ref.Cause != "off is disabled" || !strings.Contains(ref.Remedy, "enable off") {
		t.Errorf("off: %+v; want the refusal off is disabled, with the remedy to enable it", ref)
	}
}

// T3: a request while a module starts gets "starting" after 200 ms of clock time.
func TestStartingAnswersAtOnce(t *testing.T) {
	r := newRig(t, testRecord(), nil)
	r.gate = make(chan struct{})
	r.start()
	conn := r.client("ws-a", "")
	type result struct {
		a   string
		ref *msg.Refusal
	}
	got := make(chan result, 1)
	go func() { a, ref := ask(t, conn, "ws-a", "echo/ask", `"hi"`); got <- result{a, ref} }()
	if d := <-r.wc.made; d != 200*time.Millisecond {
		t.Errorf("the request waits %v; want 200ms", d)
	}
	r.c.Advance(200 * time.Millisecond)
	res := <-got
	if res.ref == nil || res.ref.Cause != "echo is starting, ask again in 1 s" {
		t.Fatalf("%q %+v; want the refusal echo is starting, ask again in 1 s", res.a, res.ref)
	}
	close(r.gate)
	answered(t, conn, "ws-a", "echo/ask", `"again"`)
}

// T4: two workspaces with different data on one version share one process. A workspace with its own build of
// echo gets a second process for that version only; twin stays shared.
func TestOneProcessPerVersion(t *testing.T) {
	own := map[string]Record{filepath.Join("/ws/c/build", RecordFile): {Components: []Component{
		{Name: "echo", Version: ownV, Program: ownBin, Hub: true, Names: []string{"echo/ask"}, Enabled: true}}}}
	r := newRig(t, testRecord(), own)
	r.start()
	a, b, c := r.client("ws-a", ""), r.client("ws-b", ""), r.client("ws-c", "/ws/c/build")
	ea, eb := answered(t, a, "ws-a", "echo/ask", `"data a"`), answered(t, b, "ws-b", "echo/ask", `"data b"`)
	if pid(ea) != pid(eb) || !strings.HasSuffix(ea, `"data a"`) || !strings.HasSuffix(eb, `"data b"`) {
		t.Errorf("a %q, b %q; want one process, each with its own data", ea, eb)
	}
	ec := answered(t, c, "ws-c", "echo/ask", `"data c"`)
	if pid(ec) == pid(ea) || !strings.HasPrefix(ec, "echo "+ownV) {
		t.Errorf("c %q; want its own build %s in a process of its own", ec, ownV)
	}
	if ta, tc := answered(t, a, "ws-a", "twin/ask", `"x"`), answered(t, c, "ws-c", "twin/ask", `"x"`); pid(ta) != pid(tc) {
		t.Errorf("twin a %q, c %q; want one shared process", ta, tc)
	}
	if r.procs.Live(echoBin) != 1 || r.procs.Live(ownBin) != 1 || r.procs.Live(twinBin) != 1 {
		t.Errorf("live echo %d, own %d, twin %d; want one each", r.procs.Live(echoBin), r.procs.Live(ownBin),
			r.procs.Live(twinBin))
	}
}

// T5: a child whose lock another copy holds exits with code 4; the hub counts no fault and starts it again once
// the lock is free.
func TestSecondCopyExits(t *testing.T) {
	r := newRig(t, testRecord(), nil)
	r.procs.Hold(module.LockPath("/run", "echo", echoV))
	r.start()
	<-r.procs.Last(echoBin).Dead()
	if code := r.procs.Last(echoBin).Code(); code != module.ExitHeld {
		t.Fatalf("exit %d; want %d", code, module.ExitHeld)
	}
	if n := r.sup.Faults("echo", echoV); n != 0 {
		t.Errorf("%d faults; want none for a held copy", n)
	}
	r.procs.Free(module.LockPath("/run", "echo", echoV))
	r.sup.Tick()
	if r.procs.Started(echoBin) != 2 {
		t.Fatalf("started %d; want a second start once the lock is free", r.procs.Started(echoBin))
	}
	answered(t, r.client("ws-a", ""), "ws-a", "echo/ask", `"hi"`)
}

// A copy that stays costs a start of a process at each try: the tries become fewer, and never stop.
func TestAHeldCopyIsTriedLessOften(t *testing.T) {
	r := newRig(t, testRecord(), nil)
	r.procs.Hold(module.LockPath("/run", "echo", echoV))
	r.start()
	for range 60 {
		<-r.procs.Last(echoBin).Dead()
		r.c.Advance(time.Second)
		r.sup.Tick()
	}
	if n := r.procs.Started(echoBin); n < 7 || n > 10 {
		t.Errorf("%d starts in a minute; want the first, the next at once, then one after 2, 4, 8 and each 10 s", n)
	}
}

// T6: another protocol, or names that differ from the record, stop the child; a request gets cause and remedy.
func TestHandshakeMismatch(t *testing.T) {
	for what, hello := range map[string]func(module.Hello) module.Hello{
		"protocol 2": func(h module.Hello) module.Hello { h.Protocol = 2; return h },
		"echo/other": func(h module.Hello) module.Hello { h.Names = []string{"echo/other"}; return h },
	} {
		t.Run(what, func(t *testing.T) {
			r := newRig(t, testRecord(), nil)
			r.procs.Program(echoBin, r.echoMain([]string{"echo/ask"}, hello))
			r.start()
			_, ref := ask(t, r.client("ws-a", ""), "ws-a", "echo/ask", `"hi"`)
			if ref == nil || !strings.Contains(ref.Cause, what) || !strings.Contains(ref.Remedy, "run the installer again") {
				t.Fatalf("%+v; want a refusal that names %s, with the remedy run the installer again", ref, what)
			}
			<-r.procs.Last(echoBin).Dead()
			if r.procs.Started(echoBin) != 1 {
				t.Errorf("started %d; want no restart after a mismatch", r.procs.Started(echoBin))
			}
		})
	}
}

// The hub waits for a module as long as the contracts say for the request; a request that declares none waits as before.
func TestTheHubWaitsForAModuleAsTheContractSays(t *testing.T) {
	r := newRig(t, testRecord(), nil)
	waits := map[string]time.Duration{}
	declared := map[string]time.Duration{"echo/ask": 10 * time.Minute}
	r.tune = func(c *SuperviseConfig) {
		dial := c.Dial
		c.Dial = func(account string) (Conn, error) {
			c, err := dial(account)
			return waitConn{c, waits}, err
		}
		c.Wait = func(name string) time.Duration { return declared[name] }
	}
	r.start()
	conn := r.client("ws-a", "")
	subject := module.Subject("ws-a", "echo/ask")
	for _, want := range []time.Duration{10 * time.Minute, wait} {
		answered(t, conn, "ws-a", "echo/ask", `"hi"`)
		if waits[subject] != want {
			t.Errorf("the hub waits %s for the module; want %s", waits[subject], want)
		}
		delete(declared, "echo/ask")
	}
}

// se services lists also the requests that a module program answers, with its asks and refusals.
func TestTheServicesHoldAModuleProgram(t *testing.T) {
	r := newRig(t, testRecord(), nil)
	r.start()
	conn := r.client("ws-a", "")
	answered(t, conn, "ws-a", "echo/ask", `"hi"`)
	ask(t, conn, "ws-a", "echo/ask", `"crash"`)
	i := slices.IndexFunc(r.sup.Services("ws-a"), func(s Served) bool { return s.Name == "echo/ask" })
	if i < 0 {
		t.Fatalf("echo/ask is not in %+v", r.sup.Services("ws-a"))
	}
	if s := r.sup.Services("ws-a")[i]; s.Module != "echo" || s.Asks != 2 || s.Refused != 1 {
		t.Errorf("%+v; want echo with 2 asks and 1 refused", s)
	}
	if ss := r.sup.Services("ws-other"); len(ss) != 0 {
		t.Errorf("a workspace that nobody opened: %+v", ss)
	}
}

// unheardConn is a connection to a busy server: a subscription counts only once a Flush came back.
type unheardConn struct {
	Conn
	late *[]func() error
}

func (c unheardConn) Subscribe(subject string, fn func([]byte) []byte) (func(), error) {
	*c.late = append(*c.late, func() error { _, err := c.Conn.Subscribe(subject, fn); return err })
	return func() {}, nil
}

func (c unheardConn) Flush() error {
	for _, subscribe := range *c.late {
		if err := subscribe(); err != nil {
			return err
		}
	}
	*c.late = nil
	return c.Conn.Flush()
}

// The hub starts a module only when the server knows that the hub listens: a hello that comes earlier is lost, and nothing
// says it again. The module would then start for ever.
func TestNoHelloIsLost(t *testing.T) {
	r := newRig(t, testRecord(), nil)
	r.tune = func(c *SuperviseConfig) {
		dial := c.Dial
		c.Dial = func(account string) (Conn, error) {
			conn, err := dial(account)
			if err != nil || !strings.HasPrefix(account, "MOD_") {
				return conn, err
			}
			return unheardConn{conn, new([]func() error)}, nil
		}
	}
	r.start()
	if a := answered(t, r.client("ws-a", ""), "ws-a", "echo/ask", `"hi"`); !strings.HasPrefix(a, "echo "+echoV) {
		t.Errorf("echo answered %q", a)
	}
}

// T7: the module dies during an ask; that ask gets "stopped while it answered" at once; the hub starts it again.
func TestCrashAnswersInFlight(t *testing.T) {
	r := newRig(t, testRecord(), nil)
	r.start()
	conn := r.client("ws-a", "")
	first := pid(answered(t, conn, "ws-a", "echo/ask", `"hi"`))
	_, ref := ask(t, conn, "ws-a", "echo/ask", `"crash"`)
	if ref == nil || ref.Cause != "echo stopped while it answered; ask again" {
		t.Fatalf("%+v; want the refusal echo stopped while it answered; ask again", ref)
	}
	// The refusal comes before the restart: the next answer shows that the new process runs.
	if again := pid(answered(t, conn, "ws-a", "echo/ask", `"hi"`)); again == first {
		t.Errorf("the answer after the crash came from the dead process %s", first)
	}
	if r.procs.Started(echoBin) != 2 {
		t.Fatalf("started %d; want a restart", r.procs.Started(echoBin))
	}
	if n := r.sup.Faults("echo", echoV); n != 1 {
		t.Errorf("%d faults; want 1", n)
	}
}

// T8: three faults within one minute make the module broken for one minute; then the hub starts it again.
func TestRestartLimit(t *testing.T) {
	r := newRig(t, testRecord(), nil)
	r.start()
	conn := r.client("ws-a", "")
	for range 3 {
		ask(t, conn, "ws-a", "echo/ask", `"crash"`)
		r.c.Advance(10 * time.Second)
	}
	if r.procs.Started(echoBin) != 3 {
		t.Fatalf("started %d; want 3, and no start after the third fault", r.procs.Started(echoBin))
	}
	_, ref := ask(t, conn, "ws-a", "echo/ask", `"hi"`)
	if ref == nil || !strings.HasPrefix(ref.Cause, "echo is broken") || !strings.Contains(ref.Cause, "echo crashed on request") {
		t.Fatalf("%+v; want the refusal echo is broken, with the last exit text", ref)
	}
	r.c.Advance(30 * time.Second)
	r.sup.Tick()
	if r.procs.Started(echoBin) != 3 {
		t.Fatalf("started %d before the minute is over", r.procs.Started(echoBin))
	}
	r.c.Advance(31 * time.Second)
	r.sup.Tick()
	if r.procs.Started(echoBin) != 4 {
		t.Fatalf("started %d; want a start one minute after the third fault", r.procs.Started(echoBin))
	}
	answered(t, conn, "ws-a", "echo/ask", `"hi"`)
}

// T9: module connections and the hub's own keep no hub alive; when the hub stops, its modules stop with it.
func TestModulesKeepNoHubAlive(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	w := idleWatch{idle: 30 * time.Minute, last: now}
	only := []string{adminAccount, hubUser + "ws-1", moduleUser + ModuleAccount("echo", echoV)}
	if n := workspaceClients(only); n != 0 {
		t.Errorf("%d workspace clients among %v; want 0", n, only)
	}
	if n := workspaceClients(append(only, "ws-1")); n != 1 {
		t.Errorf("%d workspace clients; want 1", n)
	}
	if w.done(now.Add(29*time.Minute), only) || !w.done(now.Add(30*time.Minute), only) {
		t.Error("with only module connections, the hub must stop after its idle time, not before")
	}
	w = idleWatch{idle: 30 * time.Minute, last: now}
	if w.done(now.Add(31*time.Minute), append(only, "ws-1")) {
		t.Error("the hub stopped with a workspace client")
	}
	r := newRig(t, testRecord(), nil)
	r.start()
	answered(t, r.client("ws-a", ""), "ws-a", "echo/ask", `"hi"`)
	r.f.Close()
	if n := r.procs.Live(""); n != 0 {
		t.Errorf("%d modules run after the hub stopped", n)
	}
}

// T10: from a module account, a request to a workspace subject reaches nothing; a workspace client cannot reach
// a module subject.
func TestModuleReachesNoWorkspace(t *testing.T) {
	r := newRig(t, testRecord(), nil)
	r.start()
	ws := r.client("ws-a", "")
	answered(t, ws, "ws-a", "echo/ask", `"hi"`)
	p := r.procs.Last(echoBin)
	mod, err := r.f.Dial(p.Env[module.URLEnv], p.Env[module.TokenEnv])
	if err != nil {
		t.Fatalf("the module token: %v", err)
	}
	defer mod.Close()
	subject, _ := Subject("ws-a", "echo/ask")
	if _, err := mod.Request(subject, []byte(`"hi"`), time.Second); !errors.Is(err, ErrNoResponders) {
		t.Errorf("a module reached %s: %v", subject, err)
	}
	if _, err := ws.Request(module.Subject("ws-a", "echo/ask"), []byte(`"hi"`), time.Second); !errors.Is(err, ErrNoResponders) {
		t.Errorf("a workspace client reached the module subject: %v", err)
	}
	if a := ModuleAccount("echo", echoV); strings.HasPrefix(a, "ws-") || !strings.HasPrefix(a, "MOD_echo_") {
		t.Errorf("module account %q", a)
	}
}

// T11: the hub package imports no element package: only the io doors, msg with its contract checker (MSG1.4), the IDs of the errors, the
// module SDK of se, and the resolver and the levels of the findings, parts of the core (MOD1 D2, MOD1.2, ER1.7).
func TestRouterHasNoElements(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range file.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			if strings.HasPrefix(p, "se/") && p != "se/internal/msg" && p != "se/internal/errid" && p != "se/internal/msg/contract" && p != "se/internal/module" && p != "se/internal/module/host" && p != "se/internal/hub/known" && p != "se/internal/resolve" && p != "se/internal/api" &&
				p != "se/internal/io" && !strings.HasPrefix(p, "se/internal/io/") {
				t.Errorf("%s imports %s", f, p)
			}
		}
	}
}

// The install record is read strictly, and the version joins the declared version and the program's hash (S3, S4).
func TestRecordAndVersion(t *testing.T) {
	b, _ := json.Marshal(testRecord())
	rec, err := ReadRecord(b)
	if err != nil || len(rec.Components) != 4 || !rec.Components[1].Enabled || rec.Components[3].Hub {
		t.Fatalf("%+v %v", rec, err)
	}
	if _, err := ReadRecord([]byte(`{"components":[{"name":"echo","colour":"red"}]}`)); err == nil {
		t.Error("an unknown field passed")
	}
	if v := VersionOf("1.2.0", []byte("program")); !strings.HasPrefix(v, "1.2.0+") || len(v) != len("1.2.0+")+8 {
		t.Errorf("version %q; want 1.2.0+ and 8 hex", v)
	}
	if VersionOf("1.2.0", []byte("a")) == VersionOf("1.2.0", []byte("b")) {
		t.Error("two builds of one declared version have one version")
	}
}

var _ sio.Clock = waitClock{}

// F11.j (ST1.7): the hub finds the record of a workspace's own builds below its top folder. A record that changed at the
// same path is read again, one that is gone brings the machine's build back, and the build that nobody uses any more ends, as does one
// that the project switched off.
func TestAProjectChangesItsOwnBuild(t *testing.T) {
	const next = "1.0.0+ffffffff"
	path := filepath.Join("/ws/c", filepath.FromSlash(OwnModules), RecordFile)
	r := newRig(t, testRecord(), nil)
	enabled := true
	with := func(version string) {
		r.seed(path, Record{Components: []Component{{Name: "echo", Version: version, Program: ownBin, Hub: true, Names: []string{"echo/ask"}, Enabled: enabled}}})
	}
	lives := func(want int) {
		t.Helper()
		for range 1000 { // the old process ends beside the test
			if r.procs.Live(ownBin) == want {
				return
			}
			time.Sleep(time.Millisecond)
		}
		t.Errorf("%d processes of the own builds; want %d", r.procs.Live(ownBin), want)
	}
	with(ownV)
	r.start()
	open := func(ws, top string) Conn {
		t.Helper()
		conn, _, err := startAt(r.f, r.c, ws, "", top, time.Time{})
		if err != nil {
			t.Fatalf("start %s: %v", ws, err)
		}
		t.Cleanup(conn.Close)
		return conn
	}
	a, c := open("ws-a", "/ws/a"), open("ws-c", "/ws/c")
	if ea, ec := answered(t, a, "ws-a", "echo/ask", `1`), answered(t, c, "ws-c", "echo/ask", `1`); !strings.HasPrefix(ea, "echo "+echoV) || !strings.HasPrefix(ec, "echo "+ownV) {
		t.Fatalf("a %q, c %q; want the machine's build and its own", ea, ec)
	}
	first := pid(answered(t, c, "ws-c", "echo/ask", `1`))
	open("ws-c", "/ws/c") // the next command of the project, with the same record
	if now := pid(answered(t, c, "ws-c", "echo/ask", `1`)); now != first {
		t.Errorf("the same record gave process %s after %s", now, first)
	}
	with(next)
	open("ws-c", "/ws/c")
	if ec := answered(t, c, "ws-c", "echo/ask", `1`); !strings.HasPrefix(ec, "echo "+next) {
		t.Errorf("after a new build: %q; want %s, also for a session that is open", ec, next)
	}
	lives(1)
	enabled = false // the project switched it off
	with(next)
	open("ws-c", "/ws/c")
	if _, ref := ask(t, c, "ws-c", "echo/ask", `1`); ref == nil || ref.Cause != "echo is disabled" {
		t.Errorf("off: %+v", ref)
	}
	lives(0)
	if r.sup.Faults("echo", ownV)+r.sup.Faults("echo", next) != 0 {
		t.Error("the end of an old build, or of one that is off, counts as a fault")
	}
	r.f.Disk(filepath.Dir(path), nil).Delete(filepath.Base(path))
	open("ws-c", "/ws/c")
	if ec := answered(t, c, "ws-c", "echo/ask", `1`); !strings.HasPrefix(ec, "echo "+echoV) {
		t.Errorf("with no record any more: %q; want the machine's build", ec)
	}
	if r.procs.Live(echoBin) != 1 {
		t.Errorf("the machine's build has %d processes", r.procs.Live(echoBin))
	}
}

// flushed is a connection that tells of each Flush.
type flushed struct {
	Conn
	tell func()
}

func (c flushed) Flush() error { c.tell(); return c.Conn.Flush() }

// Two worktrees can have the same build. One gives it up in the moment in which the other one registers with it: the other one still
// gets a build that runs, and not the one that ended.
func TestABuildThatEndsWhileAWorkspaceRegisters(t *testing.T) {
	own := Record{Components: []Component{{Name: "echo", Version: ownV, Program: ownBin, Hub: true, Names: []string{"echo/ask"}, Enabled: true}}}
	r := newRig(t, testRecord(), map[string]Record{filepath.Join("/ws/b/build", RecordFile): own, filepath.Join("/ws/c/build", RecordFile): own})
	var gives func()
	r.tune = func(c *SuperviseConfig) {
		dial := c.Dial
		c.Dial = func(account string) (Conn, error) {
			conn, err := dial(account)
			if err != nil || account != accountOf("ws-b") {
				return conn, err
			}
			return flushed{conn, func() {
				if give := gives; give != nil {
					gives = nil
					give()
				}
			}}, nil
		}
	}
	r.start()
	c := r.client("ws-c", "/ws/c/build")
	gives = func() {
		if err := r.sup.Register("ws-c", accountOf("ws-c"), ""); err != nil {
			t.Error(err)
		}
	}
	b := r.client("ws-b", "/ws/b/build")
	if eb := answered(t, b, "ws-b", "echo/ask", `1`); !strings.HasPrefix(eb, "echo "+ownV) {
		t.Errorf("b %q; want its own build", eb)
	}
	if ec := answered(t, c, "ws-c", "echo/ask", `1`); !strings.HasPrefix(ec, "echo "+echoV) {
		t.Errorf("c %q; want the machine's build", ec)
	}
	if n := r.procs.Live(ownBin); n != 1 {
		t.Errorf("%d processes of the own build; want 1", n)
	}
}

// A module that dies half a minute after each start is no better than one that dies at once: after three ends in a row it waits, and each wait is
// twice as long as the one before, up to half an hour. It was started again at once, for ever. The program with the door waits a minute at most, for
// no call is checked without it. One that worked for some minutes comes back at once, however often it ended before.
func TestTheWaitOfAModuleThatDiesAgainAndAgain(t *testing.T) {
	const m = time.Minute
	for name, c := range map[string]struct {
		most time.Duration
		runs time.Duration
		want []time.Duration
	}{
		"it dies after half a minute":            {0, m / 2, []time.Duration{0, 0, m, 2 * m, 4 * m, 8 * m, 16 * m, 30 * m, 30 * m}},
		"the program with the door does":         {brokenDoor, m / 2, []time.Duration{0, 0, m, m, m, m}},
		"the program that judges the calls does": {brokenJudge, m / 2, []time.Duration{0, 0, brokenJudge, brokenJudge, brokenJudge, brokenJudge}},
		"it works for ten minutes":               {0, 10 * m, []time.Duration{0, 0, 0, 0, 0}},
	} {
		rec := Record{Components: []Component{{Name: "echo", Version: "1.0.0", Program: echoBin, Hub: true, Names: []string{"echo/ask"}, Enabled: true}}}
		r := newRig(t, rec, nil)
		told := make(chan bool, 1)
		r.tune = func(s *SuperviseConfig) {
			s.Down = func(_, _ string, broken bool) { told <- broken }
			s.Record.Components[0].Most = c.most // the hub sets it, and no record holds it
		}
		r.start()
		var waits []time.Duration
		for range c.want {
			r.c.Advance(c.runs)
			n := r.procs.Started(echoBin)
			r.procs.Last(echoBin).Crash(2, "out of memory")
			broken, wait := <-told, time.Duration(0)
			for ; r.procs.Started(echoBin) == n; wait += brokenJudge {
				if wait > time.Hour {
					t.Fatalf("%s: it never starts again", name)
				}
				r.c.Advance(brokenJudge)
				r.sup.Tick()
			}
			if waits = append(waits, wait); broken != (wait > 0) {
				t.Errorf("%s: a wait of %v is told broken %v", name, wait, broken)
			}
		}
		if !slices.Equal(waits, c.want) {
			t.Errorf("%s: the waits before the next start: %v; want %v", name, waits, c.want)
		}
	}
}
