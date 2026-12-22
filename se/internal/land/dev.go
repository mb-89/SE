// Package land is E8 Push and release.
package land

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"se/internal/checks"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/vcs"
	"se/internal/state"
	"se/internal/testsel"
)

// Push is `se push dev` (C18) and `se push release` (C32).
func Push(x sio.IO, schema state.Schema, args []string, t cli.Term) cli.Answer {
	switch {
	case len(args) == 1 && args[0] == "dev":
		return PushDev(x, schema)
	case len(args) == 1 && args[0] == "release":
		return PushRelease(x, schema, t)
	}
	return cli.Refuse("se push takes dev or release", "se push dev, or se push release")
}

// PushDev is `se push dev` (C18). It checks and pushes the committed state: tracked changes that are not committed
// are put aside meanwhile, and the answer names them (use 4). It merges the work branch into the dev branch (the default branch, C37 default_branch) in a temporary tree (its commit, no
// branch checked out), with the push number and one trailer per chat setting in force. It checks the merged tree as
// committed (E6), runs its affected tests (E7) and refuses on an open error or critical finding. Untracked files
// take no part. Only then it moves the dev branch to that merge commit and checks the work branch out again. A
// refusal leaves the dev branch as it was. Then it pushes the dev branch to its remote: a push that fails is a
// warning, the merge stands; with no remote the merge stays local and says so.
func PushDev(x sio.IO, schema state.Schema) cli.Answer {
	if state.Mode(x) != "SE" {
		return state.Foreign(x, "SE does not push here", "push with git")
	}
	work, err := x.VCS.Branch()
	if err != nil {
		return cli.Refuse(vcs.Line(err), "check out the work branch, then se push dev")
	}
	main, remote, err := x.VCS.DefaultBranch()
	switch {
	case err != nil:
		return cli.Refuse(vcs.Line(err), "name it with git config init.defaultBranch <branch>, then se push dev")
	case work == main:
		return cli.Refuse("on "+main+": no work branch to push", "se push dev on the work branch")
	}
	untracked, dirty, err := local(x.VCS)
	if err != nil {
		return cli.Fail("cannot list the local changes ("+vcs.Line(err)+")", "se push dev again")
	}
	if len(dirty) == 0 {
		return pushDev(x, schema, work, main, remote, untracked)
	}
	// the committed state is checked and pushed; the uncommitted changes are put aside meanwhile (C18 use 4)
	put, err := x.VCS.Stash()
	if err != nil {
		return cli.Fail("cannot put the uncommitted changes aside ("+vcs.Line(err)+")", "commit or stash them, then se push dev")
	}
	a := pushDev(x, schema, work, main, remote, untracked)
	if put {
		if err := x.VCS.Unstash(); err != nil {
			return cli.Fail("cannot give back the uncommitted changes ("+vcs.Line(err)+")", "git stash pop --index")
		}
	}
	if a.Kind == cli.Done {
		stay := "1 file stays"
		if len(dirty) > 1 {
			stay = fmt.Sprintf("%d files stay", len(dirty))
		}
		a.Result += "; " + stay + " uncommitted: " + testsel.Brief(dirty)
	}
	return a
}

