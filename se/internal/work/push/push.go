package push

import (
	"errors"
	"fmt"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
)

// MaxTries bounds the pushes of one Package: a push that finds the remote moved merges and checks again, so two
// busy pushers cannot make a loop (WQ4.2 P3).
const MaxTries = 3

// Checks is the Checks element's door for the push: the verdict on a committed tree (checks/verdict).
type Checks interface {
	Verdict(tree, target string) (msg.Verdict, error)
}

// Git is the part of version control the push uses. Local gives it over the Git port; the Work module gives it over
// vc/read and vc/write on the hub (WQ4.2 P7). OnBranch says whether the worker is on the package branch; Merge
// merges ref into the package branch into and answers the conflicting paths of a merge that stopped, when it
// changed nothing; Fetch answers sio.ErrNotFound for a branch the remote lacks; PushWithLease answers *sio.Moved.
type Git interface {
	OnBranch(branch string) (bool, error)
	Fetch(remote, branch string) error
	Head(ref string) (sio.Commit, error)
	Log(ref string) ([]sio.Commit, error)
	Merge(into, ref, message string) (conflicts []string, err error)
	PushWithLease(remote, branch, expect string) error
}

// Local is Git over the Git port.
func Local(vc sio.VersionControl) Git { return local{vc} }

type local struct{ sio.VersionControl }

func (l local) OnBranch(branch string) (bool, error) {
	cur, err := l.Branch()
	return err == nil && cur == branch, nil
}

func (l local) Merge(_, ref, message string) ([]string, error) {
	_, conflicts, err := l.VersionControl.Merge(ref, message, nil)
	return conflicts, err
}

// Request names the package, the remote and the base branch the package is merged with. The worker is on the
// package branch.
type Request struct{ Package, Remote, Base string }

// Package hands in the worker's package (WQ4.2): it merges the latest base into the package branch, asks the
// checks for a verdict on the merged tree and pushes work/<id> with the id of the remote's branch as the lease
// (DEC26). It never pushes the base and never forces. A refusal of the package (wrong branch, a merge conflict,
// a refused verdict, a remote that kept moving) is a Verdict with allow false; an error is a failure of the
// Git port or of the checks.
func Package(vc Git, checks Checks, req Request) (msg.Verdict, error) {
	if err := checkID(req.Package); err != nil {
		return msg.Verdict{}, err
	}
	branch := Branch(req.Package)
	if on, err := vc.OnBranch(branch); err != nil {
		return msg.Verdict{}, err
	} else if !on {
		return refuse("the worker is not on "+branch,
			"the push runs on the package branch "+branch,
			"check out "+branch+", then push again"), nil
	}
	baseRef := "refs/remotes/" + req.Remote + "/" + req.Base
	pkgRef := "refs/remotes/" + req.Remote + "/" + branch
	var now string
	for try := 1; try <= MaxTries; try++ {
		if err := vc.Fetch(req.Remote, req.Base); err != nil {
			return msg.Verdict{}, err
		}
		seen := ""
		switch err := vc.Fetch(req.Remote, branch); {
		case err == nil:
			c, err := vc.Head(pkgRef)
			if err != nil {
				return msg.Verdict{}, err
			}
			seen = c.ID
		case !errors.Is(err, sio.ErrNotFound):
			return msg.Verdict{}, err
		}
		// The package branch first: another worker's push is part of the package. Then the base.
		for _, ref := range []struct{ ref, what string }{{pkgRef, branch}, {baseRef, req.Base}} {
			if ref.ref == pkgRef && seen == "" {
				continue
			}
			if conflicts, err := mergeIn(vc, branch, ref.ref, ref.what); err != nil {
				return msg.Verdict{}, err
			} else if len(conflicts) > 0 {
				return refuse(fmt.Sprintf("merging %s into %s conflicts in %s", ref.what, branch,
					strings.Join(conflicts, ", ")),
					"the merge of the base into the package has no conflict",
					"resolve the conflict in each path, commit, and push again"), nil
			}
		}
		head, err := vc.Head("HEAD")
		if err != nil {
			return msg.Verdict{}, err
		}
		v, err := checks.Verdict(head.ID, "dev")
		if err != nil {
			return msg.Verdict{}, err
		}
		if !v.Allow {
			return v, nil
		}
		err = vc.PushWithLease(req.Remote, branch, seen)
		var moved *sio.Moved
		switch {
		case err == nil:
			return msg.Verdict{Type: "verdict", V: 1, Allow: true,
				Reason: fmt.Sprintf("pushed %s to %s at %s", req.Package, branch, head.ID)}, nil
		case errors.As(err, &moved):
			now = moved.Now
		default:
			return msg.Verdict{}, err
		}
	}
	return refuse(fmt.Sprintf("the remote's %s moved %d times while pushing; it is at %s", branch, MaxTries, now),
		"nobody else pushes to "+branch+" while this push runs",
		"push again; if it moves again, ask who else works on "+req.Package), nil
}

// mergeIn merges ref into HEAD unless HEAD holds it already. It answers the conflicting paths of a merge that
// stopped; the merge then changed nothing (the port's rule).
func mergeIn(vc Git, into, ref, what string) ([]string, error) {
	tip, err := vc.Head(ref)
	if err != nil {
		return nil, err
	}
	log, err := vc.Log("HEAD")
	if err != nil {
		return nil, err
	}
	for _, c := range log {
		if c.ID == tip.ID {
			return nil, nil
		}
	}
	return vc.Merge(into, ref, "Merge "+what+" into the package")
}

func refuse(cause, expectation, remedy string) msg.Verdict {
	return msg.Verdict{Type: "verdict", V: 1, Allow: false, Cause: cause, Expectation: expectation, Remedy: remedy,
		Reason: "the push is refused"}
}
