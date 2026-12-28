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
	plain := func(s string) string {
		return strings.ToLower(strings.Join(strings.Fields(strings.ReplaceAll(s, "*", "")), " "))
	}
	lines := strings.Split(text, "\n")
	var out []string
	for i := 0; i < len(lines); i++ {
		head := rowCells(lines[i])
		if len(head) < 2 || i+1 == len(lines) || !tableRule.MatchString(lines[i+1]) {
			out = append(out, lines[i])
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
		if found < min(2, len(labels)) {
			out = append(out, lines[i])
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
			out = append(out, "- "+first+more+rest, "")
		}
	}
	return strings.Join(out, "\n")
}
