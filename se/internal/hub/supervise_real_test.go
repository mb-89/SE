package hub

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"

	"se/internal/io/osdoor"
	"se/internal/module"
	"se/internal/testkit/real"
)

// The door suite of the supervisor (HUB1.4 D1 to D4): real processes, the built echo, Linux here.

// buildEcho builds the test module echo once per test into a temporary folder.
func buildEcho(t *testing.T) string {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	return real.Build(t, t.TempDir(), "echo", "../module/testdata/echo")
}

// tokenServer is a NATS server on a loopback port that takes one token: the module account of the door tests.
func tokenServer(t *testing.T, token string) *server.Server {
	t.Helper()
	s, err := server.NewServer(&server.Options{Host: "127.0.0.1", Port: server.RANDOM_PORT, NoLog: true,
		NoSigs: true, Authorization: token})
	if err != nil {
		t.Fatal(err)
	}
	go s.Start()
	if !s.ReadyForConnections(2 * time.Second) {
		t.Fatal("the test server is not ready")
	}
	t.Cleanup(s.Shutdown)
	return s
}

// echoCmd gives a copy of echo that joins url with token, its lock in locks.
func echoCmd(bin, url, token, locks string) *exec.Cmd {
	c := exec.Command(bin)
	c.Env = append(os.Environ(), module.NameEnv+"=echo", module.VersionEnv+"=1.0.0+aaaaaaaa",
		module.URLEnv+"="+url, module.TokenEnv+"="+token, module.LocksEnv+"="+locks)
	return c
}

// exitCode gives the exit code of a finished command.
func exitCode(err error) int {
	var x *exec.ExitError
	if errors.As(err, &x) {
		return x.ExitCode()
	}
	if err != nil {
		return -1
	}
	return 0
}

// D1: ten starts of echo at once leave one process; nine exit with code 4. After a kill, a new copy takes the
// lock at once.
func TestRealOneCopy(t *testing.T) {
	bin := buildEcho(t)
	s := tokenServer(t, "tok")
	nc, err := nats.Connect(s.ClientURL(), nats.Token("tok"))
	if err != nil {
		t.Fatal(err)
	}
	defer nc.Close()
	hellos := make(chan *nats.Msg, 20)
	if _, err := nc.ChanSubscribe(module.HelloSubject, hellos); err != nil {
		t.Fatal(err)
	}
	_ = nc.Flush()
	locks := t.TempDir()
	cmds := make([]*exec.Cmd, 10)
	codes := make(chan int, 10)
	var mu sync.Mutex
	alive := map[int]*exec.Cmd{}
	for i := range cmds {
		cmds[i] = echoCmd(bin, s.ClientURL(), "tok", locks)
		if err := cmds[i].Start(); err != nil {
			t.Fatal(err)
		}
		mu.Lock()
		alive[i] = cmds[i]
		mu.Unlock()
		go func(i int) {
			code := exitCode(cmds[i].Wait())
			mu.Lock()
			delete(alive, i)
			mu.Unlock()
			codes <- code
		}(i)
	}
	for range 9 {
		select {
		case c := <-codes:
			if c != module.ExitHeld {
				t.Errorf("a copy exited with %d; want %d", c, module.ExitHeld)
			}
		case <-time.After(10 * time.Second):
			t.Fatal("nine copies did not exit")
		}
	}
	select {
	case <-hellos:
	case <-time.After(5 * time.Second):
		t.Fatal("no hello from the copy that holds the lock")
	}
	mu.Lock()
	if len(alive) != 1 {
		t.Fatalf("%d copies run; want 1", len(alive))
	}
	for _, c := range alive {
		_ = c.Process.Kill()
	}
	mu.Unlock()
	<-codes
	next := echoCmd(bin, s.ClientURL(), "tok", locks)
	if err := next.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = next.Process.Kill(); _ = next.Wait() }()
	select {
	case <-hellos:
	case <-time.After(5 * time.Second):
		t.Fatal("the new copy did not take the lock after the kill")
	}
}

