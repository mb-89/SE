package route

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/msg"
)

// wire is a hub port with one responder.
type wire struct {
	sio.HubPort
	fn func(msg.Message) ([]msg.Message, error)
}

func (w *wire) Answer(_ string, fn func(msg.Message) ([]msg.Message, error)) (func(), error) {
	w.fn = fn
	return func() {}, nil
}

// rig runs do for each command, and gives its caller.
func rig(t *testing.T, do func(c Call) int) (c Caller, r *Runs, out, errs *bytes.Buffer) {
	t.Helper()
	r = &Runs{Clock: clock.Real{}, Do: do}
	w := &wire{}
	stop, err := r.Serve(w)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	out, errs = &bytes.Buffer{}, &bytes.Buffer{}
	return Caller{In: strings.NewReader(""), Out: out, Err: errs, Ask: func(q *msg.Request) (*msg.Run, error) {
		b, err := msg.Encode(q) // as the hub sends it
		if err != nil {
			return nil, err
		}
		ask, err := msg.Decode(b)
		if err != nil {
			return nil, err
		}
		ms, err := w.fn(ask)
		if err != nil {
			return nil, err
		}
		return ms[0].(*msg.Run), nil
	}}, r, out, errs
}

// The command gets the words, the folder, the environment and the terminal of its caller, who gets both streams, more than
// one step holds, and the exit code.
func TestACommandRunsAsItsCallerTypedIt(t *testing.T) {
	long := strings.Repeat("0123456789abcdef", 200_000) + "\xff\x00"
	c, _, out, errs := rig(t, func(c Call) int {
		fmt.Fprint(c.Out, long)
		fmt.Fprintln(c.Err, c.Words, c.Dir, c.Env["A"], c.Terminal)
		return 3
	})
	code, err := c.Run([]string{"check", "a b"}, "/w/p", map[string]string{"A": "x=1"}, true)
	if err != nil || code != 3 || out.String() != long || errs.String() != "[check a b] /w/p x=1 true\n" {
		t.Errorf("exit %d, %v, %d bytes, %q", code, err, out.Len(), errs)
	}
}

// broken is an input that no command may read.
type broken struct{ t *testing.T }

func (b broken) Read([]byte) (int, error) {
	b.t.Error("the input was read, and the command did not ask for it")
	return 0, io.EOF
}

// The command reads the input of its caller to the end. An input that it does not read stays the caller's.
func TestACommandReadsTheInputOfItsCaller(t *testing.T) {
	c, _, out, _ := rig(t, func(c Call) int {
		if c.Words[0] == "read" {
			_, _ = io.Copy(c.Out, c.In)
		}
		return 0
	})
	text := strings.Repeat("a line\n", 50_000)
	c.In = strings.NewReader(text)
	if code, err := c.Run([]string{"read"}, "/", nil, false); code != 0 || err != nil || out.String() != text {
		t.Errorf("exit %d, %v, %d bytes; want %d", code, err, out.Len(), len(text))
	}
	c.In = broken{t}
	if code, err := c.Run([]string{"no"}, "/", nil, false); code != 0 || err != nil {
		t.Errorf("exit %d, %v", code, err)
	}
}

// A program that needs the terminal runs at the caller's.
func TestAProgramRunsInTheTerminalOfTheCaller(t *testing.T) {
	c, _, _, errs := rig(t, func(c Call) int {
		code, err := c.Program("claude", []string{"--agent", "se"}, "/w/p")
		if err != nil {
			fmt.Fprint(c.Err, err)
		}
		return code
	})
	var got []string
	c.Program = func(name string, args []string, dir string) (int, error) {
		got = append(got, name, strings.Join(args, " "), dir)
		return 7, nil
	}
	if code, err := c.Run([]string{"showcase"}, "/", nil, true); code != 7 || err != nil || strings.Join(got, "|") != "claude|--agent se|/w/p" {
		t.Errorf("exit %d, %v, %v", code, err, got)
	}
	c.Program = func(string, []string, string) (int, error) { return 0, errors.New("no claude here") }
	if _, err := c.Run([]string{"showcase"}, "/", nil, true); err != nil || errs.String() != "no claude here" {
		t.Errorf("%v, %q", err, errs)
	}
}

