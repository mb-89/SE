// Package localdoor is SE's local door (AB1.5, DEC-U86): the one door that owns SE's local ports. It listens on the
// loopback address only, checks each post (token, Host, JSON body), and hands it to the route a module registered
// by name. The hook route `/hook/<harness>` is the first route; another local caller may add its own. It also holds
// the thin hook forwarder's post (forward.go). It imports no hub and no module, so the forwarder stays small.
package localdoor

import (
	"bytes"
	"cmp"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"se/internal/errid"
	"se/internal/io/clock"
	"se/internal/io/localdoor/talk"
	sio "se/internal/io/port"
	"se/internal/msg"
)

// Answers says whether something listens on the loopback port: the real probe of Choose.
func Answers(port int) bool {
	c, err := net.DialTimeout("tcp", talk.Addr(port), 200*time.Millisecond)
	if err != nil {
		return false
	}
	_ = c.Close()
	return true
}

// Route answers one post on the route: name is the rest of the path (the harness of a hook), body the JSON body,
// header gives a header of the post. Its answer is the JSON body of the reply.
type Route func(name string, body []byte, header func(key string) string) []byte

// Door is the local door: its config and the routes the modules registered. All but ending is set before it serves.
type Door struct {
	cfg    talk.Config
	routes map[string]Route
	pages  Page // nil: none
	touch  func()
	mark   func() string // of Socket; nil: none
	ending atomic.Bool   // each answer closes its connection
}

// end makes each answer from now on close its connection.
func (d *Door) end() { d.ending.Store(true) }

// New gives a door with the config c and no routes.
func New(c talk.Config) *Door { return &Door{cfg: c, routes: map[string]Route{}} }

// Handle registers the route name: the door hands it each post on /<name>/<rest>.
func (d *Door) Handle(name string, r Route) { d.routes[name] = r }

// Touch sets fn, which the door calls on each post that passes its checks: the hub's idle timer (H11).
func (d *Door) Touch(fn func()) { d.touch = fn }

// Alive is the path on which the door says that SE runs: a GET with no token gets 204. Its answer holds nothing but the
// mark of Socket, and
// nobody's session is at work because of it, so it does not touch the idle timer.
const Alive = "/alive"

// MarkHeader is the header of that answer with the mark: while it stays, a status band reads no file. It is a number that
// says nothing else, for each program of the machine can ask.
const MarkHeader = "X-SE-Mark"

// ServeHTTP checks a post and hands it to its route (H6): 405 for no POST, 421 for a Host other than the
// door's, 401 for a wrong token (in constant time), 415 for a body that is not JSON, 413 for a body over MaxBody,
// 404 for no route. A page of a form has rules of its own (servePage).
func (d *Door) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	here := talk.Addr(d.cfg.Port)
	switch {
	case r.Method == http.MethodGet && r.URL.Path == Alive && r.Host == here:
		if d.mark != nil {
			w.Header().Set(MarkHeader, d.mark())
		}
		w.WriteHeader(http.StatusNoContent)
		return
	case d.pages != nil && strings.HasPrefix(r.URL.Path, PagePath):
		servePage(w, r, d.cfg.Port, d.pages, d.touch)
		return
	case r.Method != http.MethodPost:
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	case r.Host != here:
		http.Error(w, "wrong Host", http.StatusMisdirectedRequest)
		return
	case !tokenOK(r.Header.Get("Authorization"), d.cfg.Token):
		http.Error(w, "wrong token", http.StatusUnauthorized)
		return
	}
	if kind, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || kind != "application/json" {
		http.Error(w, "the body must be application/json", http.StatusUnsupportedMediaType)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, talk.MaxBody+1))
	if err != nil {
		http.Error(w, "the body cannot be read", http.StatusBadRequest)
		return
	}
	if len(body) > talk.MaxBody {
		http.Error(w, "the body is over "+strconv.Itoa(talk.MaxBody)+" bytes", http.StatusRequestEntityTooLarge)
		return
	}
	name, rest, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
	route := d.routes[name]
	if route == nil {
		http.Error(w, "no route "+name, http.StatusNotFound)
		return
	}
	if d.touch != nil {
		d.touch()
	}
	answer := route(rest, body, r.Header.Get)
	if d.ending.Load() {
		w.Header().Set("Connection", "close")
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(answer)
}

// tokenOK compares the bearer token in constant time.
func tokenOK(header, token string) bool {
	got, ok := strings.CutPrefix(header, "Bearer ")
	return ok && token != "" && subtle.ConstantTimeCompare([]byte(got), []byte(token)) == 1
}

// Setup is what Open needs of the machine.
type Setup struct {
	Env        map[string]string
	GOOS, Home string
	Read       func(path string) ([]byte, error)
	Write      func(path string, b []byte) error // writes a file only the user can read
	Listen     func(addr string) (net.Listener, error)
	Rand       io.Reader // nil: crypto/rand
	Routes     map[string]Route
	Pages      Page
	Touch      func()
	Mark       func() string // of Socket; nil: the door tells none
	// Again: the socket was open before, so an isolated door keeps the port and token of its hook.json.
	Again bool
	// Patience is how long a port that is taken may take to get free: the door of a hub that crashed closes.
	Patience time.Duration
	// Refuse takes what the person must know: a door that moved, for its port was taken; no free port; a broken hook.json. nil drops it.
	Refuse func(*msg.Refusal)
}

