package state

import (
	"slices"
	"strings"

	"se/internal/msg"
)

// tabled says whether the items with these labels can stand in a table: a row for each, and a column for each label.
func tabled(labels []msg.Named) bool {
	return len(labels) > 1 && !slices.ContainsFunc(labels, func(l msg.Named) bool { return l.Table })
}

// fromRows gives the text with each row of a table whose columns are the labels as an item with these labels, so that both forms are read as one.
// The first cell is the ID or the name of the item. Any other table stays.
func fromRows(text string, labels []msg.Named) string {
	out, _ := rowsIn(text, labels)
	return out
}

// itemText is the text of the output of h with its items in the one form that the rest reads (fromRows), and for each line there the line of the
// text that it is from, counted from 0.
func itemText(h msg.Hold, text string) (string, []int) {
	if h.Items != nil && tabled(h.Items.Labels) {
		return rowsIn(text, h.Items.Labels)
	}
	return rowsIn(text, nil)
}

// rowsIn is fromRows, with the line of the text that each line is from.
func rowsIn(text string, labels []msg.Named) (string, []int) {
	plain := func(s string) string {
		return strings.ToLower(strings.Join(strings.Fields(strings.ReplaceAll(s, "*", "")), " "))
	}
	lines := strings.Split(text, "\n")
	var out []string
	var from []int
	add := func(line int, l string) {
		out = append(out, l)
		for range strings.Count(l, "\n") + 1 {
			from = append(from, line)
		}
	}
	for i := 0; i < len(lines); i++ {
		head := rowCells(lines[i])
		if len(head) < 2 || i+1 == len(lines) || !tableRule.MatchString(lines[i+1]) {
			add(i, lines[i])
			continue
		}
		names, found := make([]string, len(head)), 0 // the label of each column
		for c := 1; c < len(head); c++ {
			for _, l := range labels {
				if strings.HasPrefix(plain(head[c])+" ", plain(l.Name)+" ") {
					names[c], found = l.Name, found+1
					break
				}
			}
		}
		if len(labels) == 0 || found < min(2, len(labels)) {
			add(i, lines[i])
			continue
		}
		for i += 2; i < len(lines); i++ {
			cells := rowCells(lines[i])
			if len(cells) < 2 {
				i--
				break
			}
			first, more, rest := strings.Trim(cells[0], "* "), "", ""
			isID := entryID.FindString(first) == first // then the next column that is no label has the name, or the text
			if isID {
				first += ":"
			}
			for c := 1; c < len(cells) && c < len(names); c++ {
				switch {
				case names[c] != "":
					rest += "\n  " + names[c] + ": " + cells[c]
				case isID:
					first, isID = first+" "+cells[c], false
				default:
					more += "\n  " + head[c] + ": " + cells[c]
				}
			}
			add(i, "- "+first+more+rest+"\n")
		}
	}
	return strings.Join(out, "\n"), from
}
