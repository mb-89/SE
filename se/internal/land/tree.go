package land

import (
	"errors"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/cli"
	"se/internal/errid"
	doors "se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/vcs"
	"se/internal/io/vcs/gitwords"
	"se/internal/state"
	"se/internal/testsel"
)

// A push and a release check a merged tree in the person's own working tree. Each can be ended at any moment, so the
// record state.UnderWay says what has to come back, and the next push or release puts it back first.

// inTree runs do, which has the working tree for itself, for the command again: it puts back what a command before it
// left half way, and at the end what do moved.
func inTree(x sio.IO, again string, do func() cli.Answer) cli.Answer {
	free, held, why := lock(x)
	if held {
		return cli.Refuse(errid.LandBusy, "another se push or se release works in this folder", "wait until it ends, then "+again)
	}
	defer free()
	told, left, no := putBack(x, again)
	if no != nil {
		return tell(*no, left)
	}
	a := do()
	_, more, no := putBack(x, again)
	left = append(left, more...)
	if no != nil { // the answer still says what was done
		no.Note.Cause, no.Each = a.Result+a.Note.Cause+"; "+no.Note.Cause, a.Each
		return tell(*no, left)
	}
	if told != "" && a.Kind == cli.Done {
		a.Result = told + "; " + a.Result
	} else if told != "" {
		a.Note.Cause = told + "; " + a.Note.Cause
	}
	if why != nil {
		left = append(left, cli.Note{Cause: "nothing keeps another se push or se release out of this folder meanwhile (" + why.Error() + ")", Remedy: "run one at a time here"})
	}
	return tell(a, left)
}

// tell adds the notes to the answer. A refusal prints no warning, so it takes them into its own line.
func tell(a cli.Answer, notes []cli.Note) cli.Answer {
	for _, n := range notes {
		if a.Kind == cli.Done {
			a = a.Warn(n.Cause, n.Remedy)
		} else {
			a.Note.Cause, a.Note.Remedy = a.Note.Cause+"; "+n.Cause, a.Note.Remedy+"; "+n.Remedy
		}
	}
	return a
}

// halt gives the answer that ends a command, as a function does whose caller goes on with none.
func halt(a cli.Answer) *cli.Answer { return &a }

// many counts what one or more names: "1 file stays", "2 files stay".
func many(n int, one, more string) string {
	if n == 1 {
		more = one
	}
	return strconv.Itoa(n) + " " + more
}

// remoteOf gives the remote of the name; the empty one when there is none, or only a bare URL.
func remoteOf(g sio.VersionControl, name string) (r sio.Remote, err error) {
	rs, err := g.Remotes()
	if i := slices.IndexFunc(rs, func(r sio.Remote) bool { return r.Name == name }); i >= 0 {
		r = rs[i]
	}
	return r, err
}

// topOf gives the top folder of the working tree of x; the Git door that x has knows it.
func topOf(x sio.IO) string {
	if g, ok := doors.As[interface{ Top() string }](x.VCS, doors.Call{Thing: "vcs", Name: "Top"}); ok {
		return g.Top()
	}
	return vcs.Top(x.Dir)
}

// lock takes the working tree for this process; the system gives it free when the process ends, however it ends. With no
// door it takes nothing. On a disk with no locks it does not either, and why says it.
func lock(x sio.IO) (free func(), held bool, why error) {
	free = func() {}
	door, ok := doors.As[interface {
		TryLock(path string) (unlock func(), held bool, err error)
	}](x.OS, doors.Call{Thing: "project-files", Name: "TryLock", Changes: true})
	if !ok || x.Dir == "" {
		return free, false, nil
	}
	const p = state.UnderWayPath + ".lock"
	if _, err := x.Files.Head(p, "the lock of se push and se release", owner); err != nil {
		return free, false, err
	}
	unlock, held, err := door.TryLock(filepath.Join(topOf(x), filepath.FromSlash(p)))
	if held || err != nil {
		return free, held, err
	}
	return unlock, false, nil
}

