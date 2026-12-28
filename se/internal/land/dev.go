// Package land is E8 Push and release.
package land

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/vcs"
	"se/internal/state"
	"se/internal/templates"
	"se/internal/testsel"
)

// Push is `se push` (C18). It checks the committed state and pushes the branch that is checked out, as it is, to the same
// name on the remote. What it checks is the merge of that branch with the one that work lands in, as the remote has it:
// the push finds what would stop the landing. No other branch moves. Tracked changes that are not committed are put aside
// meanwhile, and the answer names them (use 4). It checks the merged tree as committed (E6), runs its affected tests (E7)
// and refuses on an open error or critical finding. Untracked files take no part. The working tree comes back as it was,
// also when the push was ended half way (inTree). The branch that work lands in moves only by Into.
func Push(x sio.IO, schema state.Schema) cli.Answer {
	if state.Mode(x) != "SE" {
		return state.Foreign(x, "SE does not push here", "push with git")
	}
	return inTree(x, "se push", func() cli.Answer {
		work, to, no := branches(x, "", "se push")
		if no != nil {
			return *no
		}
		return pushOwn(x, schema, work, to)
	})
}

// Into is `se push --into <branch>` (C18): the landing, which somebody asks for by the name of the branch. The merge starts
// from that branch (to dev: mostly the default branch, C37 default_branch) as its remote has it, for another person may have
// pushed. It merges the work branch into it with no branch checked out, with the push number and one trailer per chat
// setting in force, and checks the merge as Push does. Then it pushes the merge commit to the remote, and only then the
// branch here moves to it: a push that is refused, by a check or by the remote, publishes and leaves nothing. When the
// branch moved on the remote during the checks, all of this starts again from what is there now (untilStill). With no
// remote the merge stays local and the answer says so. In a project that se-flow manages there is no such landing.
func Into(x sio.IO, schema state.Schema, branch string) cli.Answer {
	if state.Mode(x) != "SE" {
		return state.Foreign(x, "SE does not push here", "push with git")
	}
	again := state.IntoMain + branch
	if state.Flow(x.VCS) { // its merge comes after the yes of the person
		return cli.Refuse(errid.LandBranchCard, "se-flow manages this project: work lands in another branch only by the merge of the flow, not by "+again,
			"the branch that you are on goes with se push; of a card, work/<id>, next: "+state.HandIn)
	}
	if v, _ := state.Read(x, schema, "").Get(releaseBranch); v.Value == branch {
		return cli.Refuse(errid.CliUsage, "only se release writes "+branch+", the release branch", "se release")
	}
	return naming(untilStill(branch, again, func() (made, told cli.Answer) {
		told = inTree(x, again, func() cli.Answer {
			work, to, no := branches(x, branch, again)
			if no != nil {
				made = *no
			} else {
				made = land(x, schema, work, to)
			}
			return made
		})
		return made, told
	}), again)
}

// landTries is how often one landing merges and tests: a branch that moves each time is for the caller to come back to.
const landTries = 5

// untilStill lands again while the branch moved on the remote during the checks: the merge that was checked is then not the one
// that would stand there, so it is made and tested anew (C1.b). made is the answer of the landing alone, and told what the
// caller reads: where the two differ, something is to be said about the working tree, and nothing goes on past it.
func untilStill(branch, again string, once func() (made, told cli.Answer)) cli.Answer {
	for try := 1; ; try++ {
		made, a := once()
		switch {
		case a.Kind == cli.Done && try > 1:
			a.Result += fmt.Sprintf("; %s moved on meanwhile, so the work was merged and tested %d times", branch, try)
			return a
		case a.Note.ID != errid.LandRemoteMoved || a.Note.Cause != made.Note.Cause:
			return a
		case try == landTries:
			a.Note.Cause += fmt.Sprintf(", each of %d times that the work was merged and tested", try)
			a.Note.Remedy = "wait until the others have pushed, then " + again
			return a
		}
	}
}

// pushWords are the two forms of the command.
var pushWords = regexp.MustCompile(`se push( --into)?`)

// naming gives the answer of a landing: each remedy that ends in se push says the whole command.
func naming(a cli.Answer, again string) cli.Answer {
	full := func(s string) string {
		return pushWords.ReplaceAllStringFunc(s, func(m string) string {
			if m == "se push" {
				return again
			}
			return m // it names its branch
		})
	}
	a.Note.Remedy = full(a.Note.Remedy)
	for _, ns := range [][]cli.Note{a.Each, a.Warnings} {
		for i := range ns {
			ns[i].Remedy = full(ns[i].Remedy)
		}
	}
	return a
}

