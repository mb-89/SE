// Package hub is the machine's hub door (HUB1): an embedded NATS server in a detached `se hub` daemon, with one
// account per workspace. Start starts the hub or joins the one that runs; Join lets a program that se started join
// with the workspace token it inherits. The start logic runs against a Machine: the real machine (real.go,
// daemon.go) in the door suite, the fake (fake.go) in memory.
package hub

import (
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
)

// The hub's fixed names and times.
const (
	// DirEnv sets the runtime folder (tests, and a person who wants it elsewhere).
	DirEnv = sio.HubDirEnv
	// adminAccount is the account of the hub's admin token, where hub.register is answered.
	adminAccount = "SE_HUB_ADMIN"
	// registerSubject is the request that gives a workspace its token.
	registerSubject = "hub.register"
	// claimStale is the age after which a start claim counts as left behind.
	claimStale = 12 * time.Second
	// startWait is how long a start waits for a hub that answers; it goes on as soon as one does. Measured on Windows,
	// from the start of a new program file to the standing hub: 0.1 s to 0.5 s on an idle machine. With six writers and
	// compilers on its four processors, 11 of 140 took over 4 s, the longest 7.1 s, and each came. It stays below
	// claimStale: else a slow start counts as left behind. A hook waits less (Options.Until).
	startWait = 10 * time.Second
	// poll is the pause between two looks for the hub.
	poll = time.Millisecond
	// IdleStop is how long the daemon runs without a client before it stops (HUB1 D1).
	IdleStop = 30 * time.Minute
)

// TokenEnv is the variable that carries the workspace token to the programs se starts (HUB1 D3).
const TokenEnv = sio.HubTokenEnv

// ClientEnv are the variables of the one client that starts the daemon. The daemon serves every workspace, so it drops
// them: a program that it starts would act in that client's workspace.
func ClientEnv() []string { return []string{TokenEnv, WorkspaceEnv} }

// Standing is the standing file hub.json: where the hub listens, its process and its admin token.
type Standing struct {
	URL   string `json:"url"`
	Pid   int    `json:"pid"`
	Admin string `json:"admin"`
	Build Build  `json:"build"` // the build that the hub is of (builds.go)
}

// Conn is one connection to the hub, in one account. HUB1.2 builds the message port over it.
type Conn interface {
	Publish(subject string, data []byte) error
	// Subscribe calls fn with each message on subject. A request gets fn's result as its answer when it is not nil.
	Subscribe(subject string, fn func(data []byte) []byte) (stop func(), err error)
	// Answer is Subscribe for a responder: of all responders of a subject, in this process and in others, one gets
	// each request. So a request is done once, however many sessions are open.
	Answer(subject string, fn func(data []byte) []byte) (stop func(), err error)
	Request(subject string, data []byte, timeout time.Duration) ([]byte, error)
	Flush() error
	Close()
	// Bucket opens the key-value bucket name, or makes it, with the storage st (HUB1.5, LOG1.4 L6).
	Bucket(name string, st Storage) (Bucket, error)
	// Stream opens the stream name on subjects, or makes it: file storage, the oldest entries go past the limits,
	// no age limit (LOG1.4 L1, L6).
	Stream(name string, subjects []string, l StreamLimits) (Stream, error)
}

// ErrUnknownToken is Dial's error when the hub refuses the token. Any other error of Dial means no hub answers.
var ErrUnknownToken = errors.New("the hub does not know this token")

// Machine is what the start needs of the machine: the standing file, the claim, the daemon's spawn and the dial.
type Machine interface {
	// Standing reads the standing file; an error when there is none.
	Standing() (Standing, error)
	// Claim takes the start claim hub.starting; false when another caller holds a fresh one.
	Claim() (bool, error)
	// Release gives the claim back.
	Release()
	// Spawn starts the daemon, detached from the caller.
	Spawn() error
	// Dial connects to the hub at url with token.
	Dial(url, token string) (Conn, error)
	// Mine gives the build of this program, and Meets what it finds in a hub of the build o (Doors).
	Mine() Build
	Meets(o Build) Meeting
}

// Start starts the machine's hub, or joins the one that runs, and connects to the account of workspace. It gives
// the workspace token, which the programs se starts inherit as SE_WORKSPACE_TOKEN.
func Start(m Machine, c sio.Clock, workspace string) (Conn, string, error) {
	return StartModules(m, c, workspace, "")
}

// StartModules is Start for a workspace in editable mode: modules is the folder of its own module builds, with
// their install record (S6); "" for none.
func StartModules(m Machine, c sio.Clock, workspace, modules string) (Conn, string, error) {
	return startAt(m, c, workspace, modules, "", time.Time{})
}

// startAt is StartModules that also names the top folder of the workspace, when it is known: the daemon then opens
// the workspace for its parts at the register, with no hook (HUB1.9 F4). until is Options.Until.
func startAt(m Machine, c sio.Clock, workspace, modules, top string, until time.Time) (Conn, string, error) {
	st, admin, err := ensure(m, c, until)
	if err != nil {
		return nil, "", err
	}
	mine := m.Mine()
	if mine.Stamp != st.Build.Stamp { // a copy of the hub's program
		mine.ID = st.Build.ID
	}
	a := map[string]any{"workspace": workspace, "build": mine}
	if modules != "" {
		a["modules"] = modules
	}
	if top != "" {
		a["top"] = top
	}
	ask, _ := json.Marshal(a)
	b, err := admin.Request(registerSubject, ask, startWait)
	admin.Close()
	if err != nil {
		return nil, "", refused(errid.HubRegister, "the hub at "+st.URL+" gave no token for workspace "+workspace+": "+err.Error(),
			"the hub registers each workspace", "run the command again; if it fails again, stop the hub process "+
				strconv.Itoa(st.Pid)+" and run it once more")
	}
	var r msg.Reply
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, "", brokenReply(registerSubject, err)
	}
	if r.Refused != nil {
		return nil, "", r.Refused
	}
	token, _ := r.Answer.(string)
	conn, err := m.Dial(st.URL, token)
	if err != nil {
		return nil, "", noHub(st, err)
	}
	return conn, token, nil
}