// errOpen says that no socket opened, and nothing is wrong: SE is not installed for a harness.
var errOpen = errors.New("no hook.json: no door")

// socket opens the socket of the door, and gives it with the config of the door: with SE_HUB_DIR on a random port with a
// new token, written to hook.json in that folder (H4); else on the port and token of the person's hook.json (H3), or on the next free
// port when another program holds that one. A *msg.Refusal says that no port is free or hook.json is broken.
func (s Setup) socket() (net.Listener, talk.Config, error) {
	path := talk.ConfigPath(s.Env, s.GOOS, s.Home)
	var cfg talk.Config
	isolated := s.Env[sio.HubDirEnv] != "" && !s.Again
	if isolated {
		var err error
		if cfg.Token, err = talk.NewToken(cmp.Or(s.Rand, rand.Reader)); err != nil {
			return nil, cfg, err
		}
	} else {
		b, err := s.Read(path)
		if err != nil {
			return nil, cfg, errOpen
		}
		if cfg, err = talk.Decode(b); err != nil {
			return nil, cfg, err
		}
	}
	ln, err := s.Listen(talk.Addr(cfg.Port))
	for end := time.Now().Add(s.Patience); err != nil && time.Now().Before(end); ln, err = s.Listen(talk.Addr(cfg.Port)) {
		clock.Real{}.Sleep(handPause)
	}
	if err != nil && !isolated {
		ln, cfg, err = s.move(path, cfg)
	}
	if err != nil {
		return nil, cfg, err
	}
	if isolated {
		cfg.Port = ln.Addr().(*net.TCPAddr).Port
		if err := s.Write(path, cfg.Bytes()); err != nil {
			_ = ln.Close()
			return nil, cfg, err
		}
	}
	return ln, cfg, nil
}

// move opens the socket on the next free port of the range, and writes that port where the hooks read it: hook.json, and the hooks
// file of Claude Code. A session that is open keeps the port it read at its start.
func (s Setup) move(path string, cfg talk.Config) (net.Listener, talk.Config, error) {
	var ln net.Listener
	port, err := talk.Choose(cfg.Port+1, func(p int) bool { var err error; ln, err = s.Listen(talk.Addr(p)); return err != nil })
	if err != nil {
		return nil, cfg, err
	}
	now := talk.Config{Port: port, Token: cfg.Token, Was: cfg.Port}
	if err := s.Write(path, now.Bytes()); err != nil {
		_ = ln.Close()
		return nil, cfg, err
	}
	hooks := talk.HooksPath(s.Env, s.Home)
	if b, err := s.Read(hooks); err == nil && s.Env[sio.HubDirEnv] == "" { // that file is of the hub of the person alone
		_ = s.Write(hooks, bytes.ReplaceAll(b, []byte(talk.Addr(cfg.Port)+"/"), []byte(talk.Addr(port)+"/")))
	}
	return ln, now, nil
}

// Open starts the door on its socket (Setup.socket). No hook.json: no door. A broken hook.json and a range with no free port go to
// Refuse, and the program runs on with no door (H7). A door that moved is told too. stop closes the door.
func Open(s Setup) (stop func(), err error) {
	nothing := func() {}
	ln, cfg, err := s.socket()
	var r *msg.Refusal
	switch {
	case errors.Is(err, errOpen):
		return nothing, nil
	case errors.As(err, &r):
		if s.Refuse != nil {
			s.Refuse(r)
		}
		return nothing, nil
	case err != nil:
		return nothing, err
	}
	if was := cmp.Or(s.Env[wasEnv], strconv.Itoa(cfg.Was)); was != "0" && s.Refuse != nil {
		s.Refuse(msg.Refuse(errid.HubPortTaken, "another program holds the port "+was+" of SE's hooks, so SE took the port "+strconv.Itoa(cfg.Port),
			"the sentinel checks each tool call; a session that was open before still asks the old port", "start each open session again"))
	}
	d := New(cfg)
	for name, r := range s.Routes {
		d.Handle(name, r)
	}
	d.Touch(s.Touch)
	d.mark, d.pages = s.Mark, s.Pages
	busy := &conns{}
	srv := &http.Server{Handler: d, ReadHeaderTimeout: 2 * time.Second, ConnState: busy.state}
	served := make(chan struct{})
	go func() { defer close(served); _ = srv.Serve(ln) }()
	return func() { // the posts in hand get their answer first; a hook waits at most 2 s for it
		d.end()
		end := time.Now().Add(2 * time.Second)
		go func() { _ = ln.Close() }() // a socket that does not let go does not hold the daemon, which ends anyway
		select {
		case <-served: // each connection that the socket gave is counted now
		case <-clock.Real{}.After(2 * time.Second):
			return
		}
		clock.Real{}.Sleep(letGo) // a new caller waits in the socket for the next door meanwhile
		for busy.any() && time.Now().Before(end) {
			clock.Real{}.Sleep(time.Millisecond)
		}
		_ = srv.Close() // not Shutdown: that one drops a post that it reads after its begin
	}, nil
}

