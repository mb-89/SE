// Package outputs gives the text of a step's output for tests: a text that says what the step asks for.
package outputs

import (
	"strings"

	"se/internal/msg"
)

// Text gives a text that says what a hold asks for.
func Text(h msg.Hold) string {
	var b strings.Builder
	for i, s := range h.Sections {
		b.WriteString("## " + s.Name + "\n\nThe family photos of number " + strings.Repeat("very ", i) + "old albums stand twice.\n\n")
		if _, list, ok := strings.Cut(s.Says, ": ("); ok && strings.HasSuffix(list, ")") { // the list of a chapter: each line has its answer
			for _, l := range strings.Split(strings.TrimSuffix(list, ")"), "); (") {
				b.WriteString("- " + l + ": yes, in albums.md\n")
			}
			b.WriteString("\n")
		}
	}
	for _, l := range h.Lines {
		b.WriteString(l.Name + ": `make test`\n")
	}
	if h.Verdict {
		b.WriteString("\n## Listed fixes\n\nnone\n\n## Open points\n\nnone\n")
	}
	if h.Items != nil {
		b.WriteString("\n- " + h.Items.Prefix + "1: It finds equal photos.")
		if h.Items.Results {
			b.WriteString(" Result: pass.")
		}
		for _, l := range h.Items.Labels {
			b.WriteString(" " + l.Name + ": run it on three photos and see one pair.")
		}
		b.WriteString("\n")
	}
	for _, n := range h.Names {
		b.WriteString("\nThis answers " + n.Prefix + "1 with a small part.\n")
	}
	if len(h.Sections) == 0 && h.Items == nil {
		b.WriteString("print the pairs of equal photos\n")
	}
	return b.String()
}
