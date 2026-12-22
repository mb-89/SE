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
	if number, ok := args["accept"].(string); ok {
		return accept(x, number, args["of"], args["issue"])
	}
	for _, k := range []string{"issue", "of"} {
		if args[k] != nil {
			return cli.Refuse("--"+k+" goes with --accept", "se retro --accept <proposal> --"+k+" <number>")
		}
	}
	asked, _ := args["overhaul"].(bool)
	r, err := learn.RunRetro(x, learn.Ask{Overhaul: asked, Rules: switchable()})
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

// accept is se retro --accept and the request retro/accept (LN2.4): the person's yes to a proposal of a retro. It gives
// what the session needs to write the issue; se-flow makes it.
func accept(x sio.IO, number string, of, issue any) cli.Answer {
	if state.Mode(x) != "SE" {
		return state.Foreign(x, "SE keeps no retro here", "")
	}
	text, err := learn.AcceptProposal(x, whole(of), number, whole(issue))
	var refused *msg.Refusal
	switch {
	case errors.As(err, &refused):
		return cli.Refuse(refused.Cause, refused.Remedy)
	case err != nil:
		return cli.Fail("the proposal is not accepted: "+err.Error(), "repair what the cause names, then se retro --accept "+number)
	}
	return cli.Result(text)
}

// whole gives a whole number as the command line, a tool or a page brings it; 0 for none.
func whole(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	}
	return 0
}

// switchable gives the ids of the rules a person may switch off: the project's rules, not SE's own failures (se-...).
func switchable() []string {
	var rules []string
	for k := range checks.Settings() {
		if id, ok := strings.CutPrefix(k, "rule."); ok && strings.HasSuffix(id, ".on") {
			if id = strings.TrimSuffix(id, ".on"); id != "all" && !strings.HasPrefix(id, "se-") {
				rules = append(rules, id)
			}
		}
	}
	slices.Sort(rules)
	return rules
}
