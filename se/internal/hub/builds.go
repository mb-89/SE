package hub

// A hub answers the programs of its own build only: the answer of another build can be wrong, as its rules are others. The
// hub of a runtime folder belongs to one program file, and it leaves its place only for a new file at that same path
// (program.go). The standing file names the build of the hub, so a client compares it before its first ask. A client of a
// newer build asks for the place, and the ask names no program: the hub looks at its own path.

import (
	"encoding/json"
	"errors"
	"strconv"

	"se/internal/errid"
	"se/internal/msg"
)

// Build is one build of SE.
type Build struct {
	Stamp string `json:"stamp"` // of its program file (programs.StampOf)
	// ID is of what the file holds, so two installs of one build are one; "" when nobody asked for it.
	ID string `json:"id,omitempty"`
}

// same says whether two programs are of one build.
func (b Build) same(o Build) bool { return b.Stamp == o.Stamp || b.ID != "" && b.ID == o.ID }

// Mine gives the build of this program, with no ID.
func (d Doors) Mine() Build { return Build{Stamp: d.Runs} }

// known is Mine with the ID, which the first ask reads from the program.
func (d Doors) known() Build {
	b := d.Mine()
	if b.Stamp != "" && d.ID != nil {
		b.ID = d.ID()
	}
	return b
}

// Ours says whether a hub of the build o answers this program. The ID counts only when the stamps differ. A hub that names
// no build is of an SE from before this rule: it answers only where nobody may end it (Stops).
func (d Doors) Ours(o Build) bool {
	return d.Runs == "" || d.Runs == o.Stamp || o.ID != "" && d.known().same(o) || o.Stamp == "" && d.Stops == nil
}

// Stop ends the hub with the process pid, of an SE from before this rule. false: it cannot.
func (d Doors) Stop(pid int) bool { return d.Stops != nil && d.Stops(pid) }

// placeSubject is the request, in the admin account, of a program that is of another build than the hub.
const placeSubject = "hub.place"

// errOld: the hub is of an SE that does not know the ask.
var errOld = errors.New("the hub does not know how to make place")

// askPlace asks the hub at admin to leave its place to the new file at its path, which mine must be. errOld: the hub does
// not know the ask. nil: it leaves, or it tries the new file.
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

// otherBuild is the refusal of a program that is not the new file at the path of the hub.
func otherBuild() *msg.Refusal {
	return refused(errid.HubBuildOther, "the hub is of another build of SE than this program",
		"a hub answers the programs of its own build only, and leaves only for a new file at its own path",
		"run the command again; if it is refused again, run RUNME setup install, or give this program a "+DirEnv+" of its own")
}

// stays is the refusal when the hub of another build does not leave its place.
func stays(st Standing) *msg.Refusal {
	return refused(errid.HubBuildOther, "the hub with the process "+strconv.Itoa(st.Pid)+" is of another build of SE and does not leave its place",
		"the hub leaves its place when the hub of the new build starts",
		"run the command again; if it is refused again, stop that process and run RUNME setup install")
}
