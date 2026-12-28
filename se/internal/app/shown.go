package app

import (
	"regexp"
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/learn"
	"se/internal/process"
	"se/internal/state"
	"se/internal/vc"
	wstate "se/internal/work/state"
)

// This file brings the end of a step to the person (F8.c). Each step of the first chapters is shown to them as a short text in the chat, and
// nothing waits. At a real choice they say yes with a number, as at a gate, and the work goes on behind it.

// The length of the short text of a step: so many lines, and so many signs in all of them. A few lines share the signs, and each has up to
// shortLine.
const (
	shortMost  = 4
	shortSigns = 440
	shortLine  = 220
)

// shortOf gives what the step says, in a few lines: the first lines below each heading that it must have, and its items. Each part
// comes once before one comes a second time. The person reads it on a phone, so the rest stays in the file.
func shortOf(x sio.IO, s state.Step) ([]string, error) {
	text, err := outputOf(x, s)
	if err != nil {
		return nil, err
	}
	if text, err = learn.Scrubbed(x, text); err != nil {
		return nil, err
	}
	if l := skippedLine.FindString(text); l != "" {
		return []string{"The agent wants to leave this step out. " + cut(l, shortLine)}, nil
	}
	var out []string
	add := func(l string) {
		if l = strings.ReplaceAll(forPerson(l), "<", "&lt;"); !slices.Contains(out, l) {
			out = append(out, l)
		}
	}
	for n := range shortMost {
		for _, h := range s.Holds {
			for _, sec := range h.Sections {
				if body, ok := wstate.Section(text, sec.Name); ok {
					if ls := sentences(body); n < len(ls) {
						add(sec.Name + ": " + itemName.ReplaceAllString(ls[n], ""))
					}
				}
			}
		}
	}
	for _, h := range s.Holds {
		if h.Items != nil {
			item := regexp.MustCompile(`^` + regexp.QuoteMeta(h.Items.Prefix) + `[0-9]+\b`)
			for _, l := range sentences(text) {
				if item.MatchString(l) {
					add(itemName.ReplaceAllString(l, ""))
				}
			}
		}
	}
	if len(out) == 0 {
		if ls := sentences(text); len(ls) > 0 {
			add(ls[0])
		}
	}
	out = out[:min(len(out), shortMost)]
	for i, l := range out {
		n := min(shortLine, shortSigns/len(out))
		out[i] = cut(wholeOf(l, n), n)
	}
	return out, nil
}

var (
	skippedLine = regexp.MustCompile(`(?m)^\s*Skipped: \S.*$`)
	itemMark    = regexp.MustCompile(`^\s*(?:[-*+]|[0-9]+[.)])\s+`)
	ruleOfTable = regexp.MustCompile(`^\s*\|?[\s:|-]*-[\s:|-]*$`)
)

// sentences gives the sentences of a text, one line each: a paragraph or an item with the lines that go on, and a row of a table with the heads of
// its columns. Headings, front matter and code are none.
func sentences(text string) []string {
	var out, heads []string
	open, code, front := false, false, strings.HasPrefix(text, "---\n")
	cells := func(l string) []string {
		var cs []string
		for _, c := range strings.Split(strings.Trim(strings.TrimSpace(l), "|"), "|") {
			cs = append(cs, strings.TrimSpace(c))
		}
		return cs
	}
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		flat := strings.TrimSpace(l)
		switch {
		case front:
			front = i == 0 || flat != "---"
		case strings.HasPrefix(flat, "```"):
			code, open = !code, false
		case code:
		case flat == "" || strings.HasPrefix(flat, "#"):
			open, heads = false, nil
		case strings.HasPrefix(flat, "|"):
			open = false
			switch {
			case ruleOfTable.MatchString(l):
			case i+1 < len(lines) && ruleOfTable.MatchString(lines[i+1]) && strings.Contains(lines[i+1], "|"):
				heads = cells(l)
			default:
				var row []string
				for n, c := range cells(l) {
					if n < len(heads) && heads[n] != "" && c != "" {
						c = heads[n] + ": " + c
					}
					if c != "" {
						row = append(row, c)
					}
				}
				out = append(out, strings.Join(row, "; "))
			}
		case itemMark.MatchString(l):
			out, open = append(out, itemMark.ReplaceAllString(l, "")), true
		case open:
			out[len(out)-1] += " " + flat
		default:
			out, open = append(out, flat), true
		}
	}
	return out
}

