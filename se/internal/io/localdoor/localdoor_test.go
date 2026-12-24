package localdoor

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/localdoor/hookport"
	"se/internal/msg"
)

// door gives a door on port 27190 with the token t and one route "hook" that echoes the name and the role header.
func door(t *testing.T) *Door {
	t.Helper()
	return New(hookport.Config{Port: 27190, Token: strings.Repeat("ab", 32)}, map[string]Route{"hook": func(name string, body []byte, h func(string) string) []byte {
		return []byte(`{"name":"` + name + `","role":"` + h("X-SE-Role") + `"}`)
	}})
}

// postTo sends body to the door d through an in-memory recorder: no socket.
func postTo(d *Door, path, host, token, kind, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	r.Host = host
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	if kind != "" {
		r.Header.Set("Content-Type", kind)
	}
	r.Header.Set("X-SE-Role", "worker")
	w := httptest.NewRecorder()
	d.ServeHTTP(w, r)
	return w
}

// H-4 (door part): a wrong token 401, a wrong Host 421, a form body 415, an unknown route 404; a good post reaches
// its route with the name and the headers.
func TestRefusals(t *testing.T) {
	d, tok, host := door(t), strings.Repeat("ab", 32), "127.0.0.1:27190"
	for _, c := range []struct {
		what, path, host, token, kind, body string
		code                                int
	}{
		{"no token", "/hook/claude", host, "", "application/json", "{}", 401},
		{"wrong token", "/hook/claude", host, strings.Repeat("cd", 32), "application/json", "{}", 401},
		{"wrong Host", "/hook/claude", "evil.example:27190", tok, "application/json", "{}", 421},
		{"Host on another port", "/hook/claude", "127.0.0.1:1", tok, "application/json", "{}", 421},
		{"form body", "/hook/claude", host, tok, "application/x-www-form-urlencoded", "a=b", 415},
		{"unknown route", "/lsp/x", host, tok, "application/json", "{}", 404},
		{"a body over the limit", "/hook/claude", host, tok, "application/json", `"` + strings.Repeat("x", hookport.MaxBody) + `"`, 413},
	} {
		if w := postTo(d, c.path, c.host, c.token, c.kind, c.body); w.Code != c.code {
			t.Errorf("%s: HTTP %d; want %d", c.what, w.Code, c.code)
		}
	}
	w := postTo(d, "/hook/claude", host, tok, "application/json; charset=utf-8", "{}")
	if w.Code != 200 || w.Body.String() != `{"name":"claude","role":"worker"}` || w.Header().Get("Content-Type") != "application/json" {
		t.Errorf("a good post: HTTP %d, %q, %q", w.Code, w.Body.String(), w.Header().Get("Content-Type"))
	}
	r := httptest.NewRequest(http.MethodGet, "/hook/claude", nil)
	r.Host = host
	r.Header.Set("Authorization", "Bearer "+tok)
	g := httptest.NewRecorder()
	d.ServeHTTP(g, r)
	if g.Code != 405 {
		t.Errorf("GET: HTTP %d; want 405", g.Code)
	}
}

// The band asks the door whether SE runs (AB5.4): a GET with no token gets an empty 204, from the door's own Host only.
// It is no use of SE, so it does not touch the idle timer: a session that stands open would keep the hub up for ever.
func TestTheDoorSaysThatSERuns(t *testing.T) {
	d, touched := door(t), false
	d.touch = func() { touched = true }
	for _, c := range []struct {
		method, host string
		code         int
	}{
		{http.MethodGet, "127.0.0.1:27190", 204},
		{http.MethodGet, "evil.example:27190", 405},
		{http.MethodPost, "127.0.0.1:27190", 401},
	} {
		r := httptest.NewRequest(c.method, Alive, nil)
		r.Host = c.host
		w := httptest.NewRecorder()
		d.ServeHTTP(w, r)
		if w.Code != c.code || c.code == 204 && w.Body.Len() > 0 {
			t.Errorf("%s from %s: HTTP %d %q; want %d", c.method, c.host, w.Code, w.Body, c.code)
		}
	}
	var s, next Socket
	d.mark = s.mark
	was := s.mark()
	next.born.Store(1)
	if s.News(); s.mark() == was || next.mark() == s.mark() || next.mark() == was {
		t.Errorf("the marks %s, then %s, and of another door %s; want three", was, s.mark(), next.mark())
	}
	r, w := httptest.NewRequest(http.MethodGet, Alive, nil), httptest.NewRecorder()
	r.Host = "127.0.0.1:27190"
	if d.ServeHTTP(w, r); w.Code != 204 || w.Header().Get(MarkHeader) != s.mark() || w.Body.Len() > 0 {
		t.Errorf("with a mark: HTTP %d, %v, %q", w.Code, w.Header(), w.Body)
	}
	if touched {
		t.Error("the question touched the idle timer")
	}
}

