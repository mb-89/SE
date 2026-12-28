package app

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/process"
	"se/internal/state"
	"se/internal/vc"
	wstate "se/internal/work/state"
)

// This file hands a gate to the person (F61.d). A gate is an issue like every other: the issues of the steps of its chapter block it, and it
// blocks the first issue of the next chapter. SE writes its text from the report, and the flow tool does the rest: the bless comes back with the
// merge of the branch, and a send back is work on the same issue. SE asks GitHub nothing. A project without the flow tool has no issues: there
// the person passes the gate in a terminal of their own (blessHere).

// ownTerminal says whether a person typed the command in a terminal of their own: no agent, and nothing inside or below a session.
func ownTerminal(x sio.IO, t cli.Term) bool {
	return state.OwnTerminal(x, t)
}

// issuePath is the file with the text of the issue. It stays on this machine.
func issuePath(id string) string { return ".se/issues/" + id + ".md" }

// handIn brings the gate s to the person: with the text of its issue where one can carry their yes, else in a terminal of their own.
func handIn(x sio.IO, s state.Step, t cli.Term) cli.Answer {
	remotes, err := x.VCS.Remotes()
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot read the remotes ("+err.Error()+")", "se "+s.ID+" again")
	}
	p, err := pageOf(x, s)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot write what the person decides on at "+s.ID+" ("+why(err)+")", "se "+s.ID+" again")
	}
	if none := wstate.NoIssue(x.Files, remotes); none != "" {
		return blessHere(x, s, p, none, t)
	}
	if err := x.Files.Write(issuePath(s.ID), []byte(p.issue(s.ID, s.ID, cmp.Or(s.Name, "The gate of the chapter"), x.Clock.Now())), process.ModuleName); err != nil {
		return cli.Fail(errid.StateWrite, "cannot write the text of the issue of "+s.ID+" ("+err.Error()+")", "se "+s.ID+" again")
	}
	return cli.Result(s.ID + ": ready for the person, as an issue; its text is in " + issuePath(s.ID) + "\n" +
		state.HandIn + "\n" +
		"it is one issue: the issues of the steps of its chapter block it, the preparation last, and it blocks the first issue of the next chapter\n" +
		"make no issue of the next chapter before it has passed: se " + s.ID + " then names them in their order\n" +
		afterwards(p) + toIssues(p.points) +
		"only the word of the person passes " + s.ID + ": Bless on the issue, or a clear yes in the chat, which you write there in the way of the flow tool, with their words; sent back, the same issue is worked again: a new preparation, then the rounds again")
}

// afterwards says what becomes of the listed fixes once the person passed the gate; "" for none.
func afterwards(p page) string {
	if len(p.fixes) == 0 {
		return ""
	}
	return "after their bless the listed fixes are one ordinary issue, with no review and no bless of its own; it blocks the next chapter too: " +
		strings.Join(p.fixes, "; ") + "\n"
}

// nextIssues tells the agent which issues to make once the gate s has passed, in their order, with what each waits for. The flow tool links an
// issue only when it is made, and only to issues that are open then: so the listed fixes come first, no issue of the next chapter is made before,
// and none names the gate, whose issue is closed. "" for a project without issues, and behind the last gate.
func nextIssues(x sio.IO, s state.Step, model []state.Step) (string, error) {
	remotes, err := x.VCS.Remotes()
	if err != nil || !s.Gate || wstate.NoIssue(x.Files, remotes) != "" {
		return "", err
	}
	said, err := wstate.SaidOf(s.Holds, x.Files)
	if err != nil {
		return "", err
	}
	var out, first []string
	row := func(name string, after []string) {
		if name += ", after nothing"; len(after) > 0 {
			name = strings.TrimSuffix(name, "nothing") + `["` + strings.Join(after, `", "`) + `"]`
		}
		out = append(out, name)
	}
	if fixes := "fixes of " + s.ID; len(said.Fixes) > 0 {
		if err := x.Files.Write(issuePath("fixes-"+s.ID), []byte(fixesIssue(fixes, said.Fixes, x.Clock.Now())), process.ModuleName); err != nil {
			return "", err
		}
		row(fixes+", with its text in "+issuePath("fixes-"+s.ID), nil)
		first = []string{fixes}
	}
	i := slices.IndexFunc(model, func(m state.Step) bool { return m.ID == s.ID })
	if j := slices.IndexFunc(model[i+1:], func(m state.Step) bool { return m.Gate }); j >= 0 {
		next := model[i+1+j]
		chapter := state.ChapterSteps(model, next)
		var all []string
		for _, m := range model {
			prep := slices.Contains(next.Inputs, m.ID)
			if !prep && !slices.ContainsFunc(chapter, func(c state.Step) bool { return c.ID == m.ID }) {
				continue
			}
			after := slices.DeleteFunc(slices.Clone(m.Inputs), func(in string) bool { return !slices.Contains(all, in) })
			if prep {
				after = all
			} else if len(after) == 0 {
				after = first
			}
			row(m.Label(), after)
			all = append(all, m.ID)
		}
		row(next.Label(), all)
	}
	if len(out) == 0 {
		return "", nil
	}
	return "\nmake these issues now where they are missing, in this order, each with this in its line after:\n- " + strings.Join(out, "\n- "), nil
}