// D4: $SRV.INFO.se-echo in the module account names the version and the endpoints.
func TestRealMicroInfo(t *testing.T) {
	bin := buildEcho(t)
	s := tokenServer(t, "tok")
	nc, err := nats.Connect(s.ClientURL(), nats.Token("tok"))
	if err != nil {
		t.Fatal(err)
	}
	defer nc.Close()
	hello, _ := nc.SubscribeSync(module.HelloSubject)
	_ = nc.Flush()
	c := echoCmd(bin, s.ClientURL(), "tok", t.TempDir())
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Process.Kill(); _ = c.Wait() }()
	if _, err := hello.NextMsg(5 * time.Second); err != nil {
		t.Fatalf("no hello: %v", err)
	}
	m, err := nc.Request("$SRV.INFO.se-echo", nil, 2*time.Second)
	if err != nil {
		t.Fatalf("info: %v", err)
	}
	var info struct {
		Version   string `json:"version"`
		Endpoints []struct {
			Name    string `json:"name"`
			Subject string `json:"subject"`
		} `json:"endpoints"`
	}
	if err := json.Unmarshal(m.Data, &info); err != nil {
		t.Fatal(err)
	}
	if info.Version != "1.0.0+aaaaaaaa" || len(info.Endpoints) != 1 || info.Endpoints[0].Subject != "mod.*.echo.ask" {
		t.Errorf("info %s; want version 1.0.0+aaaaaaaa and the endpoint mod.*.echo.ask", m.Data)
	}
	r, err := nc.Request(module.Subject("ws-a", "echo/ask"), []byte(`"hi"`), 2*time.Second)
	if err != nil || !strings.Contains(string(r.Data), `ws-a \"hi\"`) {
		t.Errorf("ask: %s %v", r.Data, err)
	}
}

// hubDaemon gives the command of a real hub daemon (this test binary) in dir, with the installed modules of the folder modules.
func hubDaemon(dir, modules string) *exec.Cmd {
	c := exec.Command(os.Args[0])
	c.Env = append(os.Environ(), daemonEnv+"=1", DirEnv+"="+dir, ModulesEnv+"="+modules)
	return c
}

