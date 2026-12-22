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
)

// The door suite of the supervisor (HUB1.4 D1 to D4): real processes, the built echo, Linux here.

// buildEcho builds the test module echo once per test into a temporary folder.
func buildEcho(t *testing.T) string {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	out := filepath.Join(t.TempDir(), "echo")
	if b, err := exec.Command("go", "build", "-o", out, "../module/testdata/echo").CombinedOutput(); err != nil {
		t.Fatalf("build echo: %v\n%s", err, b)
	}
	return out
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

// hubDaemon gives the command of a real hub daemon (this test binary) in dir, with the installed module folders in
// modules.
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

// plantEcho plants the installed module folder of echo in modules: its module.yaml and its program, a copy of bin.
func plantEcho(t *testing.T, modules, bin string) {
	t.Helper()
	dir := filepath.Join(modules, "echo")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	prog, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	yml := "template: manifest/1\nelement: echo\nprogram: {file: echo, version: 1.0.0, names: [echo/ask]}\n"
	if err := os.WriteFile(filepath.Join(dir, "module.yaml"), []byte(yml), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "echo"), prog, 0o755); err != nil {
		t.Fatal(err)
	}
}

// D3: a real hub with a planted module folder starts echo, which answers through the hub; a killed hub leaves no module.
func TestRealModulesStartAndEnd(t *testing.T) {
	bin := buildEcho(t)
	dir := filepath.Join(t.TempDir(), "run")
	modules := filepath.Join(t.TempDir(), "modules") // the installed module folders (MOD1.11)
	plantEcho(t, modules, bin)
	prog, _ := os.ReadFile(bin)
	version := VersionOf("1.0.0", prog)
	x := realMachine(t, ModulesEnv+"="+modules)
	r := x.m.(Real)
	r.Dir = dir
	r.Env = append(r.Env, DirEnv+"="+dir)
	conn, _, err := startAt(r, x.c, "ws-one", "", "", []string{"echo"}) // the project names the component echo
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer conn.Close()
	subject, _ := Subject("ws-one", "echo/ask")
	var answer string
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		b, err := conn.Request(subject, []byte(`"hi"`), 2*time.Second)
		if err != nil {
			t.Fatalf("ask: %v", err)
		}
		if answer = string(b); strings.Contains(answer, `"answer"`) {
			break
		}
	}
	if !strings.Contains(answer, `ws-one \"hi\"`) {
		t.Fatalf("echo answered %s", answer)
	}
	st, _ := r.Standing()
	p, _ := os.FindProcess(st.Pid)
	_ = p.Kill()
	lock := module.LockPath(dir, "echo", version)
	for end := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		unlock, held, err := osdoor.Real{}.TryLock(lock)
		if err == nil && !held {
			unlock()
			return // the module ended with the hub: its lock is free
		}
		if time.Now().After(end) {
			t.Fatal("echo still holds its lock 5 s after the hub was killed")
		}
	}
}
