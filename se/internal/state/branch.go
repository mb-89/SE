package state

import (
	"errors"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/io/vcs"
)

// NameDefault is the first half of the remedy where no default branch is known. Git's setting counts for a branch that is
// here.
const NameDefault = "name a branch that is here with git config init.defaultBranch <branch> (git fetch origin <branch>:<branch> brings one)"

// OnDefault gives the cause of the refusal of an E2 commit that is not on a work branch (C02 error 4): only E8
// writes the default branch, or the merge of the flow in a project that se-flow manages. A commit with no branch checked out, or with no default branch known, is refused as
// well, as se push refuses it. The one exception is the first commit of a new project, in a repository with no
// commits; with no repository the commit answers.
// The fix is the first half of the remedy.
func OnDefault(g sio.VersionControl) (cause, fix string, ok bool) {
	const work = "switch to a work branch (git checkout -b <name>)"
	if _, err := g.Head("HEAD"); err != nil {
		return "", "", false // no commit yet, or no repository
	}
	cur, err := g.Branch()
	if err != nil {
		return "no branch is checked out (" + vcs.Line(err) + ")", work, true
	}
	def, remote, err := g.DefaultBranch()
	switch {
	case err != nil:
		return vcs.Line(err), NameDefault, true
	case remote == "" && cur == def:
		return "", "", false // no remote: nobody else works on it, so the default branch is the work branch
	case cur == def:
		by, to := "se push", work
		if Flow(g) {
			by, to = "the merge of the flow", ToCard
		}
		return def + " is the default branch; only " + by + " writes it", to, true
	}
	return "", "", false
}

// Changes gives the changed files since HEAD, every file before the first commit. Git names a repository inside this one, or
// a linked working tree, by its folder: it is no file of this project.
func Changes(g sio.VersionControl) ([]string, error) {
	read := func() ([]string, error) { return g.Changed("HEAD") }
	if _, err := g.Head("HEAD"); errors.Is(err, sio.ErrNotFound) {
		read = g.Untracked
	}
	ps, err := read()
	return slices.DeleteFunc(ps, func(p string) bool { return strings.HasSuffix(p, "/") }), err
}

// LookLine is the commit trailer that records from where a project looks again at what rests on a changed text (chk-027):
// a commit, or Here for the commit that says it. Git keeps the first one, so a later one moves nothing.
const (
	LookLine = "SE-Looks-From"
	Here     = "this commit"
)
