// Command probe is the SP1 spike: it measures an embedded NATS hub, one per
// machine, with one account per workspace. The hub code is ported from
// quackitect src/index/bus.go (StartBus, Dial) and its standing file and claim
// (door.go claims, main.go standingOf). The code is thrown away after the spike.
package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
)

// Environment a child process inherits (DEC17: a plain random workspace token).
const (
	HubEnv   = "SE_HUB"
	TokenEnv = "SE_HUB_TOKEN"
	adminAcc = "SE_HUB_ADMIN"
	register = "hub.register"
)

// ---------- the hub: ported from quackitect bus.go StartBus ----------

type Hub struct {
	srv   *server.Server
	admin string
	mu    sync.Mutex
	ws    map[string]string // token -> workspace (account name)
}

func token() string {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

// Check binds a connection to the account of its token. An unknown token is refused.
func (h *Hub) Check(c server.ClientAuthentication) bool {
	t := c.GetOpts().Token
	h.mu.Lock()
	ws, ok := h.ws[t]
	h.mu.Unlock()
	if t == h.admin {
		ws, ok = adminAcc, true
	}
	if !ok {
		return false
	}
	acc, _ := h.srv.LookupOrRegisterAccount(ws)
	c.RegisterUser(&server.User{Username: ws, Account: acc})
	return true
}

// fastReady polls readiness every 200 µs. quackitect's StartBus calls
// ReadyForConnections(10 s), which sleeps 25 ms between looks.
var fastReady = true

func ready(s *server.Server) bool {
	if !fastReady {
		return s.ReadyForConnections(10 * time.Second)
	}
	end := time.Now().Add(10 * time.Second)
	for time.Now().Before(end) {
		if s.ReadyForConnections(time.Millisecond) {
			return true
		}
		time.Sleep(200 * time.Microsecond)
	}
	return false
}

func StartHub(js bool, store string) (*Hub, error) {
	h := &Hub{admin: token(), ws: map[string]string{}}
	opts := &server.Options{
		Host: "127.0.0.1", Port: server.RANDOM_PORT, NoLog: true, NoSigs: true,
		MaxPayload: 8 << 20, CustomClientAuthentication: h,
	}
	if js {
		opts.JetStream, opts.StoreDir = true, store
	}
	s, err := server.NewServer(opts)
	if err != nil {
		return nil, err
	}
	h.srv = s
	go s.Start()
	if !ready(s) {
		s.Shutdown()
		return nil, errors.New("the hub did not get ready in 10 s")
	}
	return h, nil
}

func (h *Hub) URL() string { return h.srv.ClientURL() }

func (h *Hub) Close() { h.srv.Shutdown(); h.srv.WaitForShutdown() }

// Serve answers hub.register on the admin account: a workspace token in, its account made.
func (h *Hub) Serve() (*nats.Conn, error) {
	nc, err := nats.Connect(h.URL(), nats.Token(h.admin), nats.InProcessServer(h.srv))
	if err != nil {
		return nil, err
	}
	_, err = nc.Subscribe(register, func(m *nats.Msg) {
		var r struct{ Workspace, Token string }
		if json.Unmarshal(m.Data, &r) != nil || r.Workspace == "" || len(r.Token) < 32 {
			_ = m.Respond([]byte("refused: give a workspace and a token of 32 characters or more"))
			return
		}
		h.mu.Lock()
		h.ws[r.Token] = "ws-" + r.Workspace
		h.mu.Unlock()
		_ = m.Respond([]byte("ok"))
	})
	return nc, err
}

// ---------- the standing file and the claim: ported from quackitect ----------

type Standing struct {
	URL   string `json:"url"`
	Pid   int    `json:"pid"`
	Admin string `json:"admin"`
}

// RuntimeDir is where the standing file lives: $XDG_RUNTIME_DIR/se on Linux,
// %LOCALAPPDATA%\se on Windows, else the user cache folder.
func RuntimeDir() string {
	if d := os.Getenv("SE_HUB_DIR"); d != "" {
		return d
	}
	if d := os.Getenv("XDG_RUNTIME_DIR"); d != "" {
		return filepath.Join(d, "se")
	}
	if d := os.Getenv("LOCALAPPDATA"); d != "" {
		return filepath.Join(d, "se")
	}
	d, _ := os.UserCacheDir()
	return filepath.Join(d, "se", "run")
}

func standingPath() string { return filepath.Join(RuntimeDir(), "hub.json") }
func claimPath() string    { return filepath.Join(RuntimeDir(), "hub.starting") }

func writeStanding(s Standing) error {
	_ = os.MkdirAll(RuntimeDir(), 0o700)
	b, _ := json.Marshal(s)
	tmp := standingPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, standingPath())
}

