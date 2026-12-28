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
	"se/internal/templates"
	"se/internal/testsel"
)

// PushWork pushes the committed work of the project (push/package from a session with no package, and se push): the branch
// that is checked out, as Push does. With into, the word after --into, the work lands in that branch, as Into does. The
// default branch itself, or the one that work lands in, goes to the remote as it is when the remote does not have it yet, as
// in a project that had no remote until now: then every file is checked. With no remote it says how to add one.
func PushWork(x sio.IO, schema state.Schema, into string) cli.Answer {
	if state.Mode(x) != "SE" {
		return state.Foreign(x, "SE does not push here", "push with git")
	}
	to, err := state.Target(x, "") // where work lands when nobody names a branch
	if err != nil {
		return cli.Refuse(errid.VcDefaultNone, vcs.Line(err), "name it with git config init.defaultBranch <branch>, then se push")
	}
	remote := to.Remote
	work, err := x.VCS.Branch()
	flow := state.Flow(x.VCS)
	into = strings.TrimSpace(into)
	if v, _ := state.Read(x, schema, "").Get(releaseBranch); err == nil && v.Value == work {
		return cli.Refuse(errid.CliUsage, "only se release writes "+work+", the release branch", "git switch to your work branch, then se push; a person runs se release")
	}
	if into == work && to.Own(work) { // its own name: a plain push
		into = ""
	}
	if err == nil && !flow && remote != "" && into == "" && !to.Own(work) { // on the branch that work lands in, a push is a landing (F26.a)
		into = work
	}
	first := err == nil && !flow && remote != "" && (into == "" || into == work) && !to.Own(work)
	if first {
		there, err := fetched(x.VCS, work, remote)
		if err != nil {
			return cli.Refuse(errid.LandRemoteSilent, "cannot read "+work+" of "+remote+" ("+vcs.Line(err)+")", "make it answer, then se push")
		}
		if here, err := x.VCS.Tip("HEAD"); err == nil && there == here {
			return left(x, cli.Result("nothing to push"), remote, work, done)
		}
		first = there == ""
	}
	if !first {
		_ = checks.First(x, checks.SmallTree) // Push refuses while the findings are not known, and names the check
		if into != "" {
			return left(x, Into(x, schema, into), remote, into, done)
		}
		a := Push(x, schema)
		if flow {
			return left(x, a, remote, "", "next: "+state.HandIn)
		}
		next := to.Branch + " is as before: " + state.IntoMain + to.Branch + " lands the work there, when the person wants it"
		if ahead, err := x.VCS.Unpushed("refs/remotes/"+remote+"/"+to.Branch, "HEAD"); err == nil && len(ahead) == 0 {
			next = to.Branch + " has the work too; " + done
		}
		return left(x, a, remote, "", next)
	}
	main := work
	head, err := x.VCS.Head("HEAD")
	if err != nil {
		return cli.Refuse(errid.LandNothing, "no commit to push", "end a step with se <step>, then se push")
	}
	paths, err := x.VCS.Files("HEAD")
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot list the files to push ("+vcs.Line(err)+")", "se push again")
	}
	if err := checks.First(x, 0); err != nil {
		return cli.Fail(errid.ChecksFailed, "cannot check the project ("+err.Error()+")", "se check --all, then se push")
	}
	r, closed, err := checks.Landing(x, paths, "")
	if err != nil {
		return cli.Fail(errid.ChecksFailed, "cannot check the work ("+err.Error()+")", "se push again")
	}
	stop := append(closed, blocking(r.Blocking)...)
	if ps, err := checks.Handovers(x, paths, ""); err != nil {
		return cli.Fail(errid.VcGit, "cannot list the files to push ("+vcs.Line(err)+")", "se push again")
	} else if len(ps) > 0 { // HND1
		cause, remedy := checks.HandoverRefusal(ps)
		stop = append(stop, cli.Note{Cause: cause, Remedy: remedy + ", commit, then se push"})
	}
	if cause, remedy := templates.Home(x.Files, paths); cause != "" { // PS2.4
		stop = append(stop, cli.Note{Cause: cause, Remedy: remedy + "; commit, then se push"})
	}
	if len(stop) > 0 {
		return tally(cli.RefuseAll(errid.LandPushBlocked, "stop the push", "fix each one below, commit, then se push", stop), main, r.Blocking)
	}
	if no := kept(x, remote, main, "se push"); no != nil {
		return *no
	}
	if err := x.VCS.Push(remote, main); err != nil {
		return cli.Refuse(errid.LandRemoteRefused, fmt.Sprintf("%s does not take %s: %s", remote, main, vcs.Line(err)), "fix what the remote names, then se push")
	}
	return left(x, r.Tell(cli.Result(fmt.Sprintf("pushed %.7s to %s/%s: no open error", head.ID, remote, main))), remote, main, done)
}

// done says that a push is the whole push.
const done = "nothing is left to do for this push"

// left adds to the answer of a push what an agent asks Git for otherwise: what the remote holds, the branch that is
// checked out, what is not committed, and what comes next. to is the branch of the remote that has the work; "" for the one
// that is checked out.
func left(x sio.IO, a cli.Answer, remote, to, next string) cli.Answer {
	if a.Kind != cli.Done || remote == "" {
		return a
	}
	work, err := x.VCS.Branch()
	if err != nil {
		return a
	}
	if to == "" { // after the push: one that was ended half way had no branch checked out
		to = work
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
