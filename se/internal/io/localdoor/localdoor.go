// Package localdoor is SE's local door (AB1.5, DEC-U86): the one door that owns SE's local ports. It listens on the
// loopback address only, checks each post (token, Host, JSON body), and hands it to the route a module registered
// by name. The hook route `/hook/<harness>` is the first route; another local caller may add its own. It also holds
// the thin hook forwarder's post (forward.go). It imports no hub and no module, so the forwarder stays small.
package localdoor

import (
	"context"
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
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"se/internal/msg"
)

// The port range of the door (H2): under the ephemeral ranges of Linux (32768) and Windows (49152).
const (
	First = 27183
	Last  = 27214
)

// MaxBody is the largest body the door reads (H6).
const MaxBody = 8 << 20

// HubDirEnv names the runtime folder of a test or development SE (hub.DirEnv): the door then takes a random port
// and keeps its config in that folder (H4).
const HubDirEnv = "SE_HUB_DIR"

// The IDs of the door's errors (DEC-U81).
const (
	IDNone   = "hub.port.none"   // no free port in the range
	IDTaken  = "hub.port.taken"  // the port of hook.json is taken at the daemon's start
	IDConfig = "hub.port.config" // hook.json cannot be read
)

// Remedy is what the person does when the port is taken or none is free.
const Remedy = "run RUNME setup install --new-port; it takes another free port and writes the hooks again"

// Config is hook.json: the door's port and token (H3).
type Config struct {
	Port  int    `json:"port"`
	Token string `json:"token"`
}

// Bytes gives hook.json.
func (c Config) Bytes() []byte {
	b, _ := json.MarshalIndent(c, "", "  ")
	return append(b, '\n')
}

