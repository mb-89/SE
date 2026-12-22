package app

import (
	"fmt"
	"slices"
	"strings"

	"se/internal/checks"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/state"
)

// target is `se <step>`, the step target generated from the process model (C42; E4 keeps no copy of the step
// graph). It answers "up to date" only when the step is green (C42 use 9). Else, when the step's output is written
// (its owned files changed), it ends the step with its checkpoint: a step runs from start to end without an agent
// (F34). Else running the step lets the integrator do it (C2): the answer names its inputs, its outputs, and the
// same target to run once they are written. A step never pushes (DEC-U82).
func target(x sio.IO, s state.Step, model []state.Step, args []string) cli.Answer {
	if len(args) > 0 {
		return cli.Refuse("se "+s.ID+" takes no arguments", "se "+s.ID)
	}
	st, err := state.ReadStatus(x)
	if err != nil {
		return cli.Fail("cannot read the state ("+err.Error()+")", "se state, then se "+s.ID)
	}
	switch {
	case st.Is(s.ID, "green"):
		return cli.Result(s.Label() + ": up to date (inputs unchanged since its checkpoint)")
	case len(st.Changed[s.ID]) > 0:
		return checked(x, state.CommitStep(x, s.ID))
	}
	var paths, waiting []string
	for _, in := range s.Inputs {
		if !st.Is(in, "green") && slices.ContainsFunc(model, func(m state.Step) bool { return m.ID == in && !m.Repeatable }) {
			waiting = append(waiting, in)
		}
		for _, m := range model {
			if m.ID == in {
				paths = append(paths, m.Owns...)
			}
		}
	}
	from := "no inputs"
	if len(paths) > 0 {
		from = "inputs " + strings.Join(paths, ", ")
	}
	if len(waiting) > 0 {
		from += "; not green: " + strings.Join(waiting, ", ")
	}
	first := ""
	if cause, fix, ok := state.OnDefault(x.VCS); ok { // the checkpoint would be refused there (C02 error 4)
		first = "first " + fix + " (" + cause + "); "
	}
	done := "" // a step done before whose output still holds is marked done, not written again (C42 error 4)
	if slices.Contains(st.Done, s.ID) {
		done = `; if its output still holds: se step done ` + s.ID + ` --reason "<why>"`
	}
	return cli.Result(s.Label() + ": run (" + from + "): " + first + "write " + strings.Join(s.Owns, ", ") +
		", then se " + s.ID + done)
}

// namedFindings is how many findings the answer of a step names.
const namedFindings = 3

// checked checks the files that the end of a step committed, and names what it found: an agent writes files with shell
// commands too, and no hook sees those.
func checked(x sio.IO, a cli.Answer) cli.Answer {
	if a.Kind != cli.Done {
		return a
	}
	head, err := x.VCS.Log("HEAD")
	if err != nil || len(head) == 0 {
		return a
	}
	var ps []string
	if len(head) > 1 {
		ps, err = x.VCS.Changed(head[1].ID)
	} else {
		ps, err = x.VCS.Files("HEAD")
	}
	if err != nil {
		return a.Warn("cannot list the files of the step ("+err.Error()+")", "se check")
	}
	r, err := checks.Edited(x, x.Harness.Caller(x.Env).Chat, ps)
	if err != nil {
		return a.Warn("cannot check the files of the step ("+err.Error()+")", "se check")
	}
	for i, f := range r.Found {
		if i == namedFindings {
			a.Result += fmt.Sprintf("\nand %d more findings: se findings --open", len(r.Found)-i)
			break
		}
		a.Result += fmt.Sprintf("\n%s:%d: %s %s (%s); remedy: %s", f.Path, f.Line, f.Severity, f.Cause, f.Rule, f.Remedy)
	}
	return a
}
