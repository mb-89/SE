package localdoor

import (
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"se/internal/io/files"
	"se/internal/io/localdoor/talk"
	sio "se/internal/io/port"
)

// started is a program that the fake starter runs: the socket it got, and its end.
type started struct {
	door   *os.File
	exited func(int, string)
}

// starter keeps what it started.
type starter struct {
	door *os.File
	got  chan started
}

func (s starter) Start(_ string, _ []string, _ map[string]string, exited func(int, string)) (sio.Proc, error) {
	s.got <- started{s.door, exited}
	return nil, nil
}

// serve runs a door on the socket that the program got, as the part of the Agent module does, and gives its stop. Its
// answer names it.
func (s started) serve(t *testing.T, env map[string]string, name string) func() {
	t.Helper()
	d, err := copyOf(s.door)
	if err != nil {
		t.Fatal(err)
	}
	socket := &Socket{File: d}
	stop, err := OpenReal(env, socket, files.WritePrivate, map[string]Route{"hook": func(string, []byte, func(string) string) []byte {
		return []byte(strconv.Quote(name))
	}}, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return func() { stop(); _ = socket.File.Close() }
}

// copyOf gives a handle of its own on the socket f, as a program that is started gets one.
func copyOf(f *os.File) (*os.File, error) {
	ln, err := Listener(f)
	if err != nil {
		return nil, err
	}
	defer ln.Close()
	return ln.(*net.TCPListener).File()
}

// MOD1.12: the hub holds the socket of the door, and each program that runs the door serves it: a hook that comes while the
// first one ended and the second one starts gets its answer from the second. Another program of the hub gets no socket. With
// no program the port stays open, and a hook hears in its time that nobody checks it. The next hub takes the socket over.
func TestTheHubHoldsTheSocketOfTheDoor(t *testing.T) {
	env := map[string]string{sio.HubDirEnv: filepath.ToSlash(t.TempDir())}
	got := make(chan started, 1)
	hold := func(f *os.File) *Held {
		return Hold(&Held{Env: env, Write: files.WritePrivate, Runs: func(env map[string]string) bool { return env["M"] == "host" },
			Modules: func(door *os.File) sio.Procs { return starter{door, got} }}, f)
	}
	h := hold(nil)
	start := func(h *Held, module string) started {
		t.Helper()
		if _, err := h.Start("se", nil, map[string]string{"M": module}, func(int, string) {}); err != nil {
			t.Fatal(err)
		}
		return <-got
	}
	if x := start(h, "clock"); x.door != nil {
		t.Error("a program with no door got the socket")
	}
	config := func() talk.Config {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(env[sio.HubDirEnv], "hook.json"))
		if err != nil {
			t.Fatal(err)
		}
		c, err := talk.Decode(b)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	type answer struct {
		text string
		err  error
	}
	post := func(c talk.Config) chan answer {
		out := make(chan answer, 1)
		go func() {
			b, err := hookTo(c)
			out <- answer{b, err}
		}()
		return out
	}

	first := start(h, "host")
	c := config()
	stop := first.serve(t, env, "first")
	if a := <-post(c); a.err != nil || a.text != `"first"` {
		t.Fatalf("the first door: %q %v", a.text, a.err)
	}
	stop()
	first.exited(1, "it crashed")
	waits := post(c) // no program serves the door now
	time.Sleep(50 * time.Millisecond)
	second := start(h, "host")
	if again := config(); again != c {
		t.Errorf("the second door has %+v; want the port and the token of the first, %+v", again, c)
	}
	stop = second.serve(t, env, "second")
	if a := <-waits; a.err != nil || a.text != `"second"` {
		t.Errorf("a hook between two doors: %q %v; want the answer of the second", a.text, a.err)
	}
	stop()
	second.exited(1, "it crashed again")
	if a := <-post(c); a.err != nil || !strings.Contains(a.text, "SE did nothing") {
		t.Errorf("with no program: %q %v; want a word that nobody came", a.text, a.err)
	}
	third := start(h, "host")
	stop = third.serve(t, env, "third")
	if a := <-post(c); a.err != nil || a.text != `"third"` {
		t.Errorf("the door after a time with none: %q %v", a.text, a.err)
	}

	stop() // the hub ends, and the next one takes its place
	third.exited(0, "")
	f := h.Take()
	if f == nil || h.Take() != nil {
		t.Fatalf("the hub gives the socket %v", f)
	}
	waits = post(c)
	stop = start(hold(f), "host").serve(t, env, "next")
	if a := <-waits; a.err != nil || a.text != `"next"` {
		t.Errorf("a hook between two hubs: %q %v; want the answer of the next", a.text, a.err)
	}
	stop()
}

// failing is a starter whose program does not start.
type failing struct{}

func (failing) Start(string, []string, map[string]string, func(int, string)) (sio.Proc, error) {
	return nil, os.ErrNotExist
}

// A program that does not start serves nobody: the port stays, and a tool call hears that nobody checked it.
func TestAStartThatFailsRefusesNoCall(t *testing.T) {
	env := map[string]string{sio.HubDirEnv: filepath.ToSlash(t.TempDir())}
	h := Hold(&Held{Env: env, Write: files.WritePrivate, Runs: func(map[string]string) bool { return true }, after: 20 * time.Millisecond,
		Modules: func(*os.File) sio.Procs { return failing{} }}, nil)
	if _, err := h.Start("se", nil, nil, func(int, string) {}); err == nil {
		t.Fatal("the program started")
	}
	defer func() { _ = h.Take().Close() }()
	b, err := os.ReadFile(filepath.Join(env[sio.HubDirEnv], "hook.json"))
	if err != nil {
		t.Fatal(err)
	}
	c, err := talk.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	for range 5 {
		if got, err := hookOf(c, `{"hook_event_name":"PreToolUse"}`); err != nil || !strings.Contains(got, "[SE] not checked") {
			t.Fatalf("a tool call with no program: %q %v; want a word that nobody checked it", got, err)
		}
	}
}

// hookTo posts a hook to the door of c and gives the body of the answer.
func hookTo(c talk.Config) (string, error) { return hookOf(c, "{}") }

func hookOf(c talk.Config, body string) (string, error) {
	h := http.Header{}
	h.Set("Authorization", "Bearer "+c.Token)
	h.Set("Content-Type", "application/json")
	b, err := post(newClient(5*time.Second), "http://"+talk.Addr(c.Port)+"/hook/claude", h, []byte(body))
	return string(b), err
}

// killed is a program that somebody ends.
type killed chan struct{}

func (k killed) Kill() { close(k) }

// hangs starts programs that serve nobody.
type hangs struct{ ended chan struct{} }

func (h hangs) Start(_ string, _ []string, _ map[string]string, exited func(int, string)) (sio.Proc, error) {
	k := make(killed)
	go func() { <-k; exited(-1, "killed"); close(h.ended) }()
	return k, nil
}

// held gives a holder whose program serves nobody, the caller of its door, and what the hub hears at its end. moved is the time in seconds.
func held(t *testing.T, x hangs, moved *atomic.Int64) (h *Held, call func(), said *string) {
	t.Helper()
	said = new(string)
	h = &Held{Env: map[string]string{sio.HubDirEnv: filepath.ToSlash(t.TempDir())}, Write: files.WritePrivate, Runs: func(map[string]string) bool { return true },
		Modules: func(*os.File) sio.Procs { return x }, after: 50 * time.Millisecond, now: func() time.Time { return time.Unix(moved.Load(), 0) }}
	if _, err := h.Start("se", nil, nil, func(_ int, text string) { *said = text }); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = h.Take().Close() })
	b, err := os.ReadFile(filepath.Join(h.Env[sio.HubDirEnv], "hook.json"))
	if err != nil {
		t.Fatal(err)
	}
	c, err := talk.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	return h, func() {
		t.Helper()
		caller, err := net.Dial("tcp", "127.0.0.1:"+strconv.Itoa(c.Port))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = caller.Close() })
	}, said
}