// Ctrl-C ends the command, and its caller does not wait for it.
func TestTheCallerEndsTheCommand(t *testing.T) {
	ended := make(chan bool)
	c, _, _, _ := rig(t, func(c Call) int { <-c.Cut; ended <- true; return 0 })
	cut := make(chan struct{})
	c.Cut = cut
	time.AfterFunc(20*time.Millisecond, func() { close(cut) })
	if code, err := c.Run([]string{"test"}, "/", nil, true); code != Cut || err != nil {
		t.Errorf("exit %d, %v; want %d", code, err, Cut)
	}
	<-ended
}

// A caller whose reader is gone, as in se ... | head, ends the command too.
func TestNobodyReadsTheCommand(t *testing.T) {
	ended := make(chan bool)
	c, _, _, _ := rig(t, func(c Call) int { fmt.Fprint(c.Out, "x"); <-c.Cut; ended <- true; return 0 })
	r, w := io.Pipe()
	_ = r.Close()
	c.Out = w
	if code, err := c.Run([]string{"check"}, "/", nil, false); code != Cut || err != nil {
		t.Errorf("exit %d, %v", code, err)
	}
	<-ended
}

// A command that breaks ends alone, and says where.
func TestACommandThatBreaksEndsAlone(t *testing.T) {
	c, _, _, errs := rig(t, func(c Call) int {
		if c.Words[0] == "bad" {
			panic("a fault")
		}
		return 0
	})
	if code, err := c.Run([]string{"bad"}, "/", nil, false); code != 1 || err != nil || !strings.Contains(errs.String(), "panic: a fault") {
		t.Errorf("exit %d, %v, %q", code, err, errs)
	}
	if code, err := c.Run([]string{"good"}, "/", nil, false); code != 0 || err != nil {
		t.Errorf("the next command: exit %d, %v", code, err)
	}
}

// A command whose SE is gone says that it ended, and what to do.
func TestTheEndOfSEEndsTheCommand(t *testing.T) {
	c, _, _, _ := rig(t, func(c Call) int { fmt.Fprint(c.Out, "x"); <-c.Cut; return 0 })
	ask, n := c.Ask, 0
	c.Ask = func(q *msg.Request) (*msg.Run, error) {
		if n++; n > 1 {
			q.Args["run"] = "of another SE"
		}
		return ask(q)
	}
	_, err := c.Run([]string{"check"}, "/", nil, false)
	if r := (*msg.Refusal)(nil); !Lost(err) || !errors.As(err, &r) || r.Remedy == "" {
		t.Errorf("%v; want the refusal %s", err, errid.CliRunGone)
	}
}

// A new version of SE waits for a command that runs, but not for one that stays with its session. Once it comes, no command
// starts in the old one: its caller asks the next hub.
func TestANewVersionWaitsForACommand(t *testing.T) {
	end := make(chan bool)
	c, r, _, _ := rig(t, func(c Call) int { fmt.Fprint(c.Out, "x"); <-end; return 0 })
	r.Stays = func(words []string) bool { return words[0] == "mcp" }
	run := func(word string) chan error {
		got := make(chan error, 1)
		go func() { d := c; d.Out = io.Discard; _, err := d.Run([]string{word}, "/", nil, false); got <- err }()
		for { // until it runs
			r.mu.Lock()
			n := len(r.jobs)
			r.mu.Unlock()
			if n > 0 {
				return got
			}
			time.Sleep(time.Millisecond)
		}
	}
	got := run("test")
	if r.May() {
		t.Error("SE may end while a command runs")
	}
	end <- true
	if err := <-got; err != nil {
		t.Error(err)
	}
	got = run("mcp")
	if !r.May() {
		t.Error("SE waits for the server of a session")
	}
	_, err := c.Run([]string{"check"}, "/", nil, false)
	if x := (*msg.Refusal)(nil); !errors.As(err, &x) || x.ID != errid.HubLeaves {
		t.Errorf("a command that comes as SE ends: %v; want %s", err, errid.HubLeaves)
	}
	end <- true
	<-got
}