// branchName is a name that Git takes for a branch, and no path to a commit such as main~1.
var branchName = regexp.MustCompile(`^[^-\s~^:?*\[\\][^\s~^:?*\[\\]*$`)

// branches gives the branch that is checked out and where work lands, or the refusal of a push that knows neither.
func branches(x sio.IO, asked, again string) (work string, to state.Landing, no *cli.Answer) {
	refuse := func(id errid.ID, cause, remedy string) (string, state.Landing, *cli.Answer) {
		a := cli.Refuse(id, cause, remedy+", then "+again)
		return "", to, &a
	}
	work, err := x.VCS.Branch()
	if err != nil {
		return refuse(errid.VcBranchNone, vcs.Line(err), "check out the work branch")
	}
	if to, err = state.Target(x, asked); err != nil {
		return refuse(errid.VcDefaultNone, vcs.Line(err), state.NameDefault)
	}
	if !branchName.MatchString(to.Branch) || strings.HasPrefix(to.Branch, "refs/") || to.Branch == "HEAD" || to.Remote != "" && strings.HasPrefix(to.Branch, to.Remote+"/") {
		a := noTarget(x, to, asked == "", again)
		return "", to, &a
	}
	return work, to, nil
}

// land merges the work branch into to.Branch and pushes that.
func land(x sio.IO, schema state.Schema, work string, into state.Landing) cli.Answer {
	main, remote := into.Branch, into.Remote
	if names := several(x); remote == "" && names != "" {
		return cli.Refuse(errid.LandRemoteNone, "the project has the remotes "+names+", and neither "+work+" nor "+into.Default+" follows one", "git config branch."+into.Default+".remote <name> names the one that counts, then se push")
	}
	base, far, apart, err := level(x.VCS, main, remote)
	if work == main { // its own commits land as those of any branch do, on what the remote has
		if remote == "" {
			return cli.Refuse(errid.LandRemoteNone, "the project has no remote: the work is committed on this machine only", state.RemoteOffer)
		}
		base = far
	}
	if err == nil && apart { // the work branch may join them already
		apart, err = holds(x.VCS, heads(work), far)
		apart = !apart
	}
	switch {
	case err != nil:
		return cli.Refuse(errid.LandRemoteSilent, "cannot read "+main+" of "+cmp.Or(remote, "this repository")+" ("+vcs.Line(err)+")", "make it answer, then se push")
	case base == "":
		return noTarget(x, into, false, state.IntoMain+main)
	case apart:
		return cli.Refuse(errid.LandApart, fmt.Sprintf("%s and %s/%s each have commits that the other lacks", main, remote, main),
			"git merge "+remote+"/"+main+", then se push")
	}
	if work != main {
		if err := x.VCS.FastForward(main, base); err != nil { // before the work: nothing may hold the branch at the end
			return stuck(main, err, "se push")
		}
	}
	to := target{main: main, remote: remote, far: far, base: base, into: main}
	onMain, none, no := to.leave(x.VCS, work)
	// merges of an earlier se push, checked then, that the remote does not have: the remote is new
	if none && remote != "" && far != base && onMain[0].Trailers.Get("SE-Push-Dev") != "" {
		if no := to.publish(x, base); no != nil {
			return *no
		}
		return cli.Result(fmt.Sprintf("pushed %.6s to %s: checked and merged by an earlier se push", base, main))
	}
	if no != nil {
		return *no
	}
	return aside(x, work, base, func(untracked []string) cli.Answer { return pushDev(x, schema, work, to, onMain, untracked) })
}

// noTarget refuses a landing in a branch that is nowhere: a name with a slip makes no new one. set says that the name comes
// from the setting.
func noTarget(x sio.IO, into state.Landing, set bool, again string) cli.Answer {
	where := "there is no branch " + into.Branch
	if set {
		where = state.LandingKey + " in se.yaml names " + into.Branch + ", and there is no such branch"
	}
	short := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(into.Branch), "refs/heads/"), into.Remote+"/")
	bs, _ := x.VCS.Branches()
	near := cli.Near(short, bs)
	if len(near) == 0 {
		near = []string{into.Default}
	}
	fix := state.IntoMain + strings.Join(near, " or "+state.IntoMain)
	if set {
		fix = "write " + strings.Join(near, " or ") + " there, commit, then " + again
	}
	if short == into.Branch && branchName.MatchString(short) && short != "HEAD" && len(cli.Near(short, bs)) == 0 {
		fix = "git branch " + short + " " + into.Default + " makes a new one, then " + again + "; or " + fix
	}
	return cli.Refuse(errid.VcRefUnknown, where, fix)
}

