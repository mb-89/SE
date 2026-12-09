package app

import (
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/state"
)

// target is `se <step>`, the step target generated from the process model (C42; E4 keeps no copy of the step
// graph). Its inputs are the owned paths of its input steps. It answers "up to date" only when the step's latest
// checkpoint carries the hash of their names and contents now and its input steps are done (C42 use 5, CR-8 H1);
// else running the step lets the integrator do it (C2): the answer names the step's outputs and its checkpoint.
func target(x sio.IO, s state.Step, model []state.Step, args []string) cli.Answer {
	if len(args) > 0 {
		return cli.Refuse("se "+s.ID+" takes no arguments", "se "+s.ID)
	}
	paths, hash, err := state.Inputs(x.Files, model, s)
	if err != nil {
		return cli.Fail("cannot read the inputs of step "+s.ID+" ("+err.Error()+")", "check "+strings.Join(paths, ", ")+", then se "+s.ID)
	}
	st, err := state.ReadStatus(x)
	if err != nil {
		return cli.Fail("cannot read the state ("+err.Error()+")", "se state, then se "+s.ID)
	}
	if st.UpToDate(s, hash) {
		return cli.Result(s.ID + " " + s.Name + ": up to date (inputs unchanged since its checkpoint)")
	}
	from := "no inputs"
	if len(paths) > 0 {
		from = "inputs " + strings.Join(paths, ", ")
	}
	if waiting := st.Waiting(s); len(waiting) > 0 {
		from += "; not done: " + strings.Join(waiting, ", ")
	}
	return cli.Result(s.ID + " " + s.Name + ": run (" + from + "): write " + strings.Join(s.Owns, ", ") +
		", then se checkpoint --step " + s.ID)
}
