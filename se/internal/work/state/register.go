package state

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"se/internal/msg"

	sio "se/internal/io"
)

// registerPath is the RAID register.
const registerPath = "docs/raid.md"

// registerField is a column of the register that a step asks for, from 0, and the option of se raid change that writes it.
type registerField struct {
	column       int
	name, option string
}

func registerFields() []registerField {
	return []registerField{{3, "probability", "--p <1-5>"}, {4, "impact", "--i <1-5>"}, {7, "word on where it comes from", `--source "<where>"`}}
}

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
		ids := entriesIn(text, r.Prefix, rows)
		if len(ids) == 0 && !r.Optional && !(r.None && noEntry.MatchString(text)) {
			out = append(out, fmt.Sprintf("%s names no entry of %s: write the ID of %s, such as %s1; se raid add makes the entry", h.In, registerPath, r.Says, r.Prefix))
		}
		for _, id := range ids {
			out = append(out, entryFaults(h.In, id, rows)...)
			if row, ok := rows[id]; ok && r.High && high(row) && (row[5] == "" || row[6] == "") {
				out = append(out, fmt.Sprintf("%s in %s has the probability %s and the impact %s, and no tripwire or no fallback: se raid change %s --tripwire \"<sign>\" --fallback \"<plan>\"", id, registerPath, row[3], row[4], id))
			}
		}
	}
	return out, nil
}

// high says whether the entry has an impact of 4 or more, or a probability times impact of 9 or more.
func high(row []string) bool {
	p, _ := strconv.Atoi(row[3])
	i, _ := strconv.Atoi(row[4])
	return i >= 4 || p*i >= 9
}

// noEntry is a line that says that there is no such entry.
var noEntry = regexp.MustCompile(`(?im)^[\s>*-]*(?:[\pL ]+:\s*)?none\.?\s*$`)

// entriesIn gives the IDs of the prefix in the text, each once. "DEC11 to DEC16" also names each between that the register has: its
// numbers may have gaps.
func entriesIn(text, prefix string, rows map[string][]string) (ids []string) {
	add := func(id string) {
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	for _, m := range regexp.MustCompile(`\b(`+prefix+`)([0-9]+)\b(?:\s*(?:to|–|-)\s*([A-Z]*)([0-9]+)\b)?`).FindAllStringSubmatch(text, -1) {
		add(m[1] + m[2])
		if m[4] == "" {
			continue
		}
		if m[3] != "" && m[3] != m[1] {
			add(m[3] + m[4])
			continue
		}
		from, _ := strconv.Atoi(m[2])
		to, _ := strconv.Atoi(m[4])
		for n := from + 1; n < to && n < from+1000; n++ {
			if id := m[1] + strconv.Itoa(n); rows[id] != nil {
				add(id)
			}
		}
		add(m[1] + m[4])
	}
	return ids
}

// entryFaults gives what the register lacks of the entry id, which where names.
func entryFaults(where, id string, rows map[string][]string) (out []string) {
	row, ok := rows[id]
	if !ok {
		return []string{fmt.Sprintf("%s names %s, and %s has no such entry: add it with se raid add", where, id, registerPath)}
	}
	for _, c := range registerFields() {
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
			for _, r := range entriesIn(label(itemIn(holds, h, text, id), l.Name, h.Items.Labels), "[A-Z]+", rows) {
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
