package work

import (
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/issues"
	"se/internal/msg"
	"se/internal/work/plan"
)

// PackagesName is the value of the person's queue: every package of the plan with its state (WQ5.1).
const PackagesName = "work/packages"

// Refresh reads the plan of every iteration of repo (WQ2.1) and writes work/packages on port, the port of the
// instance work. Q, the count of the waiting packages (state.Queue), then equals the cockpit's "Waiting for you": a
// waiting package with a problem of the cockpit's item checks is left out, as the cockpit lists it under Problems.
// It gives the packages it left out, with their problems.
func Refresh(h issues.Host, repo string, port sio.HubPort) ([]Left, error) {
	p, err := plan.ReadAll(h, repo)
	if err != nil {
		return nil, err
	}
	ms := []msg.Message{}
	var left []Left
	for _, k := range p.Packages {
		waiting := k.State == "input waiting" || k.State == "output waiting"
		if waiting && len(p.Problems[k.ID]) > 0 {
			if !slices.ContainsFunc(left, func(l Left) bool { return l.ID == k.ID }) {
				left = append(left, Left{ID: k.ID, Issue: k.Issue, Problems: p.Problems[k.ID]})
			}
			continue
		}
		if slices.ContainsFunc(ms, func(m msg.Message) bool { return m.(*msg.Package).ID == k.ID }) {
			continue // one package per ID: the set is keyed by it
		}
		k := k
		ms = append(ms, &k)
	}
	return left, port.Write(PackagesName, ms...)
}

// Left is a waiting package that Refresh left out of the queue: its ID, its issue and its problems.
type Left struct {
	ID, Issue string
	Problems  []string
}

// FindingsName is the Work queue's member of the findings family (WQ5.2).
const FindingsName = "findings/work"

// The rules of the Work queue's findings (WQ5.2).
const (
	RuleItemProblem = "work.item.problem"
	RuleNoToken     = "work.forge.no-token"
)

// Findings gives the Work queue's findings: no GitHub token (noToken), and one per waiting package left out of the
// queue. None is an empty list: the Work queue has no problem.
func Findings(noToken *msg.Refusal, left []Left) []msg.Message {
	out := []msg.Message{}
	if noToken != nil {
		out = append(out, finding(RuleNoToken, RuleNoToken, noToken.Cause, noToken.Expectation, noToken.Remedy))
	}
	for _, l := range left {
		out = append(out, finding(RuleItemProblem+"@"+l.ID, RuleItemProblem,
			l.ID+" ("+l.Issue+") waits for you, but "+strings.Join(l.Problems, "; "),
			"a waiting item passes the item checks of the cockpit, so Q counts it", remedy(l)))
	}
	return out
}

// remedy gives what fixes the problems of a package that was left out.
func remedy(l Left) string {
	var rs []string
	for _, p := range l.Problems {
		switch {
		case strings.HasPrefix(p, "two state labels"):
			rs = append(rs, "keep one state label on "+l.Issue)
		case strings.Contains(p, "estimate_min"):
			rs = append(rs, "add estimate_min to the front matter of "+l.Issue)
		default:
			rs = append(rs, "fix "+l.Issue+": "+p)
		}
	}
	return strings.Join(rs, "; ")
}

// finding gives a warning of the Work queue.
func finding(id, rule, cause, expectation, remedy string) *msg.Finding {
	return &msg.Finding{Type: "finding", V: msg.Version("finding"), ID: id, Rule: rule, Severity: "warning",
		Cause: cause, Expectation: expectation, Remedy: remedy, Link: "se help " + rule}
}
