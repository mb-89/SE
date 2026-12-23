package app

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/process"
	"se/internal/state"
	"se/internal/vc"
	wstate "se/internal/work/state"
)

// This file hands a gate to the person (F61.d). A gate is an issue like every other: SE writes its text from the report, an agent
// hands it in with the flow tool, and the bless comes back with the merge of the branch (wstate.BlessIn). SE asks GitHub nothing.
// A project without the flow tool has no issues: there the person answers y in a terminal of their own (blessHere).

// ownTerminal says whether a person typed the command in a terminal of their own: no agent, and nothing inside a session.
func ownTerminal(x sio.IO, t cli.Term) bool {
	c := x.Harness.Caller(x.Env)
	return c.By == "person" && !c.Within && t.In != nil && x.Programs != nil && x.Programs.Terminal(t.In)
}

// issueID gives the ID of the next issue of the gate: its name, and after a bless the name with a number, as gate-6.2. The flow
// tool gives each ID, and each branch work/<ID>, to one issue only.
func issueID(x sio.IO, gate string) (string, error) {
	cs, _, err := x.VCS.Trailed("HEAD", vc.TrailerStep)
	blessed := map[string]bool{}
	for _, c := range vc.Marks(cs) {
		if b, ok := wstate.BlessIn(c); ok && c.Trailers.Get(vc.TrailerStep) == gate {
			blessed[b.Issue] = true
		}
	}
	if len(blessed) == 0 {
		return gate, err
	}
	return gate + "." + strconv.Itoa(len(blessed)+1), err
}

// handIn brings the gate s to the person: as an issue where the flow tool is (flow), else in a terminal of their own.
func handIn(x sio.IO, s state.Step, flow bool, t cli.Term) cli.Answer {
	if !flow {
		return blessHere(x, s, t)
	}
	id, err := issueID(x, s.ID)
	text := ""
	if err == nil {
		text, err = issueOf(x, s, id)
	}
	if err == nil {
		err = x.Files.Write(vc.AskPath(id), []byte(text), process.ModuleName)
	}
	if err != nil {
		return cli.Fail(errid.StateWrite, "cannot write the text of the issue of "+s.ID+" ("+err.Error()+")", "se "+s.ID+" again")
	}
	branch, err := x.VCS.Branch()
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot read the branch ("+err.Error()+")", "se "+s.ID+" again")
	}
	_, remote, err := x.VCS.DefaultBranch()
	if err != nil || remote == "" { // no remote yet: the name that Git gives the first one
		remote = "origin"
	}
	add := ""
	if !s.Judged() {
		add = "add a row to its table Choices for each choice, with what stood against it and why\n"
	}
	return cli.Result(s.ID + ": ready for the person, as an issue; its text is in " + vc.AskPath(id) + "\n" + add +
		"hand it in: git push " + remote + " " + branch + ":work/" + id + ", then new step " + vc.AskPath(id) + " with the flow tool\n" +
		"the bless of the person comes back with the merge of the branch; a send back is work on this branch")
}

// blessHere asks the person for their bless of the gate s, in a terminal of their own. The yes writes the lines that the merge of
// a blessed issue has, with the answer for each item in the backlog (F53.d). An agent, and a person who types inside a session, get the answer that the gate waits.
func blessHere(x sio.IO, s state.Step, t cli.Term) cli.Answer {
	said, _, err := wstate.Proposal(s.Holds, x.Files)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the report of "+s.ID+" ("+err.Error()+")", "se "+s.ID+" again")
	}
	says := s.ID + ": the reviewer says " + said.Word + "; the report is in " + state.Places(s)
	if !ownTerminal(x, t) {
		return cli.Result(says).Warn("only the person passes "+s.ID, "the person reads the report and types se "+s.ID+" in a terminal of their own")
	}
	items, err := backlogged(x)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the backlog ("+err.Error()+")", "se "+s.ID+" again")
	}
	ds, err := decidedIn(x, s)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read what you decided ("+err.Error()+")", "se "+s.ID+" again")
	}
	for _, d := range ds {
		says += "\ndecided with " + d.step + ": " + d.What + `, "` + d.Words + `" (` + d.By + ")"
	}
	says += "\n"
	kept, shown, open := askBacklog(t, items, says)
	if len(items) > 0 {
		says = shown // the first question showed the rest
	}
	if len(open) > 0 {
		have := " has"
		if len(open) > 1 {
			have = " have"
		}
		return cli.Result("no bless: " + s.ID + " waits, and " + strings.Join(open, ", ") + have + " no answer; type se " + s.ID + " again, and answer k or w for each")
	}
	if !t.Confirm(says + "Bless this gate?") {
		return cli.Result("no bless: " + s.ID + " waits; tell the agent what to change")
	}
	a := state.BlessStep(x, s.ID, kept)
	for i, it := range items {
		if a.Kind == cli.Done && kept[i].Value == it.ID+" work" {
			a.Result += "\nto work on " + it.ID + ", take the lines state: backlogged and reason: out of " + it.Path + "; SE does not change it"
		}
	}
	return a
}