func readStanding() (Standing, error) {
	var s Standing
	b, err := os.ReadFile(standingPath())
	if err != nil {
		return s, err
	}
	err = json.Unmarshal(b, &s)
	return s, err
}

func claims() bool {
	_ = os.MkdirAll(RuntimeDir(), 0o700)
	if st, err := os.Stat(claimPath()); err == nil && time.Since(st.ModTime()) > 5*time.Second {
		os.Remove(claimPath())
	}
	f, err := os.OpenFile(claimPath(), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return !errors.Is(err, fs.ErrExist)
	}
	f.Close()
	return true
}

// ---------- clients ----------

func dial(url, tok string, opts ...nats.Option) (*nats.Conn, error) {
	return nats.Connect(url, append([]nats.Option{nats.Token(tok), nats.NoReconnect()}, opts...)...)
}

// refusal turns a connect error into a cause and a remedy (Q5).
func refusal(err error) string {
	if os.Getenv(TokenEnv) == "" {
		return "refused: no workspace token in " + TokenEnv + ". Remedy: start this program from se, or from a shell of the workspace."
	}
	if errors.Is(err, nats.ErrAuthorization) || strings.Contains(err.Error(), "Authorization") {
		return "refused: the hub does not know this workspace token. Remedy: run se in the workspace to register it."
	}
	return "refused: no hub answers at " + os.Getenv(HubEnv) + " (" + err.Error() + "). Remedy: run se to start the hub."
}

// ---------- subcommands ----------

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: probe hub|launch|join|echo|child|bench")
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "hub":
		err = runHub()
	case "launch":
		err = launch()
	case "join":
		err = join()
	case "echo":
		err = echo()
	case "child":
		err = child()
	case "bench":
		err = bench()
	default:
		err = fmt.Errorf("unknown verb %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// hub: the daemon. It starts the server, writes the standing file and waits.
func runHub() error {
	t := time.Now()
	h, err := StartHub(os.Getenv("SE_HUB_JS") == "1", filepath.Join(RuntimeDir(), "js"))
	_ = t
	if err != nil {
		return err
	}
	if _, err := h.Serve(); err != nil {
		return err
	}
	if err := writeStanding(Standing{URL: h.URL(), Pid: os.Getpid(), Admin: h.admin}); err != nil {
		return err
	}
	os.Remove(claimPath())
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, os.Interrupt)
	<-sig
	h.Close()
	return nil
}

// launch: what a first se call does when no hub answers. It claims, spawns a
// detached hub, waits for the standing file and exits.
func launch() error {
	if !claims() {
		return errors.New("another caller holds the claim")
	}
	self, _ := os.Executable()
	cmd := exec.Command(self, "hub")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	for i := 0; i < 2000; i++ {
		if s, err := readStanding(); err == nil && s.Pid == cmd.Process.Pid {
			fmt.Println(cmd.Process.Pid)
			return nil
		}
		time.Sleep(time.Millisecond)
	}
	return errors.New("the hub wrote no standing file in 2 s")
}