// Decode reads hook.json; a broken file, no port or no token is the error IDConfig.
func Decode(b []byte) (Config, error) {
	var c Config
	if err := json.Unmarshal(b, &c); err != nil || c.Port <= 0 || c.Port > 65535 || c.Token == "" {
		cause := "hook.json names no port and token"
		if err != nil {
			cause = "hook.json is broken: " + err.Error()
		}
		return Config{}, refusal(IDConfig, cause, `hook.json is {"port": <1..65535>, "token": "<hex>"}`,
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

// StartAt gives the first port to try for the user: the range's start plus a hash of the name, mod the range.
func StartAt(user string) int {
	h := fnv.New32a()
	_, _ = h.Write([]byte(user))
	return First + int(h.Sum32()%uint32(Last-First+1))
}

// Choose gives the first port of the range, from the user's start and round the range, where nothing answers;
// none: the error IDNone.
func Choose(user string, answers func(port int) bool) (int, error) {
	n := Last - First + 1
	s := StartAt(user) - First
	for i := range n {
		if p := First + (s+i)%n; !answers(p) {
			return p, nil
		}
	}
	return 0, refusal(IDNone, "every port of "+strconv.Itoa(First)+" to "+strconv.Itoa(Last)+" answers",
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
func refusal(id, cause, expectation, remedy string) *msg.Refusal {
	return &msg.Refusal{ID: id, Cause: cause, Expectation: expectation, Remedy: remedy}
}

// Route answers one post on the route: name is the rest of the path (the harness of a hook), body the JSON body,
// header gives a header of the post. Its answer is the JSON body of the reply.
type Route func(name string, body []byte, header func(key string) string) []byte

// Door is the local door: its config and the routes the modules registered.
type Door struct {
	mu     sync.RWMutex
	cfg    Config
	routes map[string]Route
	touch  func()
}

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

// ServeHTTP checks a post and hands it to its route (H6): 405 for no POST, 421 for a Host other than the
// door's, 401 for a wrong token (in constant time), 415 for a body that is not JSON, 413 for a body over MaxBody,
// 404 for no route.
func (d *Door) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	d.mu.RLock()
	cfg, touch := d.cfg, d.touch
	d.mu.RUnlock()
	switch {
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
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(route(rest, body, r.Header.Get))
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
	Touch      func()
	// Take is the open door of the resident before: its port, its token and its listener. nil: open a new one.
	Take *Taken
	// Refuse takes an error the daemon runs on with: a taken port, a broken hook.json. nil drops it.
	Refuse func(*msg.Refusal)
}

// Taken is the door that a resident takes over from the one before.
type Taken struct {
	Config
	Listener net.Listener
}

// Running is the open door.
type Running struct {
	cfg Config
	ln  net.Listener
	srv *http.Server
	// ended is closed when the door takes no more posts: each post it took is then known to srv.
	ended chan struct{}
}

// Open starts the door: with SE_HUB_DIR on a random port with a new token, written to hook.json in that folder
// (H4); else on the port and token of the person's hook.json (H3). The clients need a door in any case: with no
// hook.json (SE is not installed for a harness), a broken one or a taken port it opens on a random port. A taken
// port or a broken hook.json goes to Refuse (H7): the hooks then reach no one.
func Open(s Setup) (*Running, error) {
	cfg, ln, err := s.listen()
	if err != nil {
		return nil, err
	}
	d := New(cfg)
	for name, r := range s.Routes {
		d.Handle(name, r)
	}
	d.Touch(s.Touch)
	r := &Running{cfg: cfg, ln: ln, srv: &http.Server{Handler: d, ReadHeaderTimeout: 2 * time.Second}, ended: make(chan struct{})}
	go func() {
		defer close(r.ended)
		_ = r.srv.Serve(ln)
	}()
	return r, nil
}

// listen gives the config of the door and its listener.
func (s Setup) listen() (cfg Config, ln net.Listener, err error) {
	if s.Take != nil {
		return s.Take.Config, s.Take.Listener, nil
	}
	path := ConfigPath(s.Env, s.GOOS, s.Home)
	isolated := s.Env[HubDirEnv] != ""
	if !isolated {
		if b, err := s.Read(path); err == nil {
			var r *msg.Refusal
			if cfg, err = Decode(b); err == nil {
				if ln, err = s.Listen(addr(cfg.Port)); err == nil {
					return cfg, ln, nil
				}
				r = refusal(IDTaken, "the port "+strconv.Itoa(cfg.Port)+" of SE's local door is taken: "+err.Error(),
					"SE's resident listens on the port of hook.json; while it does not, every hook passes", Remedy)
			}
			if (r != nil || errors.As(err, &r)) && s.Refuse != nil {
				s.Refuse(r)
			}
		}
	}
	rnd := s.Rand
	if rnd == nil {
		rnd = rand.Reader
	}
	if cfg.Token, err = NewToken(rnd); err != nil {
		return cfg, nil, err
	}
	if ln, err = s.Listen(addr(0)); err != nil {
		return cfg, nil, err
	}
	cfg.Port = ln.Addr().(*net.TCPAddr).Port
	if isolated {
		if err := s.Write(path, cfg.Bytes()); err != nil {
			_ = ln.Close()
			return cfg, nil, err
		}
	}
	return cfg, ln, nil
}

// At gives the port and the token of the door.
func (r *Running) At() (int, string) { return r.cfg.Port, r.cfg.Token }

// File gives the listening socket for the next resident.
func (r *Running) File() (*os.File, error) {
	l, ok := r.ln.(*net.TCPListener)
	if !ok {
		return nil, errors.New("the door has no socket to hand over")
	}
	return l.File()
}

// Pause takes no more posts and waits for the running ones, at most limit. The posts that come wait at the socket for
// the process that has its copy (File).
func (r *Running) Pause(limit time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	if err := r.srv.Shutdown(ctx); err != nil {
		return err
	}
	select { // a post taken while Shutdown looked is known now: wait for it too
	case <-r.ended:
	case <-ctx.Done():
	}
	return r.srv.Shutdown(ctx)
}

// Close ends the door at once.
func (r *Running) Close() { _ = r.srv.Close() }

// OpenReal is Open on this machine: the user's config folder, private files, and a TCP listener on the loopback
// address.
func OpenReal(env map[string]string, routes map[string]Route, touch func(), refuse func(*msg.Refusal), take *Taken) (*Running, error) {
	home, _ := os.UserHomeDir()
	return Open(Setup{Env: env, GOOS: runtime.GOOS, Home: home, Read: os.ReadFile, Write: writePrivate,
		Listen: func(a string) (net.Listener, error) { return net.Listen("tcp", a) }, Routes: routes, Touch: touch,
		Refuse: refuse, Take: take})
}

// writePrivate writes b to path in a folder and a file that only the user can read.
func writePrivate(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}
