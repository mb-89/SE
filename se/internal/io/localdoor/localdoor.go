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
	"encoding/hex"
	"encoding/json"
	"errors"
	"hash/fnv"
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
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/msg"
)

// The port range of the door (H2): under the ephemeral ranges of Linux (32768) and Windows (49152).
const (
	First = 27183
	Last  = 27214
)

// MaxBody is the largest body the door reads (H6). The hook of an edit holds the file before and after it.
const MaxBody = 64 << 20

// HubDirEnv names the runtime folder of a test or development SE (hub.DirEnv): the door then takes a random port
// and keeps its config in that folder (H4).
const HubDirEnv = sio.HubDirEnv

// Remedy is what the person does when the port is taken or none is free.
const Remedy = "run RUNME setup install --new-port; it takes another free port and writes the hooks again"

// Config is hook.json: the door's port and token (H3).
type Config struct {
	Port  int    `json:"port"`
	Token string `json:"token"`
	was   int    // the port before this one, which another program held; 0: none
}

// Bytes gives hook.json.
func (c Config) Bytes() []byte {
	b, _ := json.MarshalIndent(c, "", "  ")
	return append(b, '\n')
}

// Decode reads hook.json; a broken file, no port or no token is the error errid.HubPortConfig.
func Decode(b []byte) (Config, error) {
	var c Config
	if err := json.Unmarshal(b, &c); err != nil || c.Port <= 0 || c.Port > 65535 || c.Token == "" {
		cause := "hook.json names no port and token"
		if err != nil {
			cause = "hook.json is broken: " + err.Error()
		}
		return Config{}, refusal(errid.HubPortConfig, cause, `hook.json is {"port": <1..65535>, "token": "<hex>"}`,
			"run RUNME setup install --new-port; it writes hook.json again")
	}
	return c, nil
}

// ConfigPath gives the path of hook.json: in SE_HUB_DIR when it is set, else in SE's folder of the user config
// folder of the system goos (Go's os.UserConfigDir, with the home folder home).
func ConfigPath(env map[string]string, goos, home string) string {
	if d := env[HubDirEnv]; d != "" {
		return d + "/hook.json"
	}
	var dir string
	switch goos {
	case "windows":
		dir = env["APPDATA"]
		if dir == "" {
			dir = home + "/AppData/Roaming"
		}
	case "darwin", "ios":
		dir = home + "/Library/Application Support"
	default:
		dir = env["XDG_CONFIG_HOME"]
		if dir == "" {
			dir = home + "/.config"
		}
	}
	return dir + "/se/hook.json"
}

// HooksPath gives the path of the file in which Claude Code reads the hooks of SE, with the home folder home.
func HooksPath(env map[string]string, home string) string {
	return cmp.Or(strings.TrimSuffix(env["CLAUDE_CONFIG_DIR"], "/"), home+"/.claude") + "/skills/se/hooks/hooks.json"
}

// StartAt gives the first port to try for the user: the range's start plus a hash of the name, mod the range.
func StartAt(user string) int {
	h := fnv.New32a()
	_, _ = h.Write([]byte(user))
	return First + int(h.Sum32()%uint32(Last-First+1))
}

// Choose gives the first port of the range, from the port from on and round the range, that is not taken; none: the error
// errid.HubPortNone.
func Choose(from int, taken func(port int) bool) (int, error) {
	n := Last - First + 1
	s := max(from-First, 0)
	for i := range n {
		if p := First + (s+i)%n; !taken(p) {
			return p, nil
		}
	}
	return 0, refusal(errid.HubPortNone, "every port of "+strconv.Itoa(First)+" to "+strconv.Itoa(Last)+" answers",
		"a free loopback port for SE's local door", "stop a program that holds these ports, then "+Remedy)
}

// Answers says whether something listens on the loopback port: the real probe of Choose.
func Answers(port int) bool {
	c, err := net.DialTimeout("tcp", addr(port), 200*time.Millisecond)
	if err != nil {
		return false
	}
	_ = c.Close()
	return true
}

