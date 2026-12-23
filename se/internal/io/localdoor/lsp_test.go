package localdoor

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/iotest"
	"time"

	"se/internal/io/clock"
)

// daemon is a stand-in for the server of the route lsp: it knows the sessions that began with it.
type daemon struct {
	mu     sync.Mutex
	up     bool
	known  map[string]chan string // session -> the messages for the editor
	got    []string               // each message of the editor: "<method> <text or id>"
	spawns int
	ids    int
	clock  *clock.Fake
}

func newDaemon(up bool) *daemon {
	return &daemon{up: up, known: map[string]chan string{}, clock: clock.NewFake(time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC))}
}

func (d *daemon) world() LSPWorld {
	return LSPWorld{Post: d.post, Clock: d.clock, Spawn: func() error { d.mu.Lock(); d.spawns++; d.mu.Unlock(); return nil },
		ID: func() string { d.mu.Lock(); defer d.mu.Unlock(); d.ids++; return fmt.Sprint("s", d.ids) }}
}

func (d *daemon) post(id string, body []byte) ([]byte, error) {
	var p struct {
		Messages    []rpc
		Wait, Close bool
	}
	_ = json.Unmarshal(body, &p)
	d.mu.Lock()
	if !d.up {
		d.mu.Unlock()
		return nil, errors.New("connection refused")
	}
	if len(p.Messages) > 0 && p.Messages[0].Method == "initialize" {
		d.known[id] = make(chan string, 100)
		d.known[id] <- `{"jsonrpc":"2.0","id":` + string(p.Messages[0].ID) + `,"result":{"capabilities":{}}}`
	}
	c := d.known[id]
	for _, m := range p.Messages {
		what := m.Params.Doc.Text
		for _, x := range m.Params.Changes {
			what += x.Text
		}
		d.got = append(d.got, strings.TrimSpace(m.Method+" "+what+string(m.ID)))
	}
	if p.Close && c != nil {
		close(c)
		delete(d.known, id)
	}
	d.mu.Unlock()
	if c == nil {
		return []byte(`{"known":false,"messages":[]}`), nil
	}
	if p.Wait {
		m, ok := <-c
		if !ok {
			return []byte(`{"known":false,"messages":[]}`), nil
		}
		return []byte(`{"known":true,"messages":[` + m + `]}`), nil
	}
	return []byte(`{"known":true,"messages":[]}`), nil
}

// restart ends every session.
func (d *daemon) restart() {
	d.mu.Lock()
	for id, c := range d.known {
		close(c)
		delete(d.known, id)
	}
	d.got = nil
	d.mu.Unlock()
}

func (d *daemon) say(m string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, c := range d.known {
		c <- m
	}
}

// editor runs the forwarder with pipes.
type editor struct {
	t    *testing.T
	in   *io.PipeWriter
	out  chan string
	done chan error
}

func edit(t *testing.T, d *daemon) *editor {
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	e := &editor{t: t, in: inW, out: make(chan string, 100), done: make(chan error, 1)}
	go func() { e.done <- ForwardLSP(d.world(), inR, outW); _ = outW.Close() }()
	go func() {
		defer close(e.out)
		for r := bufio.NewReader(outR); ; {
			b, err := frame(r)
			if err != nil {
				return
			}
			e.out <- string(b)
		}
	}()
	return e
}

func framed(ms ...string) string {
	var b strings.Builder
	for _, m := range ms {
		fmt.Fprintf(&b, "Content-Length: %d\r\n\r\n%s", len(m), m)
	}
	return b.String()
}

func (e *editor) say(ms ...string) {
	e.t.Helper()
	if _, err := io.WriteString(e.in, framed(ms...)); err != nil {
		e.t.Fatal(err)
	}
}

// hears gives the next message to the editor. The wait is a hang guard; it moves the clock for a forwarder that waits.
func (e *editor) hears(d *daemon) string {
	e.t.Helper()
	for range 5000 {
		select {
		case m := <-e.out:
			return m
		case <-time.After(time.Millisecond):
			d.clock.Advance(pause)
		}
	}
	e.t.Fatal("the editor hears nothing")
	return ""
}

