package app

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/state"
	wstate "se/internal/work/state"
)

// This file reads the list "Passes when" of a chapter (F61.b): what its gate asks for. The list stands beside the steps in the process
// files, and each gate has it in what its section "Verify: built it right" must say: "...: (first); (second)" (#Asked in se/process/gates/gates.cue).
// passList is the one place that reads this form.

// The sections that answer the list: the reviewer's words in the report, and the place that shows it in the gate preparation.
const (
	verifyPart = "Verify: built it right"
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

var (
	isMet  = regexp.MustCompile(`(?i)^(?:yes|met|pass|passed|ok|done)\b`)
	halfly = regexp.MustCompile(`(?i)^\w+\W+(?:but|except|partly|only|not)\b`)
)

// met says whether the reviewer gives a clear yes to the item. Every other word goes to the person as it stands.
func (a passItem) met() bool { return isMet.MatchString(a.verdict) && !halfly.MatchString(a.verdict) }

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

// bare is a line that is a verdict alone, or begins with one: it can only be meant for the item at its place.
var bare = regexp.MustCompile(`(?i)^(?:yes|no|met|not met|partly|n/a|pass|passed|fail|failed|ok|done|open)\b`)

// answersTo gives the line that answers each item: the one that begins with its words, else one that holds them, without these words. An
// answer on the lines below the item counts too. Where no line repeats an item, the lines count by their place, but only when there are as many
// as items and each is a verdict: with an own sentence nobody knows which item it is for. "" for an item with no answer.
func answersTo(list, lines []string) []string {
	for i, l := range lines {
		lines[i] = strings.TrimSpace(unmarked(number1.ReplaceAllString(unmarked(l), "")))
	}
	at := make([]int, len(lines)) // the item that the line repeats, counted from 1; 0 for none
	out, found := make([]string, len(list)), false
	for _, begins := range []bool{true, false} {
		for i, item := range list {
			if words := wordsOf(item, begins); !slices.Contains(at, i+1) {
				if n := slices.IndexFunc(lines, words.MatchString); n >= 0 && at[n] == 0 {
					w := words.FindStringIndex(lines[n])
					at[n], out[i], found = i+1, strings.Trim(lines[n][:w[0]]+lines[n][w[1]:], " :,;"), true
				}
			}
		}
	}
	for n, i := range at { // the answer stands below its item
		for m := n + 1; i > 0 && out[i-1] == "" && m < len(lines) && at[m] == 0; m++ {
			out[i-1] = lines[m]
		}
	}
	if !found && len(lines) == len(list) && !slices.ContainsFunc(lines, func(l string) bool { return !bare.MatchString(l) }) {
		return lines
	}
	return out
}

var (
	markIn  = regexp.MustCompile("(^|[\\s(\"])[*_`]+")
	markOut = regexp.MustCompile("[*_`]+($|[\\s:;.,)\"])")
	number1 = regexp.MustCompile(`^\(?[0-9]+[.),:]+\s*`)
	bracket = regexp.MustCompile(`\s*\([^()]*\)$`)
)

// unmarked takes the signs of a format away at the ends of words, and leaves those inside a name, such as run_all.sh.
func unmarked(s string) string {
	return markOut.ReplaceAllString(markIn.ReplaceAllString(s, "$1"), "$1")
}

// wordsOf finds an item in a line, in any case and spacing, with a bracket at its end or without.
func wordsOf(item string, begins bool) *regexp.Regexp {
	end, start := bracket.FindString(item), ""
	item = strings.TrimSuffix(item, end)
	if begins {
		start = "^"
	}
	last := ""
	if end != "" {
		last = `(?:\s*` + strings.Join(quoted(strings.Fields(end)), `\s+`) + `)?`
	}
	return regexp.MustCompile(`(?i)` + start + `[("]*` + strings.Join(quoted(strings.Fields(unmarked(item))), `\s+`) + last + `[)"]*[\s:,.;-]*`)
}

func quoted(words []string) []string {
	for i, w := range words {
		words[i] = regexp.QuoteMeta(w)
	}
	return words
}

// unanswered names the lines of the list that the output of the step leaves open: a gate whose report gives no verdict on them, or a gate
// preparation that does not show them. SE takes neither without them.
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
