package hub

import (
	"encoding/json"
	"errors"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/module"
	"se/internal/msg"
)

// The versions and programs of the test record.
const (
	echoV   = "1.0.0+aaaaaaaa"
	echoBin = "/se/modules/echo/" + echoV + "/echo"
	twinBin = "/se/modules/twin/1.0.0+bbbbbbbb/twin"
	ownBin  = "/ws/c/build/echo/echo"
)

// ownProgram is the program file of the workspace c's own build of echo; its version is the declared one and the
// program's hash.
var (
	ownProgram = []byte("own echo")
	ownV       = VersionOf("1.0.0", ownProgram)
)

// Record is the components a test rig starts at the hub's start (SuperviseConfig.Always).
type Record struct{ Components []Component }

// folders gives the installed module folders of a test: for each folder, the module.yaml and the program of each
// component, as the installer writes them (MOD1.11).
func folders(own map[string]Record) func(dir string) fs.FS {
	return func(dir string) fs.FS {
		fsys := fstest.MapFS{}
		for _, c := range own[dir].Components {
			file := filepath.Base(c.Program)
			fsys[c.Name+"/module.yaml"] = &fstest.MapFile{Data: []byte("template: manifest/1\nelement: " + c.Name +
				"\nprogram: {file: " + file + ", version: 1.0.0, names: [" + strings.Join(c.Names, ", ") + "]}\n")}
			fsys[c.Name+"/"+file] = &fstest.MapFile{Data: ownProgram}
		}
		return fsys
	}
}

// testRecord is an install record with echo and twin enabled, off disabled and a side tool.
func testRecord() Record {
	return Record{Components: []Component{
		{Name: "echo", Version: echoV, Program: echoBin, Hub: true, Names: []string{"echo/ask"}, Enabled: true},
		{Name: "twin", Version: "1.0.0+bbbbbbbb", Program: twinBin, Hub: true, Names: []string{"twin/ask"}, Enabled: true},
		{Name: "off", Version: "1.0.0+dddddddd", Program: "/se/modules/off/off", Hub: true, Names: []string{"off/ask"}},
		{Name: "page", Version: "1.0.0+eeeeeeee", Program: "/se/modules/page/page", Hub: false, Enabled: true},
	}}
}

// waitClock tells the test when a wait starts, so the test moves the fake clock only then.
type waitClock struct {
	*clock.Fake
	made chan time.Duration
}

func (w waitClock) After(d time.Duration) <-chan time.Time {
	c := w.Fake.After(d)
	select {
	case w.made <- d:
	default:
	}
	return c
}

