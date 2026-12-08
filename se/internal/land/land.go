// Package land is E8 Land and release.
package land

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"se/internal/api"
	"se/internal/checks"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/git"
	"se/internal/state"
	"se/internal/testsel"
)

// Land is `se land` (C18). It refuses a tracked change that is not committed, staged or not. It merges the work
// branch into the default branch (C37 default_branch) in a temporary tree (its commit, no branch checked out), with
// the landing number and one trailer per chat setting in force. It checks the merged tree as committed (E6), runs
// its affected tests (E7) and refuses on an open error or critical finding. Untracked files take no part. Only then
// it moves the default branch to that merge commit and checks it out. A refusal leaves the default branch as it was
// and the work branch checked out. Then it pushes to the default branch's remote: a push that fails is a warning,
// the landing stands; with no remote the landing stays local and says so.
func Land(x sio.IO, args []string) cli.Answer {
	if len(args) > 0 {
		return cli.Stub
	}
	if state.Mode(x.Files) != "SE" {
		return cli.Refuse("foreign project: SE does not land here", "land with git; se new <name> starts an SE project")
	}
	work, err := x.Git.Branch()
	if err != nil {
		return cli.Refuse(git.Line(err), "check out the work branch, then se land")
	}
	main, remote, err := x.Git.DefaultBranch()
	switch {
	case err != nil:
		return cli.Refuse(git.Line(err), "name it with git config init.defaultBranch <branch>, then se land")
	case work == main:
		return cli.Refuse("on "+main+": no work branch to land", "se land on the work branch")
	}
	untracked, dirty, err := local(x.Git)
	switch {
	case err != nil:
		return cli.Fail("cannot list the local changes ("+git.Line(err)+")", "se land again")
	case len(dirty) == 1:
		return cli.Refuse("1 file has uncommitted changes ("+dirty[0]+")", "se checkpoint --step <id>, or stash it, then se land")
	case len(dirty) > 1:
		return cli.Refuse(fmt.Sprintf("%d files have uncommitted changes (%s)", len(dirty), brief(dirty)),
			"se checkpoint --step <id>, or stash them, then se land")
	}
	onMain, err := x.Git.Log(main)
	if err != nil {
		return cli.Fail("cannot read "+main+" ("+git.Line(err)+")", "se land again")
	}
	head, err := x.Git.Log("HEAD")
	if err != nil {
		return cli.Fail("cannot read "+work+" ("+git.Line(err)+")", "se land again")
	}
	if slices.ContainsFunc(onMain, func(c sio.Commit) bool { return c.ID == head[0].ID }) {
		return cli.Refuse("nothing to land: "+work+" has no commit that "+main+" lacks", "commit the work with se checkpoint, then se land")
	}
	trailers := sio.Trailers{{Key: "SE-Landing", Value: strconv.Itoa(number(onMain))}}
	chat, err := state.ChatSettings(x, x.Harness.Caller(x.Env).Chat)
	switch {
	case errors.Is(err, api.ErrNotImplemented):
		return cli.Stub // a chat file changed outside se config: its critical finding
	case err != nil:
		return cli.Refuse("cannot read the chat settings ("+err.Error()+")", "se config show")
	}
	for _, c := range chat {
		trailers = append(trailers, sio.Trailer{Key: "SE-Chat-Setting", Value: c})
	}
	if err := x.Git.Checkout(onMain[0].ID); err != nil {
		return cli.Refuse("cannot check out "+main+" ("+git.Line(err)+")",
			"move the untracked files that "+main+" also holds out of the way, then se land")
	}
	a, id := gate(x, work, main, onMain[0].ID, trailers, untracked)
	if a.Kind != cli.Done {
		if err := x.Git.Checkout(work); err != nil {
			return cli.Fail("cannot check out "+work+" again ("+git.Line(err)+")", "git checkout "+work)
		}
		return a
	}
	if err := x.Git.FastForward(main, id); err != nil {
		_ = x.Git.Checkout(work)
		return cli.Fail("cannot move "+main+" ("+git.Line(err)+")", "se land again")
	}
	if err := x.Git.Checkout(main); err != nil {
		return cli.Fail("cannot check out "+main+" ("+git.Line(err)+")", "git checkout "+main)
	}
	if remote == "" {
		a.Result += "; no remote: the landing stays local"
	} else if err := x.Git.Push(remote, main); err != nil {
		a = a.Warn(fmt.Sprintf("landed %.6s on %s; not pushed: %s", id, main, git.Line(err)),
			"fix what the remote names, then git push "+remote+" "+main)
	}
	return a
}