// join: a later se process reads the standing file, connects and flushes.
func join() error {
	t0 := time.Now()
	s, err := readStanding()
	if err != nil {
		return err
	}
	t1 := time.Now()
	nc, err := dial(s.URL, s.Admin)
	if err != nil {
		return err
	}
	if err := nc.Flush(); err != nil {
		return err
	}
	t2 := time.Now()
	nc.Close()
	fmt.Printf("%d %d\n", t1.Sub(t0).Microseconds(), t2.Sub(t1).Microseconds())
	return nil
}

// echo: a responder in its own process; its workspace token comes from the environment.
func echo() error {
	nc, err := dial(os.Getenv(HubEnv), os.Getenv(TokenEnv))
	if err != nil {
		return errors.New(refusal(err))
	}
	queue := os.Getenv("SE_QUEUE")
	_, err = nc.QueueSubscribe("echo", queue, func(m *nats.Msg) {
		if m.Header.Get("Se-Hold") != "" {
			time.Sleep(2 * time.Second)
		}
		// Mixed builds: a reader at major 1 refuses a newer major and says so.
		if v := m.Header.Get("Se-Version"); v != "" && !strings.HasPrefix(v, "1.") {
			r := nats.NewMsg(m.Reply)
			r.Header.Set("Se-Error", "refused: "+m.Header.Get("Se-Type")+" "+v+" is newer than this build reads (1.x). Remedy: update this clone's se.")
			_ = m.RespondMsg(r)
			return
		}
		_ = m.Respond(m.Data)
	})
	if err != nil {
		return err
	}
	if err := nc.Flush(); err != nil {
		return err
	}
	fmt.Println("ready")
	<-make(chan struct{})
	return nil
}

// child: a program se starts; it joins with the token it inherits or reports the refusal.
func child() error {
	nc, err := dial(os.Getenv(HubEnv), os.Getenv(TokenEnv))
	if err != nil {
		fmt.Println(refusal(err))
		return nil
	}
	defer nc.Close()
	fmt.Println("joined")
	return nil
}

// ---------- the bench ----------

type stats []time.Duration

func (s stats) pct(p float64) time.Duration {
	c := append(stats(nil), s...)
	sort.Slice(c, func(i, j int) bool { return c[i] < c[j] })
	return c[int(float64(len(c)-1)*p)]
}

