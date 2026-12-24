package worktree

import (
	"cmp"
	"errors"
	"strings"

	"se/internal/checks/store"
	sio "se/internal/io"
	"se/internal/state"
)

// FitsTrailer is the commit trailer of a node that still fits a changed text: "<node> <what it rests on> <hash of the
// text>". The message of the commit gives the reason.
const FitsTrailer = "SE-Fits"

// LastPush gives the commit up to which everything is settled: the newest commit of the work that the dev branch has, at
// the remote or, without one, here. On the dev branch itself with no remote it is the last merge of se push, else the commit
// of se new. Where the project was no SE project there, it is the commit from which SE looks (looksFrom). "" with no commit. A
// remote with no dev branch yet got no push: the dev branch here counts then, and not the merge that se push is about to send. doubt says
// why the commit can be too new: Git did not answer on the way, or does not have the common commit.
func LastPush(x sio.IO) (id string, doubt, err error) {
	g := x.VCS
	head, err := g.Tip("HEAD")
	if errors.Is(err, sio.ErrNotFound) {
		return "", nil, nil
	}
	if err != nil {
		return "", nil, err
	}
	branch, noBranch := g.Branch()
	main, remote, noMain := g.DefaultBranch()
	doubt = noMain
	var devs []string
	if noMain == nil && remote != "" {
		devs = append(devs, "refs/remotes/"+remote+"/"+main)
	}
	if noMain == nil && branch != main {
		devs = append(devs, "refs/heads/"+main)
	}
	for _, dev := range devs {
		far, err := g.Tip(dev)
		if err != nil {
			if !errors.Is(err, sio.ErrNotFound) {
				doubt = cmp.Or(doubt, err)
			}
			continue
		}
		if noBranch != nil && far == head && dev == "refs/heads/"+main {
			doubt = noBranch // no branch is checked out, as while se push checks its merge, or this is the dev branch and Git did not say so
		}
		base, err := g.Meet(far, head)
		if errors.Is(err, sio.ErrNotFound) { // a shallow clone without it: the oldest commit of the work that it has
			_, from, no := g.Trailed(dev+"..HEAD", FitsTrailer)
			if no != nil || len(from) == 0 {
				return head, err, no
			}
			return from[0], err, nil
		}
		if err != nil || base == head { // the dev branch has it all
			return base, doubt, err
		}
		is, err := had(g, base)
		if err != nil || is {
			return base, doubt, err
		}
		id, err := looksFrom(x, base+"..HEAD", head)
		return id, doubt, err
	}
	if cs, err := sio.WithTrailer(g, "HEAD", "SE-Push-Dev", 1); err != nil || len(cs) > 0 {
		if err != nil {
			return "", nil, err
		}
		return cs[0].ID, doubt, nil
	}
	id, err = looksFrom(x, "HEAD", head)
	return id, doubt, err
}

// LineFile keeps on this machine the commit at which SE first looked, for a project that SE did not make and that no push settled.
const LineFile = ".se/results/looks-from.txt"

// looksFrom gives the commit from which a project looks that was no SE project before: the first one of ref that says so, as
// that of se new does, else the one at which SE first looked here. What changed before it opens nothing, and nobody moves it with
// a later commit. A commit that Git has no more, as after a rebase, counts as not said: SE looks from now on.
func looksFrom(x sio.IO, ref, head string) (string, error) {
	cs, err := sio.WithTrailer(x.VCS, ref, state.LookLine, 0)
	if err != nil {
		return "", err
	}
	var said []string
	if len(cs) > 0 {
		first := cs[len(cs)-1]
		if v := first.Trailers.Get(state.LookLine); v != state.Here {
			said = append(said, v)
		} else {
			return first.ID, nil
		}
	}
	b, err := x.Files.Read(LineFile)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return "", err
	}
	said = append(said, strings.TrimSpace(string(b)))
	for _, v := range said {
		id, err := x.VCS.Tip(v)
		if v != "" && !errors.Is(err, sio.ErrNotFound) {
			return id, err
		}
	}
	return head, x.Files.Write(LineFile, []byte(head+"\n"), store.Owner)
}

// had says whether the project was an SE project at the commit.
func had(g sio.VersionControl, rev string) (bool, error) {
	b, err := g.Show(rev, sio.ProjectFile)
	if errors.Is(err, sio.ErrNotFound) {
		return false, nil
	}
	return err == nil && sio.MarkOf(b) != sio.Foreign, err
}
