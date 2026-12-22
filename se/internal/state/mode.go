// Package state is E2 Session and state.
package state

import (
	"errors"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/vcs"
)

// Mode is the project mode (C13): "SE" in a Git repository with the marker file se.yaml in its root (DEC-U13), else
// "foreign". A folder in no Git repository is foreign, se.yaml or not (C13 error 1). A marker that cannot be read now, as
// when another program holds it, is a marker: the rules of the project stay, and the command that needs the file says why.
func Mode(x sio.IO) string {
	if _, err := x.Files.Read(projectFile); errors.Is(err, sio.ErrNotFound) || !InRepo(x.VCS) {
		return "foreign"
	}
	return "SE"
}

// InRepo says whether the call is in a Git repository.
func InRepo(g sio.VersionControl) bool {
	_, err := g.Branch()
	return !errors.Is(err, vcs.ErrNoRepo)
}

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
	return cli.Refuse("foreign project: "+cause, remedy)
}