// pushDev pushes the committed work branch to the dev branch, with a working tree that holds no tracked change.
func pushDev(x sio.IO, schema state.Schema, work, main, remote string, untracked []string) cli.Answer {
	onMain, err := x.VCS.Log(main)
	if err != nil {
		return cli.Fail("cannot read "+main+" ("+vcs.Line(err)+")", "se push dev again")
	}
	head, err := x.VCS.Head("HEAD")
	if err != nil {
		return cli.Fail("cannot read "+work+" ("+vcs.Line(err)+")", "se push dev again")
	}
	if slices.ContainsFunc(onMain, func(c sio.Commit) bool { return c.ID == head.ID }) {
		return cli.Refuse("nothing to push: "+work+" has no commit that "+main+" lacks", "commit the work on "+work+" (se <step> commits a step's output), then se push dev")
	}
	trailers := sio.Trailers{{Key: "SE-Push-Dev", Value: strconv.Itoa(number(onMain))}}
	chat, found, err := state.ChatSettings(x, schema, x.Harness.Caller(x.Env).Chat)
	if e := checks.Apply(x, found); e != nil { // before the checks: a critical finding of the chat layer blocks
		return cli.Fail("cannot keep the findings of the chat settings ("+e.Error()+")", "se push dev again")
	}
	if err != nil {
		return cli.Refuse("cannot read the chat settings ("+err.Error()+")", "se config show")
	}
	for _, c := range chat {
		trailers = append(trailers, sio.Trailer{Key: "SE-Chat-Setting", Value: c})
	}
	if err := x.VCS.Checkout(onMain[0].ID); err != nil {
		return cli.Refuse("cannot check out "+main+" ("+vcs.Line(err)+")",
			"move the untracked files that "+main+" also holds out of the way, then se push dev")
	}
	a, id := gate(x, work, main, onMain[0].ID, trailers, untracked)
	if a.Kind != cli.Done {
		if err := x.VCS.Checkout(work); err != nil {
			return cli.Fail("cannot check out "+work+" again ("+vcs.Line(err)+")", "git checkout "+work)
		}
		return a
	}
	if err := x.VCS.FastForward(main, id); err != nil {
		_ = x.VCS.Checkout(work)
		return cli.Fail("cannot move "+main+" ("+vcs.Line(err)+")", "se push dev again")
	}
	if err := x.VCS.Checkout(work); err != nil {
		return cli.Fail("cannot check out "+work+" again ("+vcs.Line(err)+")", "git checkout "+work)
	}
	merged := fmt.Sprintf("merged %.6s into %s", id, main) + strings.TrimPrefix(a.Result, fmt.Sprintf("pushed %.6s to %s", id, main))
	if remote == "" {
		a.Result = merged + "; no remote, so nothing is pushed"
	} else if err := x.VCS.Push(remote, main); err != nil { // the merge stands, not pushed (C18 error 3)
		a.Result = merged
		a = a.Warn(fmt.Sprintf("merged %.6s into %s; not pushed: %s", id, main, vcs.Line(err)),
			"fix what the remote names, then git push "+remote+" "+main)
	}
	return a
}

// gate merges work into HEAD (main's commit, base) with the trailers, then checks the merged tree and runs its
// affected tests. With no tracked change in the working tree, the files the merge commit changes are the changed
// files but the untracked ones. It answers the push's answer and the merge commit.
func gate(x sio.IO, work, main, base string, trailers sio.Trailers, untracked []string) (cli.Answer, string) {
	id, conflicts, err := x.VCS.Merge(work, "push "+work+" to dev", trailers)
	switch {
	case err != nil:
		return cli.Fail("cannot merge "+work+" ("+vcs.Line(err)+")", "se push dev again"), ""
	case len(conflicts) > 0:
		return cli.Refuse("merge conflict with "+main+" in "+strings.Join(conflicts, ", "),
			"merge "+main+" into "+work+", solve the conflicts, commit, then se push dev"), ""
	}
	changed, err := x.VCS.Changed(base)
	if err != nil {
		return cli.Fail("cannot list the changed files ("+vcs.Line(err)+")", "se push dev again"), ""
	}
	if ps, err := checks.Handovers(x, id, base); err != nil {
		return cli.Fail("cannot list the files of the merge ("+vcs.Line(err)+")", "se push dev again"), ""
	} else if len(ps) > 0 { // HND1: no handover reaches the dev branch
		cause, remedy := checks.HandoverRefusal(ps)
		return cli.Refuse(cause, remedy+", commit, then se push dev"), ""
	}
	changed = slices.DeleteFunc(changed, func(p string) bool { return slices.Contains(untracked, p) })
	r, err := checks.Blocking(x, changed)
	var nw state.Newer
	var not sio.NotChecked
	switch {
	case errors.As(err, &nw):
		return cli.Refuse(nw.Refusal()), ""
	case errors.As(err, &not):
		return cli.Refuse(not.Error(), not.Remedy+", then se push dev"), ""
	case err != nil:
		return cli.Fail("cannot check the merged tree ("+err.Error()+")", "se push dev again"), ""
	case len(r.Blocking) > 0:
		details := []string{fmt.Sprintf("findings=%d", len(r.Blocking))}
		for _, f := range r.Blocking {
			if d := "rule=" + f.Rule; !slices.Contains(details, d) {
				details = append(details, d)
			}
		}
		return cli.Refuse(refusal(r.Blocking)).Log(details...), ""
	}
	run, err := testsel.Select(x, base, changed, id) // E7 runs the affected tests of the merged tree (C19)
	switch {
	case errors.Is(err, sio.ErrNotImplemented):
		return cli.Stub(), ""
	case err != nil:
		return cli.Fail("cannot run the tests of the merged tree ("+err.Error()+")", "se push dev again"), ""
	}
	res := run.Results
	if res.Selected > 0 {
		if res, err = testsel.ResultsFor(x.Files, id); err != nil { // C10: the results of the merged tree
			return cli.Refuse(err.Error(), "se test, then se push dev"), ""
		}
	}
	if ids := run.FailedIDs(); len(ids) > 0 {
		return cli.Refuse(fmt.Sprintf("%d of %d selected tests fail on the merged tree (%s)", res.Failed, res.Selected, testsel.Brief(ids)),
			run.Read("merge "+main+" into "+work+", make the tests pass, commit, then se push dev")).Log(fmt.Sprintf("tests_failed=%d", res.Failed)), ""
	}
	a := cli.Result(line(id, main, r, res))
	for _, n := range run.Notes {
		a = a.Warn(n.Cause, n.Remedy)
	}
	return r.Tell(a), id
}

