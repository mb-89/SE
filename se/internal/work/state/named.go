package state

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"se/internal/msg"

	sio "se/internal/io"
)

// beginsNamed finds the lines that can begin an item with a name: a heading, a list item, or a line in bold.
var beginsNamed = regexp.MustCompile(`(?m)^[ \t]*(#{1,6}[ \t]+|[-*+][ \t]+|\*\*)`)

// idBefore is an ID before the name of an item: "V1: ", "V1 ", "Story 3.1: ".
var idBefore = regexp.MustCompile(`^([A-Z]+[0-9]+|Story [0-9]+(?:\.[0-9]+)?)(?:[\s:.*]+|$)`)

// ofStories finds a list of stories in a text: "story 4", "stories 1, 2 and 3.1", "stories 1–5".
var ofStories = regexp.MustCompile(`(?i)\bstor(?:y|ies)\s+([0-9]+(?:\.[0-9]+)?(?:(?:\s*(?:,|–|-)\s*|\s+(?:and|to)\s+|,\s+and\s+)[0-9]+(?:\.[0-9]+)?)*)`)

// namesID says whether the text names the item with the ID; a story also in a list of stories.
func namesID(text, id string) bool {
	n, story := strings.CutPrefix(id, "Story ")
	if !story {
		return names(text, id)
	}
	want, _ := strconv.ParseFloat(n, 64)
	for _, m := range ofStories.FindAllStringSubmatch(text, -1) {
		for _, part := range regexp.MustCompile(`,|\band\b`).Split(m[1], -1) {
			ends := regexp.MustCompile(`\s*(?:–|-|\bto\b)\s*`).Split(strings.TrimSpace(part), 2)
			if slices.Contains(ends, n) {
				return true
			}
			if len(ends) == 2 && !strings.Contains(n, ".") {
				from, _ := strconv.ParseFloat(ends[0], 64)
				to, _ := strconv.ParseFloat(ends[1], 64)
				if from <= want && want <= to {
					return true
				}
			}
		}
	}
	return false
}

// withLabels gives the text with "<name>:" for each line that is the name of a label alone, as a heading or in bold.
func withLabels(text string, labels []msg.Named) string {
	for _, l := range labels {
		text = regexp.MustCompile(`(?mi)^[ \t]*(?:#{1,6}[ \t]+|\*\*)`+regexp.QuoteMeta(l.Name)+`(?:\*\*)?[ \t]*$`).ReplaceAllString(text, l.Name+":")
	}
	return text
}

// namedItem is an item that is known by its name: the ID that it may have, and its text.
type namedItem struct{ id, name, text string }

// namedItems gives the items of the text that have a label of the name by. The heading, the list item or the line in bold that stands
// before the label gives the name.
func namedItems(text, by string) (out []namedItem) {
	starts := beginsNamed.FindAllStringIndex(text, -1)
	var at []int
	for from := 0; ; {
		i := labelAt(text[from:], by)
		if i < 0 {
			break
		}
		i += from
		from = i + len(by) + 1
		begin := -1
		for _, s := range starts {
			if s[0] <= i && !strings.HasPrefix(strings.ToLower(strings.TrimLeft(text[s[1]:], "* \t")), strings.ToLower(by)) {
				begin = s[0]
			}
		}
		if begin >= 0 && !slices.Contains(at, begin) {
			at = append(at, begin)
		}
	}
	for n, b := range at {
		end := len(text)
		if n+1 < len(at) {
			end = at[n+1]
		}
		it := namedItem{text: text[b:end]}
		first, _, _ := strings.Cut(it.text, "\n")
		if i := labelAt(first, by); i >= 0 {
			first = first[:i]
		}
		heading := strings.HasPrefix(strings.TrimSpace(first), "#")
		first = strings.Trim(strings.TrimLeft(strings.TrimSpace(first), "#-*+ \t"), "* \t")
		if m := idBefore.FindStringSubmatch(first); m != nil {
			it.id, first = m[1], first[len(m[0]):]
		}
		if !heading {
			if i := strings.IndexAny(first, ".:"); i >= 0 {
				first = first[:i]
			}
		}
		it.name = strings.Trim(first, "*:. \t")
		out = append(out, it)
	}
	return out
}