type rig struct {
	t     *testing.T
	f     *Fake
	c     *clock.Fake
	wc    waitClock
	procs *FakeProcs
	sup   *Supervisor
	gate  chan struct{} // echo waits for it before it starts, when it is not nil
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
		e, err := s.Dial(s.Env[module.URLEnv], s.Env[module.TokenEnv], "", "")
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

func newRig(t *testing.T, rec Record, own map[string]Record) *rig {
	c := clock.NewFake(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	r := &rig{t: t, f: NewFake(c), c: c, wc: waitClock{c, make(chan time.Duration, 1)}}
	if err := r.f.Spawn(); err != nil {
		t.Fatal(err)
	}
	r.procs = NewFakeProcs(r.f)
	r.procs.Program(echoBin, r.echoMain([]string{"echo/ask"}, nil))
	r.procs.Program(twinBin, r.echoMain([]string{"twin/ask"}, nil))
	r.procs.Program(ownBin, r.echoMain([]string{"echo/ask"}, nil))
	r.sup = r.f.Supervise(SuperviseConfig{Clock: r.wc, Procs: r.procs, Always: rec.Components, Installed: installedDir, Locks: "/run",
		Folder: folders(own)})
	t.Cleanup(func() {
		if r.gate != nil {
			select {
			case <-r.gate:
			default:
				close(r.gate)
			}
		}
		r.sup.Stop()
	})
	return r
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
	b, err := conn.Request(subject, []byte(body), time.Second)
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
// claim is older than 5 s; the first hub stays the only one.
func TestOneHubLock(t *testing.T) {
	var f Fake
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
	m := NewFake(c)
	m.Silent = true // the first daemon is slow: it writes no standing file
	if _, _, err := Start(m, c, "ws-one"); err == nil {
		t.Fatal("a start with a silent daemon answered")
	}
	m.HoldClaim(c.Now().Add(-6 * time.Second)) // a stale claim: a second caller spawns again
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
	r.sup.Start()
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
	r.sup.Start()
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
	own := map[string]Record{"/ws/c/build": {Components: []Component{
		{Name: "echo", Version: ownV, Program: ownBin, Hub: true, Names: []string{"echo/ask"}, Enabled: true}}}}
	r := newRig(t, testRecord(), own)
	r.sup.Start()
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
	r.sup.Start()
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

// T6: another protocol, or names that differ from the record, stop the child; a request gets cause and remedy.
func TestHandshakeMismatch(t *testing.T) {
	for what, hello := range map[string]func(module.Hello) module.Hello{
		"protocol 2": func(h module.Hello) module.Hello { h.Protocol = 2; return h },
		"echo/other": func(h module.Hello) module.Hello { h.Names = []string{"echo/other"}; return h },
	} {
		t.Run(what, func(t *testing.T) {
			r := newRig(t, testRecord(), nil)
			r.procs.Program(echoBin, r.echoMain([]string{"echo/ask"}, hello))
			r.sup.Start()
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
	waits, dial := map[string]time.Duration{}, r.sup.c.Dial
	r.sup.c.Dial = func(account string) (Conn, error) {
		c, err := dial(account)
		return waitConn{c, waits}, err
	}
	declared := map[string]time.Duration{"echo/ask": 10 * time.Minute}
	r.sup.c.Wait = func(name string) time.Duration { return declared[name] }
	r.sup.Start()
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

// T7: the module dies during an ask; that ask gets "stopped while it answered" at once; the hub starts it again.
func TestCrashAnswersInFlight(t *testing.T) {
	r := newRig(t, testRecord(), nil)
	r.sup.Start()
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
	r.sup.Start()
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
	r.sup.Start()
	answered(t, r.client("ws-a", ""), "ws-a", "echo/ask", `"hi"`)
	r.sup.Stop()
	if n := r.procs.Live(""); n != 0 {
		t.Errorf("%d modules run after the hub stopped", n)
	}
}

// T10: from a module account, a request to a workspace subject reaches nothing; a workspace client cannot reach
// a module subject.
func TestModuleReachesNoWorkspace(t *testing.T) {
	r := newRig(t, testRecord(), nil)
	r.sup.Start()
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

// T11: the hub package imports no element package: only the io doors, msg with its contract checker (MSG1.4), the
// module SDK of se, and the resolver, a part of the core (MOD1 D2, MOD1.2).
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
			if strings.HasPrefix(p, "se/") && p != "se/internal/msg" && p != "se/internal/msg/contract" && p != "se/internal/module" && p != "se/internal/resolve" &&
				p != "se/internal/io" && !strings.HasPrefix(p, "se/internal/io/") {
				t.Errorf("%s imports %s", f, p)
			}
		}
	}
}

// The components come from installed module folders, and the version joins the declared version and the program's
// hash (MOD1.11, S4).
func TestComponentsAndVersion(t *testing.T) {
	fsys := folders(map[string]Record{"/m": testRecord()})("/m")
	cs, err := ComponentsOf(fsys, "/m")
	if err != nil || len(cs) != 4 || cs[0].Name != "echo" || !cs[0].Hub || !cs[0].Enabled || cs[0].Program != "/m/echo/echo" || cs[0].Version != VersionOf("1.0.0", ownProgram) {
		t.Fatalf("%+v %v", cs, err)
	}
	if _, err := ComponentsOf(fstest.MapFS{"echo/module.yaml": &fstest.MapFile{Data: []byte("template: manifest/1\nelement: echo\ncolour: red\n")}}, "/m"); err == nil {
		t.Error("an unknown field passed")
	}
	if _, err := ComponentsOf(fstest.MapFS{"echo/module.yaml": &fstest.MapFile{Data: []byte("template: manifest/1\nelement: echo\nprogram: {file: echo, version: 1.0.0}\n")}}, "/m"); err == nil {
		t.Error("a module with no program file passed")
	}
	if v := VersionOf("1.2.0", []byte("program")); !strings.HasPrefix(v, "1.2.0+") || len(v) != len("1.2.0+")+8 {
		t.Errorf("version %q; want 1.2.0+ and 8 hex", v)
	}
	if VersionOf("1.2.0", []byte("a")) == VersionOf("1.2.0", []byte("b")) {
		t.Error("two builds of one declared version have one version")
	}
}

var _ sio.Clock = waitClock{}

// installedDir is the folder of the installed module folders in the rigs (~/.se/modules).
const installedDir = "/home/.se/modules"

// T1 of MOD1.11: a project that names an installed module in its components gets that module's program, started
// from the module's folder; a project that names none gets none, and no record file is read.
func TestStartsFromInstalledFolders(t *testing.T) {
	bin := installedDir + "/echo/echo"
	own := map[string]Record{installedDir: {Components: []Component{
		{Name: "echo", Program: bin, Names: []string{"echo/ask"}}}}}
	r := newRig(t, Record{}, own)
	r.procs.Program(bin, r.echoMain([]string{"echo/ask"}, nil))
	r.sup.Start()
	if n := r.procs.Live(bin); n != 0 {
		t.Fatalf("%d echo before a project names it; want none", n)
	}
	subject, _ := Subject("ws-b", "echo/ask")
	b, _, err := startAt(r.f, r.c, "ws-b", "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Request(subject, []byte(`"x"`), 200*time.Millisecond); err == nil {
		t.Error("a project that names no component got an answer from echo")
	}
	b.Close()
	conn, _, err := startAt(r.f, r.c, "ws-a", "", "", []string{"echo"})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	a := answered(t, conn, "ws-a", "echo/ask", `"hi"`)
	if !strings.HasPrefix(a, "echo "+ownV) || r.procs.Live(bin) != 1 {
		t.Errorf("answer %q, %d live; want echo %s, one process", a, r.procs.Live(bin), ownV)
	}
}
