package state

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"

	sio "se/internal/io"
	"se/internal/msg"
)

// Do gives what to do for a step, for every place that names one: its name, its output and the command that ends it, then
// what the output must hold, a line for each thing.
func Do(id, name string, owns []string, holds []msg.Hold) []string {
	write := "write " + Places(owns) + ", then "
	if len(owns) == 0 { // a step of a project's own process may leave nothing behind
		write = ""
	}
	return append([]string{Label(id, name) + ": " + write + "se " + id}, HoldLines(id, holds)...)
}

// Again is Do for a step that was done, and whose output still stands as it was: only what it rests on changed.
func Again(id, name string, owns []string, holds []msg.Hold) []string {
	return append([]string{Label(id, name) + ": what it rests on changed, so read " + Places(owns) + " again. Does it still hold? Then se step done " + id +
		` --reason "<why>"; else change it, then se ` + id}, HoldLines(id, holds)...)
}

// Label is the step as the user reads it: "6.1 Interfaces", or "kickoff" when the name is the same word.
func Label(id, name string) string {
	if strings.EqualFold(name, id) {
		return id
	}
	return strings.TrimSpace(id + " " + name)
}

// Places names the owned paths of a step for a reader: a long list, as that of the code, by its first path.
func Places(owns []string) string {
	owns = slices.Clone(owns)
	for i, o := range owns {
		if file, heading := PlaceOf(o); heading != "" {
			owns[i] = fmt.Sprintf("%s below the heading %q", file, heading)
		}
	}
	if len(owns) <= 3 {
		return strings.Join(owns, ", ")
	}
	return owns[0] + " (and " + owns[1] + " and the programs and project files of your language at the top)"
}

// Decides gives what the person decides at the end of a step, by its output in f. With free it leaves out what the output takes from them: all of an
// output that is left out by its rule, and what hangs on a line that says none. That is no yes of theirs: the caller sees that none is taken back.
func Decides(holds []msg.Hold, f sio.Files, free bool) (out []string, err error) {
	for _, h := range holds {
		if free && len(h.Person) > 0 {
			if why, err := onlySkipped(h, f); err != nil {
				return nil, err
			} else if why != "" {
				continue
			}
			if none, err := lineIsNone(h, f); err != nil {
				return nil, err
			} else if none {
				continue
			}
		}
		out = append(out, h.Person...)
	}
	return out, nil
}

// Left is a question that the output of a step takes from the person. Why is the reason of a skipped step, or Line the line that says none.
type Left struct {
	Asks      []string
	Why, Line string
}

// Unasked gives what the person would have decided in the outputs of a step, where these are left out by their rule or say none.
func Unasked(holds []msg.Hold, f sio.Files) (out []Left, err error) {
	for _, h := range holds {
		if len(h.Person) == 0 {
			continue
		}
		why, err := onlySkipped(h, f)
		if err != nil {
			return nil, err
		}
		if why != "" {
			out = append(out, Left{Asks: h.Person, Why: why})
			continue
		}
		none, err := lineIsNone(h, f)
		if err != nil {
			return nil, err
		}
		if none {
			out = append(out, Left{Asks: h.Person, Line: h.PersonIf})
		}
	}
	return out, nil
}

// lineIsNone says whether the line of the output of h that the question to the person hangs on says none.
func lineIsNone(h msg.Hold, f sio.Files) (bool, error) {
	if h.PersonIf == "" {
		return false, nil
	}
	text, err := textOf(f, h.In)
	return err == nil && isNone(line(text, h.PersonIf)), err
}

// onlySkipped gives the paragraph after "Skipped:" of an output that is left out by a rule of its hold, "" for any other. An output that says
// anything beside that paragraph has something to decide; the title of the step alone says nothing.
func onlySkipped(h msg.Hold, f sio.Files) (string, error) {
	if len(h.Skip) == 0 {
		return "", nil
	}
	text, err := textOf(f, h.In)
	if err != nil || !leftOut(h, text) {
		return "", err
	}
	para := skipPara(text)
	before, after, _ := strings.Cut(text, para)
	title := strings.Fields(strings.ReplaceAll(path.Base(strings.TrimSuffix(h.In, "/")), "-", " "))
	for _, l := range strings.Split(beganSkip.ReplaceAllString(before, "")+"\n"+after, "\n") {
		m := heading.FindStringSubmatch(l)
		if m == nil && strings.IndexFunc(l, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) < 0 {
			continue
		}
		if m == nil || slices.ContainsFunc(strings.Fields(aNumber.ReplaceAllString(strings.ToLower(m[2]), " ")), func(w string) bool { return !slices.Contains(title, w) }) {
			return "", nil
		}
	}
	return strings.Join(strings.Fields(para), " "), nil
}

// aNumber is the number of a step or a chapter in its title, with the signs around it.
var aNumber = regexp.MustCompile(`\b(?:chapter|step)\b|[0-9]+(?:\.[0-9]+)*|[^\pL\s]`)

// HoldLines gives what the output of the step must hold, a line for each thing.
func HoldLines(id string, holds []msg.Hold) []string {
	var out []string
	for _, h := range holds {
		if h.Verdict { // a review has much to hold
			out = append(out, "  "+h.In+" must have:\n  - "+strings.Join(AsksEach(h), "\n  - "))
		} else {
			out = append(out, "  "+h.In+" must have "+Asks(h))
		}
		for _, q := range h.Person {
			unless := ""
			if h.PersonIf != "" {
				unless = fmt.Sprintf(", unless the line %q says none", h.PersonIf)
			}
			out = append(out, "  the person decides"+unless+": "+q)
		}
		if len(h.Person) > 0 {
			if OneByOne(holds) {
				out = append(out, "  the issue of each one waits for them, and only one that these lines give to an agent or to the plan says bless: no; "+
					"without the flow tell them what they decide, go on with the next one that does not wait for it, and stop when none is left")
			} else {
				l := "  the issue of " + id + " waits for them and never says bless: no; without the flow tell them what they decide, and wait"
				if len(h.Skip) > 0 {
					l += ". Without the flow an output that is only the line \"Skipped: ...\" asks them nothing " +
						"the first time, while the gate of the chapter waits: the text of that gate names it to them"
				}
				out = append(out, l)
			}
		}
		for _, o := range h.Open {
			out = append(out, "  open, the person decides: "+o)
		}
		switch h.Tests {
		case "fail":
			out = append(out, "  se "+id+" runs the test command; the tests must fail now, as the code is not there")
		case "pass":
			if b := h.But; b != nil {
				_, heading := PlaceOf(b.Later)
				out = append(out, fmt.Sprintf("  se %s runs the test command of %s, not the one here; every test must pass. The one here counts only while %s has an item below %q and the line %q names it",
					id, h.Command, strings.TrimSuffix(b.Later, "#"+heading), heading, b.Names))
				continue
			}
			out = append(out, "  se "+id+" runs the test command; every test must pass")
		}
	}
	return out
}
