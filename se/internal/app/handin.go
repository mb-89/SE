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
	return cli.Result(s.ID + ": ready for the person, as an issue; its text is in " + vc.AskPath(id) + "\n" +
		"hand it in: git push origin " + branch + ":work/" + id + ", then new step " + vc.AskPath(id) + " with the flow tool\n" +
		"the bless of the person comes back with the merge of the branch; a send back is work on this branch")
}

// blessHere asks the person for their bless of the gate s, in a terminal of their own. The yes writes the lines that the merge of
// a blessed issue has. An agent, and a person who types inside a session, get the answer that the gate waits.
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
	for _, it := range items {
		says += "\nin the backlog, and it stays there: " + strings.TrimSpace(it.ID+" "+it.Title) + ", " + cmp.Or(it.Reason, "no reason given")
	}
	if !t.Confirm(says + "\nBless this gate?") {
		return cli.Result("no bless: " + s.ID + " waits; tell the agent what to change")
	}
	return state.BlessStep(x, s.ID)
}

// issueOf gives the text of the issue id of the gate s, in the form "step" of the flow tool: what the reviewer says, a choice for
// each open point that has its place, and a question for each backlogged item (F53.d).
func issueOf(x sio.IO, s state.Step, id string) (string, error) {
	report, err := outputOf(x, s)
	if err != nil {
		return "", err
	}
	said, _, err := wstate.Proposal(s.Holds, x.Files)
	if err != nil {
		return "", err
	}
	items, err := backlogged(x)
	if err != nil {
		return "", err
	}
	points, _ := wstate.Points(report)
	ask := vc.Ask{ID: id, Step: s.ID, Name: cmp.Or(s.Name, "The gate of the chapter"), Event: "the report of the reviewer",
		Outcome: s.ID + " is passed, and the next chapter may start.",
		Result:  "the reviewer says " + said.Word + "; the report is in " + state.Places(s),
		Check:   "`se " + s.ID + "` ended the gate: the preparation is done, and each open point has its place",
		Bottom:  "the reviewer says " + said.Word + ". " + smallFix}
	for _, p := range points {
		ask.Choices = append(ask.Choices, [3]string{"point " + p.ID + " of the report goes to " + p.Disposition + ": " + p.Point, "settle it before this gate", cmp.Or(p.Problem, p.Proposal)})
	}
	for _, it := range items {
		ask.Points = append(ask.Points, [4]string{it.ID + " " + it.Title + " is in the backlog (" + it.Path + ")", cmp.Or(it.Reason, "no reason given"), "`it stays` or `into the work`", "it stays"})
	}
	return ask.Text(x.Clock.Now()), nil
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
