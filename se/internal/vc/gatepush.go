package vc

import (
	"errors"
	"fmt"

	"se/internal/errid"
	sio "se/internal/io/port"
	"se/internal/io/programs/quote"
	"se/internal/msg"
)

// The rules of the gate push finding, one per cause (DEC-U81: an ID a code search finds). A gate has at most one
// such finding: its id is FindingID(gate).
const (
	RuleNoRemote  = string(errid.VcGateNoRemote)  // the repository has no remote
	RuleMoved     = string(errid.VcGateMoved)     // the remote's branch moved again during the push
	RuleNotMerged = string(errid.VcGateNotMerged) // the remote's branch holds commits this branch lacks
	RuleRefused   = string(errid.VcGateRefused)   // the remote refused the push (its reason in the cause)
	RuleFailed    = string(errid.VcGateFailed)    // the branch or the remote cannot be read
	RuleMissing   = string(errid.VcGateMissing)   // derived: the remote does not hold the gate's commit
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
func PushGate(g Git, gate string) Pushed {
	var p Pushed
	if p.Branch, p.Remote, p.Finding = target(g, gate); p.Finding != nil {
		return p
	}
	branch, there := p.Branch, p.Remote+"/"+p.Branch
	seen, _ := g.Head("refs/remotes/" + there) // with no commit there, none is expected
	err := g.PushWithLease(p.Remote, branch, seen.ID)
	var moved *sio.Moved
	if errors.As(err, &moved) && moved.Now != seen.ID {
		err = g.PushWithLease(p.Remote, branch, moved.Now) // the remote moved to a commit this branch may hold (G4)
	}
	push := "push it with git push " + quote.Word(p.Remote) + " " + quote.Word(branch)
	pull := "git fetch " + quote.Word(p.Remote) + " " + quote.Word(branch) + ", merge " + there + " into " + branch + ", then " + push
	switch {
	case err == nil:
		at, _ := g.Head("refs/heads/" + branch)
		p.ID = at.ID
	case errors.Is(err, sio.ErrNotMerged):
		p.Finding = finding(gate, RuleNotMerged, there+" holds commits that "+branch+" lacks (another machine pushed it)", pull)
	case errors.As(err, &moved):
		p.Finding = finding(gate, RuleMoved, there+" moved during the push; it is at "+moved.Now, pull)
	default:
		p.Finding = finding(gate, RuleRefused, p.Remote+" refused the push of "+branch+": "+firstLine(err), "fix what the remote names, then "+push)
	}
	return p
}

// GateFinding derives the gate push finding of gate, whose verdict commit is id: none while the remote's branch,
// as this machine last saw it, holds id; else a finding. Nothing stores it: a later push that passes clears it.
func GateFinding(g Git, gate, id string) *msg.Finding {
	branch, remote, f := target(g, gate)
	if f != nil {
		return f
	}
	if left, err := g.Unpushed("refs/remotes/"+remote+"/"+branch, id); err == nil && len(left) == 0 {
		return nil
	}
	return finding(gate, RuleMissing, fmt.Sprintf("%s/%s does not hold the commit %.7s of gate %s", remote, branch, id, gate),
		"push "+branch+" with git push "+quote.Word(remote)+" "+quote.Word(branch)+"; when it is refused, fetch and merge "+remote+"/"+branch+" first")
}

// target gives the branch checked out and the remote of the default branch, or the finding why there is none.
func target(g Git, gate string) (branch, remote string, f *msg.Finding) {
	branch, err := g.Branch()
	if err != nil {
		return "", "", finding(gate, RuleFailed, "no branch is checked out ("+firstLine(err)+")",
			"switch to the work branch, then push it with git push")
	}
	_, remote, err = g.DefaultBranch()
	switch {
	case err != nil:
		return branch, "", finding(gate, RuleFailed, "the remote is not known: "+firstLine(err),
			"name the default branch with git config init.defaultBranch <branch>, then push "+branch)
	case remote == "":
		return branch, "", finding(gate, RuleNoRemote, "the repository has no remote; a new machine does not get gate "+gate,
			"add one with git remote add origin <url>, then push the work branch")
	}
	return branch, remote, nil
}

// finding gives the gate push finding of gate in the Q5 shape, a warning: the gate stands.
func finding(gate, rule, cause, remedy string) *msg.Finding {
	return &msg.Finding{Type: "finding", V: msg.Version("finding"), ID: FindingID(gate), Rule: rule,
		Severity: "warning", Step: gate, Cause: cause, Expectation: expectation, Remedy: remedy, Link: "se help " + rule}
}