// line is the line of a push to dev (C18): what the checks found on the merged tree, with the warnings named, the tests of
// the selection, and "no error finding" (an open error finding refuses the push).
func line(id, main string, r checks.Report, res testsel.Results) string {
	s := fmt.Sprintf("pushed %.6s to %s: checks %d error", id, main, checks.Count(r.Found, "error")+checks.Count(r.Found, "critical"))
	var warned []string
	for _, f := range r.Found {
		if f.Severity == "warning" {
			warned = append(warned, f.Rule+" in "+at(f))
		}
	}
	switch len(warned) {
	case 0:
	case 1:
		s += ", 1 warning (" + warned[0] + ")"
	default:
		s += fmt.Sprintf(", %d warnings (%s)", len(warned), testsel.Brief(warned))
	}
	return s + fmt.Sprintf(", %d of %d selected tests pass, no error finding", res.Passed, res.Selected)
}

// local answers the untracked files and the tracked files with a change that is not committed.
func local(g sio.VersionControl) (untracked, dirty []string, err error) {
	if untracked, err = g.Untracked(); err != nil {
		return nil, nil, err
	}
	changed, err := g.Changed("HEAD")
	return untracked, slices.DeleteFunc(changed, func(p string) bool { return slices.Contains(untracked, p) }), err
}

// at is where a finding is: its path, and its line when it has one.
func at(f checks.Finding) string {
	if f.Line > 0 {
		return f.Path + ":" + strconv.Itoa(f.Line)
	}
	return f.Path
}

// number is the number of the next push to dev: one more than the last `SE-Push-Dev:` trailer on main (E9 counts them).
func number(onMain []sio.Commit) int {
	n := 0
	for _, c := range onMain {
		if v, err := strconv.Atoi(c.Trailers.Get("SE-Push-Dev")); err == nil && v > n {
			n = v
		}
	}
	return n + 1
}

// refusal gives the cause and the remedy of a push refused for open findings (F26): per severity the count and
// where they are, then each remedy once.
func refusal(found []checks.Finding) (cause, remedy string) {
	var parts []string
	var blocking []checks.Finding // the critical ones first: their remedies come first
	for _, sev := range []string{"critical", "error"} {
		var where []string
		for _, f := range found {
			if f.Severity == sev {
				where = append(where, f.Rule+" in "+at(f))
				blocking = append(blocking, f)
			}
		}
		if len(where) == 1 {
			parts = append(parts, "1 "+sev+" finding ("+where[0]+")")
		} else if len(where) > 1 {
			parts = append(parts, fmt.Sprintf("%d %s findings (%s)", len(where), sev, strings.Join(where, ", ")))
		}
	}
	return strings.Join(parts, ", "), strings.Join(remedies(blocking), "; ")
}

// remedies gives the remedy of each finding, each once.
func remedies(fs []checks.Finding) []string {
	var out []string
	for _, f := range fs {
		if !slices.Contains(out, f.Remedy) {
			out = append(out, f.Remedy)
		}
	}
	return out
}
