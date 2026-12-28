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
	text, err := askText(x, s)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot write what the person decides on at "+s.ID+" ("+why(err)+")", "se "+s.ID+" again")
	}
	yes := func(by string) cli.Answer {
		var asked []string
		for _, h := range s.Holds {
			asked = append(asked, h.Person...)
		}
		return taken(state.BlessStep(x, s.ID, by), by, strings.Join(asked, "; "), "another text of "+s.ID+" asks again")
	}
	no := cli.Result(s.ID+": the person said no, and it waits"+standsOn(x, s.ID)).Warn("their word on "+s.ID+" is no", "ask them what they want instead, write that, then se "+s.ID+" again")
	if ownTerminal(x, t) {
		switch strings.ToLower(t.Ask(text + "\n\nThe whole is in " + state.Places(s) + ".\n\nIs it right as it stands? yes or no, and anything else leaves it open:")) {
		case "y", "yes":
			return yes(vc.ByPerson)
		case "n", "no":
			return no
		}
		return cli.Result("no word: " + s.ID + " waits")
	}
	mark, err := state.Mark(x, s.ID)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read what "+s.ID+" stands on ("+err.Error()+")", "se "+s.ID+" again")
	}
	q := askOf(s, mark+"\n"+text) // the word is on the question, on this text and on what it was made from
	const send = ": the person decides here. Send them this text in the chat, as the end of your message and word for word:\n\n"
	const goOn = "The work goes on behind it, and what stands on it is provisional until their word."
	if deaf := unheard(x); deaf != "" {
		return cli.Result(s.Label()+send+text+"\n\n"+q.typed()+"\n\n"+goOn).
			Warn("only the person decides at "+s.ID+", and a word in this chat is not seen: "+deaf, fmt.Sprintf("the person types se %s in a terminal of their own and answers yes or no", s.ID)+state.Caller(x).Below())
	}
	word, doubt := chatWord(x, text, q)
	switch word {
	case "yes":
		return yes(vc.ByWords)
	case "no":
		return no
	}
	if doubt != "" {
		doubt = ": " + doubt
	}
	return cli.Result(s.Label()+send+text+"\n\n"+q.line()+"\n\nAfter their answer run se "+s.ID+" again: SE looks for it in the chat itself. "+goOn).
		Warn("only the person decides at "+s.ID+doubt, fmt.Sprintf("the person types yes %[1]s or no %[1]s in the chat, or se %[2]s in a terminal of their own and answers yes or no", q.number, s.ID)+state.Caller(x).Below())
}

// taken says what SE took a yes for, and how the person takes it back.
func taken(a cli.Answer, by, what, back string) cli.Answer {
	if a.Kind == cli.Done {
		a.Result += "\n"
		if by == vc.ByWords { // an agent reads it
			a.Result += "tell the person: "
		}
		a.Result += "your yes is taken for this: " + what + ". To take it back, say what you want instead: " + back + "."
	}
	return a
}

// askText gives the text of the question, without its last lines. It is clean of private data (F54.d), and it says so where it leaves something out.
func askText(x sio.IO, s state.Step) (string, error) {
	out, err := outputOf(x, s)
	if err != nil {
		return "", err
	}
	if out, err = learn.Scrubbed(x, out); err != nil {
		return "", err
	}
	name := s.Name
	if name == "" {
		name = s.ID
	}
	text := "**" + name + ": your word is needed.** An agent wrote it, and the work goes on with it until you answer.\n\n**What you decide.**"
	for _, h := range s.Holds {
		for _, q := range h.Person {
			text += "\n- " + q
		}
	}
	lines, left, cut := shortOf(out)
	text += "\n\n**What stands there.**\n" + strings.Join(lines, "\n")
	if left > 0 {
		text += fmt.Sprintf("\n\nThis is only the beginning: %d more lines are not shown.", left)
	}
	if cut > 0 {
		are := " are cut, each"
		if cut == 1 {
			are = " is cut"
		}
		text += "\n\n" + count(cut, "long line") + are + " at the sign …"
	}
	return text, nil
}

// shortOf gives the first lines of the output, how many are left out, and how many are cut.
func shortOf(out string) (lines []string, left, cut int) {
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
			cut++
		}
		lines = append(lines, "- "+strings.TrimPrefix(strings.ReplaceAll(l, "<", "&lt;"), "- "))
	}
	return lines, left, cut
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

// unaskedSays names the steps to the person at the gate.
func unaskedSays(asks []string) string {
	in := asks[0]
	if len(asks) > 1 {
		in = count(len(asks), "step") + ": " + strings.Join(asks, ", ")
	}
	id, _, _ := strings.Cut(asks[0], " ")
	return "Your word is still missing in " + in + ". Your yes to this chapter does not give it: ask the agent for the question, which se " + id + " gives."
}
