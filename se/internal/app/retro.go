package app

import (
	"cmp"
	"encoding/json"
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
	"se/internal/learn/notes"
	retrospect "se/internal/learn/retro"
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
	link := cmp.Or(r.Page, r.Dir+"/manifest.md")
	if t.In == nil {
		lines = append(lines, asking(x)...)
	}
	return cli.Result(strings.Join(append(lines, link), "\n"))
}

// asking gives the agent what comes next: it shows the report, and asks the person for an answer to each decision.
func asking(x sio.IO) []string {
	n, ds, err := learn.Decisions(x.Files)
	if err != nil {
		return nil // the report of this run says what is broken
	}
	lines := []string{"Show the report to the person, as a file or beside the chat. Then ask for an answer to each decision, " +
		"and give the answers in the person's words with se_retro_answer:"}
	for i, d := range ds {
		title, id := retrospect.Titled(i+1, d), strconv.Itoa(i+1)
		if d.ID == retrospect.AnythingElse {
			title, id = d.Title, d.ID
		}
		line := fmt.Sprintf("- %s (decision %s, version %s)", title, id, d.Version(n))
		for _, o := range d.Options {
			line += "; option " + o.ID + ": " + o.Text
			if o.ID == d.Suggest {
				line += " (recommended)"
			}
		}
		lines = append(lines, line)
	}
	return lines
}

// retroAnswer is the agent's se_retro_answer (PG12): it writes what the person said into the report of the newest retro. SE has
// no page that a person could press on, so each answer is the session's; the issue that comes of a blessed decision
// waits for the bless of the person.
func retroAnswer(x sio.IO, args map[string]any) cli.Answer {
	session := x.Harness.Caller(x.Env).Chat
	form := "a JSON list, each entry with decision, version, act, option and text"
	var asked []struct{ Decision, Version, Act, Option, Text string }
	text, _ := args["answers"].(string)
	d := json.NewDecoder(strings.NewReader(text))
	d.DisallowUnknownFields()
	if err := d.Decode(&asked); err != nil || len(asked) == 0 {
		return cli.Refuse(errid.LearnRetroAnswer, "the answers cannot be read; they are "+form, "give them in this form")
	}
	var replies []learn.Reply
	for _, a := range asked {
		replies = append(replies, learn.Reply{ID: retrospect.IDOf(a.Decision), Answer: retrospect.Answer{Act: a.Act, Option: a.Option, Text: a.Text, Version: a.Version}})
	}
	out, page, err := learn.Decide(x, session, replies)
	var refused *msg.Refusal
	switch {
	case errors.As(err, &refused):
		return cli.Refuse(refused.ID, refused.Cause, refused.Remedy)
	case err != nil:
		return cli.Fail(errid.LearnRetroFailed, "the answers are not written: "+err.Error(), "repair what the cause names, then give them again")
	}
	var lines []string
	for i, o := range out {
		if o.Refusal != nil {
			lines = append(lines, "decision "+asked[i].Decision+": "+o.Refusal.Error())
			continue
		}
		lines = append(lines, o.Title+": "+o.Text)
		if o.ID == retrospect.AnythingElse {
			lines = append(lines, keepNote(x, session, asked[i].Text))
		}
		if o.Brief != "" {
			lines = append(lines, o.Brief)
		}
	}
	if page != "" {
		lines = append(lines, "The report shows the answers: "+page)
	}
	return cli.Result(strings.Join(lines, "\n"))
}

// keepNote keeps the words as a private note of the session, and says what became of them.
func keepNote(x sio.IO, session, text string) string {
	p, err := x.Hub.Port(cli.ModuleName)
	if err == nil {
		_, err = p.Call(notes.AddName, &msg.Request{Kind: notes.AddName, Actor: "agent", Session: session, Args: map[string]any{"text": strings.TrimSpace(text)}})
	}
	if err != nil {
		return "It is no note yet: " + err.Error()
	}
	return "It is a private note, too."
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
