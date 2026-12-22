package app

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"se/internal/checks"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/process"
	"se/internal/state"
	wstate "se/internal/work/state"
)

// This file hands a gate to the person (F61.d). A gate is an issue like every other: SE writes its text from the report, an agent
// hands it in with the flow tool, and the bless comes back with the merge of the branch (wstate.BlessIn). SE asks GitHub nothing.

// ownTerminal says whether a person typed the command in a terminal of their own: no agent, and nothing inside a session.
func ownTerminal(x sio.IO, t cli.Term) bool {
	c := x.Harness.Caller(x.Env)
	return c.By == "person" && !c.Within && t.In != nil && x.Programs != nil && x.Programs.Terminal(t.In)
}

// issuePath is the file with the text of the issue of the gate. It stays on this machine.
func issuePath(gate string) string { return ".se/issues/" + gate + ".md" }

// handIn writes the text of the issue of the gate s, and says how it reaches the person.
func handIn(x sio.IO, s state.Step) cli.Answer {
	text, err := issueOf(x, s)
	if err == nil {
		err = x.Files.Write(issuePath(s.ID), []byte(text), process.ModuleName)
	}
	if err != nil {
		return cli.Fail("cannot write the text of the issue of "+s.ID+" ("+err.Error()+")", "se "+s.ID+" again")
	}
	branch, err := x.VCS.Branch()
	if err != nil {
		return cli.Fail("cannot read the branch ("+err.Error()+")", "se "+s.ID+" again")
	}
	return cli.Result(s.ID + ": ready for the person, as an issue; its text is in " + issuePath(s.ID) + "\n" +
		"hand it in: git push origin " + branch + ":work/" + s.ID + ", then new step " + issuePath(s.ID) + " with the flow tool\n" +
		"the bless of the person comes back with the merge of the branch; a send back is work on this branch")
}

// issueOf gives the text of the issue of the gate s, in the form "step" of the flow tool: what the reviewer says, a choice for
// each open point that has its place, and a question for each backlogged item (F53.d).
func issueOf(x sio.IO, s state.Step) (string, error) {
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
	row := func(cells ...string) string {
		for i, c := range cells {
			cells[i] = strings.ReplaceAll(strings.Join(strings.Fields(c), " "), "|", `\|`)
		}
		return "| " + strings.Join(cells, " | ") + " |\n"
	}
	var b strings.Builder
	b.WriteString("---\ntemplate: step\nid: " + s.ID + "\nstep: " + s.ID + "\nestimate_min: 15\n---\n# " + s.ID + " " + cmp.Or(s.Name, "The gate of the chapter") + "\n\n## Versions\n\n")
	b.WriteString("| Version | Date | Event | By | What changed |\n| --- | --- | --- | --- | --- |\n" + row("v1", x.Clock.Now().Format("2006-01-02"), "Card", "", "the report of the reviewer"))
	b.WriteString("\n## Result\n\nOutcome: " + s.ID + " is passed, and the next chapter may start.\n\n| ID | Question | Met | ! | Evidence |\n| --- | --- | --- | --- | --- |\n")
	b.WriteString(row("S1", "What is the result?", "yes", "", "the reviewer says "+said.Word+"; the report is in "+state.Places(s)))
	b.WriteString(row("S2", "Does the step pass its checks?", "yes", "", "`se "+s.ID+"` ended the gate: the preparation is done, and each open point has its place"))
	if len(points) > 0 {
		b.WriteString("\n### Choices\n\n| ID | Choice | Instead of | Why |\n| --- | --- | --- | --- |\n")
		for i, p := range points {
			b.WriteString(row("CH"+strconv.Itoa(i+1), "point "+p.ID+" of the report goes to "+p.Disposition+": "+p.Point, "settle it before this gate", cmp.Or(p.Problem, p.Proposal)))
		}
	}
	if len(items) > 0 {
		b.WriteString("\n### Open points\n\n| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |\n| --- | --- | --- | --- | --- | --- | --- |\n")
		for i, it := range items {
			b.WriteString(row("OP"+strconv.Itoa(i+1), it.ID+" "+it.Title+" is in the backlog ("+it.Path+")", cmp.Or(it.Reason, "no reason given"), "decision", "`it stays` or `into the work`", "it stays", ""))
		}
	}
	b.WriteString("\nBottom line: the reviewer says " + said.Word + ".\n")
	return b.String(), nil
}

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