// shownText is the text of a step for the chat, with nothing to answer.
func shownText(x sio.IO, s state.Step) (string, error) {
	short, err := shortOf(x, s)
	if err != nil {
		return "", err
	}
	mark, err := state.TextMark(x, s)
	if err != nil {
		return "", err
	}
	return "**" + called(s) + "**" + state.Written + "\n\n- " + strings.Join(short, "\n- ") +
		"\n\nAll the rest is in " + state.Places(s) + " " + state.SeenMark(s, mark) + ".", nil
}

// byIssue says whether the gates of the project go to the person as issues. Then a worker of a card has nobody in its chat, and the issue of
// the gate shows the steps and the open choices.
func byIssue(x sio.IO) bool {
	remotes, err := x.VCS.Remotes()
	return err == nil && wstate.NoIssue(x.Files, remotes) == ""
}

// show adds the text for the person to the answer a of the step that just ended.
func show(x sio.IO, s state.Step, a cli.Answer) cli.Answer {
	if byIssue(x) {
		return a
	}
	text, err := shownText(x, s)
	if err != nil {
		return a.Warn("there is no short text of "+s.ID+" for the person ("+err.Error()+")", "tell them in the chat what the step says; the text of the gate names it as not seen")
	}
	a.Result += "\nput this text into your next message in the chat, word for word, and go on without waiting:\n\n" + text
	return a
}

// choose brings the open choice of the step s to the person: the text for the chat with a number, or the question in a terminal of their own.
func choose(x sio.IO, s state.Step, t cli.Term) cli.Answer {
	fail := func(err error) cli.Answer {
		return cli.Fail(errid.StateRead, "cannot write what the person chooses at "+s.ID+" ("+why(err)+")", "se "+s.ID+" again")
	}
	short, err := shortOf(x, s)
	if err != nil {
		return fail(err)
	}
	mark, err := state.TextMark(x, s)
	if err != nil {
		return fail(err)
	}
	opening := choiceOpening(s)
	text := opening + "\n\n- " + strings.Join(short, "\n- ") + "\n\n**What you decide.** Your yes takes the proposal. Say what you want instead when it is not right."
	if ownTerminal(x, t) {
		if !t.Confirm(text + "\n\nAll the rest is in " + state.Places(s) + ".\n\nTake it?") {
			return cli.Result(s.ID + " stays an open choice; tell the agent what you want instead" + standsOn(x, s.ID))
		}
		return state.BlessStep(x, s.ID, vc.ByPerson)
	}
	q := askOf(s, mark)
	if byIssue(x) {
		text += "\n\nWith nobody in this chat there is nothing to do: the issue of the gate asks for it too."
	}
	if deaf := unheard(x); deaf != "" { // a number would ask for a yes that nobody sees
		return cli.Result(s.ID+": an open choice of the person. Send them this text in the chat, as the end of your message and word for word:\n\n"+text+"\n\n"+q.typed()+
			"\n\nGo on with the work meanwhile: what stands on it is provisional until their yes.").
			Warn("only the person says yes to "+s.ID+", and a yes in this chat is not seen: "+deaf, "the person types se "+s.ID+" in a terminal of their own and answers y"+state.Caller(x).Below())
	}
	yes, doubt := chatYes(x, append([]string{opening}, short...), q)
	if yes {
		return state.BlessStep(x, s.ID, vc.ByWords)
	}
	if doubt != "" {
		doubt = ": " + doubt
	}
	return cli.Result(s.ID+": an open choice of the person. Send them this text in the chat, as the end of your message and word for word:\n\n"+text+"\n\n"+q.line()+
		"\n\nAfter their answer run se "+s.ID+" again: SE looks for it in the chat itself. Go on with the work meanwhile: what stands on it is provisional until their yes.").
		Warn("only the person says yes to "+s.ID+doubt, "the person types yes "+q.number+" in the chat, or se "+s.ID+" in a terminal of their own and answers y"+state.Caller(x).Below())
}

