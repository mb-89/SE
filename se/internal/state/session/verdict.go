package session

import (
	"fmt"
	"strings"
	"time"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/programs/quote"
	"se/internal/state"
	"se/internal/vc/trail"
)

// BlessStep records the bless of the person on the step id in a project without issues: a commit with the lines that the merge
// of a blessed issue has, so that the state of a gate reads one form (wstate.BlessIn). The caller asked the person in a terminal
// of their own. Who is the name that Git commits with, and when is SE's clock.
func BlessStep(x sio.IO, id string) cli.Answer {
	model, step, refused := stepFor(x, id, "se "+quote.Word(id))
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
		return cannotRead("the files of step "+id, err, "se "+id)
	}
	lines := sio.Trailers{{Key: trail.TrailerIssue, Value: NoIssue}, {Key: trail.TrailerBlessed, Value: name + " " + x.Clock.Now().UTC().Format(time.RFC3339)}}
	for _, k := range []string{trail.TrailerStep, trail.TrailerInputs, trail.TrailerOutput} {
		lines = append(lines, sio.Trailer{Key: k, Value: ts.Get(k)})
	}
	if err := state.KeepYes(x, lines); err != nil {
		return cli.Fail(errid.StateWrite, "cannot keep the yes in the settings of Git ("+err.Error()+")", "run se "+id+" again")
	}
	c, err := x.VCS.CommitEmpty(id+" is blessed", lines)
	if err != nil {
		return cli.Fail(errid.VcGit, "the commit of the bless failed ("+err.Error()+")", "run se "+id+" again")
	}
	return cli.Result(strings.Join(append([]string{fmt.Sprintf("committed %.6s: %s is blessed by %s", c, id, name)}, after(x)...), "\n"))
}

// NoIssue stands in place of the issue in a bless that the person gave in a terminal.
const NoIssue = "none"
