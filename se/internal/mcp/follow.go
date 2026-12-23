package mcp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"sync"
	"time"

	sio "se/internal/io"
)

// Follow keeps the MCP server of an open session of the build that the hub is of. The harness starts `se mcp` once and keeps
// it as long as the session. So when another build takes over, this process starts its program behind the same pipe, hands
// the client's messages to it, and tells the client that the tools changed. Until then it serves itself. It looks before
// each call of a tool, for a hub answers its own build only, and else now and then.
type Follow struct {
	Now   func() (stamp, program string) // the program that must serve now, and its stamp; "" while it is away
	Runs  string                         // the stamp of the build that this process runs
	Every time.Duration                  // how often it looks
	Clock sio.Clock
	// Start runs the program as a server on in and out, until in ends.
	Start func(program string, in io.Reader, out io.Writer) error
}

// ready is how long a new server may take for its first answer.
const ready = 20 * time.Second

// behind is one server: this process's own, or a program behind it.
type behind struct {
	in    *io.PipeWriter
	first chan []byte // the answer to the client's initialize when it is sent again; nil: every line goes to the client
	ended chan error
}

// Serve serves the client on in and out until in ends. own is the server of this process.
func (f Follow) Serve(in io.Reader, out io.Writer, own func(in io.Reader, out io.Writer) error) error {
	var mu sync.Mutex // one line of an answer at a time
	say := func(line []byte) {
		mu.Lock()
		defer mu.Unlock()
		_, _ = out.Write(append(line, '\n'))
	}
	start := func(serve func(io.Reader, io.Writer) error, again bool) *behind {
		inR, inW := io.Pipe()
		outR, outW := io.Pipe()
		b := &behind{in: inW, ended: make(chan error, 1)}
		if again {
			b.first = make(chan []byte, 1)
		}
		go func() {
			err := serve(inR, outW)
			_ = inR.CloseWithError(io.ErrClosedPipe) // a write to a server that ended does not wait
			_ = outW.CloseWithError(io.EOF)
			b.ended <- err
		}()
		go func() {
			for r, held := bufio.NewReader(outR), again; ; {
				line, err := r.ReadBytes('\n')
				if line = bytes.TrimSpace(line); len(line) > 0 {
					if held {
						b.first <- bytes.Clone(line)
						held = false
					} else {
						say(line)
					}
				}
				if err != nil {
					return
				}
			}
		}()
		return b
	}
	lines, read := make(chan []byte), make(chan error, 1)
	go func() {
		r := bufio.NewReader(in)
		for {
			line, err := r.ReadBytes('\n')
			if line = bytes.TrimSpace(line); len(line) > 0 {
				lines <- line
			}
			if err != nil {
				if err == io.EOF {
					err = nil
				}
				read <- err
				return
			}
		}
	}()
	now := start(own, false)
	runs := f.Runs
	var hello [][]byte // the client's initialize and its notification that it is ready: a new server gets them again
	follow := func() {
		s, program := f.Now()
		if s == "" || s == runs || len(hello) == 0 {
			return
		}
		runs = s // a program that does not start is tried once: the next install has another stamp
		next := start(func(in io.Reader, out io.Writer) error { return f.Start(program, in, out) }, true)
		go func() { _, _ = next.in.Write(append(bytes.Clone(hello[0]), '\n')) }()
		select {
		case <-next.first:
		case <-next.ended:
			return
		case <-f.Clock.After(ready):
			_ = next.in.Close()
			return
		}
		for _, line := range hello[1:] {
			_, _ = next.in.Write(append(bytes.Clone(line), '\n'))
		}
		_ = now.in.Close() // it ends its last answer, which still goes to the client
		now = next
		say([]byte(`{"jsonrpc":"2.0","method":"notifications/tools/list_changed"}`))
	}
	look := f.Clock.After(f.Every)
	for {
		select {
		case line := <-lines:
			switch method(line) {
			case "initialize", "notifications/initialized":
				hello = append(hello, line)
			case "tools/call":
				follow()
			}
			if _, err := now.in.Write(append(line, '\n')); err != nil {
				return <-now.ended
			}
		case err := <-read:
			_ = now.in.Close()
			if e := <-now.ended; err == nil {
				err = e
			}
			return err
		case <-look:
			look = f.Clock.After(f.Every)
			follow()
		}
	}
}

// method gives the method of a message of the client, "" for an answer.
func method(line []byte) string {
	var m struct{ Method string }
	_ = json.Unmarshal(line, &m)
	return m.Method
}