// leave gives the commits of the dev branch at to.base, and sets to.from to the commit where work leaves them. none: work
// has no commit of its own, which refuses the push.
func (to *target) leave(g sio.VersionControl, work string) (onMain []sio.Commit, none bool, no *cli.Answer) {
	stop := func(a cli.Answer) ([]sio.Commit, bool, *cli.Answer) { return onMain, none, &a }
	onMain, err := g.Log(to.base)
	if err != nil {
		return stop(cli.Fail(errid.VcGit, "cannot read "+to.main+" ("+vcs.Line(err)+")", "se push again"))
	}
	mine, err := g.Log(heads(work))
	if err != nil {
		return stop(cli.Fail(errid.VcGit, "cannot read "+work+" ("+vcs.Line(err)+")", "se push again"))
	}
	from := slices.IndexFunc(mine, func(c sio.Commit) bool {
		return slices.ContainsFunc(onMain, func(m sio.Commit) bool { return m.ID == c.ID })
	})
	if none = from == 0; none {
		return stop(cli.Refuse(errid.LandNothing, "nothing to push: "+work+" has no commit that "+to.main+" lacks", "commit the work on "+work+" (se <step> commits a step's output), then se push"))
	}
	if from > 0 {
		to.from = mine[from].ID
	}
	return onMain, false, nil
}

// aside runs do, which merges work onto the commit base, with the tracked changes that are not committed put aside: the
// committed state is checked and pushed (C18 use 4). do gets the untracked files. inTree gives the changes back.
func aside(x sio.IO, work, base string, do func(untracked []string) cli.Answer) cli.Answer {
	untracked, dirty, err := local(x.VCS)
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot list the local changes ("+vcs.Line(err)+")", "se push again")
	}
	if err := mark(x, state.UnderWay{Branch: work, At: base, Making: mergeMessage(work), Aside: dirty}); err != nil {
		return cli.Fail(errid.StateWrite, "cannot write "+state.UnderWayPath+" ("+err.Error()+")", "se push again")
	}
	if len(dirty) > 0 {
		if err := x.VCS.Stash(); err != nil {
			return cli.Fail(errid.VcGit, "cannot put the uncommitted changes aside ("+vcs.Line(err)+")", "commit or stash them, then se push")
		}
	}
	a := do(untracked)
	if a.Kind == cli.Done && len(dirty) > 0 {
		stay := "1 file stays"
		if len(dirty) > 1 {
			stay = fmt.Sprintf("%d files stay", len(dirty))
		}
		a.Result += "; " + stay + " uncommitted: " + testsel.Brief(dirty)
	}
	return a
}

// heads gives the branch by its full name: a tag can have the same short one, and Git takes the tag then.
func heads(branch string) string { return "refs/heads/" + branch }

// mergeMessage is the message of the merge commit of a push.
func mergeMessage(work string) string { return "push " + work + " to dev" }

// target is where a push goes: the branch main (the dev branch, or the branch of a card) at base, its remote ("" for none) with main at far there, and the
// commit from which the work starts.
// into is the branch that the work lands in: main itself, or the one that the own branch is checked against.
type target struct{ main, remote, far, base, from, into string }

// publish pushes the commit to the remote's dev branch, or answers why it is not there.
func (to target) publish(x sio.IO, commit string) *cli.Answer {
	cause, id := publish(x.VCS, to.remote, to.main, commit, to.far)
	if cause == "" {
		return nil
	}
	fix := "se push"
	switch id {
	case errid.LandRemoteSilent:
		a := cli.Refuse(id, to.main+" here is as before: "+cause, answerFirst+"se push, which says whether the work is there")
		return &a
	case errid.LandRemoteRefused:
		fix = "fix what the remote names, then se push"
		if to.from != "" {
			fix += fmt.Sprintf("; a file that it refuses stays in its commit: git reset --soft %.7s, then commit again without it", to.from)
		}
		if to.far != "" && to.far != to.base { // commits from before this push
			fix += fmt.Sprintf("; what it names in %s itself goes when a person runs git branch -f %s %s/%s: that drops the commits %s/%s..%s",
				to.main, to.main, to.remote, to.main, to.remote, to.main, to.main)
		}
	}
	a := cli.Refuse(id, "not pushed, "+to.main+" is as before: "+cause, fix)
	return &a
}

