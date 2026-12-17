package hub

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	neturl "net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

// Real is the real machine: the runtime folder Dir, and the daemon's command (Exe with Args and Env). The
// standing file and the claim are ported from quackitect (door.go claims, main.go standingOf) through SP1's probe.
type Real struct {
	Dir  string
	Exe  string
	Args []string
	Env  []string
	// Follow makes a long-lived client (a module, the language server) follow a restarted hub to its new port: it
	// reconnects, and each dial reads the standing file again (HUB1.7 C9). A hook and a short se call leave it off:
	// they must fail within their wait (DEC-U84).
	Follow bool
}

// ForSE gives the real machine of the se binary: the runtime folder of env, and `se hub` as the daemon.
func ForSE(env map[string]string, goos string) (Real, error) {
	exe, err := os.Executable()
	if err != nil {
		return Real{}, err
	}
	var vars []string
	for k, v := range env {
		vars = append(vars, k+"="+v)
	}
	return Real{Dir: Dir(env, goos, os.UserCacheDir), Exe: exe, Args: []string{"hub"}, Env: vars}, nil
}

// errSessionsUnknown is leadsSession's error where the system has no process sessions (Windows).
var errSessionsUnknown = errors.New("no process sessions on this system")

// The hub's files in the runtime folder.
const (
	standingFile = "hub.json"
	claimFile    = "hub.starting"
	bookFile     = "workspaces.json"
	// jsFolder is the JetStream store folder. It stays empty: every bucket is in memory (HUB1.5, DEC-U73).
	jsFolder = "jetstream"
)

func (r Real) path(name string) string { return filepath.Join(r.Dir, name) }

func (r Real) Standing() (Standing, error) {
	var s Standing
	b, err := os.ReadFile(r.path(standingFile))
	if err != nil {
		return s, err
	}
	err = json.Unmarshal(b, &s)
	return s, err
}

func (r Real) Claim() (bool, error) {
	if err := os.MkdirAll(r.Dir, 0o700); err != nil {
		return false, err
	}
	if st, err := os.Stat(r.path(claimFile)); err == nil && time.Since(st.ModTime()) > claimStale {
		_ = os.Remove(r.path(claimFile))
	}
	f, err := os.OpenFile(r.path(claimFile), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, f.Close()
}

func (r Real) Release() { _ = os.Remove(r.path(claimFile)) }

// Spawn starts the daemon detached (detach_*.go) with no standard streams. The caller does not wait for it.
func (r Real) Spawn() error {
	if err := os.MkdirAll(r.Dir, 0o700); err != nil {
		return err
	}
	cmd := detached(exec.Command(r.Exe, r.Args...))
	cmd.Env = r.Env
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }() // reaps the daemon (Unix) or its starter (Windows) if it ends first
	return nil
}

// Dial connects with the token and no reconnect (quackitect's Dial): a new hub has a new port, so a client reads
// the standing file again (H9).
func (r Real) Dial(url, token string) (Conn, error) {
	hooks := &reconnects{}
	opts := []nats.Option{nats.Token(token), nats.NoReconnect(), nats.Timeout(time.Second)}
	if r.Follow {
		opts = []nats.Option{nats.Token(token), nats.Timeout(time.Second), nats.SetCustomDialer(follower{r}),
			nats.MaxReconnects(-1), nats.ReconnectWait(20 * time.Millisecond), nats.ReconnectJitter(0, 0),
			nats.ReconnectHandler(func(*nats.Conn) { hooks.run() })}
	}
	nc, err := nats.Connect(url, opts...)
	if err != nil {
		if errors.Is(err, nats.ErrAuthorization) || strings.Contains(strings.ToLower(err.Error()), "authorization") {
			return nil, ErrUnknownToken
		}
		return nil, fmt.Errorf("dial %s: %w", url, err)
	}
	return natsConn{nc, hooks}, nil
}

// follower dials the hub that the standing file names now, whatever address the client asks for: a restarted hub
// listens on a new port (C9).
type follower struct{ r Real }

func (f follower) Dial(network, _ string) (net.Conn, error) {
	st, err := f.r.Standing()
	if err != nil {
		return nil, err
	}
	u, err := neturl.Parse(st.URL)
	if err != nil {
		return nil, err
	}
	return net.DialTimeout(network, u.Host, time.Second)
}

// reconnects are the functions a Conn runs after each reconnect.
type reconnects struct {
	mu  sync.Mutex
	fns []func()
}

func (h *reconnects) add(fn func()) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.fns = append(h.fns, fn)
}

func (h *reconnects) run() {
	h.mu.Lock()
	fns := append([]func(){}, h.fns...)
	h.mu.Unlock()
	for _, fn := range fns {
		go fn() // not in the client's own callback goroutine: fn sends requests
	}
}

