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
	if len(args) > 0 {
		return cli.Refuse(errid.CliUsage, "se "+s.ID+" takes no arguments", "se "+s.ID)
	}
	st, err := state.ReadStatus(x)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the state ("+err.Error()+")", "se state, then se "+s.ID)
	}
	gate := behind(st, s, model)
	switch {
	case gate != nil && !st.Is(s.ID, "green"): // before all else, and with nothing on what to write
		return *gate
	case s.Gate && strings.HasPrefix(st.Waits[s.ID], wstate.WaitsForYou) && len(st.Changed[s.ID]) == 0: // before all else: a step with no change is refused below
		return handIn(x, s, t)
	case st.Is(s.ID, "green"):
		next, err := nextIssues(x, s, model)
		if err != nil {
			return cli.Fail(errid.StateRead, "cannot say which issues come after "+s.ID+" ("+why(err)+")", "se "+s.ID+" again")
		}
		if s.Gate {
			next = lateReview(x, s, st) + next // the small review first, for the list stands there each time
		}
		return cli.Result(s.Label() + ": up to date (inputs unchanged since its checkpoint); for a change, edit " + state.Places(s) + ", then se " + s.ID + next)
	case len(st.Missing[s.ID]) > 0 && len(st.Changed[s.ID]) == 0 && !wstate.OneByOne(s.Holds):
		return cli.Refuse(errid.StateStepIncomplete, "step "+s.ID+" is not done: "+strings.Join(st.Missing[s.ID], "; "), "write what is missing, then se "+s.ID)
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
		if cause, remedy := unanswered(x, s, model); cause != "" {
			return cli.Refuse(errid.StateStepIncomplete, "step "+s.ID+" is not done; nothing committed: "+cause, remedy)
		}
		tried, err := triedBeside(x, s, st.Changed[s.ID]) // read before the end, which takes them in
		if err != nil {
			return cli.Fail(errid.StateRead, "cannot read the output of "+s.ID+" ("+err.Error()+")", "se "+s.ID+" again")
		}
		waits := false
		a := state.CommitStep(x, s.ID, func() *cli.Answer {
			a := askHere(x, s, t, "se "+s.ID)
			waits = a != nil
			return a
		})
		if waits {
			return a
		}
		a = done(checked(x, passed(x, s, a)))
		if early := slices.DeleteFunc(notDone(st, s, model), func(in string) bool { return slices.Contains(st.Done, in) }); a.Kind == cli.Done && len(early) > 0 {
			a = a.Warn(s.ID+" is done before "+strings.Join(early, ", ")+", which it reads from", "do "+early[0]+" first; then look at "+s.ID+" again")
		}
		if s.Gate && a.Kind == cli.Done {
			if text, err := outputOf(x, s); err == nil && wstate.SaidIn(text).Short == "" {
				a = a.Warn("the report of "+s.ID+" does not say to the person what the chapter says, so their text only says that it ends", "ask the reviewer for the line "+wstate.ShortSay+", then se "+s.ID)
			}
		}
		if parts, _, err := wstate.NotFresh(s.Holds, x.Files); a.Kind == cli.Done && err == nil && len(parts) > 0 {
			a = a.Warn("nobody with a fresh context did "+strings.Join(parts, ", ")+" of "+s.ID+", and the gate of the chapter tells the person so",
				"where a subagent can be started after all: let it do that, write what it found, then se "+s.ID)
		}
		now, err := state.ReadStatus(x)
		if a.Kind == cli.Done && err == nil {
			a = withLate(now, s, a)
			if ps, of, beside := amongOthers(now, model, s); len(ps) > 0 {
				a = a.Warn(strings.Join(ps, ", ")+" is in the place of step "+of+", which counts as changed now",
					"a test of a package stands beside its code, in "+beside+": move it there, then se "+s.ID+" again; a test of step "+of+" changes only by a change request")
			}
			if tried != "" {
				a = a.Warn(tried, "take out what was only tried; code that stays belongs to a package that names its files and its tests")
			}
			a.Result += fixesBefore(x, s, model)
		}
		if a.Kind == cli.Done && err == nil && s.Gate && strings.HasPrefix(now.Waits[s.ID], wstate.WaitsForYou) {
			v := handIn(x, s, t)
			v.Warnings = append(a.Warnings, v.Warnings...)
			v.Result = strings.Trim(a.Result+"\n"+v.Result, "\n")
			return v
		}
		return a
	case st.Waits[s.ID] != "" && st.Gate[s.ID] != "open": // an open gate with an old report gets its brief below
		return cli.Refuse(errid.StateStepIncomplete, "step "+s.ID+" is not done: "+st.Waits[s.ID], "se state names what comes next")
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
	done := ""                                                                   // a step done before whose output still holds is marked done, not written again (C42 error 4)
	if slices.Contains(st.Done, s.ID) && !s.Gate && len(st.Missing[s.ID]) == 0 { // only the person passes a gate
		done = `; if its output still holds: se step done ` + s.ID + ` --reason "<why>"`
	}
	fixes := fixesBefore(x, s, model)
	lines := []string{s.Label() + ": run (" + from + "): " + first + "write " + state.Places(s) + ", then se " + s.ID + done}
	if wstate.OneByOne(s.Holds) {
		for _, l := range st.Missing[s.ID] {
			lines = append(lines, "  now: "+l)
		}
		if none, err := wstate.NothingDue(s.Holds, s.Holds[0], x.Files); err == nil && none {
			lines = append(lines, "  now: each one is in the backlog, so nothing is asked: say that in one line in "+state.Places(s))
		}
	}
	if fixes != "" {
		lines = append(lines, strings.TrimPrefix(fixes, "\n"))
	}
	lines = append(lines, state.Way(x, s)...)
	if s.ID == model[0].ID {
		if remotes, err := x.VCS.Remotes(); err == nil && wstate.NoIssue(x.Files, remotes) == "" {
			if rows := issuesTo(model, nil); len(rows) > 0 {
				lines = append(lines, strings.TrimPrefix(makeThese, "\n")+strings.Join(rows, "\n- "))
			}
		}
	}
	if b := brief(x, s, len(waiting) > 0); b != "" { // it goes to the reviewer as it is, so it comes last
		return cli.Result(strings.Join(lines, "\n") + b)
	}
	return cli.Result(strings.Join(slices.Insert(lines, 1, s.Do()[1:]...), "\n"))
}