// H-5: the start in the range comes from the user name; the walk goes round the range; a full range gives
// hub.port.none.
func TestPortChoice(t *testing.T) {
	a, b := hookport.StartAt("alice"), hookport.StartAt("bob")
	for _, p := range []int{a, b} {
		if p < hookport.First || p > hookport.Last {
			t.Fatalf("start %d is out of %d..%d", p, hookport.First, hookport.Last)
		}
	}
	if a == b {
		t.Errorf("alice and bob start at one port %d", a)
	}
	if hookport.StartAt("alice") != a {
		t.Error("the start of one user changes")
	}
	if p, err := hookport.Choose(a, func(int) bool { return false }); err != nil || p != a {
		t.Errorf("all free: %d, %v; want %d", p, err, a)
	}
	taken := map[int]bool{}
	for p := a; p <= hookport.Last; p++ {
		taken[p] = true
	}
	if p, err := hookport.Choose(a, func(p int) bool { return taken[p] }); a != hookport.First && (err != nil || p != hookport.First) {
		t.Errorf("the top of the range taken: %d, %v; want the walk round to %d", p, err, hookport.First)
	}
	_, err := hookport.Choose(a, func(int) bool { return true })
	var r *msg.Refusal
	if !errors.As(err, &r) || r.ID != errid.HubPortNone || r.Remedy == "" {
		t.Errorf("a full range: %v; want the refusal %s with a remedy", err, errid.HubPortNone)
	}
	if hookport.Last-hookport.First+1 != 32 || hookport.First != 27183 {
		t.Errorf("the range %d..%d", hookport.First, hookport.Last)
	}
}

// memFiles is an in-memory store of files for the door's config.
type memFiles map[string][]byte

func (m memFiles) read(p string) ([]byte, error) {
	if b, ok := m[p]; ok {
		return b, nil
	}
	return nil, errors.New("no file " + p)
}

func (m memFiles) write(p string, b []byte) error { m[p] = b; return nil }

// stubListener is a listener that accepts nothing and names the port it got.
type stubListener struct {
	port   int
	closed chan struct{}
}

func (l *stubListener) Accept() (net.Conn, error) { <-l.closed; return nil, net.ErrClosed }
func (l *stubListener) Close() error {
	select {
	case <-l.closed:
	default:
		close(l.closed)
	}
	return nil
}
func (l *stubListener) Addr() net.Addr { return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: l.port} }

// H-6: another program holds the port of hook.json: the door opens on the next free one, and hook.json and the hooks of Claude Code
// name it, with the token as it was. The person hears that open sessions still ask the old port.
func TestPortTaken(t *testing.T) {
	const hooks = "/h/.claude/skills/se/hooks/hooks.json"
	fs := memFiles{"/cfg/se/hook.json": hookport.Config{Port: 27190, Token: "t"}.Bytes(), hooks: []byte(`"http://127.0.0.1:27190/hook/claude"`)}
	var got []*msg.Refusal
	stop, err := Open(Setup{Env: map[string]string{"XDG_CONFIG_HOME": "/cfg"}, GOOS: "linux", Home: "/h", Read: fs.read, Write: fs.write,
		Listen: func(a string) (net.Listener, error) {
			if a == "127.0.0.1:27190" || a == "127.0.0.1:27191" {
				return nil, errors.New("address already in use")
			}
			return &stubListener{port: 27192, closed: make(chan struct{})}, nil
		},
		Refuse: func(r *msg.Refusal) { got = append(got, r) }})
	if err != nil {
		t.Fatal(err)
	}
	stop()
	if c, err := hookport.Decode(fs["/cfg/se/hook.json"]); err != nil || c != (hookport.Config{Port: 27192, Token: "t"}) {
		t.Errorf("hook.json names %+v (%v); want the port 27192 with the same token", c, err)
	}
	if s := string(fs[hooks]); s != `"http://127.0.0.1:27192/hook/claude"` {
		t.Errorf("the hooks ask %s; want the port 27192", s)
	}
	if len(got) != 1 || got[0].ID != errid.HubPortTaken || !strings.Contains(got[0].Cause, "27190") || !strings.Contains(got[0].Cause, "27192") {
		t.Errorf("told %+v; want one %s with both ports", got, errid.HubPortTaken)
	}
}

