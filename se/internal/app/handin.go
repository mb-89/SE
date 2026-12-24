package app

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/state"
	"se/internal/vc"
	wstate "se/internal/work/state"
)

// This file hands a gate to the person (F61.d). A gate is an issue like every other: SE writes its text from the report, an agent
// hands it in with the flow tool, and the bless comes back with the merge of the branch (wstate.BlessIn). SE asks GitHub nothing.
// A project without the flow tool has no issues: there the person answers y in a terminal of their own (blessHere).

// ownTerminal says whether a person typed the command in a terminal of their own: no agent, and nothing inside or below a session.
func ownTerminal(x sio.IO, t cli.Term) bool {
	return state.OwnTerminal(x, t)
}

// issuePath is the file with the text of the issue. It stays on this machine.
func issuePath(id string) string { return ".se/issues/" + id + ".md" }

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
		err = x.Files.Write(issuePath(id), []byte(text), process.ModuleName)
	}
	if err != nil {
		return cli.Fail(errid.StateWrite, "cannot write the text of the issue of "+s.ID+" ("+err.Error()+")", "se "+s.ID+" again")
	}
	report, err := outputOf(x, s)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the report of "+s.ID+" ("+err.Error()+")", "se "+s.ID+" again")
	}
	points, _ := wstate.Points(report)
	branch, err := x.VCS.Branch()
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot read the branch ("+err.Error()+")", "se "+s.ID+" again")
	}
	return cli.Result(s.ID + ": ready for the person, as an issue; its text is in " + issuePath(id) + "\n" +
		"hand it in: git push origin " + branch + ":work/" + id + ", then new step " + issuePath(id) + " with the flow tool\n" +
		toIssues(points) + "the bless of the person comes back with the merge of the branch; a send back is work on this branch")
}

// toIssues names each point that goes to an issue, a line for the agent: SE asks GitHub nothing, so that issue does not know of it
// (PS2.12). "" for none.
func toIssues(points []msg.OpenPoint) string {
	var out []string
	for _, p := range points {
		if strings.Contains(p.Disposition, "#") {
			out = append(out, p.ID+" into "+p.Disposition+" ("+p.Point+")")
		}
	}
	if len(out) == 0 {
		return ""
	}
	return "write each point into its issue, which does not know of it: " + strings.Join(out, ", ") + "\n"
}

// byWeight gives the points in the order of how much they matter, the most first.
func byWeight(points []msg.OpenPoint) []msg.OpenPoint {
	weight := map[string]int{"high": 0, "medium": 1, "low": 2}
	out := slices.Clone(points)
	slices.SortStableFunc(out, func(a, b msg.OpenPoint) int { return weight[a.Criticality] - weight[b.Criticality] })
	return out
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
	items, err := backlogged(x, s)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the backlog ("+err.Error()+")", "se "+s.ID+" again")
	}
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the process ("+err.Error()+")", "se "+s.ID+" again")
	}
	more, err := state.NotInFixes(x, model, s)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read what changed after the review ("+err.Error()+")", "se "+s.ID+" again")
	}
	for _, id := range more {
		says += "\nchanged after the review, and no fix names it: " + id
	}
	for _, it := range items {
		says += "\n" + it.line()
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
	items, err := backlogged(x, s)
	if err != nil {
		return "", err
	}
	points, _ := wstate.Points(report)
	row := func(cells ...string) string {
		for i, c := range cells {
			cells[i] = strings.ReplaceAll(strings.Join(strings.Fields(c), " "), "|", `\|`)
		}
		return "| " + strings.Join(cells, " | ") + " |\n"
	}
	var b strings.Builder
	b.WriteString("---\ntemplate: step\nid: " + id + "\nstep: " + s.ID + "\nestimate_min: 15\n---\n# " + id + " " + cmp.Or(s.Name, "The gate of the chapter") + "\n\n## Versions\n\n")
	b.WriteString("| Version | Date | Event | By | What changed |\n| --- | --- | --- | --- | --- |\n" + row("v1", x.Clock.Now().Format("2006-01-02"), "Card", "", "the report of the reviewer"))
	b.WriteString("\n## Result\n\nOutcome: " + s.ID + " is passed, and the next chapter may start.\n\n| ID | Question | Met | ! | Evidence |\n| --- | --- | --- | --- | --- |\n")
	b.WriteString(row("S1", "What is the result?", "yes", "", "the reviewer says "+said.Words()+"; the report is in "+state.Places(s)))
	b.WriteString(row("S2", "Does the step pass its checks?", "yes", "", "`se "+s.ID+"` ended the gate: the preparation is done, and each open point has its place"))
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		return "", err
	}
	more, err := state.NotInFixes(x, model, s)
	if err != nil {
		return "", err
	}
	seen := func(it parked) bool { return it.Proof != "" } // SE sees in Git that it is done: nothing is asked
	left := slices.DeleteFunc(slices.Clone(items), func(it parked) bool { return !seen(it) })
	if items = slices.DeleteFunc(items, seen); len(points)+len(left)+len(more) > 0 {
		b.WriteString("\n### Choices\n\n| ID | Choice | Instead of | Why |\n| --- | --- | --- | --- |\n")
		for i, p := range byWeight(points) {
			b.WriteString(row("CH"+strconv.Itoa(i+1), p.Criticality+": point "+p.ID+" of the report goes to "+p.Disposition+": "+p.Point, "settle it before this gate", cmp.Or(p.Problem, p.Proposal)))
		}
		for i, id := range more {
			b.WriteString(row("CH"+strconv.Itoa(len(points)+i+1), id+" changed after the review, and no fix names it", "send back: it stays as it was reviewed", "the author changed it with the repairs, and nobody reviewed it"))
		}
		for i, it := range left {
			b.WriteString(row("CH"+strconv.Itoa(len(points)+len(more)+i+1), it.says()+" is out of the backlog", "it stays there", it.Became+" with "+it.Proof))
		}
	}
	if len(items) > 0 {
		b.WriteString("\n### Open points\n\n| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |\n| --- | --- | --- | --- | --- | --- | --- |\n")
		for i, it := range items {
			what, why, ways, proposal := it.ask()
			b.WriteString(row("OP"+strconv.Itoa(i+1), what, why, "decision", ways, proposal, ""))
		}
	}
	b.WriteString("\nBottom line: the reviewer says " + said.Word + ". " + smallFix + "\n")
	return b.String(), nil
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
