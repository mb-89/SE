package state

import (
	"fmt"
	"slices"
	"strings"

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
			out = append(out, "  the person decides: "+q)
		}
		if len(h.Person) > 0 {
			if OneByOne(holds) {
				out = append(out, "  the issue of each one waits for them, and only one that these lines give to an agent or to the plan says bless: no; "+
					"without the flow tell them what they decide, go on with the next one that does not wait for it, and stop when none is left")
			} else {
				out = append(out, "  the issue of "+id+" waits for them and never says bless: no; without the flow tell them what they decide, and wait")
			}
		}
		for _, o := range h.Open {
			out = append(out, "  open, the person decides: "+o)
		}
		switch h.Tests {
		case "fail":
			out = append(out, "  se "+id+" runs the test command; the tests must fail now, as the code is not there")
		case "pass":
			out = append(out, "  se "+id+" runs the test command; every test must pass")
		}
	}
	return out
}