// until waits for what the daemon got.
func (d *daemon) until(t *testing.T, want ...string) {
	t.Helper()
	var got []string
	for range 5000 {
		d.mu.Lock()
		got = slices.Clone(d.got)
		d.mu.Unlock()
		if slices.Equal(got, want) {
			return
		}
		time.Sleep(time.Millisecond)
		d.clock.Advance(pause)
	}
	t.Fatalf("the daemon got\n %q\nwant\n %q", got, want)
}

const (
	lspBegin  = `{"jsonrpc":"2.0","id":0,"method":"initialize","params":{}}`
	lspReady  = `{"jsonrpc":"2.0","method":"initialized","params":{}}`
	lspOpenA  = `{"jsonrpc":"2.0","method":"textDocument/didOpen","params":{"textDocument":{"uri":"file:///a.md","languageId":"markdown","version":1,"text":"one"}}}`
	lspOpenB  = `{"jsonrpc":"2.0","method":"textDocument/didOpen","params":{"textDocument":{"uri":"file:///b.md","languageId":"markdown","version":1,"text":"b"}}}`
	lspEditA  = `{"jsonrpc":"2.0","method":"textDocument/didChange","params":{"textDocument":{"uri":"file:///a.md","version":2},"contentChanges":[{"text":"two"}]}}`
	lspCloseB = `{"jsonrpc":"2.0","method":"textDocument/didClose","params":{"textDocument":{"uri":"file:///b.md"}}}`
	lspMarkA  = `{"jsonrpc":"2.0","method":"textDocument/publishDiagnostics","params":{"uri":"file:///a.md","diagnostics":[{"code":"x"}]}}`
	lspShut   = `{"jsonrpc":"2.0","id":9,"method":"shutdown"}`
	lspExit   = `{"jsonrpc":"2.0","method":"exit"}`
)

// ends says shutdown and exit, and waits for the end of the forwarder.
func (e *editor) ends(d *daemon) {
	e.t.Helper()
	e.say(lspShut)
	if got := e.hears(d); got != `{"id":9,"jsonrpc":"2.0","result":null}` {
		e.t.Errorf("shutdown: %s", got)
	}
	e.say(lspExit)
	select {
	case err := <-e.done:
		if err != nil {
			e.t.Errorf("the end: %v", err)
		}
	case <-time.After(10 * time.Second):
		e.t.Fatal("the forwarder does not end")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.known) > 0 {
		e.t.Errorf("%d sessions stay open", len(d.known))
	}
}

// L9: two messages in one read, and one message over many reads.
func TestFrames(t *testing.T) {
	const ü = `{"text":"ü"}`
	all := framed(`{"a":1}`, ü) + "content-length: 2\r\nContent-Type: application/vscode-jsonrpc; charset=utf-8\r\n\r\n{}"
	for name, in := range map[string]io.Reader{"one read": strings.NewReader(all), "byte by byte": iotest.OneByteReader(strings.NewReader(all))} {
		r := bufio.NewReader(in)
		for _, want := range []string{`{"a":1}`, ü, "{}"} {
			if b, err := frame(r); err != nil || string(b) != want {
				t.Errorf("%s: %s %v; want %s", name, b, err, want)
			}
		}
		if _, err := frame(r); err != io.EOF {
			t.Errorf("%s: at the end %v", name, err)
		}
	}
	for _, in := range []string{"Content-Length: x\r\n\r\n", "Content-Length: -1\r\n\r\n", "Content-Length: 99999999999\r\n\r\n"} {
		if _, err := frame(bufio.NewReader(strings.NewReader(in))); err == nil {
			t.Errorf("%q is no error", in)
		}
	}
}

