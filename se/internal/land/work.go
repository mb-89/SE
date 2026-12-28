package land

import (
	"fmt"
	"strings"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/vcs"
	"se/internal/state"
	"se/internal/testsel"
)

// PushWork pushes the committed work of the project (push/package from a session with no package, and se push): the branch
// that is checked out, as Push does. With into, the word after --into, the work lands in that branch, as Into does. The
// default branch itself, or the one that work lands in, goes to the remote only when the remote does not have it yet, as in
// a project that had no remote until now, or by its name: then the files that the remote lacks are checked. With no remote it
// says how to add one.
func PushWork(x sio.IO, schema state.Schema, into string) cli.Answer {
	if state.Mode(x) != "SE" {
		return state.Foreign(x, "SE does not push here", "push with git")
	}
	to, err := state.Target(x, into)
	if err != nil {
		return cli.Refuse(errid.VcDefaultNone, vcs.Line(err), "name it with git config init.defaultBranch <branch>, then se push")
	}
	remote := to.Remote
	work, err := x.VCS.Branch()
	flow := state.Flow(x.VCS)
	own, _ := state.Target(x, "") // where work lands when nobody names a branch
	itself := err == nil && !flow && (into == "" && !to.Own(work) || into == work && !own.Own(work))
	if !itself {
		_ = checks.First(x, checks.SmallTree) // Push refuses while the findings are not known, and names the check
		if into != "" && into != work {
			return left(x, Into(x, schema, into), remote, into, done)
		}
		a := Push(x, schema)
		if flow {
			return left(x, a, remote, work, "next: "+state.HandIn)
		}
		return left(x, a, remote, work, own.Branch+" is as before: "+state.IntoMain+own.Branch+" lands the work there, when the person wants it")
	}
	main := work
	if remote == "" {
		return cli.Refuse(errid.LandRemoteNone, "the project has no remote: the work is committed on this machine only", state.RemoteOffer)
	}
	head, err := x.VCS.Head("HEAD")
	if err != nil {
		return cli.Refuse(errid.LandNothing, "no commit to push", "end a step with se <step>, then se push")
	}
	far, err := x.VCS.Head(remote + "/" + main)
	if err == nil && far.ID == head.ID {
		return left(x, cli.Result("nothing to push"), remote, main, done)
	}
	if into == "" {
		switch there, err := fetched(x.VCS, main, remote); {
		case err != nil:
			return cli.Refuse(errid.LandRemoteSilent, "cannot read "+main+" of "+remote+" ("+vcs.Line(err)+")", "make it answer, then se push")
		case there != "":
			return Push(x, schema) // it names the two ways on
		}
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
	r, err := checks.Blocking(x, paths)
	if err != nil {
		return cli.Fail(errid.ChecksFailed, "cannot check the work ("+err.Error()+")", "se push again")
	}
	if len(r.Blocking) > 0 {
		return cli.RefuseAll(errid.LandPushBlocked, "stop the push", "fix each one below, commit, then se push", blocking(r.Blocking))
	}
	if err := x.VCS.Push(remote, main); err != nil {
		return cli.Refuse(errid.LandRemoteRefused, fmt.Sprintf("%s does not take %s: %s", remote, main, vcs.Line(err)), "fix what the remote names, then se push")
	}
	return left(x, r.Tell(cli.Result(fmt.Sprintf("pushed %.7s to %s/%s: no open error", head.ID, remote, main))), remote, main, done)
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
