package app

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/land"
	"se/internal/process"
	"se/internal/state"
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
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the process ("+err.Error()+")", "se "+s.ID+" again")
	}
	if err := x.Files.Write(issuePath(s.ID), []byte(p.issue(s.ID, afterOf(model, s), s.ID, cmp.Or(s.Name, "The gate of the chapter"), x.Clock.Now())), process.ModuleName); err != nil {
		return cli.Fail(errid.StateWrite, "cannot write the text of the issue of "+s.ID+" ("+err.Error()+")", "se "+s.ID+" again")
	}
	return cli.Result(s.ID + ": ready for the person, as an issue; its text is in " + issuePath(s.ID) + "\n" +
		"take over the rows that the issue has under Versions, and add one\n" +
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
// and none names the gate, whose issue is closed. A project without issues gets the listed fixes alone.
func nextIssues(x sio.IO, s state.Step, model []state.Step) (string, error) {
	remotes, err := x.VCS.Remotes()
	if err != nil || !s.Gate {
		return "", err
	}
	if wstate.NoIssue(x.Files, remotes) != "" {
		return fixesFirst(x, s), nil
	}
	said, err := wstate.SaidOf(s.Holds, x.Files)
	if err != nil {
		return "", err
	}
	var out, first []string
	if fixes := "fixes of " + s.ID; len(said.Fixes) > 0 {
		if err := x.Files.Write(issuePath("fixes-"+s.ID), []byte(fixesIssue(fixes, said.Fixes, x.Clock.Now())), process.ModuleName); err != nil {
			return "", err
		}
		out = append(out, fixes+", with its text in "+issuePath("fixes-"+s.ID)+", after nothing")
		first = []string{fixes}
	}
	i := slices.IndexFunc(model, func(m state.Step) bool { return m.ID == s.ID })
	out = append(out, issuesTo(model[i+1:], first)...)
	if len(out) == 0 {
		return "", nil
	}
	return makeThese + strings.Join(out, "\n- "), nil
}

const makeThese = "\nmake these issues now where they are missing, in this order, each with this in its line after:\n- "

// issuesTo names the issues of the steps up to the next gate of the model, in their order, each with what it waits for: the steps of its chapter that
// it reads from, or first where it reads from none. The gate and its preparation wait for all before them. None without a gate.
func issuesTo(model []state.Step, first []string) []string {
	j := slices.IndexFunc(model, func(m state.Step) bool { return m.Gate })
	if j < 0 {
		return nil
	}
	var out, all []string
	for _, m := range model[:j+1] {
		if !m.Gate && !readsFrom(model, model[j], m.ID, map[string]bool{}) {
			continue
		}
		after := slices.DeleteFunc(slices.Clone(m.Inputs), func(in string) bool { return !slices.Contains(all, in) })
		if m.Gate || slices.Contains(model[j].Inputs, m.ID) {
			after = all
		} else if len(after) == 0 {
			after = first
		}
		out = append(out, m.Label()+", after "+cmp.Or(listOf(after), "nothing"))
		all = append(all, m.ID)
	}
	return out
}

// listOf gives the names as the flow tool reads a list: ["1.1", "1.2"]; "" for none.
func listOf(names []string) string {
	if len(names) == 0 {
		return ""
	}
	return `["` + strings.Join(names, `", "`) + `"]`
}

// afterOf gives the line after of the issue of the gate s: the steps that it waits for, as issuesTo names them.
func afterOf(model []state.Step, s state.Step) string {
	var all []string
	for _, m := range model {
		if m.Gate && m.ID != s.ID {
			all = nil // the steps before another gate are of an earlier chapter
		} else if !m.Gate && readsFrom(model, s, m.ID, map[string]bool{}) {
			all = append(all, m.ID)
		} else if m.ID == s.ID {
			break
		}
	}
	return listOf(all)
}

// fixesIssue is the text of the issue with the listed fixes of a gate: a step of the flow tool that an agent works alone and that goes in by its
// green checks. No other issue that SE writes says so, for the person asked for no second review of these alone.
func fixesIssue(name string, fixes []string, day time.Time) string {
	return "---\ntemplate: step\nstep: " + name + "\nwith_person: false\nbless: no\nestimate_min: 5\n---\n# " + strings.ReplaceAll(name, " ", "-") + " The listed fixes of the gate\n\n- " +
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
	shown, a := state.Evidence(x, s.ID)
	if a != nil {
		return *a
	}
	if now, err := pageOf(x, s); err != nil || now.text() != p.text() { // it changed since the text was made
		return cli.Refuse(errid.StateStepIncomplete, s.ID+" has not passed: what it decides on changes at this moment", "se "+s.ID+" again")
	}
	switch strings.ToLower(t.Ask(p.text() + "\n\nyes passes it, no says that it is done again, and anything else leaves it open:")) {
	case "y", "yes":
		now, err := pageOf(x, s)
		if err == nil && now.text() == p.text() {
			a := state.BlessStep(x, s.ID, shown)
			if a.Kind != cli.Refusal || a.Note.ID != errid.StateStepIncomplete {
				return pushGate(x, a)
			}
		} else if err == nil {
			fmt.Fprintln(t.Out, "\n"+now.text())
		}
		return cli.Refuse(errid.StateStepIncomplete, s.ID+" has not passed: its report or its text changed while you answered, so your yes does not count for it",
			"read "+state.Places(s)+" again, then se "+s.ID)
	case "n", "no":
		return cli.Result(s.ID + " has not passed: it is done again, with a new preparation and then the rounds; tell the agent what is wrong")
	}
	return cli.Result("no verdict: " + s.ID + " waits")
}

// pushGate sends the work to the remote once the person passed the gate (DEC-U82): a step commits, and only a gate pushes. It is se push itself,
// with all that it checks and refuses, so nothing goes out by the gate that would not go out by that command. a is the answer of their yes, which
// stands whatever becomes of the push. With the flow tool the merge of the gate's issue is on the remote already.
func pushGate(x sio.IO, a cli.Answer) cli.Answer {
	if a.Kind != cli.Done {
		return a
	}
	if branch, err := x.VCS.Branch(); err == nil && branch == releaseBranch(x, schema(), "") {
		return a.Warn("the gate has passed, and it is not pushed: "+branch+" is the release branch, and only a release moves it", "run se release when you want to release")
	}
	p := land.PushWork(x, schema(), "")
	if p.Kind == cli.Done {
		a.Result += "\n" + p.Result
		a.Warnings = append(a.Warnings, p.Warnings...)
		return a
	}
	why := []string{p.Note.Cause}
	for _, n := range p.Each {
		why = append(why, n.Cause)
	}
	if p.Note.ID == errid.LandRemoteSilent { // nobody knows whether it is there
		return a.Warn("the gate has passed; whether the work is on the remote is not known: "+strings.Join(why, "; "), p.Note.Remedy)
	}
	return a.Warn("the gate has passed, and it is not pushed: "+strings.Join(why, "; "), p.Note.Remedy+"; se push is the way on")
}

// askHere asks the person for their word on a step that holds something they decide (hold.person), in a project without issues: in a terminal of
// their own, as at a gate. With issues SE only says so, and the issue of the step waits for them. command is what they type. nil: the step
// goes on to its end.
func askHere(x sio.IO, s state.Step, t cli.Term, command string) *cli.Answer {
	asks, err := wstate.Decides(s.Holds, x.Files, false)
	left := asks
	if err == nil {
		left, err = wstate.Decides(s.Holds, x.Files, true)
	}
	if err != nil {
		a := cli.Fail(errid.StateRead, "cannot read the output of "+s.ID+" ("+err.Error()+")", "se "+s.ID+" again")
		return &a
	}
	remotes, err := x.VCS.Remotes()
	if err != nil {
		a := cli.Fail(errid.VcGit, "cannot read the remotes ("+err.Error()+")", "se "+s.ID+" again")
		return &a
	}
	if s.Gate || len(asks) == 0 || wstate.OneByOne(s.Holds) || // the packages go on while one waits for an answer, and the agent tells them
		wstate.NoIssue(x.Files, remotes) == "" {
		return nil
	}
	why := ""
	if len(left) < len(asks) {
		if noYesBefore(x, s) {
			asks = left
		} else {
			why = " (the output leaves this out now, and they can have answered it before, or the gate of the chapter has passed)"
		}
	}
	if len(asks) == 0 {
		return nil
	}
	shown, places, err := behindQuestion(x, s)
	if err != nil {
		a := cli.Fail(errid.StateRead, "cannot read what "+s.ID+" asks the person about ("+err.Error()+")", "se "+s.ID+" again")
		return &a
	}
	if !ownTerminal(x, t) {
		a := cli.Refuse(errid.StateStepIncomplete, "step "+s.ID+" is not done; nothing committed: the person decides here: "+strings.Join(slices.Concat(asks, shown), "; ")+why,
			"send them what "+places+" says; then they type "+command+" in a terminal of their own and answer yes"+state.Caller(x).Below())
		return &a
	}
	read, err := outputOf(x, s)
	if err != nil {
		a := cli.Fail(errid.StateRead, "cannot read the output of "+s.ID+" ("+err.Error()+")", "se "+s.ID+" again")
		return &a
	}
	switch strings.ToLower(t.Ask("**You decide in " + s.Label() + ".** Read " + places + ".\n\n- " + strings.Join(slices.Concat(asks, shown), "\n- ") + strings.ReplaceAll(why, "they", "you") + "\n\nyes ends the step, and anything else leaves it open:")) {
	case "y", "yes":
		now, err := outputOf(x, s)
		still, _, err2 := behindQuestion(x, s)
		if err != nil || err2 != nil || now != read || !slices.Equal(still, shown) { // their yes is for what they read
			a := cli.Refuse(errid.StateStepIncomplete, "step "+s.ID+" is not done; nothing committed: "+places+" changed while you answered",
				"read it again, then se "+s.ID)
			return &a
		}
		return nil
	}
	a := cli.Result(s.ID + " waits; tell the agent what you want instead")
	return &a
}

// behindQuestion gives what the person needs to see for their word on the step s, a line for each thing, and the places where they read it: the
// packages that the plan puts off, and the ratings that stand in the register.
func behindQuestion(x sio.IO, s state.Step) (shown []string, places string, err error) {
	places = state.Places(s)
	off, asked, err := wstate.PutOff(s.Holds, x.Files)
	if err != nil {
		return nil, "", err
	}
	for _, p := range off {
		shown = append(shown, "not built now: "+strings.TrimSpace(p.ID+" "+p.What)+": "+cmp.Or(p.Why, "no reason given"))
	}
	if asked && len(off) == 0 {
		shown = append(shown, "no package is put off")
	}
	ratings, where, err := wstate.Ratings(s.Holds, x.Files)
	if err != nil {
		return nil, "", err
	}
	if where != "" {
		places += " and " + where
	}
	return append(shown, ratings...), places, nil
}

// noYesBefore says whether the output of the step s can take a question from the person, as a skip or a line that says none does: the gate of its
// chapter has not passed yet, so they still look at the chapter, and no end of the step before asked them. An end that did can have their yes.
// When SE cannot tell, they are asked.
func noYesBefore(x sio.IO, s state.Step) bool {
	st, err := state.ReadStatus(x)
	if err != nil {
		return false
	}
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		return false
	}
	if !slices.ContainsFunc(model, func(g state.Step) bool {
		return g.Gate && chapterOf(g) != "" && st.Gate[g.ID] != wstate.GatePassed &&
			slices.ContainsFunc(state.ChapterSteps(model, g), func(c state.Step) bool { return c.ID == s.ID })
	}) {
		return false
	}
	return !state.CanHaveYes(x, s, func(there sio.Files) (bool, error) {
		asked, err := wstate.Decides(s.Holds, there, true)
		return len(asked) > 0, err
	})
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