// notDone gives the steps that s reads from and that are not green. A repeatable one holds nothing back.
func notDone(st state.Status, s state.Step, model []state.Step) []string {
	return slices.DeleteFunc(slices.Clone(s.Inputs), func(in string) bool {
		return st.Is(in, "green") || !slices.ContainsFunc(model, func(m state.Step) bool { return m.ID == in && !m.Repeatable })
	})
}

// tooEarly refuses the end of a gate whose preparation is not done, for the report is on what that hands over.
func tooEarly(x sio.IO, st state.Status, s state.Step, model []state.Step) *cli.Answer {
	refuse := func(cause, remedy string) *cli.Answer {
		a := cli.Refuse(errid.StateStepIncomplete, "step "+s.ID+" is not done; nothing committed: "+cause, remedy)
		return &a
	}
	if early := notDone(st, s, model); s.Gate && len(early) > 0 {
		return refuse(strings.Join(early, ", ")+" is not done, and the report is on what it hands over", "end "+early[0]+" with se "+early[0]+", then se "+s.ID)
	}
	return nil
}

// behind refuses a step behind a gate that has not passed: nothing after a gate starts before it.
func behind(st state.Status, s state.Step, model []state.Step) *cli.Answer {
	for _, g := range model {
		if g.Gate && g.ID != s.ID && st.Gate[g.ID] != wstate.GatePassed && readsFrom(model, s, g.ID, map[string]bool{}) {
			a := cli.Refuse(errid.StateStepIncomplete, g.ID+" has not passed, and nothing after a gate starts before it: "+s.ID+" waits", "se "+g.ID+" says what it waits for")
			return &a
		}
	}
	return nil
}

