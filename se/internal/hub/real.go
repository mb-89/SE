package hub

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	sio "se/internal/io"
	"se/internal/module"
)

// Real is the real machine: the runtime folder Dir, and the resident's command (Exe with Args and Env). The hub is
// no door (DEC-U63): it reaches the files, the processes and the clock through Doors. The standing file and the claim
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
	// Post posts a client's operation on the local door (localdoor.Post). It gives ErrDown when no one listens.
	Post func(port int, token, route string, body []byte, wait time.Duration) ([]byte, error)
	// Lock takes the hub's OS lock at once or says it is held (osdoor.Real.TryLock, HUB1.4 S1).
	Lock TryLock
	// Program gives the stamp of the resident's program file (programs.Process.Stamp): "" when the file is gone;
	// nil: the resident does not follow its program (HUB1.10).
	Program func() string
	// Door opens the local door, the only way in, with the clients' route bus. h is the resident's Host for the
	// door's own routes; from is the state of the resident before, or nil.
	Door func(h module.Host, bus func(op string, body []byte) []byte, from *State) (Door, error)
	// Succeed starts the program as the next resident and gives it once it is warm: it has the listener of door, and
	// waits for the state.
	Succeed func(door Door) (Successor, error)
	// Memory gives the memory the process uses, in bytes; nil: the resident does not watch it.
	Memory func() uint64
	// Env is the environment that the resident gives its parts (Host.Env).
	Env map[string]string
}

// Door is the open local door.
type Door interface {
	// At gives the port and the token of the door.
	At() (port int, token string)
	// Pause takes no more posts and waits for the running ones, at most limit. The port stays bound while the
	// successor has it: a post waits there.
	Pause(limit time.Duration) error
	Close()
}

// Successor is the next resident, warm and waiting.
type Successor interface {
	// Give hands it the state and waits until it serves.
	Give(state []byte) error
}

// files gives the files module of the runtime folder dir; the hub owns its files.
func (d Doors) files(dir string) sio.Files {
	return d.Files(dir, map[string]string{standingFile: owner, claimFile: owner, madeFile: owner})
}

// read reads the file at path, outside the runtime folder: a project's se.yaml.
func (d Doors) read(path string) ([]byte, error) {
	return d.Files(filepath.Dir(path), nil).Read(filepath.Base(path))
}

// ForSE gives the real machine of the se binary: the runtime folder dir (see Dir), and `se hub` as the resident.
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
	madeFile     = "hub.made" // written at each start, so that the folder exists
	owner        = ModuleName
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

// Spawn starts the resident detached, with no standard streams. The caller does not wait for it.
func (r Real) Spawn() error { return r.Process.Detached(r.Exe, r.Args, r.Env) }

func (r Real) Post(at Standing, op string, body []byte) ([]byte, error) {
	if at.Port == 0 {
		return nil, ErrDown
	}
	limit := ClientWait
	if op == opPing {
		limit = startWait
	}
	return r.Doors.Post(at.Port, at.Token, Route+"/"+op, body, limit)
}

// newToken gives 32 random bytes in hex.
func newToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}
