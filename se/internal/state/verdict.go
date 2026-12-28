package state

import (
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
// commits with, and when is SE's clock. shown is the Evidence of before the question: a report that is another one now, or that is in no commit, is
// not the one that they said yes to.
func BlessStep(x sio.IO, id string, shown sio.Trailers) cli.Answer {
	_, step, refused := stepFor(x, id, "se "+id)
	if refused != nil {
		return *refused
	}
	now, refused := Evidence(x, id)
	if refused != nil {
		return *refused
	}
	if !slices.Equal(now, shown) {
		return cli.Refuse(errid.StateStepIncomplete, id+" has not passed: its report changed", "se "+id+" again")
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
	said, err := wstate.SaidOf(step.Holds, x.Files)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the report of "+id+" ("+err.Error()+")", "run se "+id+" again")
	}
	lines := sio.Trailers{{Key: vc.TrailerIssue, Value: NoIssue}, {Key: vc.TrailerBlessed, Value: name + " " + x.Clock.Now().UTC().Format(time.RFC3339)}}
	for _, k := range []string{vc.TrailerStep, vc.TrailerInputs, vc.TrailerOutput} {
		lines = append(lines, sio.Trailer{Key: k, Value: shown.Get(k)})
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

// Evidence gives what a bless of the gate id is for: the trailers with the hash of its report and of the preparation, as they stand now and in the
// last commit. A report that is in no commit is refused: no bless could count for it.
func Evidence(x sio.IO, id string) (sio.Trailers, *cli.Answer) {
	model, step, refused := stepFor(x, id, "se "+id)
	if refused != nil {
		return nil, refused
	}
	fail := func(err error) (sio.Trailers, *cli.Answer) {
		a := cli.Fail(errid.StateRead, "cannot read the files of step "+id+" ("+err.Error()+")", "run se "+id+" again")
		return nil, &a
	}
	changed, err := changes(x.VCS)
	if err != nil {
		return fail(err)
	}
	for _, p := range changed {
		if s, ok := Owner(model, p); ok && (s.ID == id || slices.Contains(step.Inputs, s.ID)) {
			a := cli.Refuse(errid.StateStepIncomplete, id+" has not passed: "+p+" changed and is in no commit", "se "+s.ID+" commits it, or git where SE says so again; then se "+id)
			return nil, &a
		}
	}
	ts, err := trailers(x, model, step)
	if err != nil {
		return fail(err)
	}
	return ts, nil
}

// NoIssue stands in place of the issue in a bless that the person gave in a terminal.
const NoIssue = "none"
