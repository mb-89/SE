package localdoor

import (
	"bufio"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"se/internal/io/clock"
	sio "se/internal/io/port"
)

// The forwarder of the language server (CK6.1): `se lsp`, which an editor starts. It gives the editor's messages to the
// route of the server in the daemon and writes what the server has for the editor. It knows no finding and no item. It
// keeps the initialize and the text of each open document, for a daemon that starts again knows nothing of the editor.

const (
	// lspWait is how long the forwarder waits for the answer of a post: longer than the server holds one open.
	lspWait = 40 * time.Second
	// lspAgain is the time between two tries while no daemon answers, after the first StartWait.
	lspAgain = 5 * time.Second
	// lspSpawn is the time between two starts of the daemon.
	lspSpawn = time.Minute
)

// LSPCapabilities are what SE's language server can do: it takes the whole text at each change, and offers values.
const LSPCapabilities = `{"textDocumentSync":{"openClose":true,"change":1,"save":true},"completionProvider":{"triggerCharacters":[" ","/",".","["]}}`

// lspAnswer is what the forwarder answers to initialize when no daemon does it in time, so that the editor does not hang. It
// names the same work as the server: the texts are kept here until a daemon comes.
const lspAnswer = `{"capabilities":` + LSPCapabilities + `,"serverInfo":{"name":"se"}}`

// lspClose is the post that ends a session.
const lspClose = `{"close":true}`

// LSPNoAnswer is what the editor shows in its log while no daemon answers.
const LSPNoAnswer = "SE does not answer yet, so no finding is shown; remedy: run se status, which starts SE; if it is refused, RUNME setup repair"

// LSPWorld is what the forwarder of the language server needs of the machine.
type LSPWorld struct {
	Post  func(session string, body []byte) ([]byte, error)
	Spawn func() error  // starts the hub daemon, detached
	ID    func() string // a new id for a session
	Clock sio.Clock
}

// rpc is the part of a JSON-RPC message that the forwarder reads.
type rpc struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params struct {
		Doc struct {
			URI     string          `json:"uri"`
			Lang    string          `json:"languageId"`
			Version json.RawMessage `json:"version"`
			Text    string          `json:"text"`
		} `json:"textDocument"`
		Changes []struct {
			Text string `json:"text"`
		} `json:"contentChanges"`
		URI   string            `json:"uri"`
		Marks []json.RawMessage `json:"diagnostics"`
	} `json:"params"`
}

// openDoc is an open document, as didOpen says it again.
type openDoc struct {
	URI     string          `json:"uri"`
	Lang    string          `json:"languageId"`
	Version json.RawMessage `json:"version"`
	Text    string          `json:"text"`
}

// lspForward is one run of the forwarder.
type lspForward struct {
	w   LSPWorld
	out io.Writer

	mu      sync.Mutex
	session string // "" while no daemon knows one
	begin   json.RawMessage
	beginID string
	ready   json.RawMessage // the message initialized
	told    bool            // the editor has its answer to initialize
	docs    []openDoc
	marked  map[string]bool // the URIs on which the editor shows a diagnostic
	pending []json.RawMessage
	wake    chan struct{} // something to send, or the session is lost
	live    chan struct{} // a session is there
	end     chan struct{}
}

// ForwardLSP forwards the messages of the editor on in until it says exit or ends in, and the messages of the server to out.
// It answers shutdown itself: an editor that closes does not wait for a daemon.
func ForwardLSP(w LSPWorld, in io.Reader, out io.Writer) error {
	f := &lspForward{w: w, out: out, marked: map[string]bool{}, wake: make(chan struct{}, 1), live: make(chan struct{}, 1), end: make(chan struct{})}
	var both sync.WaitGroup
	for _, run := range []func(){f.send, f.listen} {
		both.Add(1)
		go func() { defer both.Done(); run() }()
	}
	r := bufio.NewReader(in)
	var err error
	for {
		var b []byte
		if b, err = frame(r); err != nil || !f.take(b) {
			break
		}
	}
	close(f.end)
	f.mu.Lock()
	id := f.session
	f.mu.Unlock()
	if id != "" {
		_, _ = w.Post(id, []byte(lspClose)) // it ends the post that waits too
	}
	both.Wait()
	if errors.Is(err, io.EOF) {
		err = nil
	}
	return err
}

