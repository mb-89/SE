// Package hub is the machine's hub (HUB1): the one resident process per machine, `se hub`, which runs every part of
// every module and keeps the values of each workspace in its memory. The parts talk on a router in memory
// (static.go); every other process is a client through the local door (client.go), the only way in. A client starts
// the resident when none answers. The start runs against a Machine: the real machine (real.go), or a fake in a test.
package hub

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"time"

	sio "se/internal/io"
	"se/internal/msg"
)

// The hub's fixed names and times.
const (
	// DirEnv sets the runtime folder (tests, and a person who wants it elsewhere).
	DirEnv = "SE_HUB_DIR"
	// claimStale is the age after which a start claim counts as left behind.
	claimStale = 5 * time.Second
	// startWait is how long a start waits for a resident that answers.
	startWait = 3 * time.Second
	// poll is the pause between two looks for the resident.
	poll = time.Millisecond
	// IdleStop is how long the resident runs without an ask before it stops (HUB1 D1).
	IdleStop = 30 * time.Minute
)

// Standing is the standing file hub.json: the port and the token of the local door, and the resident's process.
type Standing struct {
	Port  int    `json:"port"`
	Token string `json:"token"`
	Pid   int    `json:"pid"`
}

// ErrDown is Post's error when no resident with the token of the standing file listens: the post reached no one.
var ErrDown = errors.New("no resident answers")

// Machine is what a client needs of the machine: the standing file, the claim, the resident's spawn and the post.
type Machine interface {
	// Standing reads the standing file; an error when there is none.
	Standing() (Standing, error)
	// Claim takes the start claim hub.starting; false when another caller holds a fresh one.
	Claim() (bool, error)
	// Release gives the claim back.
	Release()
	// Spawn starts the resident, detached from the caller.
	Spawn() error
	// Post posts body on /bus/<op> of the door at and gives the answer; ErrDown when no resident is there.
	Post(at Standing, op string, body []byte) ([]byte, error)
}

// ensure gives the standing file of a resident that answers. When none answers, it takes the claim and spawns one;
// when another caller holds the claim, it waits for that caller's. It gives up after startWait.
func ensure(m Machine, c sio.Clock) (Standing, error) {
	end := c.Now().Add(startWait)
	claimed := false
	defer func() {
		if claimed {
			m.Release()
		}
	}()
	for {
		if st, err := m.Standing(); err == nil {
			if _, err := m.Post(st, opPing, nil); err == nil {
				return st, nil
			}
		}
		if !claimed {
			ok, err := m.Claim()
			if err != nil {
				return Standing{}, refused("the hub's start claim cannot be taken: "+err.Error(),
					"se can write its runtime folder", "check that the runtime folder of se belongs to you and has room")
			}
			if ok {
				claimed = true
				if err := m.Spawn(); err != nil {
					return Standing{}, refused("the resident did not start: "+err.Error(),
						"se starts the resident `se hub` on first use", "check that the se binary can run, then run the command again")
				}
			}
		}
		if !c.Now().Before(end) {
			return Standing{}, refused("no resident answered within "+startWait.String(),
				"the first se call of the machine starts the resident, which answers within a second",
				"run the command again; if it fails again, remove the runtime folder of se and run it once more")
		}
		c.Sleep(poll)
	}
}

// refused gives a refusal in the Q5 form.
func refused(cause, expectation, remedy string) *msg.Refusal {
	return &msg.Refusal{Cause: cause, Expectation: expectation, Remedy: remedy}
}

// mustJSON gives v as JSON; v is a plain struct.
func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

// Dir is the runtime folder of the hub: SE_HUB_DIR, else $XDG_RUNTIME_DIR/se, else %LOCALAPPDATA%\se on
// Windows, else the user cache folder's se/run, else the temporary folder temp's se/run. A main gives cache and
// temp (os.UserCacheDir, os.TempDir).
func Dir(env map[string]string, goos string, cache func() (string, error), temp string) string {
	if d := env[DirEnv]; d != "" {
		return d
	}
	if d := env["XDG_RUNTIME_DIR"]; d != "" {
		return filepath.Join(d, "se")
	}
	if d := env["LOCALAPPDATA"]; d != "" && goos == "windows" {
		return filepath.Join(d, "se")
	}
	if d, err := cache(); err == nil && d != "" {
		return filepath.Join(d, "se", "run")
	}
	return filepath.Join(temp, "se", "run")
}

// IDNoContracts is the ID of the refusal of a bus opened without compiled contracts (DEC-U81).
const IDNoContracts = "hub.contracts.none"

// refusedID is refused with the ID of the error (DEC-U81).
func refusedID(id, cause, expectation, remedy string) *msg.Refusal {
	r := refused(cause, expectation, remedy)
	r.ID = id
	return r
}
