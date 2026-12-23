package app

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/learn"
	retrospect "se/internal/learn/retro"
	"se/internal/msg"
	"se/internal/state"
	"se/internal/work"
)

// retro is `se retro` and the agent's se_retro (C31, LN2): it writes the report and gives the bottom line and the place.
// This process answers, because the retro reads the project at the call's own folder. A person at a terminal also gets
// the text of the open notes; an agent gets their number, which the bottom line has: a note is private.
func retro(x sio.IO, args map[string]any, t cli.Term) cli.Answer {
	if state.Mode(x) != "SE" {
		return state.Foreign(x, "SE keeps no retro here", "")
	}
	asked, _ := args["overhaul"].(bool)
	findings, judged := args["findings"].(string)
	var r learn.Retro
	var err error
	switch {
	case judged && asked:
		return cli.Refuse(errid.CliUsage, "--findings starts no retro", "se retro --overhaul, then se retro --findings <findings>")
	case judged:
		r, err = learn.AddFindings(x, findings)
	default:
		r, err = learn.RunRetro(x, learn.Ask{Overhaul: asked, Rules: switchable(), Live: liveAsk(x)})
	}
	var refused *msg.Refusal
	switch {
	case errors.As(err, &refused):
		return cli.Refuse(refused.ID, refused.Cause, refused.Remedy)
	case err != nil:
		return cli.Fail(errid.LearnRetroFailed, "the retro did not finish: "+err.Error(), "repair what the cause names, then se retro again")
	}
	lines := []string{r.Text}
	if t.In != nil {
		for _, n := range r.Report.Noted {
			lines = append(lines, "note "+n.ID+" ("+n.Session+"): "+strings.Join(strings.Fields(n.Text), " "))
		}
	}
	link := cmp.Or(r.Page, r.Dir+"/manifest.md")
	if t.In == nil {
		lines = append(lines, asking(x)...)
	}
	return cli.Result(strings.Join(append(lines, link), "\n"))
}

// asking gives the agent what comes next: it shows the report, and writes the issue in which the person decides.
func asking(x sio.IO) []string {
	n, ds, err := learn.Decisions(x.Files)
	if err != nil {
		return nil // the report of this run says what is broken
	}
	lines := []string{"Show the report to the person, as a file or beside the chat."}
	if len(ds) < 2 {
		return lines // only the last question: nothing to decide
	}
	return append(lines, "The person decides in an issue. Write one, with node .flow/flow.html new work-item <file>. Its open points are these rows, unchanged:",
		retrospect.Rows(n, ds), "Once the person has answered on it, call se_retro_answer with its number.")
}

// retroAnswer is the agent's se_retro_answer (PG12): it writes the answers of the person into the report of the newest retro.
// The agent names the issue and no answer: SE reads the answers from the issue itself, as se-flow read it from GitHub.
func retroAnswer(x sio.IO, args map[string]any) cli.Answer {
	number, _ := strconv.Atoi(fmt.Sprint(args["issue"]))
	issue, err := work.ReadIssue(x, number)
	var said []retrospect.Said
	for _, c := range issue.Person {
		said = append(said, retrospect.Said(c))
	}
	var out []learn.Outcome
	var page string
	if err == nil {
		out, page, err = learn.Decide(x, issue.Body, said)
	}
	var refused *msg.Refusal
	switch {
	case errors.As(err, &refused):
		cause := refused.Cause
		if refused.ID == errid.LearnRetroUnanswered && issue.Others > 0 {
			cause += fmt.Sprintf("; %d of its comments are of agents or tools, and count for nothing here", issue.Others)
		}
		return cli.Refuse(refused.ID, cause, refused.Remedy)
	case err != nil:
		return cli.Fail(errid.LearnRetroFailed, "the answers are not written: "+err.Error(), "repair what the cause names, then call again")
	}
	var lines []string
	for _, o := range out {
		if o.Refusal != nil {
			lines = append(lines, o.ID+": "+o.Refusal.Error())
			continue
		}
		lines = append(lines, o.Title+": "+o.Text)
		if o.Brief != "" {
			lines = append(lines, o.Brief)
		}
	}
	if page != "" {
		lines = append(lines, "The report shows the answers: "+page)
	}
	return cli.Result(strings.Join(lines, "\n"))
}

// switchable gives the ids of the rules a person may switch off: the project's rules, not SE's own failures (se-...).
func switchable() []string {
	var rules []string
	for k := range checks.Settings() {
		if id, ok := strings.CutPrefix(k, "rule."); ok && strings.HasSuffix(id, ".on") {
			if id = strings.TrimSuffix(id, ".on"); id != "all" && !checks.OwnFault(id) {
				rules = append(rules, id)
			}
		}
	}
	slices.Sort(rules)
	return rules
}
