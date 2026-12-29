// Package outputs gives the text of a step's output for tests: a text that says what the step asks for.
package outputs

import (
	"strings"

	"se/internal/msg"
)

// Register is a RAID register with the entries that a Text names.
const Register = "---\nformat: raid/1\n---\n\n# RAID register\n\n" +
	"| id | type | entry | probability | impact | tripwire | fallback | source | check |\n|---|---|---|---|---|---|---|---|---|\n" +
	"| R1 | risk | Two photos look alike and are not equal | 2 | 3 |  |  | step 1.5 |  |\n" +
	"| A1 | assumption | Each photo is a file | 1 | 3 |  |  | story 1 |  |\n" +
	"| DEC1 | decision | Equal photos are found by their hash | 1 | 2 |  |  | F1 |  |\n"

// Commit is the name of a commit in the outputs: who has a Git puts a real one there.
const Commit = "abc1234"

// Write gives the files of the output of a hold, each to seed: its text in the file name, and a file for the first item where each has one.
func Write(h msg.Hold, name string, seed func(p, text string)) {
	p := h.In
	if strings.HasSuffix(p, "/") {
		p += name
	}
	seed(p, Text(h))
	if h.Files == nil {
		return
	}
	var b strings.Builder
	for i, s := range h.Files.Parts {
		if s.Name == "Test command" {
			b.WriteString("## Test command\n\n`make test`\n\n")
			continue
		}
		b.WriteString("## " + s.Name + "\n\nThe family photos of number " + strings.Repeat("very ", i) + "old albums stand twice.")
		if s.Commit {
			b.WriteString(" The commit is " + Commit + ".")
		}
		b.WriteString("\n\n")
	}
	seed(h.In+h.Files.Prefix+"1.md", b.String())
}

// Text gives a text that says what a hold asks for.
func Text(h msg.Hold) string {
	var b strings.Builder
	for i, s := range h.Sections {
		if h.Through != nil && s.Name == h.Through.Section { // it stands below, with its lines
			continue
		}
		b.WriteString("## " + s.Name + "\n\nThe family photos of number " + strings.Repeat("very ", i) + "old albums stand twice.\n")
		for _, n := range h.Names {
			if s.Name == n.Below {
				b.WriteString("This is " + n.Prefix + "1.\n")
			}
		}
		b.WriteString("\n")
		if s.Fresh != "" {
			b.WriteString("Fresh context: yes, only the albums.\n\n")
		}
		if _, list, ok := strings.Cut(s.Says, ": ("); ok && strings.HasSuffix(list, ")") { // the list of a chapter: each line has its answer
			for _, l := range strings.Split(strings.TrimSuffix(list, ")"), "); (") {
				b.WriteString("- " + l + ": yes, in albums.md\n")
			}
			b.WriteString("\n")
		}
	}
	if t := h.Table; t != nil {
		b.WriteString("| what | " + strings.Join(t.Columns, " | ") + " |\n|" + strings.Repeat("---|", len(t.Columns)+1) + "\n")
		for _, r := range t.Rows {
			b.WriteString("| " + r + strings.Repeat(" | x", len(t.Columns)) + " |\n")
		}
		b.WriteString("\n")
	}
	if h.Named != nil {
		b.WriteString("## Dry photos\n\n")
		for _, l := range h.Named.Labels {
			b.WriteString(l.Name + ": run it on three photos and see one pair.\n\n")
		}
	}
	for range h.Titles {
		b.WriteString("This answers dry photos with a small part.\n\n")
	}
	for _, l := range h.Lines {
		b.WriteString(l.Name + ": `make test`\n")
	}
	if h.Verdict {
		b.WriteString("\n## Listed fixes\n\nnone\n\n## Open points\n\nnone\n")
	}
	if h.Items != nil {
		b.WriteString("\n- " + h.Items.Prefix + "1: It finds equal photos.")
		if len(h.Items.OneOf) > 0 {
			b.WriteString(" It " + h.Items.OneOf[0] + " do so.")
		}
		if h.Items.Results {
			b.WriteString(" Result: pass.")
		}
		for _, l := range h.Items.Labels {
			b.WriteString(" " + l.Name + ": run it on three photos and see one pair.")
			if len(l.OneOf) > 0 {
				b.WriteString(" By " + l.OneOf[0] + ".")
			}
		}
		b.WriteString("\n")
	}
	for _, n := range h.Names {
		b.WriteString("\nThis answers " + n.Prefix + "1 with a small part.\n")
	}
	if h.Through != nil {
		b.WriteString("\n## " + h.Through.Section + "\n\n")
		for _, n := range h.Names {
			if n.Prefix != h.Through.Not.Prefix {
				b.WriteString("- " + n.Prefix + "1: " + h.Through.By[0].Prefix + "1\n")
			}
		}
	}
	for _, r := range h.Register {
		if r.Optional {
			continue
		}
		b.WriteString("\nThe register has " + r.Prefix + "1.\n")
	}
	if len(h.Sections) == 0 && h.Items == nil {
		b.WriteString("print the pairs of equal photos\n")
	}
	return b.String()
}
