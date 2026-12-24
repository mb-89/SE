package land

import (
	"cmp"
	"fmt"
	"strings"

	"se/internal/checks/itemlist"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/programs/quote"
	"se/internal/state"
)

// pushCard is se push in a project that se-flow manages. It checks the merge of the card's branch with the remote's
// default branch as a push to dev does, and then pushes the card's branch as it is. No default branch moves, neither here
// nor on the remote: only the merge of the flow writes it, after the person's yes. No setting changes that.
func (l Land) pushCard(end ender, x sio.IO, schema state.Schema, work, main, remote, file, bump string) cli.Answer {
	end.when(!state.CardBranch(work), cli.Refuse(errid.LandBranchCard, "you are on "+work+": se-flow manages this project, and it takes the work of a card from the branch work/<id>; only the merge of the flow writes "+main,
		state.ToCard+", then se push"))
	end.when(remote == "", noRemote())
	near, onMain, _, err := level(x.VCS, main, remote)
	end.silent(err, main, remote, "se push")
	to := target{main: main, base: cmp.Or(onMain, near), version: file, blessed: true}
	if onMain != "" {
		to.main = remote + "/" + main // main here may be behind it
	}
	number := raise(end, x, file, work, to.base, bump)
	end.when(to.leave(end, x.VCS, work), to.nothing(work))
	head, err := x.VCS.Head("refs/heads/" + work)
	end.git(err, "read "+work, "se push")
	far, err := fetched(x.VCS, work, remote)
	end.silent(err, work, remote, "se push")
	if far == head.ID {
		return cli.Result("nothing to push")
	}
	if far != "" {
		in, err := holds(x.VCS, work, far)
		end.git(err, "read "+work, "se push")
		end.when(!in, cli.Refuse(errid.LandApart, remote+"/"+work+" has commits that "+work+" lacks", "git merge "+quote.Word(remote+"/"+work)+", then se push"))
	}
	moves, err := itemlist.BacklogMoves(x, to.from, work)
	end.git(err, "read what "+work+" does to the backlog", "se push")
	return aside(x, number, work, to.main, to.base, func(end ender, untracked []string) cli.Answer {
		a, id := l.merged(end, x, schema, work, to, untracked)
		target{main: work, remote: remote, far: far, base: far, from: to.from}.publish(end, x, head.ID)
		a.Result = fmt.Sprintf("pushed %.6s to %s", head.ID, work) + strings.TrimPrefix(a.Result, fmt.Sprintf("pushed %.6s to %s", id, to.main))
		if len(moves) > 0 { // the person sees it before the hand-in, also when the issue is about something else (F53.a)
			a.Result += "\nthe backlog changes: " + strings.Join(moves, "; ") + "; say so in the hand-in, and ask the person there"
		}
		return a
	})
}
