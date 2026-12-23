package route

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"maps"
	"slices"
	"sync"
	"time"

	sio "se/internal/io"
)

// Follow keeps the MCP server of an open session. The harness starts se mcp once and keeps it as long as the session, and
// the server runs in the module host. So when SE ends for a new version, or after a fault, the server starts again there
// behind the same pipe, gets the client's hello again, and the client hears that the tools changed.
type Follow struct {
	Every time.Duration // the time between two tries to start the server again
	Clock sio.Clock
	// Start runs the server on in and out until in ends. Its error is Lost when SE ended.
	Start func(in io.Reader, out io.Writer) error
}

// ready is how long a new server may take for its first answer.
const ready = 20 * time.Second

// behind is one run of the server.
type behind struct {
	in    *io.PipeWriter
	first chan []byte // the answer to the client's initialize when it is sent again; nil: every line goes to the client
	ended chan error
}

// Serve serves the client on in and out until in ends.
func (f Follow) Serve(in io.Reader, out io.Writer) error {
	var mu sync.Mutex         // one line of an answer at a time
	open := map[string]bool{} // the ids of the asks that wait for their answer: nobody answers them when the server is lost
	say := func(line []byte) {
		mu.Lock()
		defer mu.Unlock()
		if m, id := head(line); m == "" {
			delete(open, id)
		}
		_, _ = out.Write(append(line, '\n'))
	}
	start := func(again bool) *behind {
		inR, inW := io.Pipe()
		outR, outW := io.Pipe()
		b := &behind{in: inW, ended: make(chan error, 1)}
		if again {
			b.first = make(chan []byte, 1)
		}
		go func() {
			err := f.Start(inR, outW)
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
	now := start(false)
	var hello [][]byte // the client's initialize and its notification that it is ready: a new server gets them again
	for {
		select {
		case line := <-lines:
			switch m, id := head(line); {
			case m == "initialize" || m == "notifications/initialized":
				hello = append(hello, line)
			case m != "" && id != "":
				mu.Lock()
				open[id] = true
				mu.Unlock()
			}
			_, _ = now.in.Write(append(line, '\n')) // a server that ended says so below
		case err := <-read:
			_ = now.in.Close()
			if e := <-now.ended; err == nil && !Lost(e) {
				err = e
			}
			return err
		case err := <-now.ended:
			if !Lost(err) || len(hello) == 0 {
				return err
			}
			for now = nil; now == nil; {
				if now = f.again(start, hello); now == nil {
					f.Clock.Sleep(f.Every)
				}
			}
			mu.Lock()
			lost := slices.Sorted(maps.Keys(open))
			mu.Unlock()
			for _, id := range lost {
				say([]byte(`{"jsonrpc":"2.0","id":` + id + `,"error":{"code":-32603,"message":"SE started again while the tool ran; look what it did, then call it again"}}`))
			}
			say([]byte(`{"jsonrpc":"2.0","method":"notifications/tools/list_changed"}`))
		}
	}
}

// again starts the server and gives it the client's hello; nil: it did not answer.
func (f Follow) again(start func(again bool) *behind, hello [][]byte) *behind {
	next := start(true)
	go func() { _, _ = next.in.Write(append(bytes.Clone(hello[0]), '\n')) }()
	select {
	case <-next.first:
	case <-next.ended:
		return nil
	case <-f.Clock.After(ready):
		_ = next.in.Close()
		return nil
	}
	for _, line := range hello[1:] {
		_, _ = next.in.Write(append(bytes.Clone(line), '\n'))
	}
	return next
}

// head gives the method of a message, "" for an answer, and its id as JSON, "" for none.
func head(line []byte) (method, id string) {
	var m struct {
		Method string
		ID     json.RawMessage
	}
	_ = json.Unmarshal(line, &m)
	return m.Method, string(m.ID)
}