// frame reads one message: its headers up to an empty line, then as many bytes as Content-Length says.
func frame(r *bufio.Reader) ([]byte, error) {
	n := -1
	for {
		l, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		if l = strings.TrimRight(l, "\r\n"); l == "" {
			if n >= 0 {
				break
			}
			continue // a line between two messages
		}
		if k, v, ok := strings.Cut(l, ":"); ok && strings.EqualFold(strings.TrimSpace(k), "Content-Length") {
			if n, err = strconv.Atoi(strings.TrimSpace(v)); err != nil || n < 0 || n > MaxBody {
				return nil, fmt.Errorf("the message of the editor has a wrong Content-Length: %q", v)
			}
		}
	}
	b := make([]byte, n)
	_, err := io.ReadFull(r, b)
	return b, err
}

// write writes one message to the editor. The caller holds f.mu.
func (f *lspForward) write(b []byte) {
	_, _ = fmt.Fprintf(f.out, "Content-Length: %d\r\n\r\n%s", len(b), b)
}

// result answers the request id of the editor. The caller holds f.mu.
func (f *lspForward) result(id json.RawMessage, result string) {
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "result": json.RawMessage(result)})
	f.write(b)
}

// take takes one message of the editor in, and keeps what a new daemon needs of it. false: the editor is done.
func (f *lspForward) take(b []byte) bool {
	var m rpc
	if json.Unmarshal(b, &m) != nil {
		return true // no message of the protocol
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	at := slices.IndexFunc(f.docs, func(d openDoc) bool { return d.URI == m.Params.Doc.URI })
	switch m.Method {
	case "exit":
		return false
	case "shutdown":
		f.result(m.ID, "null")
		return true
	case "initialize":
		f.begin, f.beginID = b, string(m.ID)
	case "initialized":
		f.ready = b
	case "textDocument/didOpen":
		d := openDoc{m.Params.Doc.URI, m.Params.Doc.Lang, m.Params.Doc.Version, m.Params.Doc.Text}
		if at >= 0 {
			f.docs[at] = d
		} else {
			f.docs = append(f.docs, d)
		}
	case "textDocument/didChange":
		if n := len(m.Params.Changes); at >= 0 && n > 0 {
			f.docs[at].Version, f.docs[at].Text = m.Params.Doc.Version, m.Params.Changes[n-1].Text
		}
	case "textDocument/didClose":
		if at >= 0 {
			f.docs = slices.Delete(f.docs, at, at+1)
		}
	}
	f.pending = append(f.pending, b)
	nudge(f.wake)
	return true
}

func nudge(c chan struct{}) {
	select {
	case c <- struct{}{}:
	default:
	}
}

func (f *lspForward) ended() bool {
	select {
	case <-f.end:
		return true
	default:
		return false
	}
}

// ask posts the messages in the session, and gives the messages for the editor. known is false when no daemon knows the
// session, for whatever cause.
func (f *lspForward) ask(id string, ms []json.RawMessage, wait bool) (out []json.RawMessage, known bool) {
	body, _ := json.Marshal(map[string]any{"messages": ms, "wait": wait})
	b, err := f.w.Post(id, body)
	var a struct {
		Known    bool              `json:"known"`
		Messages []json.RawMessage `json:"messages"`
	}
	if err != nil || json.Unmarshal(b, &a) != nil {
		return nil, false
	}
	return a.Messages, a.Known
}

// lost notes that no daemon knows the session id any more.
func (f *lspForward) lost(id string) {
	f.mu.Lock()
	if f.session == id {
		f.session = ""
		nudge(f.wake)
	}
	f.mu.Unlock()
}

// send posts what the editor says, in its order, and begins the session: at first, and again when the daemon lost it.
func (f *lspForward) send() {
	var down, spawned time.Time // since when no daemon answers, and when one was started last
	for {
		f.mu.Lock()
		id, ms := f.session, f.pending
		switch {
		case f.begin == nil:
			ms = nil // the editor begins with initialize
		case id == "":
			id, ms = f.w.ID(), f.again()
			f.pending = nil
		default:
			f.pending = nil
		}
		f.mu.Unlock()
		if len(ms) == 0 {
			select {
			case <-f.end:
				return
			case <-f.wake:
			}
			continue
		}
		if _, known := f.ask(id, ms, false); known {
			f.mu.Lock()
			f.session = id
			f.mu.Unlock()
			down = time.Time{}
			nudge(f.live)
			if f.ended() { // the editor went while the session began
				_, _ = f.w.Post(id, []byte(lspClose))
			}
			continue
		}
		f.lost(id)
		f.mu.Lock()
		f.pending = append(asks(ms), f.pending...) // the documents are kept as they are; a request would be lost
		f.mu.Unlock()
		now := f.w.Clock.Now()
		if down.IsZero() {
			down = now
		}
		if spawned.IsZero() || now.Sub(spawned) >= lspSpawn {
			spawned = now
			_ = f.w.Spawn() // a start that fails is tried again
		}
		again := pause
		if now.Sub(down) >= StartWait {
			again = lspAgain
			f.alone()
		}
		select {
		case <-f.end:
			return
		case <-f.w.Clock.After(again):
		}
	}
}

// again gives the messages that begin the session anew: the initialize, the documents as they are now, and each request of
// the editor that still waits. It takes the diagnostics away that the editor shows: the new session tells those of now.
// The caller holds f.mu.
func (f *lspForward) again() []json.RawMessage {
	out := []json.RawMessage{f.begin}
	if f.ready != nil {
		out = append(out, f.ready)
	}
	for _, d := range f.docs {
		b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "method": "textDocument/didOpen", "params": map[string]any{"textDocument": d}})
		out = append(out, b)
	}
	out = append(out, asks(f.pending)...)
	for uri := range f.marked {
		b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "method": "textDocument/publishDiagnostics", "params": map[string]any{"uri": uri, "diagnostics": []int{}}})
		f.write(b)
	}
	clear(f.marked)
	return out
}