// stuck answers that a branch cannot move: another working tree holds it, or git failed.
func stuck(branch string, err error, again string) cli.Answer {
	var held *sio.Refused
	if errors.As(err, &held) {
		return cli.Refuse(errid.LandBranchHeld, held.Msg, "commit or stash the changes there (git stash -u takes the untracked files too), then "+again)
	}
	return cli.Fail(errid.VcGit, "cannot move "+branch+" ("+vcs.Line(err)+")", again+" again")
}

// merged merges the committed work branch onto the dev branch and checks the merge, with a working tree that holds no
// tracked change. It answers the push's answer and the merge commit, and leaves that commit checked out: inTree puts the
// work branch back.
func merged(x sio.IO, schema state.Schema, work string, to target, onMain []sio.Commit, untracked []string) (cli.Answer, string) {
	trailers := sio.Trailers{{Key: "SE-Push-Dev", Value: strconv.Itoa(number(onMain))}}
	chat, found, err := state.ChatSettings(x, schema, x.Harness.Caller(x.Env).Chat)
	if e := checks.Apply(x, found); e != nil { // before the checks: a critical finding of the chat layer blocks
		return cli.Fail(errid.ChecksFindings, "cannot keep the findings of the chat settings ("+e.Error()+")", "se push again"), ""
	}
	if err != nil {
		return cli.Refuse(errid.SettingsFileUnreadable, "cannot read the chat settings ("+err.Error()+")", "se config show"), ""
	}
	for _, c := range chat {
		trailers = append(trailers, sio.Trailer{Key: "SE-Chat-Setting", Value: c})
	}
	if line, recorded, err := checks.Line(x); err != nil {
		return cli.Fail(errid.VcGit, "cannot read from where the project looks again ("+vcs.Line(err)+")", "se push again"), ""
	} else if !recorded { // once, in the history: from here on it is the same on every machine
		trailers = append(trailers, sio.Trailer{Key: state.LookLine, Value: line})
	}
	if err := x.VCS.Checkout(to.base); err != nil {
		return cli.Refuse(errid.LandCheckout, "cannot check out "+to.main+" ("+vcs.Line(err)+")",
				"move the untracked files that "+to.main+" also holds out of the way, then se push"),
			""
	}
	return gate(x, work, to, trailers, untracked)
}

// pushDev pushes the checked merge of the work branch to the dev branch.
func pushDev(x sio.IO, schema state.Schema, work string, to target, onMain []sio.Commit, untracked []string) cli.Answer {
	a, id := merged(x, schema, work, to, onMain, untracked)
	if a.Kind != cli.Done {
		return a
	}
	if to.remote == "" {
		if err := x.VCS.FastForward(to.main, id); err != nil {
			return stuck(to.main, err, "se push")
		}
		a.Result = fmt.Sprintf("merged %.6s into %s", id, to.main) +
			strings.TrimPrefix(a.Result, fmt.Sprintf("pushed %.6s to %s", id, to.main)) + "; no remote, so nothing is pushed"
		return a
	}
	if no := to.publish(x, id); no != nil {
		return *no
	}
	if err := x.VCS.FastForward(to.main, id); err != nil { // the remote has it: this is no refusal
		no := stuck(to.main, err, "se push")
		a = a.Warn(to.main+" here stays behind "+to.remote+"/"+to.main+": "+no.Note.Cause, no.Note.Remedy)
	}
	return a
}

