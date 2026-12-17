package vc

import (
	"errors"

	sio "se/internal/io"
	"se/internal/msg"
)

// The rules of the gate push finding, one per cause (DEC-U81: an ID a code search finds). A gate has at most one
// such finding: its id is FindingID(gate).
const (
	RuleNoRemote  = "vc/gate-not-pushed/no-remote"  // the repository has no remote
	RuleMoved     = "vc/gate-not-pushed/moved"      // the remote's branch moved again during the push
	RuleNotMerged = "vc/gate-not-pushed/not-merged" // the remote's branch holds commits this branch lacks
	RuleRefused   = "vc/gate-not-pushed/refused"    // the remote refused the push (its reason in the cause)
	RuleFailed    = "vc/gate-not-pushed/failed"     // the branch or the remote cannot be read
	RuleMissing   = "vc/gate-not-pushed/missing"    // derived: the remote does not hold the gate's commit
)

// FindingID is the id of the gate push finding of a gate.
func FindingID(gate string) string { return "vc/gate-not-pushed:" + gate }

const expectation = "a gate's commit is on the remote, so that a new machine starts from the last gate (F4.b)"

// Pushed is the answer of a gate push: the remote, the branch and the pushed commit, or a finding.
type Pushed struct {
	Remote, Branch, ID string
	Finding            *msg.Finding
}

// PushGate pushes the current branch after the caller committed the verdict of gate (VC2.3, DEC-U82: only a gate
// pushes). The remote is the one DefaultBranch names. The lease is the id this machine last saw there
// (refs/remotes/<remote>/<branch>); when the remote moved to a commit this branch holds, a second try takes that id.
// A push that fails is a finding, never an error: the gate and its commit stand.
func PushGate(g sio.VersionControl, gate string) Pushed {
	p := Pushed{}
	branch, err := g.Branch()
	if err != nil {
		p.Finding = finding(gate, RuleFailed, "no branch is checked out ("+firstLine(err)+")",
			"switch to the work branch, then push it with git push")
		return p
	}
	p.Branch = branch
	_, remote, err := g.DefaultBranch()
	if err != nil {
		p.Finding = finding(gate, RuleFailed, "the remote is not known: "+firstLine(err),
			"name the default branch with git config init.defaultBranch <branch>, then push "+branch)
		return p
	}
	if remote == "" {
		p.Finding = noRemote(gate)
		return p
	}
	p.Remote = remote
	expect := ""
	if l, err := g.Log("refs/remotes/" + remote + "/" + branch); err == nil && len(l) > 0 {
		expect = l[0].ID
	}
	err = g.PushWithLease(remote, branch, expect)
	var moved *sio.Moved
	if errors.As(err, &moved) && moved.Now != expect {
		err = g.PushWithLease(remote, branch, moved.Now) // the remote moved to a commit this branch may hold (G4)
	}
	pull := "git fetch " + remote + " " + branch + ", merge " + remote + "/" + branch + " into " + branch +
		", then push it with git push " + remote + " " + branch
	switch {
	case err == nil:
	case errors.Is(err, sio.ErrNotMerged):
		p.Finding = finding(gate, RuleNotMerged, remote+"/"+branch+" holds commits that "+branch+
			" lacks (another machine pushed it)", pull)
		return p
	case errors.As(err, &moved):
		p.Finding = finding(gate, RuleMoved, remote+"/"+branch+" moved during the push; it is at "+moved.Now, pull)
		return p
	default:
		p.Finding = finding(gate, RuleRefused, remote+" refused the push of "+branch+": "+firstLine(err),
			"fix what the remote names, then push it with git push "+remote+" "+branch)
		return p
	}
	if l, err := g.Log("refs/heads/" + branch); err == nil && len(l) > 0 {
		p.ID = l[0].ID
	}
	return p
}

// GateFinding derives the gate push finding of gate, whose verdict commit is id: none while the remote's branch,
// as this machine last saw it, holds id; else a finding. Nothing stores it: a later push that passes clears it.
func GateFinding(g sio.VersionControl, gate, id string) *msg.Finding {
	branch, err := g.Branch()
	if err != nil {
		return finding(gate, RuleFailed, "no branch is checked out ("+firstLine(err)+")",
			"switch to the work branch, then push it with git push")
	}
	_, remote, err := g.DefaultBranch()
	switch {
	case err != nil:
		return finding(gate, RuleFailed, "the remote is not known: "+firstLine(err),
			"name the default branch with git config init.defaultBranch <branch>, then push "+branch)
	case remote == "":
		return noRemote(gate)
	}
	if left, err := g.Unpushed("refs/remotes/"+remote+"/"+branch, id); err == nil && len(left) == 0 {
		return nil
	}
	return finding(gate, RuleMissing, remote+"/"+branch+" does not hold the commit "+short(id)+" of gate "+gate,
		"push "+branch+" with git push "+remote+" "+branch+"; when it is refused, fetch and merge "+remote+"/"+branch+" first")
}

func noRemote(gate string) *msg.Finding {
	return finding(gate, RuleNoRemote, "the repository has no remote; a new machine does not get gate "+gate,
		"add one with git remote add origin <url>, then push the work branch")
}

// finding gives the gate push finding of gate in the Q5 shape, a warning: the gate stands.
func finding(gate, rule, cause, remedy string) *msg.Finding {
	return &msg.Finding{Stamp: msg.Stamp{Type: "finding", V: msg.Version("finding")}, ID: FindingID(gate), Rule: rule,
		Severity: "warning", Step: gate, Cause: cause, Expectation: expectation, Remedy: remedy, Link: "se help " + rule}
}
