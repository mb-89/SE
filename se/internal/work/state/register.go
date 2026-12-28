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
	rows, err := registerRows(f)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, r := range h.Register {
		var ids []string
		for _, m := range regexp.MustCompile(`\b`+r.Prefix+`[0-9]+\b`).FindAllString(text, -1) {
			if !slices.Contains(ids, m) {
				ids = append(ids, m)
			}
		}
		if len(ids) == 0 && !r.Optional {
			out = append(out, fmt.Sprintf("%s names no entry of %s: write the ID of %s, such as %s1; se raid add makes the entry", h.In, registerPath, r.Says, r.Prefix))
		}
		for _, id := range ids {
			out = append(out, entryFaults(h.In, id, rows)...)
		}
	}
	return out, nil
}

// entryFaults gives what the register lacks of the entry id, which where names.
func entryFaults(where, id string, rows map[string][]string) (out []string) {
	row, ok := rows[id]
	if !ok {
		return []string{fmt.Sprintf("%s names %s, and %s has no such entry: add it with se raid add", where, id, registerPath)}
	}
	for _, c := range registerFields {
		if row[c.column] == "" || c.column == 7 && madeBy.MatchString(row[c.column]) {
			out = append(out, fmt.Sprintf("%s in %s has no %s: se raid change %s %s", id, registerPath, c.name, id, c.option))
		}
	}
	return out
}

// registerRows gives the entries of the register by their IDs, each as its cells; no register: none.
func registerRows(f sio.Files) (map[string][]string, error) {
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
	return rows, nil
}

// entryID is an ID in a text, such as A1 or DEP2.
var entryID = regexp.MustCompile(`\b[A-Z]+[0-9]+\b`)

// unregistered gives each ID in a label of an item that the register must have, and has not.
func unregistered(holds []msg.Hold, h msg.Hold, text string, f sio.Files) (out []string, err error) {
	if !slices.ContainsFunc(h.Items.Labels, func(l msg.Named) bool { return l.Register }) {
		return nil, nil
	}
	rows, err := registerRows(f)
	if err != nil {
		return nil, err
	}
	for _, id := range idsIn(holds, h, text) {
		for _, l := range h.Items.Labels {
			if !l.Register {
				continue
			}
			for _, r := range entryID.FindAllString(label(itemIn(holds, h, text, id), l.Name, h.Items.Labels), -1) {
				out = append(out, entryFaults(fmt.Sprintf(`%s of %s: "%s:"`, id, h.In, l.Name), r, rows)...)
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