// H-6: with no free port in the whole range the hub runs on with no door, and the refusal names the remedy.
func TestNoPortFree(t *testing.T) {
	fs := memFiles{"/cfg/se/hook.json": hookport.Config{Port: 27190, Token: "t"}.Bytes()}
	var got []*msg.Refusal
	stop, err := Open(Setup{Env: map[string]string{"XDG_CONFIG_HOME": "/cfg"}, GOOS: "linux", Home: "/h", Read: fs.read, Write: fs.write,
		Listen: func(string) (net.Listener, error) { return nil, errors.New("address already in use") },
		Refuse: func(r *msg.Refusal) { got = append(got, r) }})
	if err != nil {
		t.Fatalf("Open: %v; want the hub to run on", err)
	}
	stop()
	if len(got) != 1 || got[0].ID != errid.HubPortNone || !strings.Contains(got[0].Remedy, "RUNME setup install --new-port") {
		t.Errorf("refusals %+v; want one %s with the remedy RUNME setup install --new-port", got, errid.HubPortNone)
	}
}

// H-7: with SE_HUB_DIR the door takes a random port and writes hook.json in that folder, with a new token; the
// person's hook.json stays as it is.
func TestHubDirIsolated(t *testing.T) {
	person := hookport.Config{Port: 27190, Token: "the-persons"}.Bytes()
	fs := memFiles{"/cfg/se/hook.json": person}
	l := &stubListener{port: 40001, closed: make(chan struct{})}
	var addr string
	stop, err := Open(Setup{Env: map[string]string{"XDG_CONFIG_HOME": "/cfg", "SE_HUB_DIR": "/run/x"}, GOOS: "linux",
		Home: "/h", Read: fs.read, Write: fs.write, Rand: bytes.NewReader(bytes.Repeat([]byte{7}, 64)),
		Listen: func(a string) (net.Listener, error) { addr = a; return l, nil }})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	if addr != "127.0.0.1:0" {
		t.Errorf("listened on %q; want a random loopback port", addr)
	}
	c, err := hookport.Decode(fs["/run/x/hook.json"])
	if err != nil || c.Port != 40001 || len(c.Token) != 64 {
		t.Errorf("hook.json in SE_HUB_DIR: %+v, %v; want port 40001 and a 64 hex token", c, err)
	}
	if !bytes.Equal(fs["/cfg/se/hook.json"], person) {
		t.Error("the person's hook.json changed")
	}
}

// The config folder of each system, and SE_HUB_DIR first.
func TestConfigPath(t *testing.T) {
	for _, c := range []struct {
		env        map[string]string
		goos, want string
	}{
		{map[string]string{}, "linux", "/h/.config/se/hook.json"},
		{map[string]string{"XDG_CONFIG_HOME": "/x"}, "linux", "/x/se/hook.json"},
		{map[string]string{}, "darwin", "/h/Library/Application Support/se/hook.json"},
		{map[string]string{"APPDATA": `C:\Users\u\AppData\Roaming`}, "windows", `C:\Users\u\AppData\Roaming/se/hook.json`},
		{map[string]string{}, "windows", "/h/AppData/Roaming/se/hook.json"},
		{map[string]string{"SE_HUB_DIR": "/run/x"}, "linux", "/run/x/hook.json"},
	} {
		if got := hookport.ConfigPath(c.env, c.goos, "/h"); got != c.want {
			t.Errorf("%s %v: %q; want %q", c.goos, c.env, got, c.want)
		}
	}
}