// NewToken gives a token of 32 random bytes from r, as hex (H5).
func NewToken(r io.Reader) (string, error) {
	b := make([]byte, 32)
	if _, err := io.ReadFull(r, b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func addr(port int) string { return "127.0.0.1:" + strconv.Itoa(port) }

// refusal gives the error with its ID (DEC-U81).
func refusal(id errid.ID, cause, expectation, remedy string) *msg.Refusal {
	return msg.Refuse(id, cause, expectation, remedy)
}

// Route answers one post on the route: name is the rest of the path (the harness of a hook), body the JSON body,
// header gives a header of the post. Its answer is the JSON body of the reply.
type Route func(name string, body []byte, header func(key string) string) []byte

// Door is the local door: its config and the routes the modules registered.
type Door struct {
	mu     sync.RWMutex
	cfg    Config
	routes map[string]Route
	pages  Page // nil: none
	touch  func()
	mark   func() string // of Socket; nil: none
	ending bool          // each answer closes its connection
}

// end makes each answer from now on close its connection.
func (d *Door) end() { d.mu.Lock(); d.ending = true; d.mu.Unlock() }

// New gives a door with the config c and no routes.
func New(c Config) *Door { return &Door{cfg: c, routes: map[string]Route{}} }

// Handle registers the route name: the door hands it each post on /<name>/<rest>.
func (d *Door) Handle(name string, r Route) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.routes[name] = r
}

// Touch sets fn, which the door calls on each post that passes its checks: the hub's idle timer (H11).
func (d *Door) Touch(fn func()) { d.mu.Lock(); d.touch = fn; d.mu.Unlock() }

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
	d.mu.RLock()
	cfg, touch, mark, pages := d.cfg, d.touch, d.mark, d.pages
	d.mu.RUnlock()
	switch {
	case r.Method == http.MethodGet && r.URL.Path == Alive && r.Host == addr(cfg.Port):
		if mark != nil {
			w.Header().Set(MarkHeader, mark())
		}
		w.WriteHeader(http.StatusNoContent)
		return
	case pages != nil && strings.HasPrefix(r.URL.Path, PagePath):
		servePage(w, r, cfg.Port, pages, touch)
		return
	case r.Method != http.MethodPost:
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	case r.Host != addr(cfg.Port):
		http.Error(w, "wrong Host", http.StatusMisdirectedRequest)
		return
	case !tokenOK(r.Header.Get("Authorization"), cfg.Token):
		http.Error(w, "wrong token", http.StatusUnauthorized)
		return
	}
	if kind, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || kind != "application/json" {
		http.Error(w, "the body must be application/json", http.StatusUnsupportedMediaType)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, MaxBody+1))
	if err != nil {
		http.Error(w, "the body cannot be read", http.StatusBadRequest)
		return
	}
	if len(body) > MaxBody {
		http.Error(w, "the body is over "+strconv.Itoa(MaxBody)+" bytes", http.StatusRequestEntityTooLarge)
		return
	}
	name, rest, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
	d.mu.RLock()
	route := d.routes[name]
	d.mu.RUnlock()
	if route == nil {
		http.Error(w, "no route "+name, http.StatusNotFound)
		return
	}
	if touch != nil {
		touch()
	}
	answer := route(rest, body, r.Header.Get)
	d.mu.RLock()
	ending := d.ending
	d.mu.RUnlock()
	if ending {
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
	// Ours says whether a hub of SE holds the port; nil: no. That one lets go soon, for this one took its place: the port may take ourWait.
	Ours func(port int) bool
	// Refuse takes what the person must know: a door that moved, for its port was taken; no free port; a broken hook.json. nil drops it.
	Refuse func(*msg.Refusal)
}

// errOpen says that no socket opened, and nothing is wrong: SE is not installed for a harness.
var errOpen = errors.New("no hook.json: no door")

