package state

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/vc"
	wstate "se/internal/work/state"
)

// LastSaid gives what the reviewer said in the last report of the gate that is committed; false for a gate that nobody reviewed.
func LastSaid(x sio.IO, gate Step) (said wstate.Said, ok bool, err error) {
	said, _, ok, err = lastSaid(x, gate)
	return said, ok, err
}

// lastSaid is LastSaid; repaired says that a preparation is newer than that report.
func lastSaid(x sio.IO, gate Step) (said wstate.Said, repaired, ok bool, err error) {
	if _, err := x.VCS.Head("HEAD"); errors.Is(err, sio.ErrNotFound) {
		return said, false, false, nil
	}
	cs, _, err := x.VCS.Trailed("HEAD", vc.TrailerStep)
	if err != nil {
		return said, false, false, err
	}
	for _, c := range vc.Marks(cs) {
		id := c.Trailers.Get(vc.TrailerStep)
		if slices.Contains(gate.Inputs, id) {
			repaired = true
		}
		if id != gate.ID && !slices.Contains(gate.RenamedFrom, id) || c.Trailers.Get(wstate.TrailerReview) != "" {
			continue
		}
		f, err := wstate.AtCommit(x.VCS, c.ID)
		if err != nil {
			return said, false, false, err
		}
		said, _, err = wstate.Proposal(gate.Holds, f)
		return said, repaired, err == nil, err
	}
	return said, false, false, nil
}

// Unrepaired gives what the reviewer said in the last report of the gate that is committed, while nobody handed a repair over: with
// "failed", or with fixes that have no word yet, a new preparation comes before a new word (F61.d). "" when the report may end.
func Unrepaired(x sio.IO, gate Step) (string, error) {
	p, repaired, ok, err := lastSaid(x, gate)
	if ok && !repaired && (p.Word == wstate.Failed || p.Word == wstate.WithFixes && len(p.Unanswered()) == len(p.Fixes)) {
		return p.Words(), nil
	}
	return "", err
}

// BlessStep records the bless of the person on the step id in a project without issues: a commit with the lines that the merge
// of a blessed issue has, so that the state of a gate reads one form (wstate.BlessIn). The caller asked the person in a terminal
// of their own. Who is the name that Git commits with, and when is SE's clock.
func BlessStep(x sio.IO, id string) cli.Answer {
	model, step, refused := stepFor(x, id, "se "+id)
	if refused != nil {
		return *refused
	}
	name := ""
	if x.Identity != nil {
		var err error
		if name, _, err = x.Identity.Identity(); err != nil {
			return cli.Fail(errid.VcGit, "cannot read Git's identity ("+err.Error()+")", cli.IdentityRemedy)
		}
	}
	if name = strings.Join(strings.Fields(name), " "); name == "" {
		return cli.Refuse(errid.VcGit, "Git has no name of you, so "+id+" cannot say who blessed it", cli.IdentityRemedy)
	}
	ts, err := trailers(x, model, step)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the files of step "+id+" ("+err.Error()+")", "run se "+id+" again")
	}
	lines := sio.Trailers{{Key: vc.TrailerIssue, Value: NoIssue}, {Key: vc.TrailerBlessed, Value: name + " " + x.Clock.Now().UTC().Format(time.RFC3339)},
		{Key: vc.TrailerBlessedBy, Value: vc.ByPerson}}
	for _, k := range []string{vc.TrailerStep, vc.TrailerInputs, vc.TrailerOutput} {
		lines = append(lines, sio.Trailer{Key: k, Value: ts.Get(k)})
	}
	c, err := x.VCS.CommitEmpty(id+" is blessed", lines)
	if err != nil {
		return cli.Fail(errid.VcGit, "the commit of the bless failed ("+err.Error()+")", "run se "+id+" again")
	}
	return cli.Result(strings.Join(append([]string{fmt.Sprintf("committed %.6s: %s is blessed by %s", c, id, name)}, after(x)...), "\n"))
}

// NoIssue stands in place of the issue in a bless that the person gave in a terminal.
const NoIssue = "none"