// conns are the connections with a post on its way or in hand.
type conns struct{ sync.Map }

// state follows a connection (http.Server.ConnState).
func (c *conns) state(x net.Conn, s http.ConnState) {
	if s == http.StateNew || s == http.StateActive {
		c.Store(x, true)
	} else {
		c.Delete(x)
	}
}

func (c *conns) any() (some bool) {
	c.Range(func(any, any) bool { some = true; return false })
	return some
}

// letGo is how long a door that ends still serves, so that callers at work leave their kept connections.
const letGo = 50 * time.Millisecond

// How often, and how long apart, a door tries to open the socket of the last daemon. Windows can refuse it while an
// operation on the socket is at work. A new socket on the same port drops the hooks that wait in this one.
const (
	handTries = 10
	handPause = 10 * time.Millisecond
)

// Socket is the socket the door listens on, past the end of the door: who holds it gives it to the next door. A hook that
// comes between the two waits in the socket's queue, and is not lost.
type Socket struct {
	File *os.File // from the one who holds it until the door opens, and this door's own once it has ended; nil: none
	port atomic.Int32
	born atomic.Int64                         // when this program opened the door
	news atomic.Int64                         // how often News was called
	open func(*os.File) (net.Listener, error) // nil: Listener
}

// News says that something changed that the status bands show: the mark of the door is another one from now on.
func (s *Socket) News() { s.news.Add(1) }

// mark names the state of what the status bands show. A door of another program gives another one.
func (s *Socket) mark() string {
	return strconv.FormatInt(s.born.Load(), 36) + "-" + strconv.FormatInt(s.news.Load(), 10)
}

// Port gives the port that the door listens on, also when it has ended; 0 when none opened.
func (s *Socket) Port() int { return int(s.port.Load()) }

// listen listens on the address a: on the socket of the last daemon when it is the one of a, else on a new one.
func (s *Socket) listen(a string) (net.Listener, error) {
	var ln net.Listener
	if s.File != nil {
		open := s.open
		if open == nil {
			open = Listener
		}
		for n := range handTries {
			if n > 0 {
				clock.Real{}.Sleep(handPause)
			}
			var err error
			if ln, err = open(s.File); err == nil {
				break
			}
		}
		_ = s.File.Close()
		s.File = nil
		if ln != nil && ln.Addr().String() != a { // a new install took another port
			_ = ln.Close()
			ln = nil
		}
	}
	if ln == nil {
		var err error
		if ln, err = net.Listen("tcp", a); err != nil {
			return nil, err
		}
	}
	s.born.Store(time.Now().UnixNano())
	s.port.Store(int32(ln.Addr().(*net.TCPAddr).Port))
	return &kept{TCPListener: ln.(*net.TCPListener), socket: s}, nil
}

// kept is a listener whose socket outlives its Close, as socket.File. It takes that handle last, when no Accept is at
// work: on Windows a second handle takes the socket from Go's poller, and then nothing would wake an Accept or a Close.
type kept struct {
	*net.TCPListener
	socket *Socket
	mu     sync.Mutex // held by an Accept, and while the handle is taken
}

func (k *kept) Accept() (net.Conn, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	c, err := k.TCPListener.Accept()
	if errors.Is(err, os.ErrDeadlineExceeded) {
		err = net.ErrClosed
	}
	return c, err
}

func (k *kept) Close() error {
	_ = k.SetDeadline(time.Unix(1, 0)) // past: it wakes the Accept
	k.mu.Lock()
	defer k.mu.Unlock()
	if f, err := k.File(); err == nil { // else it is closed already
		k.socket.File = f
	}
	return k.TCPListener.Close()
}

// OpenReal is Open on this machine: the user's config folder, and the TCP socket s on the loopback address. write is
// Setup.Write.
func OpenReal(env map[string]string, s *Socket, write func(string, []byte) error, routes map[string]Route, pages Page, touch func(), refuse func(*msg.Refusal)) (func(), error) {
	x := onMachine(env, s, write)
	x.Routes, x.Pages, x.Touch, x.Refuse = routes, pages, touch, refuse
	return Open(x)
}

// freeWait is Setup.Patience on a real machine: long, for a door that moves is lost to the sessions that are open.
const freeWait = 3 * time.Second

// onMachine gives what the socket s needs of this machine.
func onMachine(env map[string]string, s *Socket, write func(string, []byte) error) Setup {
	home, _ := os.UserHomeDir()
	return Setup{Env: env, GOOS: runtime.GOOS, Home: home, Read: os.ReadFile, Write: write, Listen: s.listen, Patience: freeWait, Again: s.File != nil, Mark: s.mark}
}
