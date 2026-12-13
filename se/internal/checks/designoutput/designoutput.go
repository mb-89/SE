// Package designoutput is the design output check of the Checks element (DI1.2). It finds a design output that
// misses a section of its shape (prelim/README.md, the design output shape). The worker writes the output in the
// second half of the package's page (DEC-U30), under the heading "# Design output".
package designoutput

import (
	"strings"

	"se/internal/checks/designinput"
	sio "se/internal/io"
	"se/internal/msg"
)

// RuleSection is the rule of a missing section.
const RuleSection = "design-output.section"

// Template is the template of an item that is a design output as a whole.
const Template = "design-output"

// Heading starts the output half of a package's page.
const Heading = "# Design output"

// Sections are the sections of a design output, in the order of the shape.
func Sections() []string {
	return []string{"Bottom line", "Deviations you accept", "Checks handed to later packages", "Result",
		"Evidence", "Learnings", "Planned versus actual files", "What Accept means"}
}

// Check gives the findings of one item. An item with no output half gives none. An item of the hub has no front
// matter in its body, so its findings have no line (0); CheckFile gives the line in the file.
func Check(it *msg.Item) []msg.Finding { return check(it, -1) }

// CheckFile gives the findings of the Markdown file at p, with the line of "# Design output" in the file.
func CheckFile(p string, data []byte) []msg.Finding {
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	it := designinput.Parse(p, []byte(text))
	return check(it, strings.Count(text, "\n")-strings.Count(it.Body, "\n"))
}

// check gives the findings of an item whose body starts at line offset+1 of its file; offset < 0: not known.
func check(it *msg.Item, offset int) []msg.Finding {
	if it == nil {
		return nil
	}
	body, at, ok := Half(it)
	if !ok {
		return nil
	}
	line := 0
	if offset >= 0 && at > 0 {
		line = offset + at
	}
	doc := designinput.ReadAt(body, 0, 2)
	var out []msg.Finding
	for _, s := range Sections() {
		if _, ok := doc.Section(s); ok {
			continue
		}
		out = append(out, msg.Finding{
			ID:          RuleSection + "@" + it.Path + "#" + strings.ReplaceAll(strings.ToLower(s), " ", "-"), // CK1.1, checks.ID
			Rule:        RuleSection,
			Severity:    "error",
			Path:        it.Path,
			Line:        line,
			Cause:       "the design output has no section \"" + s + "\"",
			Expectation: "a design output has the sections " + strings.Join(Sections(), ", ") + " (prelim/README.md)",
			Remedy:      "add the section \"## " + s + "\" under \"" + Heading + "\"",
			Link:        "se help " + RuleSection,
		})
	}
	return out
}

// Half gives the output half of an item: the whole body for an item of the template design-output, else the text
// after the line "# Design output" (outside a fenced block). at is the line of that heading in the body, 1-based (0
// for a whole item). ok is false when the item has no output half yet.
func Half(it *msg.Item) (body string, at int, ok bool) {
	if it.Template == Template || strings.HasPrefix(it.Template, Template+"/") {
		return it.Body, 0, true
	}
	lines := strings.Split(strings.ReplaceAll(it.Body, "\r\n", "\n"), "\n")
	fence := false
	for i, l := range lines {
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			fence = !fence
		}
		if !fence && strings.EqualFold(strings.TrimSpace(l), Heading) {
			return strings.Join(lines[i+1:], "\n"), i + 1, true
		}
	}
	return "", 0, false
}

// Changed checks each item of a value of items/changed. The default (an empty set) gives no finding.
func Changed(v sio.Value) ([]msg.Finding, error) {
	var out []msg.Finding
	for _, m := range v.Messages {
		it, ok := m.(*msg.Item)
		if !ok {
			return nil, &msg.Refusal{Cause: "items/changed holds a " + msg.NameOf(m) + ", not an item",
				Expectation: "items/changed holds items (contracts.json)", Remedy: "fix the writer of items/changed"}
		}
		out = append(out, Check(it)...)
	}
	return out, nil
}
