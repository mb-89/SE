// Package state is E2 Session and state.
package state

import (
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	wstate "se/internal/work/state"
)

// Mode is the project mode (C13): "SE" in a Git repository whose se.yaml marks an SE project (sio.MarkOf), else
// "foreign". A folder in no Git repository is foreign, se.yaml or not (C13 error 1).
func Mode(x sio.IO) string {
	if !sio.IsProject(x.Files) || !InRepo(x.VCS) {
		return "foreign"
	}
	return "SE"
}

// InRepo is that of the Work module (wstate.InRepo).
func InRepo(g sio.VersionControl) bool { return wstate.InRepo(g) }

// Theirs says whether the call stands in a repository with work in it that is no SE project: its own rules count there. An
// empty folder is a place for a new project.
func Theirs(x sio.IO) bool { return Mode(x) != "SE" && InRepo(x.VCS) && !empty(x.Files) }

// FlowTool is the tool of se-flow in a project: its setup commits the file, and the jobs on GitHub run it.
const FlowTool = wstate.FlowTool

// Flow is that of the Work module (wstate.Flow).
func Flow(g sio.VersionControl) bool { return wstate.Flow(g) }

// CardBranch is that of the Work module (wstate.CardBranch).
func CardBranch(branch string) bool { return wstate.CardBranch(branch) }

// The next steps in a project that se-flow manages.
const (
	ToCard = "put the work on the branch of its card (git switch -c work/<id>)"
	HandIn = "hand the card in with the flow's push: the tool mcp__flow__push, or node " + FlowTool + " push <card> <file>"
)

// NewRemedy is the se new that makes the place of a call outside an SE project one (CR-9 K1 to K3): in a
// repository se new with no name adds SE's missing files to it; with no repository se new <name> makes a new one.
func NewRemedy(g sio.VersionControl) string {
	if InRepo(g) {
		return "se new makes this repository an SE project"
	}
	return "se new <name> starts an SE project"
}

// Foreign is the refusal of an SE writer outside an SE project: "foreign project: <cause>", and as the remedy what
// to do instead ("" for nothing) and the se new that makes the place an SE project.
func Foreign(x sio.IO, cause, instead string) cli.Answer {
	remedy := NewRemedy(x.VCS)
	if instead != "" {
		remedy = instead + "; " + remedy
	}
	return cli.Refuse(errid.StateForeign, "foreign project: "+cause, remedy)
}
