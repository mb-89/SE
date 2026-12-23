package app

import (
	"errors"
	"slices"
	"strings"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/learn"
	"se/internal/msg"
	"se/internal/state"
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
		r, err = learn.RunRetro(x, learn.Ask{Overhaul: asked, Rules: switchable()})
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
	link := r.Page
	if link == "" {
		link = r.Dir + "/manifest.md"
	}
	return cli.Result(strings.Join(append(lines, link), "\n"))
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