// gate merges work into HEAD (main's commit, base) with the trailers, then checks the merged tree and runs its
// affected tests. With no tracked change in the working tree, the files the merge commit changes are the changed
// files but the untracked ones. It answers the landing's answer and the merge commit.
func gate(x sio.IO, work, main, base string, trailers sio.Trailers, untracked []string) (cli.Answer, string) {
	id, conflicts, err := x.Git.Merge(work, "land "+work, trailers)
	switch {
	case err != nil:
		return cli.Fail("cannot merge "+work+" ("+git.Line(err)+")", "se land again"), ""
	case len(conflicts) > 0:
		return cli.Refuse("merge conflict with "+main+" in "+strings.Join(conflicts, ", "),
			"merge "+main+" into "+work+", solve the conflicts, commit, then se land"), ""
	}
	changed, err := x.Git.Changed(base)
	if err != nil {
		return cli.Fail("cannot list the changed files ("+git.Line(err)+")", "se land again"), ""
	}
	changed = slices.DeleteFunc(changed, func(p string) bool { return slices.Contains(untracked, p) })
	found, err := checks.Blocking(x, changed)
	switch {
	case err != nil:
		return cli.Fail("cannot check the merged tree ("+err.Error()+")", "se land again"), ""
	case len(found) > 0:
		return cli.Refuse(refusal(found)), ""
	}
	tests, err := testsel.For(changed)
	if err != nil {
		return cli.Stub, "" // running the selected tests
	}
	a := cli.Result(fmt.Sprintf("landed %.6s on %s: checks 0 error, tests %d/%d (selected), no error finding",
		id, main, len(tests), len(tests)))
	return testsel.Warn(a, changed), id
}

// local answers the untracked files and the tracked files with a change that is not committed.
func local(g sio.Git) (untracked, dirty []string, err error) {
	if untracked, err = g.Untracked(); err != nil {
		return nil, nil, err
	}
	changed, err := g.Changed("HEAD")
	return untracked, slices.DeleteFunc(changed, func(p string) bool { return slices.Contains(untracked, p) }), err
}

// brief names the first three paths and counts the rest, for one line.
func brief(paths []string) string {
	if len(paths) <= 3 {
		return strings.Join(paths, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(paths[:3], ", "), len(paths)-3)
}

// number is the number of the next landing: one more than the last `SE-Landing:` trailer on main (E9 counts them).
func number(onMain []sio.Commit) int {
	n := 0
	for _, c := range onMain {
		if v, err := strconv.Atoi(c.Trailers.Get("SE-Landing")); err == nil && v > n {
			n = v
		}
	}
	return n + 1
}

// refusal gives the cause and the remedy of a landing refused for open findings (F26): per severity the count and
// where they are, then each remedy once.
func refusal(found []checks.Finding) (cause, remedy string) {
	var parts, remedies []string
	for _, sev := range []string{"critical", "error"} {
		var where []string
		for _, f := range found {
			if f.Severity != sev {
				continue
			}
			at := f.Path
			if f.Line > 0 {
				at += ":" + strconv.Itoa(f.Line)
			}
			where = append(where, f.Rule+" in "+at)
			if !slices.Contains(remedies, f.Remedy) {
				remedies = append(remedies, f.Remedy)
			}
		}
		if len(where) == 1 {
			parts = append(parts, "1 "+sev+" finding ("+where[0]+")")
		} else if len(where) > 1 {
			parts = append(parts, fmt.Sprintf("%d %s findings (%s)", len(where), sev, strings.Join(where, ", ")))
		}
	}
	return strings.Join(parts, ", "), strings.Join(remedies, "; ")
}
