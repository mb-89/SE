package localdoor

import (
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/files"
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

// MOD1.12: on Windows a socket stays tied to a program that crashed, and no other program can serve it. The hub then opens
// a new one on the same port before it starts the next program.
func TestACrashThatTiesTheSocketGetsANewOne(t *testing.T) {
	got := make(chan started, 2)
	env := map[string]string{HubDirEnv: filepath.ToSlash(t.TempDir())}
	h := Hold(&Held{Env: env, Write: files.WritePrivate, Runs: func(map[string]string) bool { return true },
		Modules: func(door *os.File) sio.Procs { return starter{door, got} }}, nil)
	h.ties = true
	again := func(int, string) { // as the supervisor does: it starts the next program in the word of the end
		if _, err := h.Start("se", nil, nil, func(int, string) {}); err != nil {
			t.Error(err)
		}
	}
	if _, err := h.Start("se", nil, nil, again); err != nil {
		t.Fatal(err)
	}
	first := <-got
	first.exited(2, "it crashed")
	second := <-got
	if second.door == nil || second.door == first.door {
		t.Fatalf("the next program got the socket %v; want a new one", second.door)
	}
	stop := second.serve(t, env, "second")
	defer stop()
	b, err := os.ReadFile(filepath.Join(env[HubDirEnv], "hook.json"))
	if err != nil {
		t.Fatal(err)
	}
	c, err := Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	if a, err := hookTo(c); err != nil || a != `"second"` {
		t.Errorf("a hook after the crash: %q %v; want the answer of the second", a, err)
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
