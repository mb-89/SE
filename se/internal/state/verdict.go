package state

import (
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/vc"
	wstate "se/internal/work/state"
)

// Verdict records the verdict of the person on a gate (F61.d, Q9.b): a commit with the verdict, the name of the person
// from Git's identity, the fixes and the answers for the backlogged items. Then it pushes the branch (F4.b): a push that fails is a warning, and the verdict
// stands. It is the one writer. The caller has asked who acts: only a person gives a verdict (F64).
func Verdict(x sio.IO, gate, word string, fixes []string, backlog []wstate.Answer) cli.Answer {
	model, step, refused := stepFor(x, gate, "se "+gate)
	if refused != nil {
		return *refused
	}
	st, err := ReadStatus(x)
	switch v := st.Verdicts[gate]; {
	case err != nil:
		return unreadable(err, "check "+ModelPath)
	case !workStep(step).Judged():
		return cli.Refuse(errid.ProcessGate, gate+" is no gate with a verdict", "se state names the gates")
	case !slices.Contains([]string{wstate.Passed, wstate.WithFixes, wstate.Failed}, word):
		return cli.Refuse(errid.CliUsage, "no verdict "+word, `give "passed", "passed with fixes" or "failed"`)
	case v.Word != "":
		return cli.Refuse(errid.StateVerdictClosed, gate+" has its verdict: "+v.Line(), "a changed chapter goes through its gate preparation, and the gate opens again")
	case !slices.Contains(st.Judge, gate):
		return cli.Refuse(errid.StateVerdictClosed, gate+" is not open for a verdict: "+notOpen(st, step), "se "+gate+" says what comes next")
	}
	fixes = slices.DeleteFunc(slices.Clone(fixes), func(f string) bool { return strings.TrimSpace(f) == "" })
	if word == wstate.WithFixes && len(fixes) == 0 {
		return cli.Refuse(errid.CliUsage, `"passed with fixes" names no fix`, "name each fix")
	}
	name := ""
	if x.Identity != nil {
		if name, _, err = x.Identity.Identity(); err != nil {
			return cli.Fail(errid.VcGit, "cannot read the name that Git commits with ("+err.Error()+")", cli.IdentityRemedy)
		}
	}
	if name == "" {
		return cli.Refuse(errid.StateNewWho, "Git has no name for you, so the verdict would name nobody", cli.IdentityRemedy)
	}
	v := wstate.Verdict{Word: word, By: name, Fixes: fixes, Backlog: backlog}
	if err := record(x, model, step, v); err != nil {
		return cli.Fail(errid.VcGit, "the verdict could not be committed ("+err.Error()+")", "se "+gate+" again")
	}
	a := cli.Result(strings.Join(append([]string{gate + ": " + v.Line()}, after(x)...), "\n"))
	if f := vc.PushGate(x.VCS, gate).Finding; f != nil {
		a = a.Warn(f.Cause, f.Remedy)
	}
	return a
}

// notOpen says why the gate takes no verdict now.
func notOpen(st Status, gate Step) string {
	for _, in := range gate.Inputs {
		if !st.Is(in, "green") {
			return in + " is not done"
		}
	}
	if w := st.Waits[gate.ID]; w != "" {
		return w
	}
	return "it has no committed report"
}

// record writes the commit of the verdict v on the gate.
func record(x sio.IO, model []Step, gate Step, v wstate.Verdict) error {
	_, hash, err := Inputs(wstate.InGit(x.VCS, x.Files), model, gate)
	if err != nil {
		return err
	}
	ts := append(trailers(gate.ID, hash), sio.Trailer{Key: wstate.TrailerVerdict, Value: v.Line()})
	for _, f := range v.Fixes {
		ts = append(ts, sio.Trailer{Key: wstate.TrailerFix, Value: strings.Join(strings.Fields(f), " ")})
	}
	for _, a := range v.Backlog {
		ts = append(ts, sio.Trailer{Key: wstate.TrailerBacklog, Value: a.Text()})
	}
	if v.Of != "" {
		ts = append(ts, sio.Trailer{Key: wstate.TrailerOf, Value: v.Of})
	}
	_, err = x.VCS.CommitEmpty(gate.ID+": "+v.Line(), ts)
	return err
}

// fixed is a gate that passed with fixes, which the end of its preparation says are made.
type fixed struct {
	gate Step
	v    wstate.Verdict
}

// stands writes the verdict of the person again, for the repaired text, and names their own verdict.
func (g fixed) stands(x sio.IO, model []Step) error {
	v := g.v
	v.Of = v.Commit
	return record(x, model, g.gate, v)
}

// fixesMade gives the gates that passed with fixes and read from the step, whose end now says that the fixes are made. It
// refuses the end of the step while its output lacks one of them.
func fixesMade(x sio.IO, model []Step, step Step) ([]fixed, *cli.Answer) {
	fail := func(err error) ([]fixed, *cli.Answer) {
		a := cli.Fail(errid.StateRead, "cannot read the fixes of the gate ("+err.Error()+")", "run se "+step.ID+" again")
		return nil, &a
	}
	if !slices.ContainsFunc(model, func(s Step) bool { return workStep(s).Judged() && slices.Contains(s.Inputs, step.ID) }) {
		return nil, nil
	}
	st, err := ReadStatus(x)
	if err != nil {
		return fail(err)
	}
	var out []fixed
	for _, s := range model {
		v := st.Verdicts[s.ID]
		if v.Word != wstate.WithFixes || v.Of != "" || !slices.Contains(s.Inputs, step.ID) {
			continue
		}
		text := ""
		for _, p := range step.Owns {
			t, err := wstate.Text(x.Files, p)
			if err != nil {
				return fail(err)
			}
			text += "\n" + t
		}
		if lack := wstate.Lacking(v.Fixes, text); len(lack) > 0 {
			a := cli.Refuse(errid.StateStepIncomplete, "step "+step.ID+" is not done; nothing committed: "+Places(step)+" does not name these fixes of "+s.ID+": "+strings.Join(lack, "; "),
				"make each fix, write it there with its place, then se "+step.ID)
			return nil, &a
		}
		out = append(out, fixed{s, v})
	}
	return out, nil
}
