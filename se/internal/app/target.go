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
	wstate "se/internal/work/state"
)

// target is `se <step>`, the step target generated from the process model (C42; E4 keeps no copy of the step
// graph). It answers "up to date" only when the step is green (C42 use 9). Else, when the step's output is written
// (its owned files changed), it ends the step with its checkpoint: a step runs from start to end without an agent
// (F34). Else running the step lets the integrator do it (C2): the answer names its inputs, its outputs, and the
// same target to run once they are written. A step never pushes (DEC-U82).
func target(x sio.IO, s state.Step, model []state.Step, args []string, t cli.Term) cli.Answer {
	news, unseen := []string(nil), (*cli.Note)(nil)
	if _, prepares := gateOf(model, s); len(args) == 0 && (s.Gate || prepares) { // the person may have sent the gate back since
		news, unseen = sentBack(x)
	}
	a := runStep(x, s, model, args, t)
	if len(news) > 0 && a.Kind == cli.Done {
		a.Result = strings.Join(append(news, a.Result), "\n")
	}
	if unseen != nil {
		a = a.Warn(unseen.Cause, unseen.Remedy)
	}
	return a
}

// runStep is target after SE looked at the issue of a gate that waits.
func runStep(x sio.IO, s state.Step, model []state.Step, args []string, t cli.Term) cli.Answer {
	if len(args) > 0 {
		return cli.Refuse(errid.CliUsage, "se "+s.ID+" takes no arguments", "se "+s.ID)
	}
	st, err := state.ReadStatus(x)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the state ("+err.Error()+")", "se state, then se "+s.ID)
	}
	switch {
	case slices.Contains(st.HandIn, s.ID): // before all else: a step with no change is refused below
		return handIn(x, s, t)
	case st.Is(s.ID, "green"):
		if left := fixesLeft(x, s, model); left != "" {
			return cli.Result(left)
		}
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
		return a
	case st.Waits[s.ID] != "" && st.Gate[s.ID] != "open": // an open gate with an old report gets its brief below
		return cli.Refuse(errid.StateStepIncomplete, "step "+s.ID+" is not done: "+st.Waits[s.ID], "se state names what comes next")
	}
	if st.Gate[s.ID] == "open" { // a gate that was passed before, after a preparation that did not say its review
		if a := onlyChecks(x, s, model); a != nil {
			return *a
		}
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
	if cause, fix, ok := state.OnDefault(x); ok { // the checkpoint would be refused there (C02 error 4)
		first = "first " + fix + " (" + cause + "); "
	}
	done := ""                                     // a step done before whose output still holds is marked done, not written again (C42 error 4)
	if slices.Contains(st.Done, s.ID) && !s.Gate { // only the person passes a gate
		done = `; if its output still holds: se step done ` + s.ID + ` --reason "<why>"`
	}
	lines := []string{s.Label() + ": run (" + from + "): " + first + "write " + state.Places(s) + ", then se " + s.ID + done}
	lines = append(lines, state.Way(x, s)...)
	if b := brief(x, s, len(waiting) > 0); b != "" { // it goes to the reviewer as it is, so it comes last
		return cli.Result(strings.Join(lines, "\n") + b)
	}
	return cli.Result(strings.Join(slices.Insert(lines, 1, s.Do()[1:]...), "\n"))
}

// fixesLeft tells which listed fixes of the passed gate are still to be made; "" for none.
func fixesLeft(x sio.IO, s state.Step, model []state.Step) string {
	left, err := state.FixesLeft(x, model, s)
	if !s.Gate || err != nil || len(left) == 0 {
		return ""
	}
	return state.FixesSay(s, left)
}

// committed says whether the output of the step is in the last commit as it is now.
func committed(x sio.IO, s state.Step) bool {
	untracked, changed, err := x.VCS.Uncommitted()
	return err == nil && !slices.ContainsFunc(append(untracked, changed...), func(p string) bool { return wstate.OwnerOf(s.Owns, p) != "" })
}

// notDone gives the steps that s reads from and that are not green. A repeatable one holds nothing back.
func notDone(st state.Status, s state.Step, model []state.Step) []string {
	return slices.DeleteFunc(slices.Clone(s.Inputs), func(in string) bool {
		return st.Is(in, "green") || slices.Contains(st.HandIn, in) || !slices.ContainsFunc(model, func(m state.Step) bool { return m.ID == in && !m.Repeatable })
	})
}

// tooEarly refuses the end of a gate whose report is not on what the preparation handed over: the preparation is not done, or the
// person said failed since. nil for any other step.
func tooEarly(x sio.IO, st state.Status, s state.Step, model []state.Step) *cli.Answer {
	if !s.Gate {
		return nil
	}
	refuse := func(cause, remedy string) *cli.Answer {
		a := cli.Refuse(errid.StateStepIncomplete, "step "+s.ID+" is not done; nothing committed: "+cause, remedy)
		return &a
	}
	if failed, err := state.SaysFailed(x, s); err != nil {
		return refuse("the checkpoints cannot be read ("+err.Error()+")", "se "+s.ID+" again")
	} else if failed {
		return refuse(wstate.SaysFailed, "write "+strings.Join(s.Inputs, ", ")+" anew and end it; then the report")
	}
	if early := notDone(st, s, model); len(early) > 0 {
		return refuse(strings.Join(early, ", ")+" is not done, and the report is on what it hands over", "end "+early[0]+" with se "+early[0]+", then se "+s.ID)
	}
	return nil
}

// brief gives what the fresh reviewers of the gate s get (F61.b), for the agent to pass on; "" for a step that is no gate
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
		return "\nthere is no task for the reviewers: the files of the project cannot be read (" + err.Error() + "); se " + s.ID + " again"
	}
	b.Read, _ = state.Handed(x, s) // without it the report lacks one line
	b.Last = wstate.Files(x.Files, b.Report) > 0
	for _, h := range s.Holds {
		for i, a := range wstate.AsksEach(h) {
			if i == 0 && len(h.Sections) > 1 { // the first section is round 1
				b.AsksFirst = append(b.AsksFirst, "- "+a)
			} else {
				b.Asks = append(b.Asks, "- "+a)
			}
		}
	}
	if r, ok, err := reviewOf(x, s); ok && err == nil && r.Size == state.SizeDelta {
		var changed []process.Changed
		for _, e := range r.Edits {
			changed = append(changed, process.Changed{Name: e.ID, Was: e.Was, Now: e.Now})
		}
		b = b.ForChange(r.Base, r.Part(), append(slices.Clone(r.Paths), r.Touched...), changed)
	}
	tasks := b.Texts()
	open := ""
	for _, h := range s.Holds {
		for _, q := range h.Open {
			open += "\nopen, the person decides: " + q
		}
	}
	return open + "\nstart a reviewer with a fresh context for round 1, and give it only this:\n" + tasks[0] +
		"\n\nafter its report start a second reviewer with a fresh context for the other rounds, and give it only this:\n" + tasks[1]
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

// passed closes the findings of the tests with no pass when the step s ended and its end needs green tests: the test
// command of the project just ran, and they passed.
func passed(x sio.IO, s state.Step, a cli.Answer) cli.Answer {
	if a.Kind != cli.Done || !slices.ContainsFunc(s.Holds, func(h msg.Hold) bool { return h.Tests == "pass" }) {
		return a
	}
	if c, err := x.VCS.Head("HEAD"); err != nil || strings.Contains(c.Trailers.Get("SE-Tests"), state.NoTestSeen) { // exit 0 alone shows no test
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