// asks gives the requests among the messages, without the initialize.
func asks(ms []json.RawMessage) []json.RawMessage {
	var out []json.RawMessage
	for _, b := range ms {
		var m rpc
		if json.Unmarshal(b, &m) == nil && len(m.ID) > 0 && m.Method != "" && m.Method != "initialize" {
			out = append(out, b)
		}
	}
	return out
}

// alone answers the editor while no daemon does: its initialize, once, with the cause for its log.
func (f *lspForward) alone() {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.told {
		return
	}
	f.told = true
	f.result(json.RawMessage(f.beginID), lspAnswer)
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "method": "window/logMessage", "params": map[string]any{"type": 2, "message": LSPNoAnswer}})
	f.write(b)
}

// listen keeps one post open that waits for messages to the editor, and writes them in their order.
func (f *lspForward) listen() {
	for {
		f.mu.Lock()
		id := f.session
		f.mu.Unlock()
		if f.ended() {
			return
		}
		if id == "" {
			select {
			case <-f.end:
			case <-f.live:
			}
			continue
		}
		ms, known := f.ask(id, []json.RawMessage{}, true)
		f.mu.Lock()
		if f.session == id {
			for _, b := range ms {
				f.pass(b)
			}
		}
		f.mu.Unlock()
		if !known {
			f.lost(id)
		}
	}
}

// pass writes one message of the server to the editor. An answer to initialize goes out once. The caller holds f.mu.
func (f *lspForward) pass(b []byte) {
	var m rpc
	if json.Unmarshal(b, &m) != nil {
		return
	}
	if m.Method == "" && string(m.ID) == f.beginID {
		if f.told {
			return
		}
		f.told = true
	}
	if m.Method == "textDocument/publishDiagnostics" {
		if delete(f.marked, m.Params.URI); len(m.Params.Marks) > 0 {
			f.marked[m.Params.URI] = true
		}
	}
	f.write(b)
}

// RealLSPWorld gives the world of the forwarder on this machine, with the environment env and spawn, which starts the hub
// daemon.
func RealLSPWorld(env map[string]string, spawn func() error) LSPWorld {
	home, _ := os.UserHomeDir()
	if env["SE_HUB_OFF"] == "1" { // on purpose (HUB1.3)
		spawn = func() error { return nil }
	}
	client := newClient(lspWait)
	return LSPWorld{Spawn: spawn, Clock: clock.Real{},
		ID: func() string {
			id, err := NewToken(rand.Reader)
			if err != nil {
				return strconv.FormatInt(time.Now().UnixNano(), 16)
			}
			return id[:32]
		},
		Post: func(session string, body []byte) ([]byte, error) {
			b, err := os.ReadFile(ConfigPath(env, runtime.GOOS, home)) // a new install, and each test hub, has another port
			if err != nil {
				return nil, errNoConfig
			}
			c, err := Decode(b)
			if err != nil {
				return nil, err
			}
			h := http.Header{}
			h.Set("Authorization", "Bearer "+c.Token)
			h.Set("Content-Type", "application/json")
			return post(client, "http://"+addr(c.Port)+"/lsp/"+session, h, body)
		}}
}
