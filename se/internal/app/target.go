package app

import (
	"cmp"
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
	wstate "se/internal/work/state"
)

// target is `se <step>`, the step target generated from the process model (C42; E4 keeps no copy of the step
// graph). It answers "up to date" only when the step is green (C42 use 9). Else, when the step's output is written
// (its owned files changed), it ends the step with its checkpoint: a step runs from start to end without an agent
// (F34). Else running the step lets the integrator do it (C2): the answer names its inputs, its outputs, and the
// same target to run once they are written. A step never pushes (DEC-U82).
func target(x sio.IO, s state.Step, model []state.Step, args []string, t cli.Term) cli.Answer {
	return withAnswers(x, s.ID, func() cli.Answer { return ended(x, s, model, args, t) })
}

// ended is target without the answers of the person to other steps.
func ended(x sio.IO, s state.Step, model []state.Step, args []string, t cli.Term) cli.Answer {
	asItIs := s.Gate && slices.Equal(args, []string{state.AsItIsFlag})
	if len(args) > 0 && !asItIs {
		return cli.Refuse(errid.CliUsage, "se "+s.ID+" takes no arguments", "se "+s.ID)
	}
	st, err := state.ReadStatus(x)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the state ("+err.Error()+")", "se state, then se "+s.ID)
	}
	if asItIs && !slices.Contains(st.HandIn, s.ID) {
		p, ok, err := state.LastSaid(x, s)
		if err != nil || !ok || p.Word != wstate.Failed || len(st.Changed[s.ID]) > 0 || st.Is(s.ID, "green") {
			return cli.Refuse(errid.StateStepIncomplete, state.AsItIsFlag+" is for a gate whose last committed review says failed, and "+s.ID+" is none", "se "+s.ID)
		}
		if said, err := state.Unrepaired(x, s); err != nil || said == "" || len(changedOf(st, s, model)) > 0 { // nobody reviewed the text of today
			return cli.Refuse(errid.StateStepIncomplete, "the chapter changed after the review of "+s.ID+", so a yes to that review would pass a text that nobody read", "end the changed steps and "+strings.Join(s.Inputs, ", ")+", and let a fresh reviewer write the report")
		}
		if a := state.AsItIs(x, s.ID); a != nil {
			return *a
		}
		return handIn(x, s, t)
	}
	switch {
	case slices.Contains(st.HandIn, s.ID): // before all else: a step with no change is refused below
		return handIn(x, s, t)
	case slices.Contains(st.Choices, s.ID) && len(st.Changed[s.ID]) == 0:
		return choose(x, s, t)
	case slices.Contains(st.Unseen, s.ID) && st.Is(s.ID, "green"):
		return show(x, s, cli.Result(s.Label()+": up to date, and the person did not see it in the chat yet"))
	case st.Is(s.ID, "green"):
		return cli.Result(s.Label() + ": up to date (inputs unchanged since its checkpoint); for a change, edit " + state.Places(s) + ", then se " + s.ID)
	case len(st.Missing[s.ID]) > 0 && len(st.Changed[s.ID]) == 0:
		return cli.Refuse(errid.StateStepIncomplete, "step "+s.ID+" is not done: "+strings.Join(st.Missing[s.ID], "; "), "write what is missing, then se "+s.ID)
	case len(st.Changed[s.ID]) > 0 && s.Gate && committed(x, s): // a merge brought the report of another branch: a new review is due
	case len(st.Changed[s.ID]) > 0:
		if a := tooEarly(x, st, s, model); a != nil {
			return *a
		}
		done, refused := prepared(x, s, model, t)
		if refused != nil {
			return *refused
		}
		if a := unsettled(x, s, model); a != nil {
			return *a
		}
		late, refused := reviewed(x, s, model)
		if refused != nil {
			return *refused
		}
		a := done(checked(x, passed(x, s, state.CommitStep(x, s.ID, late...))))
		if early := slices.DeleteFunc(notDone(st, s, model), func(in string) bool { return slices.Contains(st.Done, in) }); a.Kind == cli.Done && len(early) > 0 {
			a = a.Warn(s.ID+" is done before "+strings.Join(early, ", ")+", which it reads from", "do "+early[0]+" first; then look at "+s.ID+" again")
		}
		if cause, remedy := unanswered(x, s, model); cause != "" && a.Kind == cli.Done {
			a = a.Warn(cause, remedy)
		}
		if s.Gate && a.Kind == cli.Done {
			if text, err := outputOf(x, s); err == nil {
				if wstate.SaidIn(text).Short == "" {
					a = a.Warn("the report of "+s.ID+" does not say to the person what the chapter says, so their text only says that it ends", "ask the reviewer for the line "+wstate.ShortSay+", then se "+s.ID)
				}
				if older, err := state.ReadOlder(x, s, text); err == nil && older {
					a = a.Warn("the report of "+s.ID+" is on an older text: the chapter changed after the reviewer read it", "let a fresh reviewer read it: se "+s.ID+" gives the task; or go on, and the text for the person says so")
				}
			}
		}
		now, err := state.ReadStatus(x)
		if a.Kind == cli.Done && err == nil && slices.Contains(now.HandIn, s.ID) {
			v := handIn(x, s, t)
			v.Warnings = append(a.Warnings, v.Warnings...)
			v.Result = strings.Trim(a.Result+"\n"+v.Result, "\n")
			return v
		}
		if a.Kind == cli.Done && err == nil && slices.Contains(now.Choices, s.ID) && byIssue(x) {
			a.Result += "\n" + s.ID + " is a real choice of the person: the issue of the gate asks for it, and the work goes on"
			return a
		}
		if a.Kind == cli.Done && err == nil && slices.Contains(now.Choices, s.ID) {
			v := choose(x, s, t)
			v.Warnings = append(a.Warnings, v.Warnings...)
			v.Result = a.Result + "\n" + v.Result
			return v
		}
		if a.Kind == cli.Done && s.End == process.EndShown {
			return show(x, s, a)
		}
		if err == nil && now.Gate[s.ID] == wstate.GatePassed && a.Kind == cli.Done && len(late) > 0 {
			a.Result += "\n" + s.ID + ": the yes of the person stands: a second agent read the change alone and says " + said(x, s)
		}
		if twice, err := state.FailedTwice(x, s); s.Gate && a.Kind == cli.Done && err == nil && twice {
			a = a.Warn("two reviews of "+s.ID+" in a row say failed", "stop and ask the person in the chat: repair it once more, or let them see it as it is with se "+s.ID+" "+state.AsItIsFlag)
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
	if v, _, err := wstate.Proposal(s.Holds, x.Files); err == nil && len(v.Unanswered()) > 0 && st.Gate[s.ID] == wstate.GateOpen {
		return cli.Result(s.Label() + ": " + st.Waits[s.ID] + "; then se " + s.ID)
	}
	var paths []string
	waiting := notDone(st, s, model)
	for _, in := range s.Inputs {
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
	done := ""                                     // a step done before whose output still holds is marked done, not written again (C42 error 4)
	if slices.Contains(st.Done, s.ID) && !s.Gate { // only the person passes a gate
		done = `; if its output still holds: se step done ` + s.ID + ` --reason "<why>"`
	}
	return cli.Result(s.Label() + ": run (" + from + "): " + first + "write " + state.Places(s) +
		", then se " + s.ID + done + cmp.Or(brief(x, s, len(waiting) > 0), holdText(s)))
}

// committed says whether the output of the step is in the last commit as it is now.
func committed(x sio.IO, s state.Step) bool {
	untracked, changed, err := x.VCS.Uncommitted()
	return err == nil && !slices.ContainsFunc(append(untracked, changed...), func(p string) bool { return wstate.OwnerOf(s.Owns, p) != "" })
}

// changedOf gives the steps of the chapter of the gate s, and its preparation, that are not as the gate read them. A failed review holds
// its preparation open by itself, so its own state says nothing.
func changedOf(st state.Status, s state.Step, model []state.Step) []string {
	var out []string
	for _, m := range state.ChapterSteps(model, s) {
		if !st.Is(m.ID, "green") && !m.Repeatable {
			out = append(out, m.ID)
		}
	}
	for _, in := range s.Inputs {
		if len(st.Changed[in]) > 0 {
			out = append(out, in)
		}
	}
	return out
}

// said gives the word of the report of the gate.
func said(x sio.IO, s state.Step) string {
	p, _, _ := wstate.Proposal(s.Holds, x.Files)
	return p.Word
}

// notDone gives the steps that s reads from and that are not green. A repeatable one holds nothing back.
func notDone(st state.Status, s state.Step, model []state.Step) []string {
	return slices.DeleteFunc(slices.Clone(s.Inputs), func(in string) bool {
		return st.Is(in, "green") || slices.Contains(st.HandIn, in) || !slices.ContainsFunc(model, func(m state.Step) bool { return m.ID == in && !m.Repeatable })
	})
}

// tooEarly refuses the end of a gate whose report is not on what the preparation handed over: the preparation is not done, or what
// the last review found is not repaired yet. nil for any other step.
func tooEarly(x sio.IO, st state.Status, s state.Step, model []state.Step) *cli.Answer {
	if !s.Gate {
		return nil
	}
	refuse := func(cause, remedy string) *cli.Answer {
		a := cli.Refuse(errid.StateStepIncomplete, "step "+s.ID+" is not done; nothing committed: "+cause, remedy)
		return &a
	}
	if early := notDone(st, s, model); len(early) > 0 {
		return refuse(strings.Join(early, ", ")+" is not done, and the report is on what it hands over", "end "+early[0]+" with se "+early[0]+", then se "+s.ID)
	}
	said, err := state.Unrepaired(x, s)
	if err != nil {
		return refuse("the last report cannot be read ("+err.Error()+")", "se "+s.ID+" again")
	}
	if said != "" {
		return refuse("the reviewer said "+said+", and there is no newer preparation", "repair the chapter, end "+strings.Join(s.Inputs, ", ")+" again; then the report")
	}
	return nil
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
	if b.Paths, err = there(x.Files, b.Paths); err != nil {
		return "\nthere is no task for the reviewer: the files of the project cannot be read (" + err.Error() + "); se " + s.ID + " again"
	}
	b.Read, _ = state.Handed(x, s) // without it the report lacks one line
	b.Last, b.Asks = wstate.Files(x.Files, b.Report) > 0, state.HoldLines(s)
	if r, ok, err := reviewOf(x, s); ok && err == nil && r.Size == state.SizeDelta {
		var changed []process.Changed
		for _, e := range r.Edits {
			changed = append(changed, process.Changed{Name: e.ID, Was: e.Was, Now: e.Now})
		}
		b = b.ForChange(r.Base, r.Part(), r.Paths, changed)
	}
	return "\nstart a reviewer with a fresh context, and give it only this:\n" + b.Text()
}

// there gives the paths of a brief as they are in the project: a folder stays, and a file or a pattern of the top (*.py) becomes
// the files that are there.
func there(f sio.Files, paths []string) ([]string, error) {
	top, err := f.List(".")
	if err != nil {
		return nil, err
	}
	var out []string
	for _, p := range paths {
		if strings.Contains(p, "/") {
			out = append(out, p)
			continue
		}
		for _, n := range top {
			if wstate.OwnerOf([]string{p}, n) != "" && !slices.Contains(out, n) {
				out = append(out, n)
			}
		}
	}
	return out, nil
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
