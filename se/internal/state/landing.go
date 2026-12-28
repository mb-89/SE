package state

import (
	"cmp"
	"errors"

	sio "se/internal/io"
)

// LandingKey is the setting in se.yaml that names the branch that work lands in, where it is not the default branch: a
// project works on iteration/2 for a week, and main waits.
const LandingKey = "landing.branch"

// IntoMain is how a person or an agent asks for a landing: the branch is named, so no work lands by accident.
const IntoMain = "se push --into "

// Landing says where the work of the project goes.
type Landing struct {
	Branch  string // the branch that work lands in
	Default string // the default branch of the repository
	Remote  string // its remote; "" for none
}

// Target gives the branch that a landing of now goes to. It is the one place that decides it: se push and se push --into,
// what counts as new since the last push, se state and the guard all ask here. The first of these that names one holds:
//  1. asked, the word on the command line, or the landing that runs now (Into);
//  2. the setting landing.branch in se.yaml; a chat has no say in it;
//  3. the default branch.
//
// In a project that se-flow manages the merge of the flow writes the default branch, and the setting does not count. An
// issue of the flow that names a target of its own would be read here, before the setting.
func Target(x sio.IO, asked string) (Landing, error) {
	def, remote, err := x.VCS.DefaultBranch()
	if err != nil {
		return Landing{}, err
	}
	to := Landing{Branch: def, Default: def, Remote: remote}
	if g, ok := x.VCS.(interface{ Into() string }); ok {
		asked = cmp.Or(asked, g.Into())
	}
	if asked != "" {
		to.Branch = asked
		return to, nil
	}
	if x.Files == nil {
		return to, nil
	}
	v, _ := Read(x, Schema{LandingKey: ""}, "").Get(LandingKey)
	if set, _ := v.Value.(string); set != "" && set != def && !Flow(x.VCS) {
		to.Branch = set
	}
	return to, nil
}

// Own says whether work may stand on the branch b: it is neither the default branch nor the one that work lands in.
func (l Landing) Own(b string) bool { return b != l.Branch && b != l.Default }

// Said names the branch b for a person: what it is to the project.
func (l Landing) Said(b string) string {
	if b == l.Default {
		return b + " is the default branch"
	}
	return b + " is the branch that work lands in (" + LandingKey + ")"
}

// There says whether the repository has the branch b, here or as the remote was last read.
func (l Landing) There(g sio.VersionControl, b string) (bool, error) {
	_, err := g.Tip("refs/heads/" + b)
	if errors.Is(err, sio.ErrNotFound) && l.Remote != "" {
		_, err = g.Tip("refs/remotes/" + l.Remote + "/" + b)
	}
	if errors.Is(err, sio.ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}
