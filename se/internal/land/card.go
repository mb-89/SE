package land

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/vcs"
	"se/internal/settings"
	"se/internal/state"
)

// closedBranches gives the branches that nobody pushes by hand in a project that se-flow manages, beside the default branch:
// the release branch, as this branch has the setting and as the default branch has it, here and on the remote, for a branch
// can be older than the setting; and main and master, for Git may only guess the default branch.
func closedBranches(x sio.IO, schema state.Schema, into state.Landing) ([]string, error) {
	out := []string{"main", "master"}
	v, err := state.Read(x, schema, "").Get(releaseBranch)
	if _, known := schema[releaseBranch]; known && err != nil {
		return nil, err
	}
	add := func(v any) {
		if name, _ := v.(string); name != "" {
			out = append(out, name)
		}
	}
	add(v.Value)
	for _, ref := range []string{"refs/heads/" + into.Default, "refs/remotes/" + into.Remote + "/" + into.Default} {
		b, err := x.VCS.Show(ref, settings.ProjectFile)
		if err != nil {
			continue // no such branch, or a project without settings
		}
		set, _ := settings.ParseProject(b)
		add(set[releaseBranch].Value)
	}
	return out, nil
}

// several gives the names of the remotes of the project, "" for none.
func several(x sio.IO) string {
	rs, _ := x.VCS.Remotes()
	var out []string
	for _, r := range rs {
		out = append(out, r.Name)
	}
	return strings.Join(out, ", ")
}

// withoutRemote is what a person can do with work that has no remote to go to.
func withoutRemote(work string, into state.Landing) string {
	if !into.Own(work) {
		return state.RemoteOffer
	}
	return state.RemoteOffer + "; " + state.IntoMain + into.Branch + " merges it into " + into.Branch + " here"
}

// pushOwn pushes the branch work, as it is, to the same name on the remote, once the merge of it with the branch that work
// lands in passes the checks of a landing. No other branch moves, neither here nor on the remote. In a project that se-flow
// manages the merge of the flow alone writes the default branch, and se release the release branch. Any other branch goes, as
// provisional work and an iteration have branches of their own; the answer says when no card names it.
func pushOwn(x sio.IO, schema state.Schema, work string, into state.Landing) cli.Answer {
	main, remote, flow := into.Branch, into.Remote, state.Flow(x.VCS)
	card := flow && state.CardBranch(work)
	var closed []string
	if flow {
		var err error
		if closed, err = closedBranches(x, schema, into); err != nil {
			return cli.Refuse(errid.SettingsFileUnreadable, "cannot tell which branch is the release branch ("+err.Error()+")", "repair what the cause names, then se push")
		}
	}
	switch {
	case flow && (!into.Own(work) || slices.Contains(closed, work)):
		return cli.Refuse(errid.LandBranchCard, "you are on "+work+": se-flow manages this project; only the merge of the flow writes "+main+", and the release branch moves only by se release",
			state.ToCard+" or on another branch of its own, then se push")
	case remote != "" && !into.Own(work):
		return cli.Refuse(errid.VcBranchDefault, "on "+work+": no work branch to push; "+into.Said(work), "git switch -c <name> takes the work to a branch of its own, then se push; or "+state.IntoMain+work+" pushes "+work+" itself")
	case remote == "" && several(x) != "":
		return cli.Refuse(errid.LandRemoteNone, "the project has the remotes "+several(x)+", and neither "+work+" nor "+into.Default+" follows one", "git config branch."+into.Default+".remote <name> names the one that counts, then se push")
	case remote == "" && flow:
		return cli.Refuse(errid.LandRemoteNone, "the project has no remote: the work is committed on this machine only", state.RemoteOffer)
	case remote == "":
		return cli.Refuse(errid.LandRemoteNone, "the project has no remote: the work is committed on this machine only", withoutRemote(work, into))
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
		return noTarget(x, into, main != into.Default, "se push")
	}
	if onMain != "" {
		to.main = remote + "/" + main // main here may be behind it
	}
	theirs, none, no := to.leave(x.VCS, work)
	if no != nil && !(none && !card) {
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
	if none && far == "" { // main has it all, and the remote knows no such branch
		return *no
	}
	if far != "" {
		if in, err := holds(x.VCS, heads(work), far); err != nil {
			return cli.Fail(errid.VcGit, "cannot read "+work+" ("+vcs.Line(err)+")", "se push again")
		} else if !in {
			return cli.Refuse(errid.LandApart, remote+"/"+work+" has commits that "+work+" lacks", "git merge "+remote+"/"+work+", then se push")
		}
	}
	own := target{main: work, remote: remote, far: far, base: far, from: to.from}
	if none { // the work landed, checked: the own branch on the remote follows
		if no := own.publish(x, head.ID); no != nil {
			return *no
		}
		return cli.Result(fmt.Sprintf("pushed %.6s to %s: %s has it already", head.ID, work, to.main))
	}
	return aside(x, work, to.base, func(untracked []string) cli.Answer {
		a, id := merged(x, schema, work, to, theirs, untracked)
		if a.Kind != cli.Done {
			return a
		}
		if no := own.publish(x, head.ID); no != nil {
			return *no
		}
		a.Result = fmt.Sprintf("pushed %.6s to %s", head.ID, work) + strings.TrimPrefix(a.Result, fmt.Sprintf("pushed %.6s to %s", id, to.main))
		return a
	})
}