// askBacklog asks the person for each item in the backlog whether it stays (F53.d); says stands before the first question. It
// gives the answers as lines of the bless, the same for the person to read, and the items with no answer: only k and w are one.
func askBacklog(t cli.Term, items []state.Item, says string) (kept sio.Trailers, shown string, open []string) {
	for _, it := range items {
		name, reason := strings.TrimSpace(it.ID+" "+it.Title), ", no reason given"
		if it.Reason != "" {
			reason = ", reason: " + strings.TrimRight(it.Reason, ".")
		}
		answer := t.Ask(says + name + reason + ". Keep it backlogged, or work on it? [k/w]")
		says = ""
		switch strings.ToLower(answer) {
		case "k":
			kept = append(kept, sio.Trailer{Key: vc.TrailerBacklog, Value: it.ID + " keep"})
			shown += name + ": keep it backlogged\n"
		case "w":
			kept = append(kept, sio.Trailer{Key: vc.TrailerBacklog, Value: it.ID + " work"})
			shown += name + ": work on it\n"
		default:
			open = append(open, it.ID)
		}
	}
	return kept, shown, open
}

// issueOf gives the text of the issue id of the step s, in the form "step" of the flow tool. That of a gate has what the reviewer
// says, a choice for each thing that the person decided in the chapter (F61.d) and for each open point that has its place, and a
// question for each backlogged item (F53.d). That of another step has its output, and the agent adds its choices.
func issueOf(x sio.IO, s state.Step, id string) (string, error) {
	ask := vc.Ask{ID: id, Step: s.ID, Name: cmp.Or(s.Name, "The gate of the chapter"), Event: "the result of " + s.ID,
		Outcome: s.Label() + " is done, and the next step may start.",
		Result:  "the output is in " + state.Places(s),
		Check:   "`se " + s.ID + "` ended the step: its output says what it must hold",
		Bottom:  s.Label() + " is ready. Its output is in " + state.Places(s) + "."}
	if !s.Judged() {
		return ask.Text(x.Clock.Now()), nil
	}
	report, err := outputOf(x, s)
	if err != nil {
		return "", err
	}
	said, _, err := wstate.Proposal(s.Holds, x.Files)
	if err != nil {
		return "", err
	}
	ask.Outcome = s.ID + " is passed, and the next chapter may start."
	ask.Result = "the reviewer says " + said.Word + "; the report is in " + state.Places(s)
	ask.Check = "`se " + s.ID + "` ended the gate: the preparation is done, and each open point has its place"
	ask.Bottom = "the reviewer says " + said.Word + ". " + smallFix
	ds, err := decidedIn(x, s)
	if err != nil {
		return "", err
	}
	for _, d := range ds {
		ask.Choices = append(ask.Choices, [3]string{d.step + ": " + d.What, "another answer: send back, and name it", `"` + d.Words + `" (` + d.By + ", " + d.At + ")"})
	}
	points, _ := wstate.Points(report)
	for _, p := range points {
		ask.Choices = append(ask.Choices, [3]string{"point " + p.ID + " of the report goes to " + p.Disposition + ": " + p.Point, "settle it before this gate", cmp.Or(p.Problem, p.Proposal)})
	}
	items, err := backlogged(x)
	if err != nil {
		return "", err
	}
	for _, it := range items {
		ask.Points = append(ask.Points, [4]string{it.ID + " " + it.Title + " is in the backlog (" + it.Path + ")", cmp.Or(it.Reason, "no reason given"), "`it stays` or `into the work`", "it stays"})
	}
	return ask.Text(x.Clock.Now()), nil
}

// decision is a decision of the person with the step that it ended.
type decision struct {
	state.Decision
	step string
}

// decidedIn gives what the person decided in the chapter of the gate g, in the order of the steps.
func decidedIn(x sio.IO, g state.Step) ([]decision, error) {
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		return nil, err
	}
	var out []decision
	for _, s := range model {
		if s.Gate || !slices.Contains(g.Inputs, s.ID) && !slices.ContainsFunc(state.ChapterSteps(model, g), func(c state.Step) bool { return c.ID == s.ID }) {
			continue
		}
		ds, err := state.Decided(x, s)
		if err != nil {
			return nil, err
		}
		for _, d := range ds {
			out = append(out, decision{d, s.Label()})
		}
	}
	return out, nil
}

// smallFix tells the person that a bless with changes is a bless, and a fix that the flow tool brings to another issue. It
// stands in the bottom line, which the page shows at the top; a chapter is folded there.
const smallFix = `A small fix can wait: bless with the line "forward to #12: the fix", and it becomes an open point of issue 12.`

// backlogged gives the items of the project that are in the backlog.
func backlogged(x sio.IO) ([]state.Item, error) {
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		return nil, err
	}
	dirs := []string{"docs"}
	for _, s := range model {
		dirs = append(dirs, s.Owns...)
	}
	all, err := checks.Backlog(wstate.InGit(x.VCS, x.Files), dirs)
	seen := map[string]bool{}
	return slices.DeleteFunc(all, func(it state.Item) bool {
		if seen[it.Path] {
			return true
		}
		seen[it.Path] = true
		return false
	}), err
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
