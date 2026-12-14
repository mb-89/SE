package hub

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/nats-io/nats.go"

	sio "se/internal/io"
)

// Real is the real machine: the runtime folder Dir, and the daemon's command (Exe with Args and Env). The hub is no
// door (DEC-U63): it reaches the files, the processes and the clock through Doors. The standing file and the claim
// are ported from quackitect (door.go claims, main.go standingOf) through SP1's probe.
type Real struct {
	Dir  string
	Exe  string
	Args []string
	Env  []string
	Doors
}

// Doors are the doors the hub reaches the outside world through; a main builds the real ones.
type Doors struct {
	// Files gives the files module of the runtime folder dir, private to the user, where owners names the element
	// of each file.
	Files   func(dir string, owners map[string]string) sio.Files
	Process sio.Process
	Clock   sio.Clock
}

// files gives the files module of the runtime folder dir; the hub owns its three files.
func (d Doors) files(dir string) sio.Files {
	return d.Files(dir, map[string]string{standingFile: owner, claimFile: owner, bookFile: owner})
}

// ForSE gives the real machine of the se binary: the runtime folder dir (see Dir), and `se hub` as the daemon.
func ForSE(dir string, env map[string]string, d Doors) (Real, error) {
	exe, err := d.Process.Exe()
	if err != nil {
		return Real{}, err
	}
	var vars []string
	for k, v := range env {
		vars = append(vars, k+"="+v)
	}
	return Real{Dir: dir, Exe: exe, Args: []string{"hub"}, Env: vars, Doors: d}, nil
}

// The hub's files in the runtime folder, and their owner.
const (
	standingFile = "hub.json"
	claimFile    = "hub.starting"
	bookFile     = "workspaces.json"
	owner        = "hub"
)

func (r Real) Standing() (Standing, error) {
	var s Standing
	b, err := r.files(r.Dir).Read(standingFile)
	if err != nil {
		return s, err
	}
	err = json.Unmarshal(b, &s)
	return s, err
}

// Claim takes the claim file, whose one line is the claimer's time by the clock and a new token. A claim older
// than claimStale is left behind: it is removed and taken again.
func (r Real) Claim() (bool, error) {
	f := r.files(r.Dir)
	mine := strconv.FormatInt(r.Clock.Now().UnixNano(), 10) + " " + newToken()
	for range 2 {
		got, err := f.Head(claimFile, mine, owner)
		if err != nil || got == mine {
			return err == nil, err
		}
		at, _, _ := strings.Cut(got, " ")
		if n, err := strconv.ParseInt(at, 10, 64); err == nil && r.Clock.Now().Sub(time.Unix(0, n)) <= claimStale {
			return false, nil
		}
		if err := f.Remove(claimFile, owner); err != nil {
			return false, err
		}
	}
	return false, nil
}

func (r Real) Release() { _ = r.files(r.Dir).Remove(claimFile, owner) }

// Spawn starts the daemon detached, with no standard streams. The caller does not wait for it.
func (r Real) Spawn() error { return r.Process.Detached(r.Exe, r.Args, r.Env) }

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
