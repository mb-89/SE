package app

import (
	"fmt"
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/learn"
	"se/internal/state"
	"se/internal/vc"
	wstate "se/internal/work/state"
)

// This file asks the person for their word inside a step (hold.person): what they decide there, and what the agent wrote, in short lines. The question
// has a number, and the answer is found as at a gate (chatYes). The work goes on behind it, marked as provisional.

// askMost is how many lines of the output the text shows; the rest stands in the file.
const askMost = 12

// askStep asks for the word of the person on the step s, in a terminal of their own or in the chat.
func askStep(x sio.IO, s state.Step, t cli.Term) cli.Answer {
	text, is, err := askText(x, s)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot write what the person decides on at "+s.ID+" ("+why(err)+")", "se "+s.ID+" again")
	}
	if ownTerminal(x, t) {
		if !t.Confirm(text + "\n\nIs it right as it stands?") {
			return cli.Result(s.ID + " waits; tell the agent what you want instead" + standsOn(x, s.ID))
		}
		return state.BlessStep(x, s.ID, vc.ByPerson)
	}
	mark, err := state.Mark(x, s.ID)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read what "+s.ID+" stands on ("+err.Error()+")", "se "+s.ID+" again")
	}
	if s.Item == "" {
		_, mark, _ = strings.Cut(mark, " ") // the word is on this text, whatever it was made from
	}
	q := askOf(s, mark)
	text += "\n\n" + q.line()
	yes, doubt := chatYes(x, is, q)
	if yes {
		return state.BlessStep(x, s.ID, vc.ByWords)
	}
	if doubt != "" {
		doubt = ": " + doubt
	}
	return cli.Result(s.Label()+": the person decides here. Send them this text in the chat, as the end of your message and word for word:\n\n"+text+"\n\n"+
		"After their answer run se "+s.ID+" again: SE looks for it in the chat itself. The work goes on behind it, and what stands on it is provisional until their word.").
		Warn("only the person decides at "+s.ID+doubt, fmt.Sprintf("the person types yes %s in the chat, or se %s in a terminal of their own and answers y", q.number, s.ID)+state.Caller(x).Below())
}

// askText gives the text of the question, without its last line, and its first sentence. It is clean of private data (F54.d).
func askText(x sio.IO, s state.Step) (text, is string, err error) {
	out, err := outputOf(x, s)
	if err != nil {
		return "", "", err
	}
	if out, err = learn.Scrubbed(x, out); err != nil {
		return "", "", err
	}
	if s.Item != "" { // the word on a package is on what its steps before this one wrote, too
		model, err := state.Model(x.Files, x.VCS)
		if err != nil {
			return "", "", err
		}
		for _, m := range model {
			if m.Item == s.Item && slices.Contains(s.Inputs, m.ID) {
				before, err := outputOf(x, state.Step{Owns: m.Owns[:1]})
				if err != nil {
					return "", "", err
				}
				if before, err = learn.Scrubbed(x, before); err != nil {
					return "", "", err
				}
				out = before + "\n" + out
			}
		}
	}
	name := s.Name
	if name == "" {
		name = s.ID
	}
	is = name + ": your word is needed."
	text = "**" + name + ": your word is needed.** An agent wrote it, and the work goes on with it until you answer.\n\n**What you decide.**"
	for _, h := range s.Holds {
		for _, q := range h.Person {
			text += "\n- " + q
		}
	}
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		return "", "", err
	}
	if ids, err := state.Trivial(x, model, s); err != nil {
		return "", "", err
	} else if len(ids) > 0 {
		text += "\n- that these packages are trivial, and go from here to the merge with no review of their own: " + strings.Join(ids, ", ")
	}
	lines, left := shortOf(out)
	text += "\n\n**What stands there.**\n" + strings.Join(lines, "\n") + "\n\n"
	if left > 0 {
		return text + fmt.Sprintf("%d more lines, the whole is in %s.", left, state.Places(s)), is, nil
	}
	return text + "That is all of " + state.Places(s) + ".", is, nil
}

// shortOf gives the first lines of the output, each cut, and how many are left out.
func shortOf(out string) (lines []string, left int) {
	for l := range strings.SplitSeq(out, "\n") {
		if l = strings.TrimSpace(l); l == "" || strings.Trim(l, "|-: ") == "" {
			continue
		}
		if len(lines) == askMost {
			left++
			continue
		}
		if head, ok := strings.CutPrefix(l, "#"); ok {
			l = strings.TrimSpace(strings.TrimLeft(head, "#")) + ":"
		}
		if r := []rune(l); len(r) > lineMost {
			l = string(r[:lineMost]) + "…"
		}
		lines = append(lines, "- "+strings.TrimPrefix(strings.ReplaceAll(l, "<", "&lt;"), "- "))
	}
	return lines, left
}

// unasked names the steps of the chapter of the gate s that wait for the word of the person: their yes to the gate is no word on them.
func unasked(x sio.IO, model []state.Step, s state.Step) ([]string, error) {
	st, err := state.ReadStatus(x)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, m := range state.ChapterSteps(model, s) {
		if slices.Contains(st.HandIn, m.ID) && st.Waits[m.ID] == wstate.WaitsForWord {
			out = append(out, m.Label())
		}
	}
	return out, nil
}

// unaskedHow says how the person answers the steps.
func unaskedHow(asks []string) string {
	id, _, _ := strings.Cut(asks[0], " ")
	return "ask the agent for the question of each, which se " + id + " gives."
}
