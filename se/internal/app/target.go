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
	switch {
	case slices.Contains(st.HandIn, s.ID): // before all else: a step with no change is refused below
		return handIn(x, s, st.Flow, t)
	case st.Is(s.ID, "green"):
		return cli.Result(s.Label() + ": up to date (inputs unchanged since its checkpoint); for a change, edit " + state.Places(s) + ", then se " + s.ID)
	case len(st.Missing[s.ID]) > 0 && len(st.Changed[s.ID]) == 0:
		return cli.Refuse(errid.StateStepIncomplete, "step "+s.ID+" is not done: "+strings.Join(st.Missing[s.ID], "; "), "write what is missing, then se "+s.ID)
	case len(st.Changed[s.ID]) > 0:
		done, refused := prepared(x, s, model, t)
		if refused != nil {
			return *refused
		}
		if a := unsettled(x, s); a != nil {
			return *a
		}
		late, refused := reviewed(x, s, model)
		if refused != nil {
			return *refused
		}
		code, err := codeOf(x, s)
		if err != nil {
			return cli.Fail(errid.StateRead, "cannot read the code of the project ("+err.Error()+")", "se "+s.ID+" again")
		}
		a := done(checked(x, passed(x, s, code, state.CommitStep(x, s.ID, state.Ending{Late: late, Said: said, Own: ownTerminal(x, t)}))))
		if st, err := state.ReadStatus(x); a.Kind == cli.Done && err == nil && slices.Contains(st.HandIn, s.ID) {
			v := handIn(x, s, st.Flow, t)
			v.Warnings = append(a.Warnings, v.Warnings...)
			v.Result = strings.Trim(a.Result+"\n"+v.Result, "\n")
			return v
		}
		if a.Kind == cli.Done && s.End == process.EndBless && !s.Gate {
			v := handIn(x, s, st.Flow, t)
			v.Warnings, v.Result = append(a.Warnings, v.Warnings...), a.Result+"\n"+v.Result
			return v
		}
		return a
	case st.Waits[s.ID] != "" && st.Gate[s.ID] != "open": // an open gate with an old report gets its brief below
		return cli.Refuse(errid.StateStepIncomplete, "step "+s.ID+" is not done: "+st.Waits[s.ID], "se state names what comes next")
	}
	if st.Gate[s.ID] == "open" { // a gate that was passed before, after a preparation that did not say its review
		if a := onlyChecks(x, s, model); a != nil {
			return *a
		}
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
	}
	a := cli.Result(s.Label() + ": run (" + from + "): " + first + "write " + state.Places(s) +
		", then se " + s.ID + state.WithYou(s) + done + holdText(s) + brief(x, s, len(waiting) > 0))
	if first != "" || len(waiting) > 0 || !state.ToForm(x.Files, s) {
		return a
	}
	file, asks, err := state.MakeForm(x, s)
	if err != nil { // the step takes a file of any form
		return a.Warn("cannot make the file of the step from the form "+s.Form+" ("+err.Error()+")", "write the file by hand, or run se "+s.ID+" again")
	}
	return cli.Result(s.Label() + ": run (" + from + "): made " + file + " from the form " + s.Form + "; answer its questions, then se " + s.ID +
		state.WithYou(s) + done + "\n" + strings.Join(append(asks, state.Traces(s)...), "\n"))
}

// brief gives what the fresh reviewer of the gate s gets (F61.b), for the agent to pass on; "" for a step that is no gate
// of a chapter, and for a gate whose preparation is not done.
func brief(x sio.IO, s state.Step, early bool) string {
	if !s.Gate || early {
		return ""
	}
	r, _ := process.ProjectGuidance(x.Files, x.VCS) // a process that does not load gives no brief, and se state says why
	b, err := process.BriefOf(r, s.ID)
	if err != nil {
		return ""
	}
	if r, ok, err := reviewOf(x, s); ok && err == nil && r.Size == state.SizeDelta {
		var changed []process.Changed
		for _, e := range r.Edits {
			changed = append(changed, process.Changed{Name: e.ID, Was: e.Was, Now: e.Now})
		}
		b = b.ForChange(r.Base, r.Part(), r.Paths, changed)
	}
	return "\nstart a reviewer with a fresh context, and give it only this:\n" + b.Text()
}

// holdText gives what the output of the step must hold, on lines of its own; "" for a step that names nothing.
func holdText(s state.Step) string {
	if ls := state.HoldLines(s); len(ls) > 0 {
		return "\n" + strings.Join(ls, "\n")
	}
	return ""
}

// passed closes the findings of the tests with no pass when the step s ended and its end needs green tests: the test
// command of the project just ran, and they passed. code is the hash of the code before it ran.
func passed(x sio.IO, s state.Step, code string, a cli.Answer) cli.Answer {
	if a.Kind != cli.Done || !needsGreen(s) {
		return a
	}
	switch moved, err := testsel.AllPass(x, code); {
	case err != nil:
		return a.Warn("cannot close the findings of the tests ("+err.Error()+")", "se test")
	case moved != nil:
		return a.Warn(moved.Cause, moved.Remedy+": se test --all")
	}
	return a
}

// needsGreen says whether the end of the step runs the tests, and needs them to pass.
func needsGreen(s state.Step) bool {
	return slices.ContainsFunc(s.Holds, func(h msg.Hold) bool { return h.Tests == "pass" })
}

// codeOf gives the hash of the code for passed; "" for a step that runs no tests.
func codeOf(x sio.IO, s state.Step) (string, error) {
	if !needsGreen(s) {
		return "", nil
	}
	return testsel.Code(x)
}

// namedFindings is how many findings the answer of a step names.
const namedFindings = 3

// checked checks the files that the end of a step committed, and names what it found: an agent writes files with shell
// commands too, and no hook sees those.
func checked(x sio.IO, a cli.Answer) cli.Answer {
	if a.Kind != cli.Done {
		return a
	}
	files, err := x.VCS.Changed("HEAD~1..HEAD")
	if err != nil { // the first commit: all that it has
		if files, err = x.VCS.Files("HEAD"); err != nil {
			return a
		}
	}
	r, err := checks.Edited(x, x.Harness.Caller(x.Env).Chat, files)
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
