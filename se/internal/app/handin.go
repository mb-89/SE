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
	"se/internal/learn"
	"se/internal/process"
	"se/internal/state"
	"se/internal/vc"
	wstate "se/internal/work/state"
)

// This file hands a gate to the person (F61.d). A gate is an issue like every other: SE writes its text from the report, an agent
// hands it in with the flow tool, and the bless comes back with the merge of the branch (wstate.BlessIn). SE asks GitHub nothing.
// A project without the flow tool has no issues: there the person answers y in a terminal of their own (blessHere).

// ownTerminal says whether a person typed the command in a terminal of their own.
func ownTerminal(x sio.IO, t cli.Term) bool {
	return state.ByPerson(x) && t.In != nil && x.Programs != nil && x.Programs.Terminal(t.In)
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
	if err == nil { // everybody may read an issue: what the report and the backlog say goes through the private check (F54.d)
		text, err = learn.Scrubbed(x, text)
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
// a blessed issue has. An agent, and a person who types inside a session, get the answer that the gate waits.
func blessHere(x sio.IO, s state.Step, t cli.Term) cli.Answer {
	said, _, err := wstate.Proposal(s.Holds, x.Files)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the report of "+s.ID+" ("+err.Error()+")", "se "+s.ID+" again")
	}
	says := s.ID + ": the reviewer says " + said.Words() + "; the report is in " + state.Places(s)
	if !ownTerminal(x, t) {
		return cli.Result(says).Warn("only the person passes "+s.ID, "the person reads the report and types se "+s.ID+" in a terminal of their own"+state.Caller(x).Below())
	}
	items, err := checks.Backlog(x)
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
	if len(items) > 0 {
		says += "\n" + backlogAsk + strconv.Itoa(len(items)) + ":\n  " + strings.Join(withReasons(items), "\n  ")
	}
	if !t.Confirm(says + "\nBless this gate?") {
		return cli.Result("no bless: " + s.ID + " waits; tell the agent what to change")
	}
	return state.BlessStep(x, s.ID)
}

// issueOf gives the text of the issue id of the step s, in the form "step" of the flow tool. That of a gate is
// small (F61.d): the report in short lines, one choice for all that the person decided in the chapter and one for each open point that has
// its place, and one question on the whole backlog (F53.d). That of another step has its output, and the agent adds its choices.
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
	clean, err := learn.Scrubbed(x, report) // before a line is cut: no list knows half a token
	if err != nil {
		return "", err
	}
	ask.Lines = reportLines(said, clean, state.Places(s))
	if len(ds) > 0 {
		var in []string
		for _, d := range ds {
			in = append(in, d.path)
		}
		ask.Choices = append(ask.Choices, [3]string{"the " + count(len(ds), "decision") + " of the chapter stay: " + strings.Join(slices.Compact(in), ", "),
			"another answer: send back, and name it", "you gave each one with its step, and your words stand there"})
	}
	points, _ := wstate.Points(report)
	for _, p := range points {
		ask.Choices = append(ask.Choices, [3]string{"point " + p.ID + " of the report goes to " + p.Disposition + ": " + p.Point, "settle it before this gate", cmp.Or(p.Problem, p.Proposal)})
	}
	items, err := checks.Backlog(x)
	if err != nil {
		return "", err
	}
	if len(items) > 0 {
		ask.Points = [][4]string{{backlogAsk + strconv.Itoa(len(items)) + ": " + strings.Join(withReasons(items), "; "), "what stays there is out of the work and out of each review",
			"`it stays` or `into the work`, with the ID of each that goes back", "it stays"}}
	}
	return ask.Text(x.Clock.Now()), nil
}

// The length of a report in an issue: so many lines, each of so many signs. The rest stands in its file.
const (
	reportMost = 39
	lineMost   = 300
)

// reportLines gives the report in the folder at as the issue of the gate has it: the verdict, then one line for each fix, each finding
// and each open point, whose text stands in its choice. A long one is cut, and says where the whole is.
func reportLines(said wstate.Said, report, at string) []string {
	out := []string{"Verdict: " + said.Word + ", by " + said.By}
	for _, f := range said.Fixes {
		out = append(out, "Fix: "+f)
	}
	out = append(out, wstate.Findings(report)...)
	points, _ := wstate.Points(report)
	for _, p := range points {
		out = append(out, p.ID+", "+p.Criticality+": "+p.Proposal)
	}
	if left := len(out) - reportMost; left > 0 {
		out = append(out[:reportMost], strconv.Itoa(left)+" more lines: the whole report is in "+at)
	}
	for i, l := range out {
		if r := []rune(l); len(r) > lineMost {
			l = string(r[:lineMost]) + "…"
		}
		out[i] = strings.ReplaceAll(l, "<", "&lt;") // a tag would fold or hide what comes after it
	}
	return out
}

// backlogAsk begins the one question on the backlog. After it comes how much it holds.
const backlogAsk = "Is the backlog as you want it? It holds "

// withReasons gives each thing in the backlog with its title and its reason.
func withReasons(items []state.Item) []string {
	var out []string
	for _, it := range items {
		out = append(out, strings.TrimSpace(it.ID+" "+it.Title)+" ("+cmp.Or(it.Reason, "no reason given")+")")
	}
	return out
}

// decision is a decision of the person with the step that it ended, and the file that has it.
type decision struct {
	state.Decision
	step, path string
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
			out = append(out, decision{d, s.Label(), state.DecidedPath(s)})
		}
	}
	return out, nil
}

// smallFix tells the person that a bless with changes is a bless, and a fix that the flow tool brings to another issue. It
// stands in the bottom line, which the page shows at the top; a chapter is folded there.
const smallFix = `A small fix can wait: bless with the line "forward to #12: the fix", and it becomes an open point of issue 12.`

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