// gate merges work into HEAD (the commit to.base of the branch to.main) with the trailers, then checks the merged tree and runs its
// affected tests. With no tracked change in the working tree, the files the merge commit changes are the changed
// files but the untracked ones. It answers the push's answer and the merge commit.
func gate(x sio.IO, work string, to target, trailers sio.Trailers, untracked []string) (cli.Answer, string) {
	main, base := to.main, to.base
	id, conflicts, err := x.VCS.Merge(heads(work), mergeMessage(work), trailers)
	switch {
	case err != nil:
		return cli.Fail(errid.VcGit, "cannot merge "+work+" ("+vcs.Line(err)+")", "se push again"), ""
	case len(conflicts) > 0:
		return cli.Refuse(errid.VcConflict, "merge conflict with "+main+" in "+strings.Join(conflicts, ", "),
				"merge "+main+" into "+work+", solve the conflicts, commit, then se push"),
			""
	}
	changed, err := x.VCS.Changed(base)
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot list the changed files ("+vcs.Line(err)+")", "se push again"), ""
	}
	asked := x
	asked.VCS = compared{x.VCS, base, slices.Clone(changed), to.into}
	// Every error that is open stops the push, and the answer names them all: the person repairs them in one go.
	var stop []cli.Note
	var details []string
	changed = slices.DeleteFunc(changed, func(p string) bool { return slices.Contains(untracked, p) })
	if ps, err := checks.Handovers(x, changed, base); err != nil {
		return cli.Fail(errid.VcGit, "cannot list the files of the merge ("+vcs.Line(err)+")", "se push again"), ""
	} else if len(ps) > 0 { // HND1: no handover reaches the dev branch
		cause, remedy := checks.HandoverRefusal(ps)
		stop = append(stop, cli.Note{Cause: cause, Remedy: remedy + ", commit, then se push"})
	}
	if cause, remedy := templates.Home(x.Files, changed); cause != "" { // PS2.4: a commit that no guard saw
		stop = append(stop, cli.Note{Cause: cause, Remedy: remedy + "; commit, then se push"})
	}
	r, err := checks.Blocking(asked, changed)
	var nw state.Newer
	var not sio.NotChecked
	switch {
	case errors.As(err, &nw):
		id, cause, remedy := nw.Refusal()
		return cli.Refuse(id, cause, remedy), ""
	case errors.As(err, &not):
		return cli.Refuse(errid.ChecksInput, not.Error(), not.Remedy+", then se push"), ""
	case err != nil:
		return cli.Fail(errid.ChecksFailed, "cannot check the merged tree ("+err.Error()+")", "se push again"), ""
	}
	said, own, notes, no := tested(x, main, work, base, id, changed)
	if r.Blocking, err = still(x, r.Blocking); err != nil {
		return cli.Fail(errid.StateRead, "cannot read the findings of the tests ("+err.Error()+")", "se push again"), ""
	}
	if len(r.Blocking) > 0 {
		stop = append(stop, blocking(r.Blocking)...)
		details = append(details, fmt.Sprintf("findings=%d", len(r.Blocking)))
		for _, f := range r.Blocking {
			if d := "rule=" + f.Rule; !slices.Contains(details, d) {
				details = append(details, d)
			}
		}
	}
	stop = append(stop, own.stop...)
	switch {
	case no != nil && no.Kind == cli.Refusal:
		stop, details = append(stop, no.Note), append(details, no.Details...)
	case no != nil && len(stop) == 0:
		return *no, ""
	case no != nil:
		stop = append(stop, cli.Note{Cause: cmp.Or(no.Note.Cause, "the tests of the merged tree did not run"), Remedy: cmp.Or(no.Note.Remedy, "se test")})
	}
	if len(stop) > 0 {
		return cli.RefuseAll(errid.LandPushBlocked, "stop the push", "fix each one below, commit, then se push", stop).Log(details...), ""
	}
	a := cli.Result(line(id, main, r, said) + own.line)
	if said, err := checks.AgentFits(asked); err != nil {
		return cli.Fail(errid.VcGit, "cannot read who closed the looks ("+vcs.Line(err)+")", "se push again"), ""
	} else if said != "" {
		a = a.Warn(said, "read them; change what does not fit")
	}
	for _, n := range notes {
		a = a.Warn(n.Cause, n.Remedy)
	}
	return r.Tell(a), id
}

// compared is Git with its answer to what differs from the commit base: the merge stays as it is while the checks read it.
type compared struct {
	sio.VersionControl
	base  string
	paths []string
	into  string
}

// Into gives the branch of the landing that is checked, for state.Target: what is new is measured from there.
func (c compared) Into() string { return c.into }

func (c compared) Changed(base string) ([]string, error) {
	if base == c.base {
		return slices.Clone(c.paths), nil
	}
	return c.VersionControl.Changed(base)
}

// still gives the findings without those of a test that the run of this push closed: a test that passes in this very push
// does not stop it. The checks ran before the tests, so the finding was open then.
func still(x sio.IO, fs []checks.Finding) ([]checks.Finding, error) {
	if !slices.ContainsFunc(fs, func(f checks.Finding) bool { return testsel.Judged(f.Rule) }) {
		return fs, nil
	}
	open, err := checks.Open(x)
	return slices.DeleteFunc(fs, func(f checks.Finding) bool {
		return testsel.Judged(f.Rule) && !slices.ContainsFunc(open.Findings, func(o checks.Finding) bool {
			return o.Rule == f.Rule && o.Path == f.Path && o.Cause == f.Cause
		})
	}), err
}