// mark writes the record.
func mark(x sio.IO, u state.UnderWay) error {
	b, err := yaml.Marshal(u)
	if err != nil {
		return err
	}
	return x.Files.Write(state.UnderWayPath, b, owner)
}

// noMark answers that the record is not written.
func noMark(err error, again string) cli.Answer {
	return cli.Fail(errid.StateWrite, "cannot write "+state.UnderWayPath+" ("+err.Error()+")", again+" again")
}

// putBack checks out what the record names, gives back the uncommitted changes, and removes the record. What a person
// did since then stays: it stops where that would be lost, and names the way out. told says what came back, "" when no
// record was there. left names what is not in the tree: a file that the tests or a person changed meanwhile and that is
// in the way goes into a commit of its own, on no branch.
func putBack(x sio.IO, again string) (told string, left []cli.Note, no *cli.Answer) {
	refuse := func(a cli.Answer) (string, []cli.Note, *cli.Answer) { return "", left, &a }
	u, ok, err := state.ReadUnderWay(x.Files)
	if err != nil {
		return refuse(cli.Fail(errid.StateRead, err.Error(), again))
	}
	if !ok {
		return "", nil, nil
	}
	on, err := x.VCS.Branch()
	if err != nil { // no branch is checked out
		c, err := x.VCS.Head("HEAD")
		if err != nil {
			return refuse(cli.Fail(errid.VcGit, "cannot read HEAD ("+gitwords.Line(err)+")", again))
		}
		if first, _, _ := strings.Cut(c.Message, "\n"); c.ID != u.At && first != u.Making && !onBranch(x.VCS, c.ID) {
			return refuse(cli.Refuse(errid.LandHalfWay, "a push was ended half way, and the commit "+c.ID[:7]+" was made since then on no branch",
				"git branch <name> "+c.ID[:7]+", git checkout "+u.Branch+", then "+again))
		}
		// With nothing put aside no local change can be in the way of one: git moves no file that has a change, and says so.
		if len(u.Aside) > 0 || !ofAPush(u) || x.VCS.Checkout(u.Branch) != nil {
			var no *cli.Answer
			if left, no = backWith(x, u, again); no != nil {
				return refuse(*no)
			}
		}
		on = u.Branch
	}
	told = "a push was ended half way: " + on + " is checked out"
	if len(u.Aside) > 0 {
		switch err := x.VCS.Unstash(); {
		case err == nil:
			told += ", and the uncommitted changes of " + u.Branch + " are back"
		case !errors.Is(err, sio.ErrNotFound):
			return refuse(cli.Fail(errid.LandPutBack, "cannot give back the uncommitted changes of "+u.Branch+" ("+gitwords.Line(err)+")",
				"commit the changed files, then git stash pop; after a conflict solve it, commit, then git stash drop; then "+again))
		default: // they never left, or the person took them back, or the folder has another name now
			_, dirty, err := local(x.VCS)
			gone := slices.DeleteFunc(slices.Clone(u.Aside), func(p string) bool { return slices.Contains(dirty, p) })
			if err != nil {
				return refuse(cli.Fail(errid.VcGit, "cannot list the local changes ("+gitwords.Line(err)+")", again))
			}
			if len(gone) > 0 {
				left = append(left, cli.Note{Cause: testsel.Brief(gone) + " had uncommitted changes that this folder does not show, nor a stash that SE made here",
					Remedy: "git stash list, when you miss them"})
			}
		}
	}
	if err := x.Files.Remove(state.UnderWayPath, owner); err != nil {
		return refuse(cli.Fail(errid.StateWrite, "cannot remove "+state.UnderWayPath+" ("+err.Error()+")", again))
	}
	return told, left, nil
}

// onBranch says whether a branch holds the commit id: then no checkout loses it.
func onBranch(g sio.VersionControl, id string) bool {
	tips, err := g.Tips()
	if err != nil {
		return false
	}
	for _, tip := range tips {
		if in, err := holds(g, tip, id); err == nil && in {
			return true
		}
	}
	return false
}

