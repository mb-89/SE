package land

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/vcs"
	"se/internal/state"
)

// A push and a release check a merged tree in the person's own working tree. Each can be ended at any moment, so the
// record state.UnderWay says what has to come back, and the next push or release puts it back first.

// inTree runs do, which has the working tree for itself, for the command again: it puts back what a command before it
// left half way, and at the end what do moved.
func inTree(x sio.IO, again string, do func() cli.Answer) cli.Answer {
	free, held := lock(x)
	if held {
		return cli.Refuse("another se push or se release works in this folder", "wait until it ends, then "+again)
	}
	defer free()
	told, no := putBack(x, again)
	if no != nil {
		return *no
	}
	a := do()
	if _, no := putBack(x, again); no != nil { // the answer still says what was done
		no.Note.Cause = a.Result + a.Note.Cause + "; " + no.Note.Cause
		return *no
	}
	if told != "" && a.Kind == cli.Done {
		a.Result = told + "; " + a.Result
	} else if told != "" {
		a.Note.Cause = told + "; " + a.Note.Cause
	}
	return a
}

// lock takes the working tree for this process; the system gives it free when the process ends, however it ends. With no
// door, or on a disk with no locks, it takes nothing.
func lock(x sio.IO) (free func(), held bool) {
	free = func() {}
	door, ok := x.OS.(interface {
		TryLock(path string) (unlock func(), held bool, err error)
	})
	if !ok || x.Dir == "" {
		return free, false
	}
	const p = state.UnderWayPath + ".lock"
	if _, err := x.Files.Head(p, "the lock of se push and se release", owner); err != nil {
		return free, false
	}
	unlock, held, err := door.TryLock(filepath.Join(vcs.Top(x.Dir), filepath.FromSlash(p)))
	if held || err != nil {
		return free, held
	}
	return unlock, false
}

// mark writes the record.
func mark(x sio.IO, u state.UnderWay) error {
	b, err := yaml.Marshal(u)
	if err != nil {
		return err
	}
	return x.Files.Write(state.UnderWayPath, b, owner)
}

// putBack checks out what the record names, gives back the uncommitted changes, and removes the record. What a person
// did since then stays: it stops where that would be lost, and names the way out. told says what came back, "" when no
// record was there.
func putBack(x sio.IO, again string) (told string, no *cli.Answer) {
	u, ok := state.ReadUnderWay(x.Files)
	if !ok {
		return "", nil
	}
	refuse := func(a cli.Answer) (string, *cli.Answer) { return "", &a }
	on, err := x.VCS.Branch()
	if err != nil { // no branch is checked out
		c, err := x.VCS.Head("HEAD")
		if err != nil {
			return refuse(cli.Fail("cannot read HEAD ("+vcs.Line(err)+")", again))
		}
		if first, _, _ := strings.Cut(c.Message, "\n"); c.ID != u.At && first != u.Making {
			return refuse(cli.Refuse("a push was ended half way, and the commit "+c.ID[:7]+" was made since then on no branch",
				"git branch <name> "+c.ID[:7]+", git checkout "+u.Branch+", then "+again))
		}
		if err := x.VCS.Checkout(u.Branch); err != nil {
			return refuse(cli.Fail("cannot check out "+u.Branch+" again ("+vcs.Line(err)+")",
				"git merge --abort, if a merge is open; git checkout "+u.Branch+"; then "+again))
		}
		on = u.Branch
	}
	told = "a push was ended half way: " + on + " is checked out"
	if u.Aside {
		switch err := x.VCS.Unstash(); {
		case err == nil:
			told += ", and the uncommitted changes of " + u.Branch + " are back"
		case !errors.Is(err, sio.ErrNotFound): // not found: the person took them back
			return refuse(cli.Fail("cannot give back the uncommitted changes of "+u.Branch+" ("+vcs.Line(err)+")",
				"commit the changed files, then git stash pop --index, or git stash drop when nothing is missing; then "+again))
		}
	}
	if err := x.Files.Remove(state.UnderWayPath, owner); err != nil {
		return refuse(cli.Fail("cannot remove "+state.UnderWayPath+" ("+err.Error()+")", again))
	}
	return told, nil
}

// level reads the remote's branch and gives the commit that a merge into the branch starts from: the remote's when it
// holds the local one, else the local one; "" when neither side has the branch. far is the remote's commit, "" for none.
// apart: each side has commits that the other lacks.
func level(g sio.VersionControl, branch, remote string) (base, far string, apart bool, err error) {
	near, err := g.Head("refs/heads/" + branch)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return "", "", false, err
	}
	rs, err := g.Remotes()
	if err != nil || !slices.ContainsFunc(rs, func(r sio.Remote) bool { return r.Name == remote }) { // none, or a bare URL
		return near.ID, "", false, err
	}
	if far, err = fetched(g, branch, remote); err != nil || far == "" || far == near.ID {
		return near.ID, far, false, err
	}
	switch ahead, err := holds(g, far, near.ID); {
	case err != nil || ahead || near.ID == "":
		return far, far, false, err
	}
	behind, err := holds(g, near.ID, far)
	return near.ID, far, !behind, err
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
	c, err := g.Head("refs/remotes/" + remote + "/" + branch)
	return c.ID, err
}

// holds says whether the commit id is in the history of tip.
func holds(g sio.VersionControl, tip, id string) (bool, error) {
	log, err := g.Log(tip)
	return slices.ContainsFunc(log, func(c sio.Commit) bool { return c.ID == id }), err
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
	return vcs.Line(err), false
}
