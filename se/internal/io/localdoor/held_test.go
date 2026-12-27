package localdoor

import (
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/msg"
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
	}}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return func() { stop(); socket.Free() }
}

// copyOf gives a handle of its own on the socket f, as a program that is started gets one.
func copyOf(f *os.File) (*os.File, error) {
	ln, err := net.FileListener(f)
	if err != nil {
		return nil, err
	}
	defer ln.Close()
	return ln.(*net.TCPListener).File()
}

// MOD1.12: the hub holds the socket of the door, and each program that runs the door serves it: a hook that comes while the
// first one ended and the second one starts gets its answer from the second. Another program of the hub gets no socket. With
// no program for awayFor the port is closed, and the next one opens it again. The next hub takes the socket over.
func TestTheHubHoldsTheSocketOfTheDoor(t *testing.T) {
	env := map[string]string{HubDirEnv: filepath.ToSlash(t.TempDir())}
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
	config := func() Config {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(env[HubDirEnv], "hook.json"))
		if err != nil {
			t.Fatal(err)
		}
		c, err := Decode(b)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	type answer struct {
		text string
		err  error
	}
	post := func(c Config) chan answer {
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
	time.Sleep(awayFor) // past the time of the first one's end
	if !Answers(c.Port) {
		t.Error("the end of the first program closed the socket of the second")
	}
	stop()
	second.exited(1, "it crashed again")
	for end := time.Now().Add(10 * awayFor); Answers(c.Port); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("with no program for the door the port stays open: each hook waits in vain")
		}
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

// failing starts nothing, as for a program whose file went.
type failing struct{}

func (failing) Start(string, []string, map[string]string, func(int, string)) (sio.Proc, error) {
	return nil, os.ErrNotExist
}

// killable is a program that the hub can end.
type killable struct{ killed chan struct{} }

func (k killable) Kill() { close(k.killed) }

// ending starts one killable program.
type ending struct {
	proc   killable
	exited chan func(int, string)
}

func (e ending) Start(_ string, _ []string, _ map[string]string, exited func(int, string)) (sio.Proc, error) {
	e.exited <- exited
	return e.proc, nil
}

// holding gives the hub's side of a door whose program runs on procs, in a run folder of its own, and the config of its door.
func holding(t *testing.T, procs func() sio.Procs) (*Held, func() Config) {
	t.Helper()
	env := map[string]string{HubDirEnv: filepath.ToSlash(t.TempDir())}
	h := Hold(&Held{Env: env, Write: files.WritePrivate, Runs: func(map[string]string) bool { return true },
		Modules: func(*os.File) sio.Procs { return procs() }}, nil)
	t.Cleanup(func() {
		if f := h.Take(); f != nil {
			_ = f.Close()
		}
	})
	return h, func() Config {
		b, err := os.ReadFile(filepath.Join(env[HubDirEnv], "hook.json"))
		if err != nil {
			t.Fatal(err)
		}
		c, err := Decode(b)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
}

// MOD1.12, DEC-3b: the hub does not try again after a program that does not start. So the port closes, also when the
// program before it ended a moment ago: else each hook waits in vain for as long as the hub runs.
func TestThePortClosesWhenTheProgramDoesNotStart(t *testing.T) {
	first := ending{killable{make(chan struct{})}, make(chan func(int, string), 1)}
	procs := sio.Procs(first)
	h, config := holding(t, func() sio.Procs { return procs })
	if _, err := h.Start("se", nil, nil, func(int, string) {}); err != nil {
		t.Fatal(err)
	}
	(<-first.exited)(1, "it crashed")
	procs = failing{}
	if _, err := h.Start("se", nil, nil, func(int, string) {}); err == nil {
		t.Fatal("a program that does not start gives no error")
	}
	for end := time.Now().Add(3 * awayFor); Answers(config().Port); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the port stays open with no program behind it")
		}
	}
}

// MOD1.12: a hub that ends its program hands the socket over next, and saves its values before that. The hooks that wait
// are not lost when this takes longer than awayFor.
func TestTheSocketOutlastsASlowHandover(t *testing.T) {
	e := ending{killable{make(chan struct{})}, make(chan func(int, string), 1)}
	h, config := holding(t, func() sio.Procs { return e })
	p, err := h.Start("se", nil, nil, func(int, string) {})
	if err != nil {
		t.Fatal(err)
	}
	p.Kill()
	<-e.proc.killed
	(<-e.exited)(1, "killed")
	time.Sleep(awayFor + 200*time.Millisecond)
	if !Answers(config().Port) {
		t.Error("the socket closed before the hub gave it away")
	}
}

// port stands in for what Windows keeps of a socket: the program to whose I/O port it is tied, "" for none. A tied socket
// opens in no other program, also when its program has ended. Go ties a socket that it opens, and ties it again when it
// takes a handle on it (net.TCPListener.File).
type port struct {
	mu sync.Mutex
	to string
}

func (p *port) tie(to string) { p.mu.Lock(); p.to = to; p.mu.Unlock() }

func (p *port) untie(*os.File) { p.tie("") }