// A broken hook.json is an error with an ID; a good one reads back.
func TestDecode(t *testing.T) {
	var r *msg.Refusal
	if _, err := hookport.Decode([]byte(`{"port":"x"}`)); !errors.As(err, &r) || r.ID != errid.HubPortConfig {
		t.Errorf("broken: %v; want %s", err, errid.HubPortConfig)
	}
	if _, err := hookport.Decode([]byte(`{"port":27190}`)); !errors.As(err, &r) || r.ID != errid.HubPortConfig {
		t.Errorf("no token: %v; want %s", err, errid.HubPortConfig)
	}
	c := hookport.Config{Port: 27190, Token: "t"}
	if got, err := hookport.Decode(c.Bytes()); err != nil || got != c {
		t.Errorf("round trip: %+v, %v", got, err)
	}
	var m map[string]any
	if json.Unmarshal(c.Bytes(), &m) != nil || len(m) != 2 {
		t.Errorf("hook.json: %s", c.Bytes())
	}
}

// A post that comes between two daemons waits in the socket and is answered by the second one, on the same port; a
// daemon with another port gets a socket of its own.
func TestTheSocketPassesOn(t *testing.T) {
	first := &Socket{}
	ln, err := first.listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	a := ln.Addr().String()
	ended := make(chan error, 1)
	go func() { _, err := ln.Accept(); ended <- err }()
	time.Sleep(20 * time.Millisecond) // the Accept is at work
	if first.File != nil {
		t.Error("a door at work has a second handle: on Windows nothing would end its Accept")
	}
	_ = ln.Close() // the first daemon's door ends
	select {
	case err := <-ended:
		if !errors.Is(err, net.ErrClosed) {
			t.Errorf("the Accept of a door that ends: %v; want %v", err, net.ErrClosed)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the Accept of a door that ends does not end")
	}
	c, err := net.DialTimeout("tcp", a, time.Second)
	if err != nil {
		t.Fatalf("a hook between two daemons: %v; want it to wait", err)
	}
	defer c.Close()
	second := &Socket{File: first.File}
	next, err := second.listen(a)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	got := make(chan error, 1)
	go func() {
		c, err := next.Accept()
		if err == nil {
			_ = c.Close()
		}
		got <- err
	}()
	select {
	case err := <-got:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		_ = c.SetReadDeadline(time.Now().Add(time.Second))
		_, lost := c.Read(make([]byte, 1)) // reset: the socket is a new one; a time limit: the system still holds the caller
		if d, err := net.DialTimeout("tcp", a, time.Second); err == nil {
			defer d.Close()
		}
		select {
		case err := <-got:
			t.Fatalf("the caller between two daemons never came to the second one (%v), which took the next caller (%v)", lost, err)
		case <-time.After(5 * time.Second):
			t.Fatalf("the caller between two daemons never came to the second one (%v), nor did the next caller", lost)
		}
	}
	_ = next.Close()
	if second.File == nil {
		t.Fatal("the second daemon has no socket for a third one")
	}
	moved, err := second.listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer moved.Close()
	if moved.Addr().String() == a {
		t.Error("the old port again; want the one that was asked for")
	}
	_ = second.File.Close()
}

// A system that does not give the handed socket at the first try gives it at the next one: a new socket on the same port
// would drop the callers that wait in this one.
func TestASocketThatIsNotFreeYetKeepsItsCallers(t *testing.T) {
	first := &Socket{}
	ln, err := first.listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	a := ln.Addr().String()
	_ = ln.Close()
	c, err := net.DialTimeout("tcp", a, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	tries := 0
	second := &Socket{File: first.File, open: func(f *os.File) (net.Listener, error) {
		if tries++; tries < 3 {
			return nil, errors.New("an operation on the socket is still at work")
		}
		return Listener(f)
	}}
	next, err := second.listen(a)
	if err != nil {
		t.Fatal(err)
	}
	_ = next.(*kept).SetDeadline(time.Now().Add(5 * time.Second)) // hang safety: the caller is gone
	got, err := next.Accept()
	if err != nil {
		t.Fatalf("the caller that waited in the socket is lost: %v", err)
	}
	_ = got.Close()
	_ = next.Close()
	_ = second.File.Close()
}

// A handle that never becomes a listener does not hold the door: it opens on a socket of its own.
func TestAHandleThatIsNoSocketOpensANewOne(t *testing.T) {
	f, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	s := &Socket{File: f}
	ln, err := s.listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_ = ln.Close()
	_ = s.File.Close()
}

// The door of a real socket ends, also when no caller came: a daemon that waits for it forever never stops.
func TestADoorOnASocketEnds(t *testing.T) {
	s := &Socket{}
	stop, err := Open(Setup{Env: map[string]string{sio.HubDirEnv: "/run/x"}, Listen: s.listen,
		Write: func(string, []byte) error { return nil }})
	if err != nil {
		t.Fatal(err)
	}
	ended := make(chan struct{})
	go func() { defer close(ended); stop() }()
	select {
	case <-ended:
	case <-time.After(10 * time.Second):
		t.Fatal("the door does not end")
	}
	if s.File != nil {
		_ = s.File.Close()
	}
}

// A door that ends tells each caller to close its connection with the answer: else it closes a kept connection at the
// moment when a hook comes on it, and that hook gets no answer.
func TestADoorThatEndsLetsItsConnectionsGo(t *testing.T) {
	d := door(t)
	ask := func() string {
		w := postTo(d, "/hook/claude", "127.0.0.1:27190", strings.Repeat("ab", 32), "application/json", "{}")
		if w.Code != 200 {
			t.Fatalf("the post is refused: %d", w.Code)
		}
		return w.Header().Get("Connection")
	}
	if got := ask(); got != "" {
		t.Errorf("a door at work answers with Connection %q; want the connection kept", got)
	}
	d.ending.Store(true)
	if got := ask(); got != "close" {
		t.Errorf("a door that ends answers with Connection %q; want close", got)
	}
}

// lateListener gives one connection after it was closed, as a socket does that took one in that moment.
type lateListener struct {
	closed chan struct{}
	once   sync.Once
	conn   net.Conn
	port   int
}

func (l *lateListener) Accept() (net.Conn, error) {
	<-l.closed
	time.Sleep(20 * time.Millisecond)
	if c := l.conn; c != nil {
		l.conn = nil
		return c, nil
	}
	return nil, net.ErrClosed
}
func (l *lateListener) Close() error   { l.once.Do(func() { close(l.closed) }); return nil }
func (l *lateListener) Addr() net.Addr { return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: l.port} }

// A hook that the door took in the moment of its end gets its answer.
func TestADoorThatEndsAnswersItsLastHook(t *testing.T) {
	here, there := net.Pipe()
	defer here.Close()
	_ = here.SetDeadline(time.Now().Add(5 * time.Second)) // a hang guard only
	files := memFiles{}
	stop, err := Open(Setup{Env: map[string]string{sio.HubDirEnv: "/run/t"}, Read: files.read, Write: files.write,
		Listen: func(string) (net.Listener, error) {
			return &lateListener{closed: make(chan struct{}), conn: there, port: 27190}, nil
		}, Routes: map[string]Route{"hook": func(string, []byte, func(string) string) []byte { return []byte(`{}`) }}})
	if err != nil {
		t.Fatal(err)
	}
	c, err := hookport.Decode(files["/run/t/hook.json"])
	if err != nil {
		t.Fatal(err)
	}
	stopped := make(chan struct{})
	go func() { stop(); close(stopped) }()
	time.Sleep(letGo + 100*time.Millisecond) // the door ends now, and the hook is on its way
	r, _ := http.NewRequest(http.MethodPost, "http://127.0.0.1:27190/hook/claude", strings.NewReader("{}"))
	r.Header.Set("Authorization", "Bearer "+c.Token)
	r.Header.Set("Content-Type", "application/json")
	if err := r.Write(here); err != nil {
		t.Fatalf("the hook was cut: %v", err)
	}
	res, err := http.ReadResponse(bufio.NewReader(here), r)
	if err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("the last hook: %+v %v; want its answer", res, err)
	}
	<-stopped
}

// heldListener is a socket that nothing wakes: its Accept and its Close wait for ever, as on Windows once a second
// handle on the socket was taken (kept).
type heldListener struct{ net.Listener }

func (heldListener) Accept() (net.Conn, error) { select {} }
func (heldListener) Close() error              { select {} }
func (heldListener) Addr() net.Addr            { return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 27190} }

// A door whose socket does not let go still ends, so the daemon can leave its place to the next one.
func TestAHeldSocketDoesNotHoldTheDoor(t *testing.T) {
	files := memFiles{}
	stop, err := Open(Setup{Env: map[string]string{sio.HubDirEnv: "/run/t"}, Read: files.read, Write: files.write,
		Listen: func(string) (net.Listener, error) { return heldListener{}, nil }})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { stop(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Error("the door still waits for its socket")
	}
}
