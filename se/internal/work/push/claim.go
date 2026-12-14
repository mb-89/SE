// Package push holds the worker's side of a package branch: the claim (WQ4.1), later the push (WQ4.2).
//
// A worker claims a package by pushing its branch work/<id> with one empty claim commit (DEC-9c). The remote
// takes the first push and refuses every later one, so one worker holds a package, on any machine.
package push

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	sio "se/internal/io"
)

// The trailers of a claim commit.
const (
	TrailerClaim   = "SE-Claim"
	TrailerClaimer = "SE-Claimer"
)

// ClaimRequest names the package, the claimer (the worker's id), the remote and the ref the branch starts from.
type ClaimRequest struct{ Package, Worker, Remote, Base string }

// Held is a claim held: the package branch and its claim commit. Again: the worker held it already.
type Held struct {
	Package, Branch, Commit string
	Again                   bool
}

// Taken is the refusal of a claim: another holds the package. By is the claimer, "" when the branch has no claim
// commit (a branch made by hand). Commit is the branch's id on the remote.
type Taken struct{ Package, Branch, By, Commit string }

func (t *Taken) Error() string {
	by := t.By
	if by == "" {
		by = "an unknown holder"
	}
	return fmt.Sprintf("package %s is taken: %s holds %s at %s", t.Package, by, t.Branch, t.Commit)
}

// ErrBadPackage: the package id is not a safe branch name.
var ErrBadPackage = errors.New("the package id is not a safe branch name")

var safeID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// Branch gives the package branch of a package id.
func Branch(id string) string { return "work/" + id }

func checkID(id string) error {
	if !safeID.MatchString(id) || strings.Contains(id, "..") || strings.HasSuffix(id, ".lock") ||
		strings.HasSuffix(id, ".") {
		return fmt.Errorf("%q: %w", id, ErrBadPackage)
	}
	return nil
}

// Claim claims a package for a worker (DEC-9c). The worker ends on the package branch. When the remote holds a
// claim of the same worker, it answers that claim with Again and pushes nothing. When another holds the package,
// it answers *Taken and leaves the worker on the branch it was on, with no local package branch. The push
// decides, not the last fetch: a fetch does not prune, so a stale tracking ref must not refuse a claim.
func Claim(vc sio.VersionControl, req ClaimRequest) (Held, error) {
	if err := checkID(req.Package); err != nil {
		return Held{}, err
	}
	if req.Worker == "" || strings.ContainsAny(req.Worker, "\n\r") {
		return Held{}, fmt.Errorf("claim %s: the worker id must be one line, not empty", req.Package)
	}
	branch := Branch(req.Package)
	// Fetch the package branch alone (DEC-U60). A remote without it holds no claim.
	fetched := vc.Fetch(req.Remote, branch)
	if fetched != nil && !errors.Is(fetched, sio.ErrNotFound) {
		return Held{}, fetched
	}
	tracked := req.Remote + "/" + branch
	if fetched == nil {
		if log, err := vc.Log("refs/remotes/" + tracked); err == nil && len(log) > 0 {
			if by, id := holder(log, req.Package); by == req.Worker {
				return again(vc, req, branch, log[0].ID, id)
			}
		}
	}
	locals, err := vc.Branches()
	if err != nil {
		return Held{}, err
	}
	for _, b := range locals {
		if b == branch {
			return Held{}, fmt.Errorf("claim %s: a local branch %s exists that the remote does not hold for %s; "+
				"push or delete it first", req.Package, branch, req.Worker)
		}
	}
	back, err := here(vc)
	if err != nil {
		return Held{}, err
	}
	if err := vc.Checkout(req.Base); err != nil {
		return Held{}, err
	}
	if err := vc.CheckoutNew(branch); err != nil {
		_ = vc.Checkout(back)
		return Held{}, err
	}
	id, err := vc.CommitEmpty("Claim "+req.Package, sio.Trailers{
		{Key: TrailerClaim, Value: req.Package}, {Key: TrailerClaimer, Value: req.Worker}})
	if err == nil {
		err = vc.PushWithLease(req.Remote, branch, "")
	}
	if err == nil {
		return Held{Package: req.Package, Branch: branch, Commit: id}, nil
	}
	// Refused or failed: leave the worker as it was found.
	_ = vc.Checkout(back)
	_ = vc.BranchDelete(branch)
	var moved *sio.Moved
	if !errors.As(err, &moved) {
		return Held{}, err
	}
	t := &Taken{Package: req.Package, Branch: branch, Commit: moved.Now}
	if moved.Now != "" && vc.Fetch(req.Remote, branch) == nil {
		if log, err := vc.Log(moved.Now); err == nil {
			t.By, _ = holder(log, req.Package)
		}
	}
	return Held{}, t
}

// holder gives the claimer and the claim commit of the newest claim commit of pkg in log, or "" for none.
func holder(log []sio.Commit, pkg string) (by, id string) {
	for _, c := range log {
		if c.Trailers.Get(TrailerClaim) == pkg {
			return c.Trailers.Get(TrailerClaimer), c.ID
		}
	}
	return "", ""
}

// again puts the worker on its own claim. A missing local branch is made at the remote's tip; an existing one is
// kept as it is, since it may hold the worker's own commits that are not pushed yet (WQ4.2 merges them).
func again(vc sio.VersionControl, req ClaimRequest, branch, tip, claim string) (Held, error) {
	locals, err := vc.Branches()
	if err != nil {
		return Held{}, err
	}
	have := false
	for _, b := range locals {
		have = have || b == branch
	}
	if !have {
		if err := vc.FastForward(branch, tip); err != nil {
			return Held{}, err
		}
	}
	if cur, err := vc.Branch(); err != nil || cur != branch {
		if err := vc.Checkout(branch); err != nil {
			return Held{}, err
		}
	}
	return Held{Package: req.Package, Branch: branch, Commit: claim, Again: true}, nil
}

// here gives what to check out to come back: the branch, or the commit when HEAD is detached.
func here(vc sio.VersionControl) (string, error) {
	if b, err := vc.Branch(); err == nil {
		return b, nil
	}
	log, err := vc.Log("HEAD")
	if err != nil || len(log) == 0 {
		return "", fmt.Errorf("claim: no commit to come back to: %v", err)
	}
	return log[0].ID, nil
}
