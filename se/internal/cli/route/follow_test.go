package route

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"se/internal/io/clock"
)

// F1.e: an open session keeps its pipe when SE ends for a new version. The server that starts again gets the client's hello
// again, whose answer the client does not see twice. The client hears that a tool call was lost, and that the tools changed.
func TestAnOpenSessionGetsTheServerOfTheNewSE(t *testing.T) {
	ends := make(chan bool)
	var starts atomic.Int32
	f := Follow{Every: 5 * time.Millisecond, Clock: clock.Real{}, Start: func(in io.Reader, out io.Writer) error {
		n := starts.Add(1)
		if n == 2 {
			return Gone("no hub yet")
		}
		over := make(chan error, 1)
		go func() {
			for s := bufio.NewScanner(in); s.Scan(); {
				if !strings.Contains(s.Text(), "slow") {
					fmt.Fprintln(out, strings.Replace(s.Text(), `"method":`, fmt.Sprintf(`"server":%d,"to":`, n), 1))
				}
			}
			over <- nil
		}()
		select {
		case err := <-over:
			return err
		case <-ends:
			return Gone("SE ended")
		}
	}}
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	ended := make(chan error, 1)
	go func() { ended <- f.Serve(inR, outW) }()
	answers := bufio.NewScanner(outR)
	expect := func(want string) {
		t.Helper()
		if !answers.Scan() || !strings.Contains(answers.Text(), want) {
			t.Fatalf("the client reads %q; want %q", answers.Text(), want)
		}
	}
	send := func(line string) { _, _ = io.WriteString(inW, line+"\n") }
	const hello, call = `{"id":1,"method":"initialize"}`, `{"id":2,"method":"tools/call"}`
	send(hello)
	expect(`"id":1,"server":1`)
	send(call)
	expect(`"id":2,"server":1`)
	send(`{"id":7,"method":"tools/call","slow":true}`)
	time.Sleep(20 * time.Millisecond) // the server has it
	ends <- true
	expect(`"id":7,"error"`)
	expect("notifications/tools/list_changed")
	send(call)
	expect(`"id":2,"server":3`)
	_ = inW.Close()
	if err := <-ended; err != nil {
		t.Errorf("the session ended: %v", err)
	}
}

// A server that ends for another reason, as with an input it cannot read, ends the session with its error.
func TestASessionEndsWithItsServer(t *testing.T) {
	broken := errors.New("broken")
	f := Follow{Every: time.Millisecond, Clock: clock.Real{}, Start: func(io.Reader, io.Writer) error { return broken }}
	in, _ := io.Pipe()
	if err := f.Serve(in, io.Discard); err != broken {
		t.Errorf("%v; want the error of the server", err)
	}
}
