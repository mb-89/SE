package state

import (
	"errors"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/io/vcs"
)

// InRepo says whether the call is in a Git repository.
func InRepo(g sio.VersionControl) bool {
	_, err := g.Branch()
	return !errors.Is(err, vcs.ErrNoRepo)
}

// Flow says whether se-flow manages the project. Then the work of a card is on the branch work/<id>, and it goes into the
// default branch only by the merge of the flow, after the person's yes. The commit that is checked out has the tool, or the
// default branch has it, here or on the remote: a branch from before the flow lacks it.
func Flow(g sio.VersionControl) bool {
	var refs []string
	if main, remote, err := g.DefaultBranch(); err == nil {
		refs = append(refs, "refs/heads/"+main, "refs/remotes/"+remote+"/"+main)
	}
	return slices.ContainsFunc(append(refs, "HEAD"), func(ref string) bool {
		ps, err := g.Files(ref + ":" + FlowTool)
		return err == nil && len(ps) > 0
	})
}

// CardBranch says whether the branch is one that the flow takes a card's work from: work/<id>.
func CardBranch(branch string) bool { return strings.HasPrefix(branch, "work/") }