// backWith checks out the branch of u again, where a local change can be in the way: that one goes into a commit of its own.
func backWith(x sio.IO, u state.UnderWay, again string) (left []cli.Note, no *cli.Answer) {
	untracked, dirty, err := local(x.VCS)
	if err == nil {
		_, dirty, err = unmade(x, untracked, dirty)
	}
	if err != nil {
		return nil, halt(cli.Fail(errid.VcGit, "cannot list the local changes ("+gitwords.Line(err)+")", again))
	}
	keep := func() {
		if id, err := x.VCS.Commit("changed while "+again+" ran", nil, dirty); err != nil {
			left = append(left, cli.Note{Cause: testsel.Brief(dirty) + " changed while the push ran, and no commit holds that change (" + gitwords.Line(err) + ")", Remedy: "look at them with git status"})
		} else {
			left = append(left, cli.Note{Cause: testsel.Brief(dirty) + " changed while the push ran; the tree is as before it, and the commit " + id[:7] + " holds that change",
				Remedy: "git show " + id[:7] + ", and git checkout " + id[:7] + " -- <file> to take a file from it"})
		}
	}
	if slices.ContainsFunc(dirty, func(p string) bool { return slices.Contains(u.Aside, p) }) {
		keep()
	}
	err = x.VCS.Checkout(u.Branch)
	if err != nil && len(dirty) > 0 && left == nil {
		keep()
		err = x.VCS.Checkout(u.Branch)
	}
	if err != nil {
		return left, halt(cli.Fail(errid.LandPutBack, "cannot check out "+u.Branch+" again ("+gitwords.Line(err)+")",
			"git merge --abort, if a merge is open; git checkout "+u.Branch+"; then "+again))
	}
	return left, nil
}

// level reads the remote's branch and gives the commit that a merge into the branch starts from: the remote's when it
// holds the local one, else the local one; "" when neither side has the branch. far is the remote's commit, "" for none.
// apart: each side has commits that the other lacks.
func level(g sio.VersionControl, branch, remote string) (base, far string, apart bool, err error) {
	near, err := g.Tip("refs/heads/" + branch)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return "", "", false, err
	}
	if r, err := remoteOf(g, remote); err != nil || r.Name == "" {
		return near, "", false, err
	}
	if far, err = fetched(g, branch, remote); err != nil || far == "" || far == near {
		return near, far, false, err
	}
	if ahead, err := holds(g, far, near); err != nil || ahead || near == "" {
		return far, far, false, err
	}
	behind, err := holds(g, near, far)
	return near, far, !behind, err
}

// fetched reads the remote's branch and gives its commit; "" when the remote has no such branch.
func fetched(g sio.VersionControl, branch, remote string) (string, error) {
	err := g.Fetch(remote, branch)
	if errors.Is(err, sio.ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return g.Tip("refs/remotes/" + remote + "/" + branch)
}

// holds says whether the commit id is in the history of tip.
func holds(g sio.VersionControl, tip, id string) (bool, error) {
	if tip == "" || id == "" {
		return false, nil
	}
	at, err := g.Meet(tip, id)
	if errors.Is(err, sio.ErrNotFound) {
		return false, nil
	}
	return at == id, err
}

// publish pushes the commit id to the remote's branch, which was at far. The local branch follows only after it, so a
// push that is refused moves nothing here. It gives why the remote does not have the commit, "" when it has it, and
// whether the remote's branch moved meanwhile.
func publish(g sio.VersionControl, remote, branch, id, far string) (cause string, moved bool) {
	err := g.Push(remote, id+":refs/heads/"+branch)
	if err == nil {
		return "", false
	}
	switch now, ferr := fetched(g, branch, remote); {
	case ferr == nil && now == id: // the remote took it, and only its answer was lost
		return "", false
	case ferr == nil && now != far:
		return branch + " of " + remote + " moved on meanwhile", true
	}
	return gitwords.Line(err), false
}