// stepsFor gives what the gate g takes with the yes of the person, for its text: the steps that they did not see yet, and each real choice
// of the chapter with whose yes it has.
func stepsFor(x sio.IO, st state.Status, g state.Step) (unseen []string, open []state.Step, choices []string) {
	now := map[string]bool{}
	for _, s := range state.SeenInChat(x) {
		id, mark, _ := strings.Cut(s, " ")
		for _, m := range st.Model {
			if is, err := state.TextMark(x, m); m.ID == id && err == nil && is == mark {
				now[id] = true
			}
		}
	}
	for _, s := range state.ChapterSteps(st.Model, g) {
		if slices.Contains(st.Unseen, s.ID) && !now[s.ID] {
			unseen = append(unseen, called(s))
		}
		if s.End != process.EndChoice {
			continue
		}
		if b, ok := st.ChosenBy[s.ID]; ok {
			choices = append(choices, "Choice "+s.Label()+": yes, by "+b.By+", "+b.At.Format("2006-01-02"))
		} else if slices.Contains(st.Choices, s.ID) {
			open = append(open, s)
			choices = append(choices, "Choice "+s.Label()+": still open")
		}
	}
	return unseen, open, choices
}

func choiceOpening(s state.Step) string {
	return "**What it is.** " + upper(called(s)) + ": a real choice of yours. An agent made a proposal, and the work goes on with it."
}

// answers takes each yes that the person typed in this chat while the work went on, to an open choice and to a gate that waits, and gives a
// line for each. The step now is left out: its own command looks.
func answers(x sio.IO, st state.Status, now string) []string {
	if len(st.HandIn)+len(st.Choices) == 0 || !typedYes(x) {
		return nil
	}
	issues := byIssue(x)
	var out []string
	for _, s := range st.Model {
		var needs []string
		var mark string
		var err error
		switch {
		case s.ID == now:
			continue
		case slices.Contains(st.Choices, s.ID):
			var short []string
			if short, err = shortOf(x, s); err == nil {
				needs = append([]string{choiceOpening(s)}, short...)
				mark, err = state.TextMark(x, s)
			}
		case slices.Contains(st.HandIn, s.ID) && !issues:
			var p page
			if p, err = pageOf(x, s); err == nil {
				needs = p.needs
				mark, err = state.Mark(x, s.ID)
			}
		default:
			continue
		}
		if err != nil {
			continue // its own command says why
		}
		if yes, _ := chatYes(x, needs, askOf(s, mark)); yes {
			if a := state.BlessStep(x, s.ID, vc.ByWords); a.Kind == cli.Done {
				first, _, _ := strings.Cut(a.Result, "\n")
				out = append(out, first)
			}
		}
	}
	return out
}

// withAnswers runs a command that ends the step id, with what the person said meanwhile before it, and each choice that opened behind it.
func withAnswers(x sio.IO, id string, run func() cli.Answer) cli.Answer {
	st, err := state.ReadStatus(x)
	if err != nil || !slices.ContainsFunc(st.Model, func(s state.Step) bool { return s.End != process.EndGreen }) {
		return run()
	}
	heard := answers(x, st, id)
	a := run()
	if len(heard) > 0 {
		a.Result = strings.Join(heard, "\n") + "\n" + a.Result
	}
	now, err := state.ReadStatus(x)
	if err != nil || a.Kind != cli.Done {
		return a
	}
	for _, c := range now.Choices {
		if c != id && !slices.Contains(st.Choices, c) {
			a.Result += "\n" + c + " is an open choice of the person now: se " + c + " gives the text for them"
		}
	}
	return a
}
