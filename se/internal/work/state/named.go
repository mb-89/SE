package state

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"se/internal/msg"

	sio "se/internal/io"
)

// beginsNamed finds the lines that can begin an item with a name: a heading, a list item, or a line in bold.
var beginsNamed = regexp.MustCompile(`(?m)^[ \t]*(#{1,6}[ \t]+|[-*+][ \t]+|\*\*)`)

// idBefore is an ID before the name of an item: "V1: ", "V1 ".
var idBefore = regexp.MustCompile(`^([A-Z]+[0-9]+)\b[\s:.*]*`)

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

// namedFaults gives what is missing of the items of the hold h that are known by their names.
func namedFaults(h msg.Hold, text string) (out []string) {
	labels := h.Named.Labels
	items := namedItems(text, labels[0].Name)
	if len(items) == 0 {
		return []string{fmt.Sprintf(`%s has none: write a heading with its name, and below it a line "%s: ..." and the others: %s`, h.In, labels[0].Name, h.Named.Says)}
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
	in := " " + squeeze(text) + " "
	var lack []string
	for _, it := range namedItems(from, n.By) {
		if it.id != "" && names(text, it.id) || it.name != "" && strings.Contains(in, " "+squeeze(it.name)+" ") {
			continue
		}
		lack = append(lack, fmt.Sprintf("%q", strings.TrimSpace(it.name+" "+it.id)))
	}
	if len(lack) == 0 {
		return nil, nil
	}
	return []string{fmt.Sprintf("%s does not name %s of %s: each there needs its answer here", h.In, strings.Join(lack, ", "), n.From)}, nil
}