// ownTests is what the test command of the project gave: a line for the answer, or what stops the push.
type ownTests struct {
	line string
	stop []cli.Note
}

// tested runs the tests that the merged tree id affects (C19, C10) and the test command of the project, and answers what
// the push says of them, or why they do not let it through.
func tested(x sio.IO, main, work, base, id string, changed []string) (said string, own ownTests, notes []cli.Note, no *cli.Answer) {
	stop := func(a cli.Answer) (string, ownTests, []cli.Note, *cli.Answer) { return said, own, nil, &a }
	command := testsel.Command(x)
	if command != "" {
		ran, red, err := testsel.RunCommand(x, command)
		switch {
		case err != nil:
			return stop(cli.Fail(errid.TestselResultsUnkept, "cannot keep the result of the project's tests ("+err.Error()+")", "se push again"))
		case red != nil:
			own.stop = []cli.Note{{Cause: red.Cause, Remedy: red.Remedy + ", commit, then se push"}}
		case ran:
			own.line = ", the project's tests pass (" + command + ")"
		default:
			own.line = ", the project's tests passed on this code before (" + command + ")"
		}
	}
	run, err := testsel.Select(x, base, changed, id)
	switch {
	case errors.Is(err, sio.ErrNotImplemented):
		return stop(cli.Stub())
	case err != nil:
		return stop(cli.Fail(errid.TestselFailed, "cannot run the tests of the merged tree ("+err.Error()+")", "se push again"))
	}
	if err := testsel.KeepFindings(x, run); err != nil {
		return stop(cli.Fail(errid.StateWrite, "cannot keep the findings of the tests ("+err.Error()+")", "se push again"))
	}
	if run.Selected > 0 {
		if run.Results, err = testsel.ResultsFor(x.Files, id); err != nil {
			return stop(cli.Refuse(errid.TestselResultsNone, err.Error(), "se test, then se push"))
		}
	}
	if command == "" || run.Selected > 0 { // else the line tells of the command alone
		said = ", " + run.Said()
	}
	if ids := run.FailedIDs(); len(ids) > 0 {
		return stop(cli.Refuse(errid.TestselRed, fmt.Sprintf("%d of %d selected tests fail on the merged tree (%s)", run.Failed, run.Selected, testsel.Brief(ids)),
			run.Read("merge "+main+" into "+work+", make the tests pass, commit, then se push")).Log(fmt.Sprintf("tests_failed=%d", run.Failed)))
	}
	if len(run.OverTime) > 0 {
		return stop(cli.Refuse(errid.TestselStopped, strings.Join(run.OverTime, "; ")+" (on the merged tree)", run.Read(testsel.OverTimeRemedy+"; then se push")))
	}
	switch why := run.Unproven(changed); {
	case command != "": // it ran the tests, whatever SE's own runner of the language says
		if len(own.stop) == 0 {
			if err := testsel.AllPass(x); err != nil {
				return stop(cli.Fail(errid.StateWrite, "cannot close the findings of the tests ("+err.Error()+")", "se push again"))
			}
		}
		return said, own, run.Quiet(), nil
	case len(run.Stopped) > 0: // nobody knows whether the tests pass
		return stop(cli.Refuse(errid.TestselStopped, strings.Join(run.Stopped, "; ")+" (on the merged tree)",
			"merge "+main+" into "+work+", make se test run them, or name the command that runs them: "+testsel.SetCommand+"; commit, then se push"))
	case why != "":
		return said, own, append(run.Quiet(), cli.Note{Cause: why, Remedy: testsel.SetCommand}), nil
	}
	return said, own, run.Notes, nil
}

// line is the line of a push to dev (C18): what the checks found on the merged tree, with the warnings named, the tests of
// the selection, and "no error finding" (an open error finding refuses the push).
func line(id, main string, r checks.Report, said string) string {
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
	return s + said + ", no error finding"
}

// local answers the untracked files and the tracked files with a change that is not committed.
func local(g sio.VersionControl) (untracked, dirty []string, err error) {
	return g.Uncommitted()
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

// blocking gives each finding that stops a push (F26) with its own remedy, the critical ones first.
func blocking(found []checks.Finding) []cli.Note {
	var out []cli.Note
	for _, sev := range []string{"critical", "error"} {
		for _, f := range found {
			if f.Severity == sev {
				out = append(out, cli.Note{Cause: sev + " " + f.Rule + " in " + at(f) + ": " + f.Cause, Remedy: f.Remedy})
			}
		}
	}
	return out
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
