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
		if id != gate.ID && !slices.Contains(gate.RenamedFrom, id) || wstate.ChecksOnly(c) {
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

// BlessStep records the yes of the person to the step id, a gate in a project without issues or a real choice: a commit with the lines that the merge
// of a blessed issue has, so that the state of a gate reads one form (wstate.BlessIn). by says how the caller knows that the yes is the person's: vc.ByPerson in a terminal
// of their own, vc.ByWords in the chat. Who is the name that Git commits with, and when is SE's clock.
func BlessStep(x sio.IO, id, by string) cli.Answer {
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
	if by == vc.ByWords { // the chat does not name them, and Git can have the name of the agent there
		name = "the person in the chat"
	}
	ts, err := trailers(x, model, step)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the files of step "+id+" ("+err.Error()+")", "run se "+id+" again")
	}
	done := "blessed"
	if !step.Gate {
		done = "taken"
	}
	lines := sio.Trailers{{Key: vc.TrailerIssue, Value: NoIssue}, {Key: vc.TrailerBlessed, Value: name + " " + x.Clock.Now().UTC().Format(time.RFC3339)},
		{Key: vc.TrailerBlessedBy, Value: by}}
	for _, k := range []string{vc.TrailerStep, vc.TrailerInputs, vc.TrailerOutput} {
		lines = append(lines, sio.Trailer{Key: k, Value: ts.Get(k)})
	}
	if !step.Gate {
		lines = append(lines, sio.Trailer{Key: wstate.TrailerReview, Value: wstate.ChoiceSays(by, name, x.Clock.Now().UTC().Format(time.RFC3339))})
	}
	c, err := x.VCS.CommitEmpty(id+" is "+done, lines)
	if err != nil {
		return cli.Fail(errid.VcGit, "the commit of the bless failed ("+err.Error()+")", "run se "+id+" again")
	}
	return cli.Result(strings.Join(append([]string{fmt.Sprintf("committed %.6s: %s is %s by %s", c, id, done, name)}, after(x)...), "\n"))
}

// AsItIs hands the gate id, whose last review failed, to the person as it is: a checkpoint of the gate with the same evidence, so that a
// yes can name it. It passes nothing. The caller checked that the last report says failed.
func AsItIs(x sio.IO, id string) *cli.Answer {
	model, step, refused := stepFor(x, id, "se "+id+" "+AsItIsFlag)
	if refused != nil {
		return refused
	}
	ts, err := trailers(x, model, step)
	if err == nil {
		_, err = x.VCS.CommitEmpty(id+" goes to the person as it is, though its review failed", append(ts, sio.Trailer{Key: vc.TrailerAsItIs, Value: "the review failed"}))
	}
	if err != nil {
		a := cli.Fail(errid.VcGit, "cannot hand "+id+" over as it is ("+err.Error()+")", "se "+id+" "+AsItIsFlag+" again")
		return &a
	}
	return nil
}

// AsItIsFlag is the option of a gate whose review failed: the person wants to see it all the same.
const AsItIsFlag = "--as-it-is"

// FailedTwice says whether the last two reviews of the gate both failed, with no yes between them.
func FailedTwice(x sio.IO, gate Step) (bool, error) {
	cs, _, err := x.VCS.Trailed("HEAD", vc.TrailerStep)
	if err != nil {
		return false, err
	}
	n, last := 0, ""
	for _, c := range vc.Marks(cs) {
		id, out := c.Trailers.Get(vc.TrailerStep), c.Trailers.Get(vc.TrailerOutput)
		if id != gate.ID && !slices.Contains(gate.RenamedFrom, id) || wstate.ChecksOnly(c) || out == last {
			continue
		}
		if b, ok := wstate.BlessIn(c); ok && b.Own() {
			return false, nil
		}
		if p, err := saidAt(x.VCS, gate, c.ID); err != nil || p.Word != wstate.Failed {
			return false, err
		}
		if last, n = out, n+1; n == 2 {
			return true, nil
		}
	}
	return false, nil
}

// Mark names what the step id read and what it wrote, as its checkpoint would.
func Mark(x sio.IO, id string) (string, error) {
	model, err := Model(x.Files, x.VCS)
	if err != nil {
		return "", err
	}
	i := slices.IndexFunc(model, func(s Step) bool { return s.ID == id })
	if i < 0 {
		return "", errors.New("no step " + id)
	}
	ts, err := trailers(x, model, model[i])
	return ts.Get(vc.TrailerInputs) + " " + ts.Get(vc.TrailerOutput), err
}

// OutputAt gives the hash of the output of the step at the commit.
func OutputAt(g sio.VersionControl, commit string, s Step) (string, error) {
	f, err := wstate.AtCommit(g, commit)
	if err != nil {
		return "", err
	}
	return wstate.OutputHash(workStep(s), f)
}

// NoIssue stands in place of the issue in a bless that the person gave in a terminal or in the chat.
const NoIssue = "none"
