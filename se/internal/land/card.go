package land

import (
	"cmp"
	"fmt"
	"strings"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/vcs/gitwords"
	"se/internal/state"
	"se/internal/state/session"
)

// pushCard is se push in a project that se-flow manages. It checks the merge of the card's branch with the remote's
// default branch as a push to dev does, and then pushes the card's branch as it is. No default branch moves, neither here
// nor on the remote: only the merge of the flow writes it, after the person's yes. No setting changes that.
func pushCard(x sio.IO, schema state.Schema, work, main, remote, bump string) cli.Answer {
	switch {
	case !state.CardBranch(work):
		return cli.Refuse(errid.LandBranchCard, "you are on "+work+": se-flow manages this project, and it takes the work of a card from the branch work/<id>; only the merge of the flow writes "+main,
			state.ToCard+", then se push")

	case remote == "":
		return cli.Refuse(errid.LandRemoteNone, "the project has no remote: the work is committed on this machine only", session.RemoteOffer)
	}
	unread := func(branch string, err error) cli.Answer {
		return cli.Refuse(errid.LandRemoteSilent, "cannot read "+branch+" of "+remote+" ("+gitwords.Line(err)+")", "make it answer, then se push")
	}
	near, onMain, _, err := level(x.VCS, main, remote)
	if err != nil {
		return unread(main, err)
	}
	file, err := versionFile(x, schema)
	if err != nil {
		return *noSettings(err, strings.TrimSuffix("se push --bump "+bump, " --bump "))
	}
	to := target{main: main, base: cmp.Or(onMain, near), version: file, blessed: true}
	if onMain != "" {
		to.main = remote + "/" + main // main here may be behind it
	}
	number, no := raise(x, file, work, to.base, bump)
	if no != nil {
		return *no
	}
	if _, no := to.leave(x.VCS, work); no != nil {
		return *no
	}
	head, err := x.VCS.Head("refs/heads/" + work)
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot read "+work+" ("+gitwords.Line(err)+")", "se push again")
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
			return cli.Fail(errid.VcGit, "cannot read "+work+" ("+gitwords.Line(err)+")", "se push again")
		} else if !in {
			return cli.Refuse(errid.LandApart, remote+"/"+work+" has commits that "+work+" lacks", "git merge "+remote+"/"+work+", then se push")
		}
	}
	moves, err := checks.BacklogMoves(x, to.from, work)
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot read what "+work+" does to the backlog ("+gitwords.Line(err)+")", "se push again")
	}
	return saysVersion(number, aside(x, work, to.main, to.base, func(untracked []string) cli.Answer {
		a, id := merged(x, schema, work, to, untracked)
		if a.Kind != cli.Done {
			return a
		}
		if no := (target{main: work, remote: remote, far: far, base: far, from: to.from}).publish(x, head.ID); no != nil {
			return *no
		}
		a.Result = fmt.Sprintf("pushed %.6s to %s", head.ID, work) + strings.TrimPrefix(a.Result, fmt.Sprintf("pushed %.6s to %s", id, to.main))
		if len(moves) > 0 { // the person sees it before the hand-in, also when the issue is about something else (F53.a)
			a.Result += "\nthe backlog changes: " + strings.Join(moves, "; ") + "; say so in the hand-in, and ask the person there"
		}
		return a
	}))
}