// socket opens the socket of the door, and gives it with the config of the door: with SE_HUB_DIR on a random port with a
// new token, written to hook.json in that folder (H4); else on the port and token of the person's hook.json (H3), or on the next free
// port when another program holds that one. A *msg.Refusal says that no port is free or hook.json is broken.
func (s Setup) socket() (net.Listener, Config, error) {
	path := ConfigPath(s.Env, s.GOOS, s.Home)
	var cfg Config
	isolated := s.Env[HubDirEnv] != "" && !s.Again
	if isolated {
		rnd := s.Rand
		if rnd == nil {
			rnd = rand.Reader
		}
		token, err := NewToken(rnd)
		if err != nil {
			return nil, cfg, err
		}
		cfg.Token = token
	} else {
		b, err := s.Read(path)
		if err != nil {
			return nil, cfg, errOpen
		}
		if cfg, err = Decode(b); err != nil {
			return nil, cfg, err
		}
	}
	ln, err := s.Listen(addr(cfg.Port))
	for from := time.Now(); err != nil; ln, err = s.Listen(addr(cfg.Port)) {
		if took := time.Since(from); took >= s.Patience && (took >= ourWait || s.Ours == nil || !s.Ours(cfg.Port)) {
			break
		}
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
func (s Setup) move(path string, cfg Config) (net.Listener, Config, error) {
	var ln net.Listener
	port, err := Choose(cfg.Port+1, func(p int) bool { var err error; ln, err = s.Listen(addr(p)); return err != nil })
	if err != nil {
		return nil, cfg, err
	}
	now := Config{Port: port, Token: cfg.Token, was: cfg.Port}
	if err := s.Write(path, now.Bytes()); err != nil {
		_ = ln.Close()
		return nil, cfg, err
	}
	hooks := HooksPath(s.Env, s.Home)
	if b, err := s.Read(hooks); err == nil && s.Env[HubDirEnv] == "" { // that file is of the hub of the person alone
		_ = s.Write(hooks, bytes.ReplaceAll(b, []byte(addr(cfg.Port)+"/"), []byte(addr(port)+"/")))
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
	if was := cmp.Or(s.Env[wasEnv], strconv.Itoa(cfg.was)); was != "0" && s.Refuse != nil {
		s.Refuse(refusal(errid.HubPortTaken, "another program holds the port "+was+" of SE's hooks, so SE took the port "+strconv.Itoa(cfg.Port),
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
type conns struct {
	mu sync.Mutex
	m  map[net.Conn]bool
}

// state follows a connection (http.Server.ConnState).
func (c *conns) state(x net.Conn, s http.ConnState) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if s != http.StateNew && s != http.StateActive {
		delete(c.m, x)
		return
	}
	if c.m == nil {
		c.m = map[net.Conn]bool{}
	}
	c.m[x] = true
}

func (c *conns) any() bool { c.mu.Lock(); defer c.mu.Unlock(); return len(c.m) > 0 }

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
		var err error
		ln, err = open(s.File)
		for n := 1; err != nil && n < handTries; n++ {
			clock.Real{}.Sleep(handPause)
			ln, err = open(s.File)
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

// ourWait is the longest wait for a port that another hub of SE holds. It sees within a second that it lost its place, and then ends its work.
const ourWait = 12 * time.Second

// ours says whether a hub of SE holds the port: its door says so, or nobody takes the caller, as between two hubs.
func ours(port int) bool {
	res, err := newClient(aliveWait).Get("http://" + addr(port) + Alive)
	if err != nil {
		var e net.Error
		return errors.As(err, &e) && e.Timeout()
	}
	return res.Body.Close() == nil && res.StatusCode == http.StatusNoContent && res.Header.Get(MarkHeader) != ""
}

// onMachine gives what the socket s needs of this machine.
func onMachine(env map[string]string, s *Socket, write func(string, []byte) error) Setup {
	home, _ := os.UserHomeDir()
	return Setup{Env: env, GOOS: runtime.GOOS, Home: home, Read: os.ReadFile, Write: write, Listen: s.listen, Patience: freeWait, Ours: ours, Again: s.File != nil, Mark: s.mark}
}
