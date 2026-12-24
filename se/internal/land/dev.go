// Package land is E8 Push and release.
package land

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"se/internal/api"
	"se/internal/checks"
	"se/internal/cli"
	"se/internal/errid"
	doors "se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/vcs/gitwords"
	"se/internal/state"
	"se/internal/testsel"
)

// Push is `se push` (C18). It checks and pushes the committed state: tracked changes that are not committed
// are put aside meanwhile, and the answer names them (use 4). The merge starts from the dev branch (the default branch,
// C37 default_branch) as its remote has it, for another person may have pushed. It merges the work branch into it with no
// branch checked out, with the push number and one trailer per chat setting in force. It checks the merged tree as
// committed (E6), runs its affected tests (E7) and refuses on an open error or critical finding. Untracked files
// take no part. Then it pushes the merge commit to the remote, and only then the dev branch here moves to it: a push that
// is refused, by a check or by the remote, publishes and leaves nothing. With no remote the merge stays local and the
// answer says so. In a project that se-flow manages it checks the same merge, of the card's branch work/<id> with the
// remote's default branch, and pushes the card's branch as it is: no default branch moves. The working tree comes back as it was, also when the push was ended half way (inTree).
// bump, "" for none, raises the version of the project first (raise).
func Push(x sio.IO, schema state.Schema, bump string) cli.Answer {
	if state.Mode(x) != "SE" {
		return state.Foreign(x, "SE does not push here", "push with git")
	}
	return inTree(x, "se push", func() cli.Answer { return push(x, schema, bump) })
}

func push(x sio.IO, schema state.Schema, bump string) cli.Answer {
	if err := Machinery(x); err != nil {
		return cli.Fail(errid.ChecksFailed, "cannot keep what SE found of its own files ("+err.Error()+")", "se push again")
	}
	if no := unread(x, schema, strings.TrimSuffix("se push --bump "+bump, " --bump ")); no != nil {
		return *no
	}
	work, err := x.VCS.Branch()
	if err != nil {
		return cli.Refuse(errid.VcBranchNone, gitwords.Line(err), "check out the work branch, then se push")
	}
	main, remote, err := x.VCS.DefaultBranch()
	flow, no := state.Flow(x.VCS)
	switch {
	case err != nil:
		return cli.Refuse(errid.VcDefaultNone, gitwords.Line(err), state.NameDefault+", then se push")
	case no != nil:
		return noFlow(no)
	case flow:
		return pushCard(x, schema, work, main, remote, bump)
	case work == main:
		return cli.Refuse(errid.VcBranchDefault, "on "+main+": no work branch to push", "se push on the work branch")
	}
	base, far, apart, err := level(x.VCS, main, remote)
	if err == nil && apart { // the work branch may join them already
		apart, err = holds(x.VCS, work, far)
		apart = !apart
	}
	switch {
	case err != nil:
		return cli.Refuse(errid.LandRemoteSilent, "cannot read "+main+" of "+cmp.Or(remote, "this repository")+" ("+gitwords.Line(err)+")", "make it answer, then se push")
	case apart:
		return cli.Refuse(errid.LandApart, fmt.Sprintf("%s and %s/%s each have commits that the other lacks", main, remote, main),
			"git merge "+remote+"/"+main+", then se push")
	}
	if err := x.VCS.FastForward(main, base); err != nil { // before the work: nothing may hold the branch at the end
		return stuck(main, err, "se push")
	}
	file, err := versionFile(x, schema)
	if err != nil {
		return *noSettings(err, strings.TrimSuffix("se push --bump "+bump, " --bump "))
	}
	number, stop := raise(x, file, work, base, bump)
	if stop != nil {
		return *stop
	}
	to := target{main: main, remote: remote, far: far, base: base, version: file}
	none, stop := to.leave(x.VCS, work)
	if none && remote != "" && far != base {
		if tip, err := x.VCS.Head(base); err != nil {
			return cli.Fail(errid.VcGit, "cannot read "+main+" ("+gitwords.Line(err)+")", "se push again")
		} else if tip.Trailers.Get("SE-Push-Dev") != "" { // merges of an earlier se push, checked then: the remote is new
			if no := to.publish(x, base); no != nil {
				return *no
			}
			return cli.Result(fmt.Sprintf("pushed %.6s to %s: checked and merged by an earlier se push", base, main))
		}
	}
	if stop != nil {
		return *stop
	}
	return saysVersion(number, aside(x, work, main, base, func(untracked []string) cli.Answer { return pushDev(x, schema, work, to, untracked) }))
}

