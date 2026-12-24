package app

import (
	"bytes"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/learn"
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
		a := done(checked(x, passed(x, s, code, state.CommitStep(x, s.ID, state.Ending{Late: late, Said: said, Own: state.OwnTerminal(x, t)}))))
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
	if v, _, err := wstate.Proposal(s.Holds, x.Files); err == nil && len(v.Unanswered()) > 0 && st.Gate[s.ID] == wstate.GateOpen {
		return cli.Result(s.Label() + ": " + st.Waits[s.ID] + "; then se " + s.ID)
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
	reviewer, err := brief(x, s, len(waiting) > 0)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot leave out of the brief what is in the backlog ("+err.Error()+")", "se "+s.ID+" again")
	}
	a := cli.Result(s.Label() + ": run (" + from + "): " + first + "write " + state.Places(s) +
		", then se " + s.ID + state.WithYou(s) + done + holdText(s) + reviewer)
	if first != "" || len(waiting) > 0 || !state.ToForm(x.Files, s) {
		return a
	}
	file, asks, err := state.MakeForm(x, s)
	if err != nil { // the step takes a file of any form
		return a.Warn("cannot make the file of the step from the form "+s.Form+" ("+err.Error()+")", "write the file by hand, or run se "+s.ID+" again")
	}
	asks = append(asks, `the form lacks something that it should have? go on, and keep it for the retro: se note "form `+s.Form+`: <what it lacks>"`)
	return cli.Result(s.Label() + ": run (" + from + "): made " + file + " from the form " + s.Form + "; fill it from what the project says, and ask the person only what that does not answer, then se " + s.ID +
		state.WithYou(s) + done + "\n" + strings.Join(append(asks, state.Traces(s)...), "\n"))
}

// brief gives what the fresh reviewer of the gate s gets (F61.b), for the agent to pass on; "" for a step that is no gate
// of a chapter, and for a gate whose preparation is not done. For a prose review it gives the paths that its agent reads. What is in the
// backlog is in neither (F53.b).
func brief(x sio.IO, s state.Step, early bool) (string, error) {
	if early {
		return "", nil
	}
	r, _ := process.ProjectGuidance(x.Files, x.VCS) // a process that does not load gives no brief, and se state says why
	b, err := process.BriefOf(r, s.ID)
	prose := false
	if u, ok := r.Use(s.ID); ok && slices.Contains(u.Tags, "prose-review") {
		prose, err = true, nil
		b = process.Brief{Gate: s.ID, Report: s.Owns[0]}
		for _, in := range u.Inputs {
			if of, ok := r.Use(in); ok {
				b.Paths = append(b.Paths, of.Owns...)
			}
		}
	}
	if err != nil {
		return "", nil
	}
	clipped, cut, err := checks.Clipped(x)
	if err != nil {
		return "", err
	}
	if r, ok, err := reviewOf(x, s); ok && err == nil && r.Size == state.SizeDelta {
		var changed []process.Changed
		for _, e := range r.Edits {
			was, _ := cut(e.Path, []byte(e.Was)) // nothing for a page that is in the backlog as a whole
			now, _ := cut(e.Path, []byte(e.Now))
			if !slices.Contains(clipped, e.ID) && (len(clipped) == 0 || !bytes.Equal(was, now)) {
				changed = append(changed, process.Changed{Name: e.ID, Was: string(was), Now: string(now)})
			}
		}
		b = b.ForChange(r.Base, r.Part(), r.Paths, changed)
	}
	if len(clipped) > 0 {
		gone, copies, err := withoutBacklog(x, b, clipped, cut)
		if err != nil {
			return "", err
		}
		b = b.Without(gone, copies)
	}
	if prose {
		return "\n" + strings.Join(append([]string{"start the agent se-prose-review, and give it these paths: " + strings.Join(b.Paths, ", ") + "."}, b.LeftOut()...), "\n"), nil
	}
	lost, err := checks.LostSincePush(x)
	if err != nil {
		return "", err
	}
	text := b.Text()
	if len(lost) > 0 {
		text += "\nThe work since the last push takes something away. Say of each line, in the round on the goals, whether the project can do without it:\n" + strings.Join(lost, "\n")
	}
	return "\nstart a reviewer with a fresh context, and give it only this:\n" + text, nil
}

// cutPages is the folder with the pages of a gate without what is in the backlog. Each brief makes those of its gate anew.
const cutPages = ".se/review/"

// withoutBacklog gives what of the files of the brief is in the backlog, and writes a copy of each page that holds some of it.
// The report of the gate stays whole: the reviewer writes in it.
func withoutBacklog(x sio.IO, b process.Brief, clipped []string, cut func(string, []byte) ([]byte, bool)) (gone []string, copies []process.Copy, err error) {
	files, err := checks.Tree(x.VCS)
	if err != nil {
		return nil, nil, err
	}
	dir := cutPages + b.Gate
	if err := emptied(x.Files, dir); err != nil {
		return nil, nil, err
	}
	reads := func(p string) bool {
		return wstate.OwnerOf(b.Paths, p) != "" && !strings.HasPrefix(p, b.Report)
	}
	for _, id := range clipped { // a file of code, or one test of it
		if p, _, test := strings.Cut(id, "::"); reads(p) && (!test || !slices.Contains(clipped, p)) {
			gone = append(gone, id)
		}
	}
	for _, p := range files {
		if path.Ext(p) != ".md" || !reads(p) {
			continue
		}
		page, err := x.Files.Read(p)
		if errors.Is(err, sio.ErrNotFound) {
			continue // a file that is gone, but not committed yet
		}
		if err != nil {
			return nil, nil, err
		}
		switch out, keep := cut(p, page); {
		case !keep:
			gone = append(gone, p)
		case !bytes.Equal(out, page):
			c := process.Copy{Page: p, At: dir + "/" + p}
			if err := x.Files.Write(c.At, out, process.ModuleName); err != nil {
				return nil, nil, err
			}
			copies = append(copies, c)
		}
	}
	slices.Sort(gone)
	return gone, copies, nil
}

// emptied removes all that is below the folder dir; a missing one is no error.
func emptied(f sio.Files, dir string) error {
	names, err := f.List(dir)
	if errors.Is(err, sio.ErrNotFound) {
		return nil
	}
	for _, n := range names {
		p := dir + "/" + n
		if f.Remove(p, process.ModuleName) == nil {
			continue
		}
		if err := emptied(f, p); err != nil { // a folder with files in it
			return err
		}
		if err := f.Remove(p, process.ModuleName); err != nil {
			return err
		}
	}
	return err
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
// commands too, and no hook sees those. It names the comments of a review that still wait on them too.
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
	if says := learn.CommentsOn(x, files); says != "" {
		a.Result += "\n" + says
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