// fixesIssue is the text of the issue with the listed fixes of a gate: a step of the flow tool that goes in by its green checks. No other issue
// that SE writes says so, for the person asked for no second review of these alone.
func fixesIssue(name string, fixes []string, day time.Time) string {
	return "---\ntemplate: step\nstep: " + name + "\nbless: no\nestimate_min: 5\n---\n# " + strings.ReplaceAll(name, " ", "-") + " The listed fixes of the gate\n\n- " +
		strings.Join(fixes, "\n- ") + "\n\n## Versions\n\n| Version | Date | Event | By | What changed |\n| --- | --- | --- | --- | --- |\n| v1 | " +
		day.Format("2006-01-02") + " | Card |  | the fixes that the reviewers list |\n"
}

// toIssues names each point that goes to an issue, a line for the agent: SE asks GitHub nothing, so that issue does not know of it
// (PS2.12). "" for none.
func toIssues(points []wstate.Point) string {
	var out []string
	for _, p := range points {
		if strings.Contains(p.Where, "#") {
			out = append(out, p.ID+" into "+p.Where+" ("+p.Point+")")
		}
	}
	if len(out) == 0 {
		return ""
	}
	return "write each point into its issue, which does not know of it: " + strings.Join(out, ", ") + "\n"
}

// byWeight gives the points in the order of how much they matter, the most first.
func byWeight(points []wstate.Point) []wstate.Point {
	weight := map[string]int{"H": 0, "M": 1, "L": 2}
	of := func(p wstate.Point) int { return weight[p.Impact]*3 + weight[p.Difficulty] }
	out := slices.Clone(points)
	slices.SortStableFunc(out, func(a, b wstate.Point) int { return of(a) - of(b) })
	return out
}

// blessHere asks the person for their verdict on the gate s in a terminal of their own. An agent, and a person who types inside a session, get
// the text for them, and nothing passes. none says why no issue carries the bless.
func blessHere(x sio.IO, s state.Step, p page, none string, t cli.Term) cli.Answer {
	if !ownTerminal(x, t) {
		return cli.Result(s.ID+": ready for the person; "+none+". Send them this text:\n\n"+p.text()+"\n\n"+toIssues(p.points)+
			"Nothing after this gate starts before they passed it.").
			Warn("only the person passes "+s.ID, "the person types se "+s.ID+" in a terminal of their own and answers yes or no"+state.Caller(x).Below())
	}
	switch strings.ToLower(t.Ask(p.text() + "\n\nyes passes it, no says that it is done again, and anything else leaves it open:")) {
	case "y", "yes":
		return pushGate(x, s, state.BlessStep(x, s.ID))
	case "n", "no":
		return cli.Result(s.ID + " has not passed: it is done again, with a new preparation and then the rounds; tell the agent what is wrong")
	}
	return cli.Result("no verdict: " + s.ID + " waits")
}

// pushGate pushes the branch that is checked out, once the person passed the gate s (DEC-U82): a step commits, and only a gate pushes. a is the
// answer of their yes, which stands whatever becomes of the push. The hooks of Git judge it like each other push, and a refusal is a warning with
// their words. With the flow tool the merge of the gate's issue is on the remote already, so nothing is left to push there.
func pushGate(x sio.IO, s state.Step, a cli.Answer) cli.Answer {
	if a.Kind != cli.Done {
		return a
	}
	if branch, err := x.VCS.Branch(); err == nil && branch == releaseBranch(x, schema(), "") {
		return a.Warn("not pushed: "+branch+" is the release branch, and only se release moves it", "se release when you want to release")
	}
	p := vc.PushGate(x.VCS, s.ID)
	if p.Finding != nil {
		return a.Warn("not pushed: "+p.Finding.Cause, p.Finding.Remedy)
	}
	a.Result += "\npushed " + p.Branch + " to " + p.Remote
	return a
}

// askHere asks the person for their word on a step that holds something they decide (hold.person), in a project without issues: in a terminal of
// their own, as at a gate. With issues SE only says so, and the issue of the step waits for them. nil: the step goes on to its end.
func askHere(x sio.IO, s state.Step, t cli.Term) *cli.Answer {
	var asks []string
	for _, h := range s.Holds {
		asks = append(asks, h.Person...)
	}
	remotes, err := x.VCS.Remotes()
	if err != nil {
		a := cli.Fail(errid.VcGit, "cannot read the remotes ("+err.Error()+")", "se "+s.ID+" again")
		return &a
	}
	if s.Gate || len(asks) == 0 || wstate.NoIssue(x.Files, remotes) == "" {
		return nil
	}
	if !ownTerminal(x, t) {
		a := cli.Refuse(errid.StateStepIncomplete, "step "+s.ID+" is not done; nothing committed: the person decides here: "+strings.Join(asks, "; "),
			"send them what "+state.Places(s)+" says; then they type se "+s.ID+" in a terminal of their own and answer yes"+state.Caller(x).Below())
		return &a
	}
	switch strings.ToLower(t.Ask("**You decide in " + s.Label() + ".** Read " + state.Places(s) + ".\n\n- " + strings.Join(asks, "\n- ") + "\n\nyes ends the step, and anything else leaves it open:")) {
	case "y", "yes":
		return nil
	}
	a := cli.Result(s.ID + " waits; tell the agent what you want instead")
	return &a
}

// outputOf gives the text of what the step wrote.
func outputOf(x sio.IO, s state.Step) (string, error) {
	var out []string
	for _, p := range s.Owns {
		t, err := wstate.Text(x.Files, p)
		if err != nil {
			return "", err
		}
		out = append(out, t)
	}
	return strings.Join(out, "\n"), nil
}