// ends waits for the end of the program, and looks what the hub hears of it.
func (h hangs) ends(t *testing.T, said *string) {
	t.Helper()
	select {
	case <-h.ended:
	case <-time.After(10 * time.Second): // a hang guard only
		t.Fatal("a program that takes no caller goes on")
	}
	if !strings.Contains(*said, "took no call") {
		t.Errorf("the hub hears %q; want why it was ended", *said)
	}
}

// A program that hangs between two calls takes no caller: the hub ends it, and says why. One that started a moment ago has its time.
func TestAProgramThatTakesNoCallIsEnded(t *testing.T) {
	var moved atomic.Int64
	x := hangs{make(chan struct{})}
	_, call, said := held(t, x, &moved)
	call()
	select {
	case <-x.ended:
		t.Fatal("the program had no time to start")
	case <-time.After(300 * time.Millisecond):
	}
	moved.Store(int64(settled / time.Second))
	call() // the first one got its word
	x.ends(t, said)
}

// A program that took a caller has started: when it hangs a moment later, the hub ends it with no wait for the time of a start.
func TestAProgramThatHangsRightAfterItsFirstCallIsEnded(t *testing.T) {
	x := hangs{make(chan struct{})}
	h, call, said := held(t, x, new(atomic.Int64))
	l, err := Listener(h.socket.File)
	if err != nil {
		t.Fatal(err)
	}
	took := func() bool { h.mu.Lock(); defer h.mu.Unlock(); return h.serves.took }
	for !took() { // a call that is taken at once can pass between two looks of the hub
		call()
		time.Sleep(20 * time.Millisecond)
		_ = l.(*net.TCPListener).SetDeadline(time.Now().Add(time.Second))
		if c, err := l.Accept(); err == nil { // else the hub gave it its word, on a machine that is slow
			defer c.Close()
		}
		time.Sleep(20 * time.Millisecond)
	}
	_ = l.Close()
	call()
	x.ends(t, said)
}

// While no hub is there, a tool call hears that nobody checked it, and the start of a session gets no answer: se-hook then starts a hub. After the
// stop the socket is free for the next one.
func TestTheHooksHearThatNoHubIsThere(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	f, err := ln.(*net.TCPListener).File()
	if err != nil {
		t.Fatal(err)
	}
	_ = ln.Close()
	stop, err := Away(f)
	if err != nil {
		t.Fatal(err)
	}
	url := "http://" + ln.Addr().String() + "/hook/claude"
	for event, want := range map[string]string{"PreToolUse": "not checked", "PostToolUse": "SE did nothing", "SessionStart": ""} {
		b, err := post(newClient(talk.HookWait), url, http.Header{}, []byte(`{"hook_event_name":"`+event+`"}`))
		if (err != nil) != (want == "") || !strings.Contains(string(b), want) {
			t.Errorf("%s: %q %v; want %q", event, b, err, want)
		}
	}
	stop()
	_ = f.Close()
	at := ln.Addr().String()
	for range 100 { // the watch gives its handle back a moment later
		if ln, err = net.Listen("tcp", at); err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("the port is not free: %v", err)
	}
	_ = ln.Close()
}
