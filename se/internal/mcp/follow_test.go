package mcp

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"se/internal/io/clock"
)

// echo is a server that answers each line with its name and the line.
func echo(name string, stopped chan<- string) func(io.Reader, io.Writer) error {
	return func(in io.Reader, out io.Writer) error {
		for s := bufio.NewScanner(in); s.Scan(); {
			fmt.Fprintf(out, "%s %s\n", name, s.Text())
		}
		stopped <- name
		return nil
	}
}

// F1.e: an open session keeps its pipe when an update puts another program in the place of se mcp. The new one gets the
// client's hello again, whose answer the client does not see twice, and the client hears that the tools changed.
func TestAnOpenSessionGetsTheServerOfTheNewSE(t *testing.T) {
	var stamp atomic.Value
	stamp.Store("a")
	stopped := make(chan string, 3)
	var programs atomic.Int32
	f := Follow{Runs: "a", Stamp: func() string { return stamp.Load().(string) }, Every: 5 * time.Millisecond, Clock: clock.Real{},
		Start: func(in io.Reader, out io.Writer) error {
			n := programs.Add(1)
			if n == 2 {
				return errors.New("it does not start")
			}
			return echo(fmt.Sprint("new", n), stopped)(in, out)
		}}
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	ended := make(chan error, 1)
	go func() { ended <- f.Serve(inR, outW, echo("own", stopped)) }()
	answers := bufio.NewScanner(outR)
	expect := func(want string) {
		t.Helper()
		if !answers.Scan() || answers.Text() != want {
			t.Fatalf("the client reads %q; want %q", answers.Text(), want)
		}
	}
	send := func(line string) { _, _ = io.WriteString(inW, line+"\n") }
	const hello, call = `{"method":"initialize"}`, `{"method":"tools/call"}`
	const changed = `{"jsonrpc":"2.0","method":"notifications/tools/list_changed"}`
	send(hello)
	expect("own " + hello)
	stamp.Store("") // the file is away while an install puts it there
	time.Sleep(20 * time.Millisecond)
	send(call)
	expect("own " + call)
	stamp.Store("b")
	expect(changed)
	if s := <-stopped; s != "own" {
		t.Errorf("%s stopped; want the server of the old SE", s)
	}
	send(call)
	expect("new1 " + call)
	stamp.Store("c") // this one does not start, so the one that runs goes on
	for programs.Load() < 2 {
		time.Sleep(time.Millisecond)
	}
	send(call)
	expect("new1 " + call)
	stamp.Store("d")
	expect(changed)
	send(call)
	expect("new3 " + call)
	_ = inW.Close()
	err, last := <-ended, []string{<-stopped, <-stopped}
	slices.Sort(last) // each server ends on its own, so they come in no order
	if err != nil || strings.Join(last, " ") != "new1 new3" {
		t.Errorf("the session ended: %v, and %q stopped; want new1 and new3", err, last)
	}
}

// slowOut is a client that takes its time to read a line.
type slowOut struct{ strings.Builder }

func (o *slowOut) Write(b []byte) (int, error) { time.Sleep(time.Second); return o.Builder.Write(b) }

// The process of the server ends with Serve. So the last answer is with the client before it comes back, also when the client closed its
// side at once, as `echo '<a call>' | se mcp` does.
func TestTheLastAnswerIsNotLost(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := Follow{Runs: "a", Stamp: func() string { return "a" }, Every: time.Hour, Clock: clock.Real{}}
		var out slowOut
		if err := f.Serve(strings.NewReader("last\n"), &out, echo("own", make(chan string, 1))); err != nil {
			t.Fatal(err)
		}
		if got := out.String(); got != "own last\n" {
			t.Errorf("the client got %q; want the answer of its last line", got)
		}
	})
}
