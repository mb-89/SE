package hub

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
)

// Real is the real machine: the runtime folder Dir, and the daemon's command (Exe with Args and Env). The
// standing file and the claim are ported from quackitect (door.go claims, main.go standingOf) through SP1's probe.
type Real struct {
	Dir  string
	Exe  string
	Args []string
	Env  []string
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
	nc, err := nats.Connect(url, nats.Token(token), nats.NoReconnect(), nats.Timeout(time.Second))
	if err != nil {
		if errors.Is(err, nats.ErrAuthorization) || strings.Contains(strings.ToLower(err.Error()), "authorization") {
			return nil, ErrUnknownToken
		}
		return nil, fmt.Errorf("dial %s: %w", url, err)
	}
	return natsConn{nc}, nil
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
type natsConn struct{ nc *nats.Conn }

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