// namedHeading says which heading an item that is known by its name begins with.
func namedHeading(n *msg.HoldNamed) string {
	if n.Number == "" {
		return "a heading with its name"
	}
	return fmt.Sprintf(`a heading with its number and its name, such as "## %s 1: <name>"`, n.Number)
}

// Unnumbered gives the items of the outputs that have no number before their name, where the step asks for one: a hint, and no
// fault. Each says which heading it has.
func Unnumbered(holds []msg.Hold, f sio.Files) ([]string, error) {
	var out []string
	for _, h := range holds {
		if h.Named == nil || h.Named.Number == "" {
			continue
		}
		text, err := textOf(f, h.In)
		if err != nil {
			return nil, err
		}
		labels := h.Named.Labels
		for _, it := range namedItems(withLabels(text, labels), labels[0].Name) {
			if !strings.HasPrefix(it.id, h.Named.Number+" ") {
				out = append(out, fmt.Sprintf("%q of %s", strings.TrimSpace(it.id+" "+it.name), h.In))
			}
		}
	}
	return out, nil
}

// namedFaults gives what is missing of the items of the hold h that are known by their names.
func namedFaults(h msg.Hold, text string) (out []string) {
	labels := h.Named.Labels
	text = withLabels(text, labels)
	items := namedItems(text, labels[0].Name)
	if len(items) == 0 {
		return []string{fmt.Sprintf(`%s has none: write %s, and below it a line "%s: ..." and the others: %s`, h.In, namedHeading(h.Named), labels[0].Name, h.Named.Says)}
	}
	for _, it := range items {
		name := it.name
		if name == "" {
			name = it.id
		}
		if name == "" {
			out = append(out, fmt.Sprintf(`%s has one with no name before "%s:": %s`, h.In, labels[0].Name, h.Named.Says))
		}
		for _, l := range labels {
			switch value := label(it.text, l.Name, labels); {
			case l.Table && labelAt(it.text, l.Name) < 0 && slices.ContainsFunc(strings.Split(it.text, "\n"), func(s string) bool { return len(rowCells(s)) >= 2 }):
			case l.None && isNone(value):
			case labelAt(it.text, l.Name) < 0:
				out = append(out, fmt.Sprintf(`%q of %s has no "%s: ...": %s`, name, h.In, l.Name, l.Says))
			case l.Short && !tells(value), !l.Short && !says(value):
				out = append(out, fmt.Sprintf(`%q of %s: "%s:" says too little; write %s`, name, h.In, l.Name, l.Says))
			}
		}
	}
	return out
}

// untitled gives the items of the output that n names which the text does not name, by the name or by the ID that it has.
func untitled(h msg.Hold, n msg.HoldTitle, text string, f sio.Files) ([]string, error) {
	from, err := textOf(f, n.From)
	if err != nil {
		return nil, err
	}
	if n.Also != "" {
		also, err := textOf(f, n.Also)
		if err != nil {
			return nil, err
		}
		text += "\n" + also
	}
	in := " " + squeeze(text) + " "
	var lack []string
	for _, it := range namedItems(withLabels(fromRows(from, []msg.Named{{Name: n.By}}), []msg.Named{{Name: n.By}}), n.By) {
		if it.id != "" && namesID(text, it.id) || it.name != "" && strings.Contains(in, " "+squeeze(it.name)+" ") {
			continue
		}
		lack = append(lack, fmt.Sprintf("%q", strings.TrimSpace(it.name+" "+it.id)))
	}
	if len(lack) == 0 {
		return nil, nil
	}
	return []string{fmt.Sprintf("%s does not name %s of %s: each there needs its answer here", orIn(h.In, n.Also), strings.Join(lack, ", "), n.From)}, nil
}