func (s stats) line(name string) {
	fmt.Printf("%-44s n=%-6d min=%-10v median=%-10v p99=%-10v max=%v\n", name, len(s),
		s.pct(0), s.pct(0.5), s.pct(0.99), s.pct(1))
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func bench() error {
	self, _ := os.Executable()
	tmp, _ := os.MkdirTemp("", "sp1")
	defer os.RemoveAll(tmp)
	os.Setenv("SE_HUB_DIR", tmp)

	// 1a. In-process start, no JetStream and with JetStream.
	for _, c := range []struct{ fast, js bool }{{false, false}, {true, false}, {true, true}} {
		fastReady = c.fast
		js := c.js
		var s stats
		for i := 0; i < 30; i++ {
			t := time.Now()
			h, err := StartHub(js, filepath.Join(tmp, "js"+strconv.Itoa(i)))
			must(err)
			nc, err := dial(h.URL(), h.admin)
			must(err)
			must(nc.Flush())
			s = append(s, time.Since(t))
			nc.Close()
			h.Close()
		}
		s.line(fmt.Sprintf("1a in-process start+flush fast=%v js=%v", c.fast, js))
	}
	fastReady = true

	// 1b. Cold start through a detached daemon: claim, spawn, standing file, first flush.
	{
		var s stats
		for i := 0; i < 15; i++ {
			os.Remove(standingPath())
			t := time.Now()
			out, err := exec.Command(self, "launch").Output()
			must(err)
			st, err := readStanding()
			must(err)
			nc, err := dial(st.URL, st.Admin)
			must(err)
			must(nc.Flush())
			s = append(s, time.Since(t))
			nc.Close()
			pid, _ := strconv.Atoi(strings.TrimSpace(string(out)))
			syscall.Kill(pid, syscall.SIGTERM)
			time.Sleep(20 * time.Millisecond)
		}
		s.line("1b first se: launch daemon to first flush")
	}

	// From here one daemon hub runs for the rest of the bench.
	os.Remove(standingPath())
	out, err := exec.Command(self, "launch").Output()
	must(err)
	hubPid, _ := strconv.Atoi(strings.TrimSpace(string(out)))
	defer syscall.Kill(hubPid, syscall.SIGTERM)
	st, err := readStanding()
	must(err)

	// 1c. A second se process joins: inside the process, and from exec.
	{
		var in, ex stats
		for i := 0; i < 30; i++ {
			t := time.Now()
			o, err := exec.Command(self, "join").Output()
			must(err)
			ex = append(ex, time.Since(t))
			f := strings.Fields(string(o))
			a, _ := strconv.Atoi(f[0])
			b, _ := strconv.Atoi(f[1])
			in = append(in, time.Duration(a+b)*time.Microsecond)
		}
		in.line("1c join inside process: read file+connect")
		ex.line("1c join from exec to exit (process cost)")
	}

	admin, err := dial(st.URL, st.Admin)
	must(err)
	reg := func(ws string) string {
		tok := token()
		b, _ := json.Marshal(map[string]string{"Workspace": ws, "Token": tok})
		r, err := admin.Request(register, b, time.Second)
		must(err)
		if string(r.Data) != "ok" {
			panic(string(r.Data))
		}
		return tok
	}
	tokA, tokB := reg("A"), reg("B")

	spawn := func(tok string, extra ...string) *exec.Cmd {
		cmd := exec.Command(self, "echo")
		cmd.Env = append(os.Environ(), HubEnv+"="+st.URL, TokenEnv+"="+tok)
		cmd.Env = append(cmd.Env, extra...)
		pipe, _ := cmd.StdoutPipe()
		must(cmd.Start())
		buf := make([]byte, 6)
		_, err := pipe.Read(buf)
		must(err)
		return cmd
	}

	// 2. Round trip between two processes through the daemon hub (three processes).
	echoA := spawn(tokA)
	defer echoA.Process.Kill()
	ca, err := dial(st.URL, tokA)
	must(err)
	for _, size := range []int{64, 2048, 65536} {
		body := make([]byte, size)
		var s stats
		for i := 0; i < 200; i++ { // warm up
			_, err := ca.Request("echo", body, time.Second)
			must(err)
		}
		for i := 0; i < 10000; i++ {
			t := time.Now()
			_, err := ca.Request("echo", body, time.Second)
			must(err)
			s = append(s, time.Since(t))
		}
		s.line(fmt.Sprintf("2 round trip %d B, 2 clients + daemon", size))
	}

	// 3. Workspaces: B sees nothing of A; a wrong token is refused.
	{
		cb, err := dial(st.URL, tokB)
		must(err)
		got := 0
		_, err = cb.Subscribe(">", func(m *nats.Msg) {
			if string(m.Data) == "x" {
				got++
			}
		})
		must(err)
		must(cb.Flush())
		for i := 0; i < 100; i++ {
			must(ca.Publish("echo", []byte("x")))
		}
		must(ca.Flush())
		_, err = cb.Request("echo", nil, 200*time.Millisecond)
		time.Sleep(100 * time.Millisecond)
		fmt.Printf("3 workspace B subscribed to '>' saw %d of 100 messages of A; B request to A's echo: %v\n", got, err)
		_, err = dial(st.URL, token())
		fmt.Printf("3 unknown token: %v\n", err)
		cb.Close()
	}

	// 4. Token inheritance.
	for _, tok := range []string{tokA, ""} {
		cmd := exec.Command(self, "child")
		cmd.Env = append(os.Environ(), HubEnv+"="+st.URL)
		if tok != "" {
			cmd.Env = append(cmd.Env, TokenEnv+"="+tok)
		}
		o, err := cmd.Output()
		must(err)
		fmt.Printf("4 child with token=%v: %s", tok != "", o)
	}

	// 7. Mixed builds: version headers on the hub.
	for _, v := range []string{"1.3", "2.0"} {
		m := nats.NewMsg("echo")
		m.Header.Set("Se-Type", "WorkItem")
		m.Header.Set("Se-Version", v)
		m.Data = []byte("{}")
		r, err := ca.RequestMsg(m, time.Second)
		must(err)
		fmt.Printf("7 message version %s: error header %q\n", v, r.Header.Get("Se-Error"))
	}
	_, err = ca.Request("echo", nil, time.Second)
	fmt.Printf("7 after the refusal the reader still answers: %v\n", err == nil)

	// Q18: 3 workers in one queue group, 2,000 items.
	{
		var ws []*exec.Cmd
		for i := 0; i < 3; i++ {
			ws = append(ws, spawn(tokA, "SE_QUEUE=w"))
		}
		echoA.Process.Kill()
		echoA.Wait()
		t := time.Now()
		var wg sync.WaitGroup
		sem := make(chan struct{}, 16)
		for i := 0; i < 2000; i++ {
			wg.Add(1)
			sem <- struct{}{}
			go func() {
				defer wg.Done()
				_, err := ca.Request("echo", make([]byte, 2048), 2*time.Second)
				must(err)
				<-sem
			}()
		}
		wg.Wait()
		fmt.Printf("Q18 3 worker processes, 2000 requests of 2 KB, 16 in flight: %v\n", time.Since(t))
		for _, w := range ws {
			w.Process.Kill()
			w.Wait()
		}
	}

	// 5. Lifetime.
	// 5a. First-caller model: the hub lives in this process; a client in another process.
	{
		h, err := StartHub(false, "")
		must(err)
		h.ws[tokA] = "ws-A"
		cmd := exec.Command(self, "echo")
		cmd.Env = append(os.Environ(), HubEnv+"="+h.URL(), TokenEnv+"="+tokA)
		pipe, _ := cmd.StdoutPipe()
		must(cmd.Start())
		buf := make([]byte, 6)
		pipe.Read(buf)
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		h.Close()
		select {
		case err := <-done:
			fmt.Printf("5a first-caller hub ends: the other process loses the hub and ends (%v)\n", err)
		case <-time.After(2 * time.Second):
			fmt.Println("5a first-caller hub ends: the other process still runs, but has no hub")
			cmd.Process.Kill()
		}
	}
	// 5b. Daemon model: the launcher process already exited; the hub still answers.
	fmt.Printf("5b daemon outlives its launcher: launcher exited, hub pid %d still answers: %v\n", hubPid, ca.Flush() == nil)
	// 5c. The daemon dies hard: a request in flight fails, a new daemon takes over.
	{
		slow := spawn(tokA)
		defer slow.Process.Kill()
		inflight := make(chan error, 1)
		closed := make(chan struct{})
		ca.SetClosedHandler(func(*nats.Conn) { close(closed) })
		go func() {
			hm := nats.NewMsg("echo")
			hm.Header.Set("Se-Hold", "1")
			_, err := ca.RequestMsg(hm, 3*time.Second)
			inflight <- err
		}()
		time.Sleep(20 * time.Millisecond)
		t := time.Now()
		syscall.Kill(hubPid, syscall.SIGKILL)
		<-closed
		detect := time.Since(t)
		err := <-inflight
		os.Remove(standingPath())
		o, err2 := exec.Command(self, "launch").Output()
		must(err2)
		hubPid, _ = strconv.Atoi(strings.TrimSpace(string(o)))
		st2, _ := readStanding()
		nc, err2 := dial(st2.URL, st2.Admin)
		must(err2)
		must(nc.Flush())
		fmt.Printf("5c hub killed: request in flight got %q; close seen in %v; new hub ready after %v\n", err, detect, time.Since(t))
		_, err2 = dial(st2.URL, tokA)
		fmt.Printf("5c old workspace token on the new hub (registration lost): %v\n", err2)
		nc.Close()
		defer syscall.Kill(hubPid, syscall.SIGTERM)
	}
	return nil
}
