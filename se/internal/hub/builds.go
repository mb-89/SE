package hub

// One build at a time: a hub answers the programs of its own build only. An answer of another build can be wrong, as its
// rules are others. Each side knows the other's build before the first ask: the standing file names the hub's, and each
// register names the client's. When they differ, the build whose program file was written last goes first (Meets):
//   - a newer program asks the hub to make place. The hub hands over to that program (handover.go), so no hook is lost;
//   - an older program gets no answer. It never ends the hub of a newer build, so two builds at work do not end each
//     other's hub in turn. The command of an older build runs with the program of the hub (Real.Instead).

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"se/internal/errid"
	"se/internal/msg"
)

// Build is one build of SE on this machine.
type Build struct {
	Program string `json:"program"` // the path of its file
	Stamp   string `json:"stamp"`   // of its file (programs.StampOf)
	// ID is of what the file holds, so two copies of one build are one; "" when nobody asked for it.
	ID string `json:"id,omitempty"`
}

// same says whether two programs are of one build.
func (b Build) same(o Build) bool { return b.Stamp == o.Stamp || b.ID != "" && b.ID == o.ID }

// after says whether the file of b was written after the one of o. Two that were written at once have an order too.
func (b Build) after(o Build) bool {
	if x, y := b.written(), o.written(); x != y {
		return x > y
	}
	return b.Stamp+b.ID > o.Stamp+o.ID
}

// written gives the time in the stamp of b, in nanoseconds.
func (b Build) written() int64 {
	_, at, _ := strings.Cut(b.Stamp, " ")
	n, _ := strconv.ParseInt(at, 10, 64)
	return n
}

// Meeting is what a program finds when it meets another one of SE.
type Meeting int

const (
	Same    Meeting = iota // one build
	Older                  // the other one is older, or an SE that names no build
	Newer                  // the other one is newer
	Leaving                // the other one is newer, and its file is gone or another one: it ends soon
)

// Mine gives the build of this program, with no ID.
func (d Doors) Mine() Build { return Build{Program: d.Path, Stamp: d.Runs} }

// known gives b with its ID, which is read from the program. A program that ended has none.
func (d Doors) known(b Build) Build {
	if b.ID == "" && d.ID != nil {
		b.ID = d.ID(b)
	}
	return b
}

// Meets gives what this program finds in another one of the build o. It opens a file only when the stamps differ. A program
// with no stamp takes each build as its own (a test).
func (d Doors) Meets(o Build) Meeting {
	mine := d.Mine()
	switch {
	case mine.Stamp == "" || mine.same(o):
		return Same
	case o.Stamp == "":
		return Older
	}
	if mine, o = d.known(mine), d.known(o); mine.same(o) {
		return Same
	}
	switch {
	case mine.after(o):
		return Older
	case d.StampOf != nil && d.StampOf(o.Program) != o.Stamp:
		return Leaving
	}
	return Newer
}

// placeSubject is the request, in the admin account, of a newer build that wants to run the hub.
const placeSubject = "hub.place"

// Makes says whether this hub makes place for the build o, and tells it so on place.
func (d Doors) Makes(o Build, place chan<- Build) bool {
	if o.Program == "" || d.Meets(o) != Newer {
		return false
	}
	select {
	case place <- o:
	default: // it leaves already
	}
	return true
}

// makesPlace answers the ask of a build on placeSubject.
func (d Doors) makesPlace(ask []byte, place chan<- Build) []byte {
	var o Build
	if json.Unmarshal(ask, &o) != nil || o.Program == "" {
		return refusedReply(refused(errid.HubAskInvalid, "the ask on "+placeSubject+" names no program",
			`an ask {"program": "<the path of se>", "stamp": "<its size and time>"}`, "send the program"))
	}
	if !d.Makes(o, place) {
		return refusedReply(otherBuild(d.Mine()))
	}
	return []byte("{}")
}

// errOld: the hub is of an SE that does not know the ask.
var errOld = errors.New("the hub does not know how to make place")

// askPlace asks the hub at admin to make place for the build mine. errOld: it cannot. Any other error of the connection
// says that the hub leaves already.
func askPlace(admin Conn, mine Build) error {
	b, err := admin.Request(placeSubject, mustJSON(mine), leaveWait)
	if errors.Is(err, ErrNoResponders) {
		return errOld
	}
	var r msg.Reply
	if err == nil && json.Unmarshal(b, &r) == nil && r.Refused != nil {
		return r.Refused
	}
	return nil
}

// foreign answers the register ask of a program of another build with a refusal; nil: it is of this hub's build.
func (d Doors) foreign(ask []byte) []byte {
	var a struct {
		Build Build `json:"build"`
	}
	_ = json.Unmarshal(ask, &a)
	if d.Runs == "" || a.Build.same(d.Mine()) || a.Build.ID != "" && a.Build.ID == d.known(d.Mine()).ID {
		return nil
	}
	return refusedReply(otherBuild(d.Mine()))
}

// otherBuild is the refusal of a program that is of another build than the hub.
func otherBuild(hub Build) *msg.Refusal {
	return refused(errid.HubBuildOther, "the hub is of another build of SE than this program: "+hub.Program,
		"a hub answers the programs of its own build only",
		"run the command again; if it is refused again, run "+hub.Program+", or RUNME setup install")
}

// stays is the refusal when a hub of another build does not leave its place.
func stays(st Standing) *msg.Refusal {
	return refused(errid.HubBuildOther, "the hub is of another build of SE than this program, and does not end",
		"the hub of an older build makes place for a newer one",
		"stop its process "+strconv.Itoa(st.Pid)+" or run RUNME setup install, then run the command again")
}

// placed is the end of a hub that makes place for the program of another build.
type placed struct{ Build }

func (p placed) Error() string { return "a newer build of SE takes over: " + p.Program }
func (placed) Unwrap() error   { return ErrReplaced }

// Next gives the program that takes the place of a hub that ended with err; own, unless a newer build asked for it.
func Next(err error, own string) string {
	if p := (placed{}); errors.As(err, &p) {
		return p.Program
	}
	return own
}

// Instead gives the program that must do the work of this one, for the hub that stands is of a newer build. For none it
// gives the standing file that it read, nil when there is none. A standing file that a crash left names no program.
func (r Real) Instead() (*Standing, string) {
	st, err := r.Standing()
	if err != nil {
		return nil, ""
	}
	if r.Meets(st.Build) != Newer || st.Build.Program == r.Path {
		return &st, ""
	}
	c, err := r.Dial(st.URL, st.Admin)
	if err != nil {
		return &st, ""
	}
	c.Close()
	return nil, st.Build.Program
}
