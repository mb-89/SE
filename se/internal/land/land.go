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

const (
	Main   = "main"   // the default branch
	Remote = "origin" // the remote a landing pushes to, when the repository has it
)

// Land is `se land` (C18). It refuses a tracked change that is not committed, staged or not. It merges the work
// branch into main in a temporary tree (main's commit, no branch checked out), with the landing number and the chat
// settings in force as trailers. It checks the merged tree as committed (E6), runs its affected tests (E7) and
// refuses on an open error or critical finding. Untracked files take no part. Only then it moves main to that merge
// commit, checks main out and pushes it. A refusal leaves main as it was and the work branch checked out.
func Land(x sio.IO, args []string) cli.Answer {
	if len(args) > 0 {
		return cli.Stub
	}
	if state.Mode(x.Files) != "SE" {
		return cli.Refuse("foreign project: SE does not land here", "land with git; se new <name> starts an SE project")
	}
	work, err := x.Git.Branch()
	switch {
	case err != nil:
		return cli.Refuse(err.Error(), "check out the work branch, then se land")
	case work == Main:
		return cli.Refuse("on "+Main+": no work branch to land", "se land on the work branch")
	}
	untracked, dirty, err := local(x.Git)
	switch {
	case err != nil:
		return cli.Fail("cannot list the local changes ("+git.Line(err)+")", "se land again")
	case len(dirty) > 0:
		return cli.Refuse("changes not committed: "+brief(dirty),
			"commit them with se checkpoint --step <id>, or undo them, then se land")
	}
	onMain, err := x.Git.Log(Main)
	if err != nil {
		return cli.Fail("cannot read "+Main+" ("+err.Error()+")", "se land again")
	}
	head, err := x.Git.Log("HEAD")
	if err != nil {
		return cli.Fail("cannot read "+work+" ("+err.Error()+")", "se land again")
	}
	if slices.ContainsFunc(onMain, func(c sio.Commit) bool { return c.ID == head[0].ID }) {
		return cli.Refuse("nothing to land: "+work+" has no commit that "+Main+" lacks", "commit the work with se checkpoint, then se land")
	}
	trailers := map[string]string{"SE-Landing": strconv.Itoa(number(onMain))}
	chat, err := state.ChatSettings(x, x.Env["SE_CHAT_ID"])
	switch {
	case errors.Is(err, api.ErrNotImplemented):
		return cli.Stub // a chat file changed outside se config: its critical finding
	case err != nil:
		return cli.Refuse("cannot read the chat settings ("+err.Error()+")", "se config show")
	case len(chat) > 0:
		trailers["SE-Chat-Setting"] = strings.Join(chat, ", ")
	}
	if err := x.Git.Checkout(onMain[0].ID); err != nil {
		return cli.Refuse("cannot check out "+Main+" ("+git.Line(err)+")",
			"move the untracked files that "+Main+" also holds out of the way, then se land")
	}
	a, id := gate(x, work, onMain[0].ID, trailers, untracked)
	if a.Kind != cli.Done {
		if err := x.Git.Checkout(work); err != nil {
			return cli.Fail("cannot check out "+work+" again ("+git.Line(err)+")", "git checkout "+work)
		}
		return a
	}
	if err := x.Git.FastForward(Main, id); err != nil {
		_ = x.Git.Checkout(work)
		return cli.Fail("cannot move "+Main+" ("+git.Line(err)+")", "se land again")
	}
	if err := x.Git.Checkout(Main); err != nil {
		return cli.Fail("cannot check out "+Main+" ("+git.Line(err)+")", "git checkout "+Main)
	}
	remotes, err := x.Git.Remotes()
	if err == nil && slices.Contains(remotes, Remote) {
		err = x.Git.Push(Remote, Main)
	}
	if err != nil {
		return cli.Refuse(fmt.Sprintf("landed %.6s on %s here, but the push to %s failed: %s", id, Main, Remote, git.Line(err)),
			"fix what the remote names, then push "+Main+" to "+Remote)
	}
	return a
}

// gate merges work into HEAD (main's commit, base) with the trailers, then checks the merged tree and runs its
// affected tests. With no tracked change in the working tree, the files the merge commit changes are the changed
// files but the untracked ones. It answers the landing's answer and the merge commit.
func gate(x sio.IO, work, base string, trailers map[string]string, untracked []string) (cli.Answer, string) {
	id, conflicts, err := x.Git.Merge(work, "land "+work, trailers)
	switch {
	case err != nil:
		return cli.Fail("cannot merge "+work+" ("+git.Line(err)+")", "se land again"), ""
	case len(conflicts) > 0:
		return cli.Refuse("merge conflict with "+Main+" in "+strings.Join(conflicts, ", "),
			"merge "+Main+" into "+work+", solve the conflicts, commit, then se land"), ""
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
		id, Main, len(tests), len(tests)))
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
		if v, err := strconv.Atoi(c.Trailers["SE-Landing"]); err == nil && v > n {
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
