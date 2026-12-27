package app

import (
	"fmt"
	"slices"
	"strings"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/state"
	"se/internal/testsel"
)

// target is `se <step>`, the step target generated from the process model (C42; E4 keeps no copy of the step
// graph). It answers "up to date" only when the step is green (C42 use 9). Else, when the step's output is written
// (its owned files changed), it ends the step with its checkpoint: a step runs from start to end without an agent
// (F34). Else running the step lets the integrator do it (C2): the answer names its inputs, its outputs, and the
// same target to run once they are written. A step never pushes (DEC-U82).
func target(x sio.IO, s state.Step, model []state.Step, args []string, t cli.Term) cli.Answer {
	said, ok := state.Said(args)
	if !ok {
		if s.End == process.EndYes {
			return cli.Refuse(errid.CliUsage, "se "+s.ID+" takes only the yes of the person", state.YesForm(s))
		}
		return cli.Refuse(errid.CliUsage, "se "+s.ID+" takes no arguments", "se "+s.ID)
	}
	st, err := state.ReadStatus(x)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the state ("+err.Error()+")", "se state, then se "+s.ID)
	}
	own := ownTerminal(x, t)
	switch {
	case st.Is(s.ID, "green"):
		return cli.Result(s.Label() + ": up to date (inputs unchanged since its checkpoint); for a change, edit " + state.Places(s) + ", then se " + s.ID)
	case len(st.Missing[s.ID]) > 0 && len(st.Changed[s.ID]) == 0:
		return cli.Refuse(errid.StateStepIncomplete, "step "+s.ID+" is not done: "+strings.Join(st.Missing[s.ID], "; "), "write what is missing, then se "+s.ID)
	case len(st.Changed[s.ID]) > 0, len(said) > 0, // the yes to a text that is committed already
		own && s.End == process.EndYes && state.Held(x, s): // as SE told the person to type
		return checked(x, passed(x, s, state.CommitStep(x, s.ID, state.Ending{Said: said, Own: own})))
	}
	var paths, waiting []string
	for _, in := range s.Inputs {
		if !st.Is(in, "green") && slices.ContainsFunc(model, func(m state.Step) bool { return m.ID == in && !m.Repeatable }) {
			waiting = append(waiting, in)
		}
		for _, m := range model {
			if m.ID == in {
				paths = append(paths, state.Places(m))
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
		if s.End == process.EndYes {
			done = "" // WithYou says it
		}
	}
	return cli.Result(s.Label() + ": run (" + from + "): " + first + "write " + state.Places(s) +
		", then se " + s.ID + state.WithYou(s) + done + holdText(s))
}

// ownTerminal says whether a person typed the command in a terminal of their own: no agent, and nothing inside a session.
func ownTerminal(x sio.IO, t cli.Term) bool {
	c := x.Harness.Caller(x.Env)
	return c.By == "person" && !c.Within && t.In != nil && x.Programs != nil && x.Programs.Terminal(t.In)
}

// holdText gives what the output of the step must hold, on lines of its own; "" for a step that names nothing.
func holdText(s state.Step) string {
	if ls := state.HoldLines(s); len(ls) > 0 {
		return "\n" + strings.Join(ls, "\n")
	}
	return ""
}

// passed closes the findings of the tests with no pass when the step s ended and its end needs green tests: the test
// command of the project just ran, and they passed.
func passed(x sio.IO, s state.Step, a cli.Answer) cli.Answer {
	if a.Kind != cli.Done || !slices.ContainsFunc(s.Holds, func(h msg.Hold) bool { return h.Tests == "pass" }) {
		return a
	}
	if err := testsel.AllPass(x); err != nil {
		return a.Warn("cannot close the findings of the tests ("+err.Error()+")", "se test")
	}
	return a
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
	r, err := checks.Edited(x, x.Harness.Caller(x.Env).Chat, head[0].Files)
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