// L10: the daemon starts again and knows nothing: it gets the initialize and the open documents with their text of now. The
// editor hears no second answer, and what it showed is cleared before the new session tells what stands.
func TestReplayAfterRestart(t *testing.T) {
	d := newDaemon(true)
	e := edit(t, d)
	e.say(lspBegin)
	if got := e.hears(d); !strings.Contains(got, `"id":0,"result"`) {
		t.Fatalf("initialize: %s", got)
	}
	e.say(lspReady, lspOpenA, lspOpenB, lspEditA, lspCloseB)                                                                                               // the session stands: each goes to it as it is
	d.until(t, "initialize 0", "initialized", "textDocument/didOpen one", "textDocument/didOpen b", "textDocument/didChange two", "textDocument/didClose") // none is on its way at the restart
	d.say(lspMarkA)
	if got := e.hears(d); got != lspMarkA {
		t.Errorf("a finding: %s", got)
	}
	d.restart()
	d.until(t, "initialize 0", "initialized", "textDocument/didOpen two")
	if got := e.hears(d); !strings.Contains(got, `"diagnostics":[]`) || !strings.Contains(got, "file:///a.md") {
		t.Errorf("what it showed: %s", got)
	}
	d.say(lspMarkA)
	if got := e.hears(d); got != lspMarkA {
		t.Errorf("after the restart: %s; want the finding, and no second answer to initialize", got)
	}
	e.ends(d)
	if d.spawns > 1 {
		t.Errorf("%d starts of a daemon", d.spawns)
	}
}

// L11: no daemon: one is started, once, and the editor gets its answer all the same. The daemon that comes later gets all.
func TestNoDaemon(t *testing.T) {
	d := newDaemon(false)
	e := edit(t, d)
	e.say(lspBegin)
	if got := e.hears(d); !strings.Contains(got, `"textDocumentSync"`) || !strings.Contains(got, `"id":0`) {
		t.Errorf("initialize: %s", got)
	}
	if got := e.hears(d); !strings.Contains(got, "window/logMessage") || !strings.Contains(got, "remedy: run se status") {
		t.Errorf("the log: %s", got)
	}
	e.say(lspReady, lspOpenA, lspEditA, `{"jsonrpc":"2.0","id":4,"method":"x"}`)
	time.Sleep(10 * time.Millisecond)
	d.mu.Lock()
	if d.spawns != 1 {
		t.Errorf("%d starts of a daemon; want 1", d.spawns)
	}
	d.up = true
	d.mu.Unlock()
	d.until(t, "initialize 0", "initialized", "textDocument/didOpen two", "x 4")
	d.say(lspMarkA)
	if got := e.hears(d); got != lspMarkA {
		t.Errorf("the first finding: %s", got)
	}
	e.ends(d)
}

// An editor that goes with no word ends the forwarder, also while no daemon answers.
func TestTheEditorGoes(t *testing.T) {
	for _, up := range []bool{true, false} {
		d := newDaemon(up)
		e := edit(t, d)
		e.say(lspBegin)
		e.hears(d)
		_ = e.in.Close()
		select {
		case err := <-e.done:
			if err != nil {
				t.Errorf("up %v: %v", up, err)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("up %v: the forwarder does not end", up)
		}
	}
}

func TestPathsAndURIs(t *testing.T) {
	for uri, p := range map[string]string{"file:///w/a%20b.md": "/w/a b.md", "file:///c%3A/w/x.md": "c:/w/x.md", "file:///C:/w": "C:/w",
		"file://host/share/x.md": "//host/share/x.md", "file://localhost/w/": "/w", "untitled:Untitled-1": "", "": ""} {
		if got := PathOf(uri); got != p {
			t.Errorf("PathOf(%s) = %q; want %q", uri, got, p)
		}
	}
	for _, c := range [][3]string{{"/w", "a b/ü.md", "file:///w/a%20b/%C3%BC.md"}, {"C:/w", "x.md", "file:///C%3A/w/x.md"}, {"//host/share", "x.md", "file://host/share/x.md"}} {
		if got := URIOf(c[0], c[1]); got != c[2] || PathOf(got) != c[0]+"/"+c[1] {
			t.Errorf("URIOf(%s, %s) = %s, and back %s; want %s", c[0], c[1], got, PathOf(got), c[2])
		}
	}
}