// writePrivate writes b to the file name in dir with mode 0600, through a temporary name and a rename, so a
// reader never sees half a file.
func writePrivate(dir, name string, b []byte) error {
	tmp := filepath.Join(dir, name+".tmp")
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, name))
}

// natsConn is a Conn over a NATS connection.
type natsConn struct {
	nc    *nats.Conn
	hooks *reconnects
}

// onReconnect runs fn after each reconnect of a following connection.
func (c natsConn) onReconnect(fn func()) {
	if c.hooks != nil {
		c.hooks.add(fn)
	}
}

func (c natsConn) Publish(subject string, data []byte) error { return c.nc.Publish(subject, data) }

func (c natsConn) Subscribe(subject string, fn func([]byte) []byte) (func(), error) {
	s, err := c.nc.Subscribe(subject, func(m *nats.Msg) {
		if r := fn(m.Data); r != nil && m.Reply != "" {
			_ = m.Respond(r)
		}
	})
	if err != nil {
		return nil, err
	}
	return func() { _ = s.Unsubscribe() }, nil
}

// subscribeEach is Subscribe with each message in a goroutine of its own (the supervisor's forward, S11).
func (c natsConn) subscribeEach(subject string, fn func([]byte) []byte) (func(), error) {
	s, err := c.nc.Subscribe(subject, func(m *nats.Msg) {
		go func() {
			if r := fn(m.Data); r != nil && m.Reply != "" {
				_ = m.Respond(r)
			}
		}()
	})
	if err != nil {
		return nil, err
	}
	return func() { _ = s.Unsubscribe() }, nil
}

func (c natsConn) Request(subject string, data []byte, timeout time.Duration) ([]byte, error) {
	m, err := c.nc.Request(subject, data, timeout)
	if errors.Is(err, nats.ErrNoResponders) {
		return nil, ErrNoResponders
	}
	if err != nil {
		return nil, err
	}
	return m.Data, nil
}

func (c natsConn) Flush() error { return c.nc.Flush() }

func (c natsConn) Close() { c.nc.Close() }

// Bucket opens the key-value bucket name in the connection's account, or makes it: memory storage, one entry per
// key (HUB1.5 V1, V3). Two callers that make it at once make the same bucket.
func (c natsConn) Bucket(name string) (Bucket, error) {
	js, err := jetstream.New(c.nc)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	defer cancel()
	kv, err := js.KeyValue(ctx, name)
	if errors.Is(err, jetstream.ErrBucketNotFound) {
		kv, err = js.CreateKeyValue(ctx, jetstream.KeyValueConfig{Bucket: name, History: 1,
			Storage: jetstream.MemoryStorage})
	}
	if err != nil {
		return nil, fmt.Errorf("the value bucket %s: %w", name, err)
	}
	return jsBucket{kv}, nil
}

// jsBucket is a Bucket in JetStream.
type jsBucket struct{ kv jetstream.KeyValue }

// ctx gives the context of one bucket call: it waits as long as a read (wait).
func ctx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), wait)
}

func (b jsBucket) Get(key string) ([]byte, uint64, error) {
	c, cancel := ctx()
	defer cancel()
	e, err := b.kv.Get(c, key)
	if errors.Is(err, jetstream.ErrKeyNotFound) {
		return nil, 0, ErrNoKey
	}
	if err != nil {
		return nil, 0, err
	}
	return e.Value(), e.Revision(), nil
}

func (b jsBucket) Put(key string, data []byte) (uint64, error) {
	c, cancel := ctx()
	defer cancel()
	return b.kv.Put(c, key, data)
}

func (b jsBucket) Delete(key string) error {
	c, cancel := ctx()
	defer cancel()
	return b.kv.Purge(c, key)
}

func (b jsBucket) Keys() ([]string, error) {
	c, cancel := ctx()
	defer cancel()
	keys, err := b.kv.Keys(c)
	if errors.Is(err, jetstream.ErrNoKeysFound) {
		return nil, nil
	}
	return keys, err
}

// Watch watches key with updates only (V7). Puts reach fn in order, from one goroutine; a delete or a purge does not.
// Its context lives until stop: the ordered consumer uses it again when it resets.
func (b jsBucket) Watch(key string, fn func([]byte)) (func(), error) {
	c, cancel := context.WithCancel(context.Background())
	w, err := b.kv.Watch(c, key, jetstream.UpdatesOnly())
	if err != nil {
		cancel()
		return nil, err
	}
	go func() {
		for e := range w.Updates() {
			if e != nil && e.Operation() == jetstream.KeyValuePut {
				fn(e.Value())
			}
		}
	}()
	return func() { _ = w.Stop(); cancel() }, nil
}