// leave sets to.from to the commit where work leaves the dev branch at to.base, "" where they share none, and where work has no
// commit of its own (none), which refuses the push.
func (to *target) leave(g sio.VersionControl, work string) (none bool, no *cli.Answer) {
	tip, err := g.Tip(work)
	at := ""
	if err == nil {
		at, err = g.Meet(to.base, tip)
	}
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		a := cli.Fail(errid.VcGit, "cannot read "+work+" ("+gitwords.Line(err)+")", "se push again")
		return false, &a
	}
	if at == "" || at != tip {
		to.from = at
		return false, nil
	}
	a := cli.Refuse(errid.LandNothing, "nothing to push: "+work+" has no commit that "+to.main+" lacks", "commit the work on "+work+" (se <step> commits a step's output), then se push")
	return true, &a
}

// aside runs do, which merges work onto the commit base, with the tracked changes that are not committed put aside: the
// committed state is checked and pushed (C18 use 4). do gets the untracked files. inTree gives the changes back.
func aside(x sio.IO, work, main, base string, do func(untracked []string) cli.Answer) cli.Answer {
	untracked, dirty, err := local(x.VCS)
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot list the local changes ("+gitwords.Line(err)+")", "se push again")
	}
	if err := mark(x, state.UnderWay{Branch: work, At: base, Making: mergeMessage(work, main), Aside: dirty}); err != nil {
		return cli.Fail(errid.StateWrite, "cannot write "+state.UnderWayPath+" ("+err.Error()+")", "se push again")
	}
	if len(dirty) > 0 {
		if err := x.VCS.Stash(); err != nil {
			return cli.Fail(errid.VcGit, "cannot put the uncommitted changes aside ("+gitwords.Line(err)+")", "commit or stash them, then se push")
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

// mergeMessage is the message of the merge commit of a push into the branch main.
func mergeMessage(work, main string) string { return "push " + work + " to " + main }

// ofAPush says that the record is of a push, into whichever branch.
func ofAPush(u state.UnderWay) bool { return strings.HasPrefix(u.Making, mergeMessage(u.Branch, "")) }

// target is where a push goes: the branch main (the dev branch, or the branch of a card) at base, its remote ("" for none) with main at far there, and the
// commit from which the work starts. version is the file with the project's version, "" for none. blessed says that the person
// blesses the work after this push, as with a card.
type target struct {
	main, remote, far, base, from, version string
	blessed                                bool
}

// publish pushes the commit id to the remote's dev branch, or answers why it is not there.
func (to target) publish(x sio.IO, id string) *cli.Answer {
	if no := kept(x, to.remote, id, "se push"); no != nil {
		return no
	}
	cause, moved := publish(x.VCS, to.remote, to.main, id, to.far)
	if cause == "" {
		return nil
	}
	fix := "se push"
	if !moved {
		fix = "fix what the remote names, then se push"
		if to.from != "" {
			fix += fmt.Sprintf("; a file that it refuses stays in its commit: git reset --soft %.7s, then commit again without it", to.from)
		}
		if to.far != "" && to.far != to.base { // commits from before this push
			fix += fmt.Sprintf("; what it names in %s itself goes when a person runs git branch -f %s %s/%s: that drops the commits %s/%s..%s",
				to.main, to.main, to.remote, to.main, to.remote, to.main, to.main)
		}
	}
	a := cli.Refuse(errid.LandRemoteRefused, "not pushed, "+to.main+" is as before: "+cause, fix)
	return &a
}

// stuck answers that a branch cannot move: another working tree holds it, or git failed.
func stuck(branch string, err error, again string) cli.Answer {
	var held *sio.Refused
	if errors.As(err, &held) {
		return cli.Refuse(errid.LandBranchHeld, held.Msg, "commit or stash the changes there (git stash -u takes the untracked files too), then "+again)
	}
	return cli.Fail(errid.VcGit, "cannot move "+branch+" ("+gitwords.Line(err)+")", again+" again")
}

// merged merges the committed work branch onto the dev branch and checks the merge, with a working tree that holds no
// tracked change. It answers the push's answer and the merge commit, and leaves that commit checked out: inTree puts the
// work branch back.
func merged(x sio.IO, schema state.Schema, work string, to target, untracked []string) (cli.Answer, string) {
	pushes, err := sio.WithTrailer(x.VCS, to.base, "SE-Push-Dev", 0)
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot read the pushes to "+to.main+" ("+gitwords.Line(err)+")", "se push again"), ""
	}
	trailers := sio.Trailers{{Key: "SE-Push-Dev", Value: strconv.Itoa(number(pushes))}}
	chat, err := state.ChatSettings(x, schema, x.Harness.Caller(x.Env).Chat)
	if err != nil {
		return cli.Refuse(errid.SettingsFileUnreadable, "cannot read the chat settings ("+err.Error()+")", "fix the file that the line names, or remove it"), ""
	}
	for _, c := range chat {
		trailers = append(trailers, sio.Trailer{Key: "SE-Chat-Setting", Value: c})
	}
	if id, done, err := over(x.VCS, to.base, work, mergeMessage(work, to.main), trailers); done && err != nil {
		return cli.Fail(errid.VcGit, "cannot check out the merge of "+work+" ("+gitwords.Line(err)+")", "se push again"), ""
	} else if done {
		return checked(x, work, to, id, untracked)
	}
	if err := x.VCS.Checkout(to.base); err != nil {
		return cli.Refuse(errid.LandCheckout, "cannot check out "+to.main+" ("+gitwords.Line(err)+")",
				"move the untracked files that "+to.main+" also holds out of the way, then se push"),
			""
	}
	return gate(x, work, to, trailers, untracked)
}

// pushDev pushes the checked merge of the work branch to the dev branch.
func pushDev(x sio.IO, schema state.Schema, work string, to target, untracked []string) cli.Answer {
	a, id := merged(x, schema, work, to, untracked)
	if a.Kind != cli.Done {
		return a
	}
	switch _, dirty, err := local(x.VCS); { // the push sends id; a release checks all of it again
	case err != nil:
		a = a.Warn("cannot see whether a file changed while the push ran ("+gitwords.Line(err)+")", "se test")
	case len(dirty) > 0:
		a = a.Warn(testsel.Brief(dirty)+" changed while the push ran, so its tests can speak of that change", "se test, then se push it")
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

// gate merges work into HEAD (to.base, the commit of to.main) with the trailers, then checks the merged tree and runs its
// affected tests. With no tracked change in the working tree, the files the merge commit changes are the changed
// files but the untracked ones. It answers the push's answer and the merge commit.
func gate(x sio.IO, work string, to target, trailers sio.Trailers, untracked []string) (cli.Answer, string) {
	main := to.main
	id, conflicts, err := x.VCS.Merge(work, mergeMessage(work, main), trailers)
	switch {
	case err != nil:
		return cli.Fail(errid.VcGit, "cannot merge "+work+" ("+gitwords.Line(err)+")", "se push again"), ""
	case len(conflicts) > 0:
		return cli.Refuse(errid.VcConflict, "merge conflict with "+main+" in "+strings.Join(conflicts, ", "),
				"merge "+main+" into "+work+", solve the conflicts"+joinVersion(conflicts, to.version)+", commit, then se push"),
			""
	}
	return checked(x, work, to, id, untracked)
}

// over makes the merge of a push with the shortcut of the real Git (vcs.Real.MergeOver); done is false where it has none.
func over(g sio.VersionControl, base, work, message string, trailers sio.Trailers) (id string, done bool, err error) {
	if d, ok := doors.As[interface {
		MergeOver(base, work, message string, trailers sio.Trailers) (string, bool, error)
	}](g, doors.Call{Thing: "vcs", Name: "MergeOver", Changes: true}); ok {
		return d.MergeOver(base, work, message, trailers)
	}
	return "", false, nil
}

// inCommits adds to taken, which is about the merged tree, what the commits of work send: a file that a later commit takes out goes too. Where
// both speak of a rule only the second is told: its way out takes the file out of the commit too.
func inCommits(x sio.IO, work string, to target, taken []checks.Taken, chat string) (checks.Sends, error) {
	id, err := x.VCS.Tip(work)
	if err != nil {
		return checks.Sends{}, err
	}
	s, err := checks.PushTakes(x, to.remote, id, "", chat)
	if err != nil {
		return s, err
	}
	s.Taken, s.Maybe = append(s.Taken, s.Maybe...), nil // the push has just asked the remote
	for _, e := range taken {
		if !slices.ContainsFunc(s.Taken, func(o checks.Taken) bool { return o.Rule == e.Rule }) {
			s.Taken = append(s.Taken, e)
		}
	}
	return s, nil
}

// goesOut gives what the look at the files of a push stops, and what it only tells, by the level of each rule. then ends each remedy.
func goesOut(x sio.IO, s checks.Sends, chat, then string) (stop, warns []cli.Note) {
	if cause, remedy := s.Doubt(); cause != "" {
		warns = append(warns, cli.Note{Cause: cause, Remedy: remedy})
	}
	for i, e := range slices.Concat(s.Taken, s.Maybe) {
		n := cli.Note{Cause: e.Cause, Remedy: e.Remedy + then}
		switch level := checks.AtPush(x, e.Rule, chat); {
		case level == "off" || level == "info":
		case level == "warning" || i >= len(s.Taken):
			warns = append(warns, n)
		default: // an error stops a push too
			stop = append(stop, n)
		}
	}
	return stop, warns
}

// checked checks the merge commit id, which is checked out, as gate says.
func checked(x sio.IO, work string, to target, id string, untracked []string) (cli.Answer, string) {
	main, base := to.main, to.base
	changed, err := x.VCS.Changed(base + ".." + id) // of the commits: the tree had no other change when the push began
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot list the changed files ("+gitwords.Line(err)+")", "se push again"), ""
	}
	changed = slices.Compact(slices.Sorted(slices.Values(slices.Concat(changed, untracked))))
	asked := x
	asked.VCS = compared{x.VCS, base, slices.Clone(changed)}
	// Every error that is open stops the push, and the answer names them all: the person repairs them in one go.
	var stop []cli.Note
	var details []string
	changed = slices.DeleteFunc(changed, func(p string) bool { return slices.Contains(untracked, p) })
	chat := x.Harness.Caller(x.Env).Chat
	taken, err := checks.Takes(x, base, changed, checks.AllowedIn(x, chat)) // a commit that no rule saw
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot list the files of the merge ("+gitwords.Line(err)+")", "se push again"), ""
	}
	for i := range taken {
		taken[i].Remedy += "; commit"
	}
	look := checks.Sends{Taken: taken, All: true}
	if to.remote != "" { // else nothing goes out
		if look, err = inCommits(x, work, to, taken, chat); err != nil {
			return cli.Fail(errid.VcGit, "cannot list the files of the commits ("+gitwords.Line(err)+")", "se push again"), ""
		}
	}
	refused, warns := goesOut(x, look, chat, "; then se push")
	stop = append(stop, refused...)
	lost, unseen, err := checks.Lost(asked, checks.Span{Remote: to.remote, From: base, To: id, Here: true})
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot tell what the push of "+work+" loses ("+gitwords.Line(err)+")", "se push again"), ""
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
	notes = append(notes, warns...)
	lost, told := losing(lost)
	stop, notes = append(stop, blocking(lost)...), append(notes, told...)
	if unseen > 0 {
		cause, remedy := checks.NotCompared(unseen, to.remote)
		notes = append(notes, cli.Note{Cause: cause, Remedy: remedy})
	}
	if r.Blocking, err = still(x, r.Blocking); err != nil {
		return cli.Fail(errid.StateRead, "cannot read the findings of the tests ("+err.Error()+")", "se push again"), ""
	}
	if slices.ContainsFunc(taken, func(e checks.Taken) bool { return e.Rule == checks.RetroName }) { // one word for a retro is enough
		r.Blocking = slices.DeleteFunc(r.Blocking, func(f checks.Finding) bool { return f.Rule == string(errid.RetroTracked) })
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
	if r.Waits != "" && !to.blessed { // after this push the look is forgotten: so the person says yes before it
		stop = append(stop, cli.Note{Cause: r.Waits, Remedy: "the person reads them and runs se fits --yes in a terminal of their own"})
	}
	if len(stop) > 0 {
		return cli.RefuseAll(errid.LandPushBlocked, "stop the push", "fix each one below, commit, then se push", stop).Log(details...), ""
	}
	a := cli.Result(line(id, main, r, said) + own.line)
	if r.Waits != "" {
		a = a.Warn(r.Waits, "the person reads them with the work; the bless of the card is the yes, or se fits --yes")
	}
	for _, n := range notes {
		a = a.Warn(n.Cause, n.Remedy)
	}
	if set := chatRules(x); len(set) > 0 {
		a = a.Warn("this push counted settings of the chat: "+strings.Join(set, "; ")+". The merge commit names them, and a release counts only the settings of the project",
			"repair what they hide before the release, or let the person set the rule for the project, with --project")
	}
	return r.Tell(a), id
}

// chatRules gives the settings of the rules that hold for this chat only, each with who set it and why.
func chatRules(x sio.IO) []string {
	in := state.Read(x, checks.Settings(), x.Harness.Caller(x.Env).Chat)
	var out []string
	for _, key := range slices.Sorted(maps.Keys(checks.Settings())) {
		scope, by, why := in.Who(key)
		if scope != "chat" {
			continue
		}
		v, _ := in.Get(key)
		s := fmt.Sprintf("%s = %v", key, v.Value)
		if who := strings.Join(slices.DeleteFunc([]string{by, why}, func(s string) bool { return s == "" }), ": "); who != "" {
			s += " (" + who + ")"
		}
		out = append(out, s)
	}
	return out
}

// compared is Git with its answer to what differs from the commit base: the merge stays as it is while the checks read it.
type compared struct {
	sio.VersionControl
	base  string
	paths []string
}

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

// tested runs the tests that the merged tree id affects (C19, C10) and the test command of the project, compares
// the code with the elements when that is a green point, and answers what the push says of them, or why they do not let it
// through.
func tested(x sio.IO, main, work, base, id string, changed []string) (said string, own ownTests, notes []cli.Note, no *cli.Answer) {
	stop := func(a cli.Answer) (string, ownTests, []cli.Note, *cli.Answer) { return said, own, nil, &a }
	command, err := testsel.Command(x)
	if err != nil {
		return stop(cli.Fail(errid.TestselFailed, "cannot read which command runs the project's tests ("+err.Error()+")", "se state says what is wrong with the process; then se push again"))
	}
	code := "" // the code on which the command passed
	if command != "" {
		ran, on, red, err := testsel.RunCommand(x, command, false)
		code = on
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
	left, err := testsel.Filtered(x, changed)
	if err != nil {
		return stop(cli.Fail(errid.TestselFailed, "cannot read what the environment leaves out of the tests ("+err.Error()+")", "se push again"))
	}
	passed := command != "" && len(own.stop) == 0
	listed, err := testsel.Checks(x, changed, testsel.WithChange, testsel.WithPush)
	if err != nil {
		return stop(cli.Refuse(errid.TestselFailed, "cannot run the checks of the project ("+err.Error()+")", "correct "+testsel.ListPath+", then se push"))
	}
	if l := listed.Line(); l != "" {
		said += ", " + l
	}
	for _, n := range listed.Red {
		own.stop = append(own.stop, cli.Note{Cause: n.Cause, Remedy: n.Remedy + ", commit, then se push"})
	}
	green, told, err := testsel.GreenPoint(x, run, changed, passed)
	if id, cause, remedy, ok := api.AsRefusal(err); ok { // as of a process model that does not load
		return stop(cli.Refuse(id, cause, remedy))
	}
	if err != nil {
		return stop(cli.Fail(errid.TestselFailed, "cannot compare the code with the elements ("+err.Error()+")", "make go list ./... run in each Go module, then se push"))
	}
	told = append(told, left...)
	own.stop = append(own.stop, blocking(green)...)
	for _, f := range green {
		if f.Severity == "warning" {
			told = append(told, cli.Note{Cause: "warning " + f.Rule + " in " + at(f) + ": " + f.Cause, Remedy: f.Remedy})
		}
	}
	switch why := run.Unproven(changed); {
	case command != "": // it ran the tests, whatever SE's own runner of the language says
		if passed {
			switch moved, err := testsel.AllPass(x, code); {
			case err != nil:
				return stop(cli.Fail(errid.StateWrite, "cannot close the findings of the tests ("+err.Error()+")", "se push again"))
			case moved != nil:
				told = append(told, *moved)
			}
		}
		return said, own, append(run.Quiet(), told...), nil
	case len(run.Stopped) > 0: // nobody knows whether the tests pass
		return stop(cli.Refuse(errid.TestselStopped, strings.Join(run.Stopped, "; ")+" (on the merged tree)",
			"merge "+main+" into "+work+", make se test run them, or name the command that runs them: "+testsel.SetCommand+"; commit, then se push"))
	case why != "":
		return said, own, append(append(run.Quiet(), cli.Note{Cause: why, Remedy: testsel.SetCommand}), told...), nil
	}
	return said, own, append(run.Notes, told...), nil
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

// number is the number of the next push to dev: one more than the last `SE-Push-Dev:` trailer of pushes (E9 counts them).
func number(pushes []sio.Commit) int {
	n := 0
	for _, c := range pushes {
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

// losing parts what a push loses in what stops it and what it only tells: what goes on purpose, and what a branch of work deletes.
func losing(fs []checks.Finding) (stop []checks.Finding, told []cli.Note) {
	for _, f := range fs {
		if f.Severity == "critical" || f.Severity == "error" {
			stop = append(stop, f)
		} else {
			told = append(told, cli.Note{Cause: "this push loses something: " + f.Cause, Remedy: f.Remedy})
		}
	}
	return stop, told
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
