package land

import (
	"cmp"
	"fmt"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/vcs"
	"se/internal/state"
)

// pushOwn pushes the branch work, as it is, to the same name on the remote, once the merge of it with the branch that work
// lands in passes the checks of a landing. No other branch moves, neither here nor on the remote. In a project that se-flow
// manages work is the branch of a card, and no setting changes that.
func pushOwn(x sio.IO, schema state.Schema, work string, into state.Landing) cli.Answer {
	main, remote, flow := into.Branch, into.Remote, state.Flow(x.VCS)
	switch {
	case flow && !state.CardBranch(work):
		return cli.Refuse(errid.LandBranchCard, "you are on "+work+": se-flow manages this project, and it takes the work of a card from the branch work/<id>; only the merge of the flow writes "+main,
			state.ToCard+", then se push")
	case !flow && !into.Own(work):
		return cli.Refuse(errid.VcBranchDefault, "on "+work+": no work branch to push; "+into.Said(work), "git switch -c <name> takes the work to a branch of its own, then se push; or "+state.IntoMain+work+" pushes "+work+" itself")
	case remote == "" && flow:
		return cli.Refuse(errid.LandRemoteNone, "the project has no remote: the work is committed on this machine only", state.RemoteOffer)
	case remote == "":
		return cli.Refuse(errid.LandRemoteNone, "the project has no remote: the work is committed on this machine only", state.RemoteOffer+"; "+state.IntoMain+main+" merges it into "+main+" here")
	}
	unread := func(branch string, err error) cli.Answer {
		return cli.Refuse(errid.LandRemoteSilent, "cannot read "+branch+" of "+remote+" ("+vcs.Line(err)+")", "make it answer, then se push")
	}
	near, onMain, _, err := level(x.VCS, main, remote)
	if err != nil {
		return unread(main, err)
	}
	to := target{main: main, base: cmp.Or(onMain, near), into: main}
	if to.base == "" {
		return noTarget(x, into, "se push")
	}
	if onMain != "" {
		to.main = remote + "/" + main // main here may be behind it
	}
	theirs, _, no := to.leave(x.VCS, work) // no commit of its own: nothing to push
	if no != nil {
		return *no
	}
	head, err := x.VCS.Head("refs/heads/" + work)
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot read "+work+" ("+vcs.Line(err)+")", "se push again")
	}
	far, err := fetched(x.VCS, work, remote)
	if err != nil {
		return unread(work, err)
	}
	if far == head.ID {
		return cli.Result("nothing to push")
	}
	if far != "" {
		if in, err := holds(x.VCS, work, far); err != nil {
			return cli.Fail(errid.VcGit, "cannot read "+work+" ("+vcs.Line(err)+")", "se push again")
		} else if !in {
			return cli.Refuse(errid.LandApart, remote+"/"+work+" has commits that "+work+" lacks", "git merge "+remote+"/"+work+", then se push")
		}
	}
	return aside(x, work, to.base, func(untracked []string) cli.Answer {
		a, id := merged(x, schema, work, to, theirs, untracked)
		if a.Kind != cli.Done {
			return a
		}
		if no := (target{main: work, remote: remote, far: far, base: far, from: to.from}).publish(x, head.ID); no != nil {
			return *no
		}
		a.Result = fmt.Sprintf("pushed %.6s to %s", head.ID, work) + strings.TrimPrefix(a.Result, fmt.Sprintf("pushed %.6s to %s", id, to.main))
		return a
	})
}
