package land

import (
	"fmt"
	"strings"

	"se/internal/checks"
	"se/internal/checks/joinloss"
	"se/internal/checks/store"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/vcs/gitwords"
	"se/internal/state"
	"se/internal/testsel/words"
)

// PushWork pushes the committed work of the project (push/package from a session with no package, and se push): on a work
// branch as Push does, and in a project that se-flow manages on every branch. On the default branch, the work of a project that had no remote until now, it checks the
// files that the remote lacks and pushes the branch. With no remote it says how to add one.
// bump, "" for none, raises the version, on a work branch only.
func (l Land) PushWork(x sio.IO, schema state.Schema, bump string, verify Verify) cli.Answer {
	return answered(func(end ender) cli.Answer { return l.pushWork(end, x, schema, bump, verify) })
}

func (l Land) pushWork(end ender, x sio.IO, schema state.Schema, bump string, verify Verify) cli.Answer {
	if state.Mode(x) != "SE" {
		return state.Foreign(x, "SE does not push here", "push with git")
	}
	main, remote, err := x.VCS.DefaultBranch()
	end.must(err, cli.Refuse, errid.VcDefaultNone, "", "name it with git config init.defaultBranch <branch>, then se push")
	work, err := x.VCS.Branch()
	flow := managed(end, x)
	if err != nil || work != main || flow {
		_ = checks.First(x, false) // Push refuses while the findings are not known, and names the check
		a := l.Push(x, schema, bump, verify)
		if flow {
			return left(x, a, remote, work, "next: "+state.HandIn)
		}
		return left(x, a, remote, main, done)
	}
	end.when(bump != "", cli.Refuse(errid.VcBranchDefault, "on "+main+": the version rises on a work branch only", "git switch -c <name>, then se push --bump "+bump))
	end.when(remote == "", noRemote())
	head, err := x.VCS.Head("HEAD")
	end.must(err, cli.Refuse, errid.LandNothing, "no commit to push", "end a step with se <step>, then se push")
	far, err := x.VCS.Head(remote + "/" + main)
	end.git(found(err), "read "+remote+"/"+main, "se push")
	if far.ID == head.ID {
		return left(x, cli.Result("nothing to push"), remote, main, done)
	}
	readable(end, x, schema, "se push")
	paths, err := x.VCS.Files("HEAD")
	if err == nil && far.ID != "" {
		paths, err = x.VCS.Changed(far.ID)
	}
	end.git(err, "list the files to push", "se push")
	end.must(checks.First(x, true), cli.Fail, errid.ChecksFailed, "cannot check the project", "se check --all, then se push")
	end.must(Machinery(x, verify), cli.Fail, errid.ChecksFailed, "cannot keep what SE found of its own files", "se push again")
	r, err := checks.Blocking(x, paths)
	end.must(err, cli.Fail, errid.ChecksFailed, "cannot check the work", "se push again")
	stop, unseen := r.Blocking, 0
	if far.ID != "" {
		var lost []store.Finding
		lost, unseen, err = joinloss.LostInJoins(x, joinloss.Span{Remote: remote, From: far.ID, To: head.ID})
		end.git(err, "compare the joins of "+main+" with their parents", "se push")
		stop = append(stop, lost...)
	}
	end.when(len(stop) > 0, cli.RefuseAll(errid.LandPushBlocked, "stop the push", "fix each one below, commit, then se push", blocking(stop)))
	kept(end, x, remote, main, "se push")
	if err := x.VCS.Push(remote, main); err != nil {
		return cli.Refuse(errid.LandRemoteRefused, fmt.Sprintf("%s does not take %s: %s", remote, main, gitwords.Line(err)), "fix what the remote names, then se push")
	}
	a := cli.Result(fmt.Sprintf("pushed %.7s to %s/%s: no open error", head.ID, remote, main))
	if unseen > 0 {
		a = a.Warn(joinloss.NotCompared(unseen, remote))
	}
	return left(x, r.Tell(a), remote, main, done)
}

// managed says whether se-flow manages the project. It halts where nobody knows it: then nobody knows which branch a push may write.
func managed(end ender, x sio.IO) bool {
	flow, err := state.Flow(x.VCS)
	end.git(err, "read whether se-flow manages this project", "se push")
	return flow
}

func noRemote() cli.Answer {
	return cli.Refuse(errid.LandRemoteNone, "the project has no remote: the work is committed on this machine only", state.RemoteOffer)
}

// readable halts an act that counts on the settings in force when one of their files does not read: the defaults would count then, and
// a rule that the person made an error would be none.
func readable(end ender, x sio.IO, schema state.Schema, again string) {
	end.must(state.Read(x, schema, x.Harness.Caller(x.Env).Chat).Unread(), cli.Refuse, errid.SettingsFileUnreadable,
		"cannot read the settings", "fix the file that the line names, then "+again)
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
	untracked, dirty, no := local(x.VCS)
	if err != nil || no != nil {
		return a
	}
	files := "every file is committed"
	if open := append(dirty, untracked...); len(open) > 0 {
		files = "not committed, so not pushed: " + words.Brief(open)
	}
	a.Result = fmt.Sprintf("%s\n%s/%s holds every commit of %s; you are on %s; %s; %s",
		strings.TrimSpace(a.Result), remote, to, work, work, files, next)
	return a
}