// D2: two hubs started at once on one folder leave one standing file and one process; the other exits with 4.
func TestRealHubLock(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	dir := filepath.Join(t.TempDir(), "run")
	a, b := hubDaemon(dir, ""), hubDaemon(dir, "")
	var errA, errB strings.Builder
	a.Stderr, b.Stderr = &errA, &errB
	if err := a.Start(); err != nil {
		t.Fatal(err)
	}
	if err := b.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Process.Kill(); _ = b.Process.Kill() })
	ends := make(chan struct {
		code int
		text *strings.Builder
	}, 2)
	go func() {
		ends <- struct {
			code int
			text *strings.Builder
		}{exitCode(a.Wait()), &errA}
	}()
	go func() {
		ends <- struct {
			code int
			text *strings.Builder
		}{exitCode(b.Wait()), &errB}
	}()
	select {
	case e := <-ends:
		if e.code != ExitHubRuns || !strings.Contains(e.text.String(), "another hub runs") {
			t.Errorf("the second hub exited %d: %s; want %d and another hub runs", e.code, e.text, ExitHubRuns)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("both hubs run")
	}
	end := time.Now().Add(3 * time.Second)
	for {
		if _, err := (Real{Dir: dir, Doors: realDoors()}).Standing(); err == nil {
			break
		}
		if time.Now().After(end) {
			t.Fatal("no standing file")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// plant installs the program bin as the module name in the folder modules, as an installer does: the program under a new
// name, then the module.yaml in one step.
func plant(t *testing.T, modules, name, version, bin string) {
	t.Helper()
	dir := filepath.Join(modules, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	file := name + "-" + version + filepath.Ext(bin)
	if err := os.WriteFile(filepath.Join(dir, file), b, 0o755); err != nil {
		t.Fatal(err)
	}
	text := "template: manifest/1\nelement: " + name + "\nprogram: {file: " + file + ", args: [" + name + "/ask], version: " +
		version + ", names: [" + name + "/ask]}\n"
	if err := os.WriteFile(filepath.Join(dir, "new"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(dir, "new"), filepath.Join(dir, "module.yaml")); err != nil {
		t.Fatal(err)
	}
}

// realModules is a real hub with the modules echo and twin installed, and a project that names them in its se.yaml.
type realModules struct {
	t                *testing.T
	r                Real
	c                machine
	ws, modules, bin string
	conn             Conn
}

func startModules(t *testing.T) *realModules {
	x := &realModules{t: t, modules: filepath.Join(t.TempDir(), "modules"), bin: buildEcho(t)}
	plant(t, x.modules, "echo", "1.0.0", x.bin)
	plant(t, x.modules, "twin", "1.0.0", x.bin)
	top := t.TempDir()
	if err := os.WriteFile(filepath.Join(top, "se.yaml"), []byte("components:\n  echo: {}\n  twin: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	x.c = realMachine(t, ModulesEnv+"="+x.modules)
	x.r, x.ws = x.c.m.(Real), Workspace(top)
	conn, _, err := startAt(x.r, x.c.c, registerAsk{Workspace: x.ws, Top: top}) // the daemon reads the project itself
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	t.Cleanup(conn.Close)
	x.conn = conn
	return x
}

// says asks the module name until its answer fits, and gives the answer. A refusal is no answer.
func (x *realModules) says(name, body string, fits func(answer string) bool) string {
	x.t.Helper()
	subject, _ := Subject(x.ws, name+"/ask")
	last := ""
	for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		b, err := x.conn.Request(subject, []byte(body), 5*time.Second)
		if err != nil {
			last = err.Error()
			continue
		}
		var r struct{ Answer string }
		last = string(b)
		if json.Unmarshal(b, &r) == nil && r.Answer != "" && fits(r.Answer) {
			return r.Answer
		}
	}
	x.t.Fatalf("%s: the last answer is %s", name, last)
	return ""
}

func anyAnswer(string) bool { return true }

// D3: a module of its own program starts once for the project that names it and stays; after a crash it comes back; a
// killed hub leaves no module.
func TestRealModuleStartsOnceStaysAndComesBack(t *testing.T) {
	x := startModules(t)
	first := x.says("echo", `"hi"`, anyAnswer)
	if !strings.HasPrefix(first, "echo 1.0.0+") || !strings.HasSuffix(first, x.ws+` "hi"`) {
		t.Fatalf("echo answered %q", first)
	}
	twin := pid(x.says("twin", `"hi"`, anyAnswer))
	for range 200 {
		if got := pid(x.says("echo", `"hi"`, anyAnswer)); got != pid(first) {
			t.Fatalf("process %s answers; want %s", got, pid(first))
		}
	}
	subject, _ := Subject(x.ws, "echo/ask")
	if b, err := x.conn.Request(subject, []byte(`"crash"`), 5*time.Second); err != nil || !strings.Contains(string(b), "stopped while it answered") {
		t.Errorf("the ask of the crash: %s %v", b, err)
	}
	again := x.says("echo", `"hi"`, anyAnswer)
	if pid(again) == pid(first) {
		t.Errorf("the dead process %s answers", pid(first))
	}
	if got := pid(x.says("twin", `"hi"`, anyAnswer)); got != twin {
		t.Errorf("twin runs in %s after the crash of echo; want %s", got, twin)
	}
	st, _ := x.r.Standing()
	p, _ := os.FindProcess(st.Pid)
	_ = p.Kill()
	lock := module.LockPath(x.r.Dir, "echo", strings.Fields(again)[1])
	for end := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		unlock, held, err := osdoor.Real{}.TryLock(lock)
		if err == nil && !held {
			unlock()
			return // the module ended with the hub: its lock is free
		}
		if time.Now().After(end) {
			t.Fatal("echo still holds its lock 10 s after the hub was killed")
		}
	}
}

// A new version of echo takes over with no command and no restart of the hub or of twin, and no ask is refused on the
// way. A module that is removed stops.
func TestRealModuleIsSwappedAlone(t *testing.T) {
	x := startModules(t)
	old, twin := x.says("echo", `"hi"`, anyAnswer), pid(x.says("twin", `"hi"`, anyAnswer))
	hub, _ := x.r.Standing()
	plant(t, x.modules, "echo", "2.0.0", x.bin)
	subject, _ := Subject(x.ws, "echo/ask")
	var last string
	for end := time.Now().Add(20 * time.Second); !strings.Contains(last, "echo 2.0.0+"); time.Sleep(2 * time.Millisecond) {
		b, err := x.conn.Request(subject, []byte(`"hi"`), 5*time.Second)
		if last = string(b); err != nil || strings.Contains(last, `"refused"`) {
			t.Fatalf("an ask during the swap: %s %v", b, err)
		}
		if time.Now().After(end) {
			t.Fatalf("the new version does not come: %s", last)
		}
	}
	if got := pid(x.says("twin", `"hi"`, anyAnswer)); got != twin {
		t.Errorf("twin runs in %s after the swap of echo; want %s", got, twin)
	}
	if now, _ := x.r.Standing(); now != hub {
		t.Error("another hub runs after the swap")
	}
	lock := module.LockPath(x.r.Dir, "echo", strings.Fields(old)[1])
	if err := waitFor(func() bool {
		unlock, held, err := osdoor.Real{}.TryLock(lock)
		if err != nil || held {
			return false
		}
		unlock()
		return true
	}); err != nil {
		t.Error("the old version still runs")
	}
	if err := os.RemoveAll(filepath.Join(x.modules, "echo")); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(20 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if _, err := x.conn.Request(subject, []byte(`"hi"`), 5*time.Second); errors.Is(err, ErrNoResponders) {
			break
		}
		if time.Now().After(end) {
			t.Fatal("echo answers after its folder is gone")
		}
	}
}
