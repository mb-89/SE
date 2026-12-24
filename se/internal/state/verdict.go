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

// Unrepaired gives what the reviewer said in the last report of the gate that is committed, while nobody handed a repair over: with
// "failed", or with fixes that have no word yet, a new preparation comes before a new word (F61.d). "" when the report may end.
func Unrepaired(x sio.IO, gate Step) (string, error) {
	if _, err := x.VCS.Head("HEAD"); errors.Is(err, sio.ErrNotFound) {
		return "", nil
	}
	cs, _, err := x.VCS.Trailed("HEAD", vc.TrailerStep)
	if err != nil {
		return "", err
	}
	for _, c := range vc.Marks(cs) {
		id := c.Trailers.Get(vc.TrailerStep)
		if slices.Contains(gate.Inputs, id) {
			return "", nil
		}
		if id != gate.ID && !slices.Contains(gate.RenamedFrom, id) || c.Trailers.Get(wstate.TrailerReview) != "" {
			continue
		}
		f, err := wstate.AtCommit(x.VCS, c.ID)
		if err != nil {
			return "", err
		}
		p, _, err := wstate.Proposal(gate.Holds, f)
		if p.Word == wstate.Failed || p.Word == wstate.WithFixes && len(p.Unanswered()) == len(p.Fixes) {
			return p.Words(), err
		}
		return "", err
	}
	return "", nil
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
	lines := sio.Trailers{{Key: vc.TrailerIssue, Value: NoIssue}, {Key: vc.TrailerBlessed, Value: name + " " + x.Clock.Now().UTC().Format(time.RFC3339)}}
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
