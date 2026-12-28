package state

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"se/internal/msg"

	sio "se/internal/io"
)

// registerPath is the RAID register.
const registerPath = "docs/raid.md"

// The columns of an entry in the register that a step asks for, from 0, and the option of se raid change that writes each.
var registerFields = []struct {
	column       int
	name, option string
}{{3, "probability", "--p <1-5>"}, {4, "impact", "--i <1-5>"}, {7, "word on where it comes from", `--source "<where>"`}}

// madeBy is what se raid add writes as the source when nobody names one: it says who wrote the entry, not where it comes from.
var madeBy = regexp.MustCompile(`^(person|agent|chat\b.*)?$`)

// registerFaults gives what is missing of the entries of the register that the text of an output names.
func registerFaults(h msg.Hold, text string, f sio.Files) ([]string, error) {
	b, err := f.Read(registerPath)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return nil, err
	}
	rows := map[string][]string{}
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		if cells := rowCells(l); len(cells) > 7 {
			rows[cells[0]] = cells
		}
	}
	var out []string
	for _, r := range h.Register {
		var ids []string
		for _, m := range regexp.MustCompile(`\b`+r.Prefix+`[0-9]+\b`).FindAllString(text, -1) {
			if !slices.Contains(ids, m) {
				ids = append(ids, m)
			}
		}
		if len(ids) == 0 {
			out = append(out, fmt.Sprintf("%s names no entry of %s: write the ID of %s, such as %s1; se raid add makes the entry", h.In, registerPath, r.Says, r.Prefix))
		}
		for _, id := range ids {
			row, ok := rows[id]
			if !ok {
				out = append(out, fmt.Sprintf("%s names %s, and %s has no such entry: add it with se raid add", h.In, id, registerPath))
				continue
			}
			for _, c := range registerFields {
				if row[c.column] == "" || c.column == 7 && madeBy.MatchString(row[c.column]) {
					out = append(out, fmt.Sprintf("%s in %s has no %s: se raid change %s %s", id, registerPath, c.name, id, c.option))
				}
			}
		}
	}
	return out, nil
}

// rowCells gives the cells of a row of a Markdown table; "\\|" is a "|" in a cell.
func rowCells(l string) []string {
	l = strings.TrimSpace(l)
	if len(l) < 2 || l[0] != '|' || l[len(l)-1] != '|' {
		return nil
	}
	cells := strings.Split(strings.ReplaceAll(l[1:len(l)-1], `\|`, "\x00"), "|")
	for i, c := range cells {
		cells[i] = strings.TrimSpace(strings.ReplaceAll(c, "\x00", "|"))
	}
	return cells
}
