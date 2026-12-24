package land

import (
	"fmt"
	"strings"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/vcs"
	"se/internal/learn"
	"se/internal/state"
	"se/internal/testsel"
)

// PushWork pushes the committed work of the project (push/package from a session with no package, and se push): on a work
// branch as Push does, and in a project that se-flow manages on every branch. On the default branch, the work of a project that had no remote until now, it checks the
// files that the remote lacks and pushes the branch. With no remote it says how to add one.
// bump, "" for none, raises the version, on a work branch only.
func PushWork(x sio.IO, schema state.Schema, bump string) cli.Answer {
	if state.Mode(x) != "SE" {
		return state.Foreign(x, "SE does not push here", "push with git")
	}
	kept, notes := scripts(x)
	a := pushWork(x, schema, bump)
	if a.Kind == cli.Done && kept != "" {
		a.Result = kept + "\n" + a.Result
	}
	for _, n := range notes {
		a = a.Warn(n.Cause, n.Remedy)
	}
	return a
}

// scripts commits the one-off scripts of the session before the push (F54.e), and gives the line for the answer; "" for
// none. In a project that se-flow manages it does so only on the branch of a card. Scripts that it cannot commit stay
// where they are and stop no push; a warning names each file that holds private data.
func scripts(x sio.IO) (string, []cli.Note) {
	if branch, err := x.VCS.Branch(); err != nil || state.Flow(x.VCS) && !state.CardBranch(branch) {
		return "", nil
	}
	r, err := learn.RecordScripts(x)
	if err != nil {
		return "", []cli.Note{{Cause: "the one-off scripts of the session are not committed (" + vcs.Line(err) + ")", Remedy: "repair what the cause names, then se push"}}
	}
	var notes []cli.Note
	for _, h := range r.Held {
		switch {
		case h.Link:
			notes = append(notes, cli.Note{Cause: sio.ScratchDir + h.File + " is left alone: " + h.Why, Remedy: "put a copy there when it belongs to the scripts"})
		case h.Private:
			notes = append(notes, cli.Note{Cause: sio.ScratchDir + h.File + " is not committed: " + h.Why, Remedy: "take it out of the file, then se push; or delete the file"})
		}
	}
	if r.Commit == "" {
		return "", notes
	}
	return "committed first, for the field report: " + r.Line(), notes
}

// pushWork is PushWork for the commits that are there.
func pushWork(x sio.IO, schema state.Schema, bump string) cli.Answer {
	main, remote, err := x.VCS.DefaultBranch()
	if err != nil {
		return cli.Refuse(errid.VcDefaultNone, vcs.Line(err), "name it with git config init.defaultBranch <branch>, then se push")
	}
	work, err := x.VCS.Branch()
	flow := state.Flow(x.VCS)
	if err != nil || work != main || flow {
		_ = checks.First(x, checks.SmallTree) // Push refuses while the findings are not known, and names the check
		a := Push(x, schema, bump)
		if flow {
			return left(x, a, remote, work, "next: "+state.HandIn)
		}
		return left(x, a, remote, main, done)
	}
	if bump != "" {
		return cli.Refuse(errid.VcBranchDefault, "on "+main+": the version rises on a work branch only", "git switch -c <name>, then se push --bump "+bump)
	}
	if remote == "" {
		return cli.Refuse(errid.LandRemoteNone, "the project has no remote: the work is committed on this machine only", state.RemoteOffer)
	}
	head, err := x.VCS.Head("HEAD")
	if err != nil {
		return cli.Refuse(errid.LandNothing, "no commit to push ("+vcs.Line(err)+")", "end a step with se <step>, then se push")
	}
	far, err := x.VCS.Head(remote + "/" + main)
	if err == nil && far.ID == head.ID {
		return left(x, cli.Result("nothing to push"), remote, main, done)
	}
	paths, err := x.VCS.Files("HEAD")
	if err == nil && far.ID != "" {
		paths, err = x.VCS.Changed(far.ID)
	}
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot list the files to push ("+vcs.Line(err)+")", "se push again")
	}
	if err := checks.First(x, 0); err != nil {
		return cli.Fail(errid.ChecksFailed, "cannot check the project ("+err.Error()+")", "se check --all, then se push")
	}
	if err := Machinery(x); err != nil {
		return cli.Fail(errid.ChecksFailed, "cannot keep what SE found of its own files ("+err.Error()+")", "se push again")
	}
	r, err := checks.Blocking(x, paths)
	if err != nil {
		return cli.Fail(errid.ChecksFailed, "cannot check the work ("+err.Error()+")", "se push again")
	}
	unseen := 0
	if far.ID != "" {
		var lost []checks.Finding
		lost, unseen, err = checks.LostInJoins(x, checks.Span{Remote: remote, From: far.ID, To: head.ID})
		if err != nil {
			return cli.Fail(errid.VcGit, "cannot compare the joins of "+main+" with their parents ("+vcs.Line(err)+")", "se push again")
		}
		r.Blocking = append(r.Blocking, lost...)
	}
	if len(r.Blocking) > 0 {
		return cli.RefuseAll(errid.LandPushBlocked, "stop the push", "fix each one below, commit, then se push", blocking(r.Blocking))
	}
	if no := kept(x, remote, main, "se push"); no != nil {
		return *no
	}
	if err := x.VCS.Push(remote, main); err != nil {
		return cli.Refuse(errid.LandRemoteRefused, fmt.Sprintf("%s does not take %s: %s", remote, main, vcs.Line(err)), "fix what the remote names, then se push")
	}
	a := cli.Result(fmt.Sprintf("pushed %.7s to %s/%s: no open error", head.ID, remote, main))
	if unseen > 0 {
		a = a.Warn(checks.NotCompared(unseen, remote))
	}
	return left(x, r.Tell(a), remote, main, done)
}

// done says that a push is the whole push.
const done = "nothing is left to do for this push"

// left adds to the answer of a push what an agent asks Git for otherwise: what the remote holds, the branch that is
// checked out, what is not committed, and what comes next. to is the branch of the remote that has the work.
func left(x sio.IO, a cli.Answer, remote, to, next string) cli.Answer {
	if a.Kind != cli.Done || remote == "" {
		return a
	}
	work, err := x.VCS.Branch()
	if err != nil {
		return a
	}
	untracked, dirty, err := local(x.VCS)
	if err != nil {
		return a
	}
	files := "every file is committed"
	if open := append(dirty, untracked...); len(open) > 0 {
		files = "not committed, so not pushed: " + testsel.Brief(open)
	}
	a.Result = fmt.Sprintf("%s\n%s/%s holds every commit of %s; you are on %s; %s; %s",
		strings.TrimSpace(a.Result), remote, to, work, work, files, next)
	return a
}
