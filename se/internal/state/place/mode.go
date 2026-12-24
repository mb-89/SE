// Package place is what SE knows of the place where a command runs: whether it is a project of SE, its settings and its steps, who calls,
// and which push has the working tree. The parts of SE that only ask this need no more of the state.
package place

import (
	"cmp"
	"errors"
	"path"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/vcs/gitwords"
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

// InRepo says whether the call is in a Git repository.
func InRepo(g sio.VersionControl) bool {
	_, err := g.Branch()
	return !errors.Is(err, gitwords.ErrNoRepo)
}

// FlowTool is the tool of se-flow in a project: its setup commits the file, and the jobs on GitHub run it.
const FlowTool = wstate.FlowTool

// Flow says whether se-flow manages the project. Then the work of a card is on the branch work/<id>, and it goes into the
// default branch only by the merge of the flow, after the person's yes. The commit that is checked out has the tool, or the
// default branch has it, here or on the remote: a branch from before the flow lacks it. An error: Git did not say it of one of
// them, and no other has the tool.
func Flow(g sio.VersionControl) (is bool, err error) {
	var refs []string
	if main, remote, err := g.DefaultBranch(); err == nil {
		refs = append(refs, "refs/heads/"+main)
		if remote != "" {
			refs = append(refs, "refs/remotes/"+remote+"/"+main)
		}
	}
	for _, ref := range append(refs, "HEAD") {
		ps, no := g.Files(ref + ":" + FlowTool)
		if len(ps) > 0 && no == nil {
			return true, nil
		}
		if no != nil && !errors.Is(no, sio.ErrNotFound) && !gitwords.None(no) {
			err = cmp.Or(err, no)
		}
	}
	return false, err
}

// CardBranch says whether the branch is one that the flow takes a card's work from: work/<id>.
func CardBranch(branch string) bool { return strings.HasPrefix(branch, "work/") }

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

// LookLine is the commit trailer that records from where a project looks again at what rests on a changed text (chk-027):
// a commit, or Here for the commit that says it. Git keeps the first one, so a later one moves nothing.
const (
	LookLine = "SE-Looks-From"
	Here     = "this commit"
)

// IsHandoverFile says whether p is a handover file that must never be committed (HND1): docs/handover.md, or a
// file named HANDOVER.md or handover.md (any case) in any folder. SE's local note in .se/ is none: Git ignores it.
func IsHandoverFile(p string) bool {
	p = path.Clean(strings.ReplaceAll(p, "\\", "/"))
	return !strings.HasPrefix(p, ".se/") && strings.EqualFold(path.Base(p), "handover.md")
}
