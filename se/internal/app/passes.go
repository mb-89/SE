package app

import (
	"regexp"
	"strconv"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/state"
	wstate "se/internal/work/state"
)

// This file reads the list "Passes when" of a chapter (F61.b): what its gate asks for. The list stands beside the steps in the process
// files, and each gate has it in what its section "Verify" must say: "...: (first); (second)" (#Asked in se/process/gates/gates.cue).
// passList is the one place that reads this form.

// The sections that answer the list: the reviewer's words in the report, and the place that shows it in the gate preparation.
const (
	verifyPart = "Verify"
	passesPart = "Passes when"
)

// passList gives the lines of the list that the gate asks for; none for a process with no list.
func passList(holds []msg.Hold) []string {
	for _, h := range holds {
		for _, s := range h.Sections {
			_, list, ok := strings.Cut(s.Says, ": (")
			if s.Name != verifyPart || !ok || !strings.HasSuffix(list, ")") {
				continue
			}
			return strings.Split(strings.TrimSuffix(list, ")"), "); (")
		}
	}
	return nil
}

// passItem is a line of the list with what the reviewer says of it, and where the preparation shows it; "" for what nobody wrote.
type passItem struct{ item, verdict, shown string }

// passItems pairs the list of the gate s with its answers in the report and in the preparation.
func passItems(x sio.IO, s state.Step, report string) ([]passItem, error) {
	list := passList(s.Holds)
	if len(list) == 0 {
		return nil, nil
	}
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		return nil, err
	}
	prep := ""
	for _, m := range model {
		for _, in := range s.Inputs {
			if m.ID == in {
				t, err := outputOf(x, m)
				if err != nil {
					return nil, err
				}
				prep += t + "\n"
			}
		}
	}
	verdicts, shown := answersTo(list, wstate.Listed(report, verifyPart)), answersTo(list, wstate.Listed(prep, passesPart))
	var out []passItem
	for i, item := range list {
		out = append(out, passItem{item, verdicts[i], shown[i]})
	}
	return out, nil
}

// answersTo gives the line that answers each item: the one that repeats it, without its words, else the one at its place where there are as
// many lines as items and none repeats an item. "" for an item with no answer.
func answersTo(list, lines []string) []string {
	out := make([]string, len(list))
	found := false
	for i, item := range list {
		words := regexp.MustCompile(`(?i)[("]*` + strings.Join(quoted(strings.Fields(item)), `\s+`) + `[)"]*[\s:,.;-]*`)
		for _, l := range lines {
			if at := words.FindStringIndex(l); at != nil {
				out[i], found = strings.Trim(l[:at[0]]+l[at[1]:], " :,;"), true
				break
			}
		}
	}
	if !found && len(lines) == len(list) {
		return lines
	}
	return out
}

func quoted(words []string) []string {
	for i, w := range words {
		words[i] = regexp.QuoteMeta(w)
	}
	return words
}

// unanswered names the lines of the list that the output of the step leaves open: a gate whose report gives no verdict on them, or a gate
// preparation that does not show them. It stops nothing: SE names them to the agent, and the text of the gate names them to the person.
func unanswered(x sio.IO, s state.Step, model []state.Step) (cause, remedy string) {
	g, part, lack := s, verifyPart, "gives no verdict on"
	if !s.Gate {
		var ok bool
		if g, ok = gateOf(model, s); !ok {
			return "", ""
		}
		part, lack = passesPart, "does not show"
	}
	list := passList(g.Holds)
	text, err := outputOf(x, s)
	if len(list) == 0 || err != nil {
		return "", ""
	}
	var open []string
	for i, a := range answersTo(list, wstate.Listed(text, part)) {
		if a == "" {
			open = append(open, list[i])
		}
	}
	if len(open) == 0 {
		return "", ""
	}
	return state.Places(s) + " " + lack + " " + strconv.Itoa(len(open)) + " of the " + count(len(list), "line") + ` of "Passes when": ` + strings.Join(open, "; "),
		`answer each in the section "` + part + `", on a line of its own that begins with its words, then se ` + s.ID
}

// says gives the item with its answer on one line.
func (p passItem) says() string {
	l := upper(p.item) + ": "
	if p.verdict == "" {
		l += "the review says nothing of it"
	} else {
		l += p.verdict
	}
	if p.shown != "" {
		l += " (shown by: " + p.shown + ")"
	}
	return l
}

func upper(s string) string { return strings.ToUpper(s[:1]) + s[1:] }
