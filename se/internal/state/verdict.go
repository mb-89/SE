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

// BlessStep records the bless of the person on the step id in a project without issues, which they gave in a terminal of their own: a commit
// with the lines that the merge of a blessed issue has, so that the state of a gate reads one form (wstate.BlessIn). Who is the name that Git
// commits with, and when is SE's clock.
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
	said, err := wstate.SaidOf(step.Holds, x.Files)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the report of "+id+" ("+err.Error()+")", "run se "+id+" again")
	}
	lines := sio.Trailers{{Key: vc.TrailerIssue, Value: NoIssue}, {Key: vc.TrailerBlessed, Value: name + " " + x.Clock.Now().UTC().Format(time.RFC3339)},
		{Key: vc.TrailerBlessedBy, Value: vc.ByPerson}}
	for _, k := range []string{vc.TrailerStep, vc.TrailerInputs, vc.TrailerOutput} {
		lines = append(lines, sio.Trailer{Key: k, Value: ts.Get(k)})
	}
	c, err := x.VCS.CommitEmpty(id+": "+said.Word(), lines)
	if err != nil {
		return cli.Fail(errid.VcGit, "the commit of the bless failed ("+err.Error()+")", "run se "+id+" again")
	}
	out := []string{fmt.Sprintf("committed %.6s: %s: %s, by %s", c, id, said.Word(), name)}
	if len(said.Fixes) > 0 {
		out = append(out, "make the listed fixes before the next chapter, with no review of their own: "+strings.Join(said.Fixes, "; "))
	}
	return cli.Result(strings.Join(append(out, after(x)...), "\n"))
}

// NoIssue stands in place of the issue in a bless that the person gave in a terminal.
const NoIssue = "none"

// LastPassed gives the commit with the newest bless of the person on the gate; "" for none. From there a later review reads what changed (F37.e).
func LastPassed(x sio.IO, gate Step) (string, error) {
	if _, err := x.VCS.Head("HEAD"); errors.Is(err, sio.ErrNotFound) {
		return "", nil
	}
	cs, _, err := x.VCS.Trailed("HEAD", vc.TrailerStep)
	for _, c := range vc.Marks(cs) {
		id := c.Trailers.Get(vc.TrailerStep)
		if b, ok := wstate.BlessIn(c); ok && b.Own() && (id == gate.ID || slices.Contains(gate.RenamedFrom, id)) {
			return c.ID, err
		}
	}
	return "", err
}