// opener opens a socket as the program by does.
func (p *port) opener(by string) func(*os.File) (net.Listener, error) {
	return func(f *os.File) (net.Listener, error) {
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.to != "" && p.to != by {
			return nil, errors.New("the socket is tied to " + p.to)
		}
		p.to = by
		return net.FileListener(f)
	}
}

// heldRig is a hub whose door is on a socket that ties as on Windows.
type heldRig struct {
	t    *testing.T
	port port
	h    *Held
	env  map[string]string
	got  chan started
}

func newHeldRig(t *testing.T, untie func(*port) func(*os.File)) *heldRig {
	t.Helper()
	r := &heldRig{t: t, env: map[string]string{HubDirEnv: filepath.ToSlash(t.TempDir())}, got: make(chan started, 1)}
	r.h = Hold(&Held{Env: r.env, Write: files.WritePrivate, Runs: func(map[string]string) bool { return true }, Untie: untie(&r.port),
		Modules: func(door *os.File) sio.Procs {
			if r.port.to == "the hub" { // a start asks for the number of the handle, and Go unties what this program tied
				r.port.tie("")
			}
			return starter{door, r.got}
		}}, nil)
	r.h.socket.open = r.port.opener("the hub")
	t.Cleanup(func() {
		if f := r.h.Take(); f != nil {
			_ = f.Close()
		}
	})
	return r
}

// program starts a program that serves the door as by. stop ends it in order, crash at once.
func (r *heldRig) program(by string) (stop, crash func()) {
	r.t.Helper()
	if _, err := r.h.Start("se", nil, nil, func(int, string) {}); err != nil {
		r.t.Fatal(err)
	}
	p := <-r.got
	d, err := copyOf(p.door)
	if err != nil {
		r.t.Fatal(err)
	}
	s := &Socket{File: d, open: r.port.opener(by), untie: r.port.untie}
	end, err := OpenReal(r.env, s, files.WritePrivate, map[string]Route{"hook": func(string, []byte, func(string) string) []byte {
		return []byte(strconv.Quote(by))
	}}, nil, func(m *msg.Refusal) { r.t.Errorf("%s has no door: %s", by, m.Cause) })
	if err != nil {
		r.t.Fatal(err)
	}
	return func() { end(); r.port.tie(by); s.Free(); p.exited(0, "") },
		func() { end(); r.port.tie(by); _ = s.File.Close(); p.exited(2, "it crashed") }
}

// hook posts a hook and gives the channel of its answer.
func (r *heldRig) hook() chan string {
	r.t.Helper()
	b, err := os.ReadFile(filepath.Join(r.env[HubDirEnv], "hook.json"))
	if err != nil {
		r.t.Fatal(err)
	}
	c, err := Decode(b)
	if err != nil {
		r.t.Fatal(err)
	}
	out := make(chan string, 1)
	go func() {
		a, err := hookTo(c)
		if err != nil {
			a = err.Error()
		}
		out <- a
	}()
	return out
}

// MOD1.12: a door that ends in order leaves its socket untied, so the next program serves the hook that waits in it. Go
// does this by itself, with no call that only Windows has.
func TestADoorThatEndsUntiesItsSocket(t *testing.T) {
	r := newHeldRig(t, func(*port) func(*os.File) { return func(*os.File) {} })
	stop, _ := r.program("first")
	stop()
	waits := r.hook()
	time.Sleep(50 * time.Millisecond)
	stop, _ = r.program("second")
	defer stop()
	if a := <-waits; a != `"second"` {
		t.Errorf("a hook between two doors: %s; want the answer of the second", a)
	}
}

// MOD1.12: a program that crashes leaves the socket tied. The hub unties it, and the hook that waits gets its answer.
func TestTheHubUntiesTheSocketOfACrash(t *testing.T) {
	r := newHeldRig(t, func(p *port) func(*os.File) { return p.untie })
	_, crash := r.program("first")
	crash()
	waits := r.hook()
	time.Sleep(50 * time.Millisecond)
	stop, _ := r.program("second")
	defer stop()
	if a := <-waits; a != `"second"` {
		t.Errorf("a hook after a crash: %s; want the answer of the second", a)
	}
}

// MOD1.12: a socket that stays tied is of no use. The hub opens a new one on the same port, so the door comes back.
func TestASocketThatStaysTiedGivesWayToANewOne(t *testing.T) {
	r := newHeldRig(t, func(*port) func(*os.File) { return func(*os.File) {} })
	_, crash := r.program("first")
	crash()
	r.h.socket.open = func(*os.File) (net.Listener, error) { // the new socket has no tie
		if r.port.to != "" {
			defer r.port.tie("")
		}
		return nil, errors.New("tied")
	}
	stop, _ := r.program("second")
	defer stop()
	if a := <-r.hook(); a != `"second"` {
		t.Errorf("a hook after a crash: %s; want the answer of the second", a)
	}
}

// hookTo posts a hook to the door of c and gives the body of the answer.
func hookTo(c Config) (string, error) {
	h := http.Header{}
	h.Set("Authorization", "Bearer "+c.Token)
	h.Set("Content-Type", "application/json")
	b, err := post(newClient(5*time.Second), "http://"+addr(c.Port)+"/hook/claude", h, []byte("{}"))
	return string(b), err
}