// readsFrom says whether the step s reads from the step id, directly or through other steps.
func readsFrom(model []state.Step, s state.Step, id string, seen map[string]bool) bool {
	return slices.ContainsFunc(s.Inputs, func(in string) bool {
		if in == id {
			return true
		}
		i := slices.IndexFunc(model, func(m state.Step) bool { return m.ID == in })
		if i < 0 || seen[in] {
			return false
		}
		seen[in] = true
		return readsFrom(model, model[i], id, seen)
	})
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
	for _, h := range s.Holds {
		for i, a := range wstate.AsksEach(h) {
			if i == 0 && len(h.Sections) > 1 { // the first section is round 1
				b.AsksFirst = append(b.AsksFirst, "- "+a)
			} else {
				b.Asks = append(b.Asks, "- "+a)
			}
		}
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

// withLate adds to the end a of the step s that the gate of its chapter has passed and stays so.
func withLate(st state.Status, s state.Step, a cli.Answer) cli.Answer {
	for _, g := range st.Model {
		if a.Kind == cli.Done && g.Gate && slices.ContainsFunc(state.ChapterSteps(st.Model, g), func(m state.Step) bool { return m.ID == s.ID }) {
			a.Result = strings.Join(append([]string{a.Result}, st.LateLine(g.ID)...), "\n")
		}
	}
	return a
}

// lateReview gives the task for the small review of what changed in the chapter since its gate passed (F37.e); "" for no change.
func lateReview(x sio.IO, s state.Step, st state.Status) string {
	if len(st.Late[s.ID]) == 0 {
		return ""
	}
	r, _ := process.ProjectGuidance(x.Files, x.VCS)
	b, err := process.BriefOf(r, s.ID)
	if err != nil { // a process of the project's own, whose gate names no chapter: it has no method of the review
		b = process.Brief{Gate: s.ID, Report: s.Owns[0]}
	}
	page := b.Report + process.LatePage
	return "\nits chapter changed after the reviewers looked. It stays passed, and nothing comes back to the person. Is the change only the listed fixes? Then one line in " + page + " that says so is enough. " +
		"Else give a reviewer with a fresh context the task below. Then end it with se " + s.ID + ", and leave the answer as a note on the issue of " + s.ID + ":\n" + b.Late(st.Looked[s.ID], st.Late[s.ID])
}

// fixesBefore is fixesFirst for the gates that the step s reads from.
func fixesBefore(x sio.IO, s state.Step, model []state.Step) (out string) {
	for _, g := range model {
		if g.Gate && slices.Contains(s.Inputs, g.ID) {
			out += fixesFirst(x, g)
		}
	}
	return out
}

// fixesFirst names the listed fixes of the passed gate g in a project without issues, where no issue holds them; "" for none.
func fixesFirst(x sio.IO, g state.Step) string {
	remotes, err := x.VCS.Remotes()
	said, _ := wstate.SaidOf(g.Holds, x.Files)
	if err != nil || len(said.Fixes) == 0 || wstate.NoIssue(x.Files, remotes) == "" {
		return ""
	}
	return "\nthe listed fixes of " + g.ID + " come before the next chapter, with no review of their own: " + strings.Join(said.Fixes, "; ") +
		". Nothing waits for them: when they are made, write \"" + g.ID + " fixes: done\" into the next gate preparation, else the next gate names them to the person"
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
	c, err := x.VCS.Head("HEAD")
	if ran := c.Trailers.Get("SE-Tests"); err != nil || ran == "" || strings.Contains(ran, state.NoTestSeen) { // no run shows nothing, and exit 0 alone shows no test
		return a
	}
	if err := testsel.AllPass(x); err != nil {
		return a.Warn("cannot close the findings of the tests ("+err.Error()+")", "se test")
	}
	return a
}

// triedBeside says which code goes in with packages whose cards say that they have none, where no package with code goes in with them; "" for none.
func triedBeside(x sio.IO, s state.Step, changed []string) (string, error) {
	bare, code, err := wstate.Bare(s.Holds, x.Files, changed)
	if err != nil || code || len(bare) == 0 {
		return "", err
	}
	files, err := state.CodeChanged(x, s)
	if err != nil || len(files) == 0 {
		return "", err
	}
	_, headings, _, _, _ := wstate.NoCode(s.Holds, x.Files)
	return strings.Join(files, ", ") + " goes in with " + strings.Join(bare, ", ") + ", whose card says none for its " + strings.ToLower(strings.Join(headings, " and its ")), nil
}

// amongOthers gives the files that changed among the tests of an earlier step, which must fail there, whoever committed them, at the end of a step that
// goes package by package and whose own tests must pass; of is that step, and beside the place of the code.
func amongOthers(st state.Status, model []state.Step, s state.Step) (ps []string, of, beside string) {
	i := slices.IndexFunc(s.Holds, func(h msg.Hold) bool { return h.Tests == "pass" })
	if i < 0 || !wstate.OneByOne(s.Holds) {
		return nil, "", ""
	}
	for _, o := range model {
		for _, p := range st.Changed[o.ID] {
			if slices.ContainsFunc(o.Holds, func(h msg.Hold) bool { return h.Tests == "fail" && wstate.OwnerOf([]string{h.In}, p) != "" }) {
				ps, of = append(ps, p), o.ID
			}
		}
	}
	return ps, of, s.Holds[i].In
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
