package state

import (
	"strings"

	"se/internal/msg"
)

// Do gives what to do for a step, for every place that names one: its name, its output and the command that ends it, then
// what the output must hold, a line for each thing. A step with a form makes its file itself, so no line speaks of headings.
func Do(id, name string, owns []string, holds []msg.Hold, form string) []string {
	if form != "" {
		return append([]string{Label(id, name) + ": se " + id + " makes its file with the questions in it, or goes on with the file that is there; answer them, then se " + id},
			HoldLines(id, BesideForm(holds))...)
	}
	write := "write " + Places(owns) + ", then "
	if len(owns) == 0 { // a step of a project's own process may leave nothing behind
		write = ""
	}
	return append([]string{Label(id, name) + ": " + write + "se " + id}, HoldLines(id, holds)...)
}

// Again is Do for a step that was done, and whose output still stands as it was: only what it rests on changed.
func Again(id, name string, owns []string, holds []msg.Hold, form string) []string {
	if form != "" {
		holds = BesideForm(holds)
	}
	return append([]string{Label(id, name) + ": what it rests on changed, so read " + Places(owns) + " again. Does it still hold? Then se step done " + id +
		` --reason "<why>"; else change it, then se ` + id}, HoldLines(id, holds)...)
}

// BesideForm gives what the holds of a step ask beside its form: the items that it names, and its tests.
func BesideForm(holds []msg.Hold) []msg.Hold {
	var out []msg.Hold
	for i, h := range holds {
		if i == 0 {
			h.Sections, h.Items, h.Skip = nil, nil, false
		}
		if len(h.Names)+len(h.Lines) > 0 || h.Tests != "" || i > 0 {
			out = append(out, h)
		}
	}
	return out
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
	if len(owns) <= 3 {
		return strings.Join(owns, ", ")
	}
	return owns[0] + " (and " + owns[1] + " and the programs and project files of your language at the top)"
}

// HoldLines gives what the output of the step must hold, a line for each thing.
func HoldLines(id string, holds []msg.Hold) []string {
	var out []string
	for _, h := range holds {
		out = append(out, "  "+h.In+" must have "+Asks(h))
		switch h.Tests {
		case "fail":
			out = append(out, "  se "+id+" runs the test command; the tests must fail now, as the code is not there")
		case "pass":
			out = append(out, "  se "+id+" runs the test command; every test must pass")
		}
	}
	return out
}