// Join connects a program that se started to its workspace, with the token of env[TokenEnv]. It starts the hub
// when none answers. A program without the token, or with a token the hub does not know, gets a *msg.Refusal.
func Join(m Machine, c sio.Clock, env map[string]string, until time.Time) (Conn, error) {
	token := env[TokenEnv]
	if token == "" {
		return nil, refused(errid.HubTokenNone, "no workspace token in "+TokenEnv,
			"a program joins the hub with the token of its workspace, which se gives to the programs it starts",
			"start this program from se, or from a shell of the workspace")
	}
	st, err := m.Standing()
	conn, derr := dialIf(m, st, err, token)
	if derr == nil && m.Meets(st.Build) != Same {
		conn.Close()
		derr = errPlace
	}
	if derr != nil && !errors.Is(derr, ErrUnknownToken) { // no hub answers: start one; it reads its book
		var admin Conn
		if st, admin, err = ensure(m, c, until); err != nil {
			return nil, err
		}
		admin.Close()
		conn, derr = m.Dial(st.URL, token)
	}
	if errors.Is(derr, ErrUnknownToken) {
		return nil, refused(errid.HubTokenUnknown, "the hub does not know the workspace token in "+TokenEnv,
			"a program joins with the token se gave it; the hub knows the token of each workspace it registered",
			"start this program again from se in its workspace, so it gets the current token")
	}
	if derr != nil {
		return nil, noHub(st, derr)
	}
	return conn, nil
}

// dialIf dials the hub of the standing file st when there is one.
func dialIf(m Machine, st Standing, err error, token string) (Conn, error) {
	if err != nil {
		return nil, err
	}
	return m.Dial(st.URL, token)
}

// errPlace: the hub is of another build, and leaves its place.
var errPlace = errors.New("the hub of another build of SE leaves its place")

// placeWait is how long a hub that does not know the ask for its place may take to see that its program file is another
// one now (programWatch).
const placeWait = 4 * time.Second

// ensure gives the standing file of a hub of this build that answers, and a connection with its admin token. It asks a hub
// of an older build to make place, and refuses under a newer one. When no hub
// answers, it takes the claim and spawns the daemon; when another caller holds the claim, it waits for that
// caller's hub. It gives up after startWait, or at until when that is earlier (zero: never). Then the hub that it
// started may still come, so its claim stays: the next caller starts no second one.
func ensure(m Machine, c sio.Clock, until time.Time) (Standing, Conn, error) {
	begin := c.Now()
	end, early := begin.Add(startWait), false
	if !until.IsZero() && until.Before(end) {
		end, early = until, true
	}
	left, old := "", false // where the hub listens that leaves its place, and whether it knows the ask for it
	claimed := false
	defer func() {
		if claimed {
			m.Release()
		}
	}()
	for {
		st, err := m.Standing()
		admin, why := dialIf(m, st, err, st.Admin)
		if why == nil {
			if st.URL != left {
				meets := m.Meets(st.Build)
				if meets == Same {
					return st, admin, nil
				}
				if meets == Older {
					err = askPlace(admin, m.Mine())
				}
				if meets == Newer {
					err = otherBuild(st.Build)
				}
				left, old = st.URL, errors.Is(err, errOld)
			}
			admin.Close()
			if r := (*msg.Refusal)(nil); errors.As(err, &r) {
				return st, nil, r
			}
			if !c.Now().Before(end) || old && c.Now().Sub(begin) >= placeWait {
				return st, nil, stays(st)
			}
			c.Sleep(10 * poll) // its place is not free yet
			continue
		}
		if !c.Now().Before(end) {
			claimed = claimed && !early
			return st, nil, refused(errid.HubStartLate, "no hub answered within "+max(end.Sub(begin), 0).String()+": "+why.Error(),
				"the first se call of the machine starts the hub daemon, which answers in a moment",
				"run the command again; if it fails again, remove the runtime folder of se and run it once more")
		}
		if !claimed {
			ok, err := m.Claim()
			if err != nil {
				return st, nil, refused(errid.HubStartClaim, "the hub's start claim cannot be taken: "+err.Error(),
					"se can write its runtime folder", "check that the runtime folder of se belongs to you and has room")
			}
			if ok {
				claimed = true
				if err := m.Spawn(); err != nil {
					return st, nil, refused(errid.HubStartFailed, "the hub daemon did not start: "+err.Error(),
						"se starts the hub daemon `se hub` on first use", "check that the se binary can run, then run the command again")
				}
			}
		}
		c.Sleep(poll)
	}
}

// refused gives a refusal in the Q5 form, with the ID of the error that the module.yaml of the hub declares (ER1.2).
func refused(id errid.ID, cause, expectation, remedy string) *msg.Refusal {
	return msg.Refuse(id, cause, expectation, remedy)
}

// noHub is the refusal when the hub of the standing file st does not answer.
func noHub(st Standing, err error) *msg.Refusal {
	return refused(errid.HubNone, "no hub answers at "+st.URL+": "+err.Error(), "the machine's hub answers while se runs",
		"run the command again: se starts a new hub")
}
