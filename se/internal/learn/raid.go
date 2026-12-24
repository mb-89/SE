package learn

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/api"
	sio "se/internal/io"
	"se/internal/keep"
)

const (
	raidPath   = "docs/raid.md" // the RAID register (C09)
	raidFormat = "raid/1"       // C41
	raidFolder = "raid"         // the entries that are a file each, from the template se-std/item/raid
	// closedHead heads the list of closed entries below the table: "- R46 closed 2026-12-09 by person: <why>".
	closedHead = "## Closed"
	// highImpact: a risk of this impact or more needs a tripwire (C09 error 1) and is a high risk for a release.
	highImpact = 4
)

// entry is one row of the register: id, type, entry, probability, impact, tripwire, fallback, source, check (C09).
// A row of an older register has no check: it is read with an empty one.
type entry [9]string

// columns is the head row of the register.
func columns() entry {
	return entry{"id", "type", "entry", "probability", "impact", "tripwire", "fallback", "source", "check"}
}

func (e entry) impact() int { n, _ := strconv.Atoi(e[4]); return n }

// prefix gives the id prefix of a type of entry; "" for no such type.
func prefix(kind string) string {
	return map[string]string{"risk": "R", "assumption": "A", "issue": "I", "dependency": "D"}[kind]
}

// uncoded gives the lines with an empty one for each of a block of code: what stands there is quoted, and no entry. open is the line, from 1,
// of a block that never ends; 0: none.
func uncoded(lines []string) (out []string, open int) {
	out = slices.Clone(lines)
	var fence keep.Fence
	for i, l := range lines {
		if fence.In(l) {
			out[i] = ""
		}
	}
	return out, fence.Open()
}

// readRaid reads the register (raid/1): the format line of its front matter, the rows of its table and the ids in
// the list of closed entries. No register: no rows.
func readRaid(b []byte) ([]entry, map[string]bool, error) {
	if b == nil {
		return nil, nil, nil
	}
	lines := strings.Split(string(b), "\n")
	format := ""
	if strings.TrimSpace(strings.TrimPrefix(lines[0], keep.BOM)) == "---" {
		for _, l := range lines[1:] {
			if strings.TrimSpace(l) == "---" {
				break
			}
			if v, ok := strings.CutPrefix(l, "format:"); ok {
				format = strings.TrimSpace(v)
			}
		}
	}
	if err := api.Format(raidPath, format, raidFormat); err != nil {
		return nil, nil, err
	}
	read, open := uncoded(lines)
	if open > 0 { // it would hide each entry below it
		return nil, nil, fmt.Errorf("the block of code that begins at line %d has no end: %s", open, strings.TrimSpace(lines[open-1]))
	}
	var rows []entry
	closed, inClosed := map[string]bool{}, false
	for _, l := range read {
		if strings.HasPrefix(l, "## ") {
			inClosed = strings.TrimSpace(l) == closedHead
		}
		if f := strings.Fields(l); inClosed && len(f) > 2 && f[0] == "-" && f[2] == "closed" {
			closed[f[1]] = true
		}
		cells := cellsOf(l)
		if len(cells) == len(entry{})-1 {
			cells = append(cells, "")
		}
		if len(cells) != len(entry{}) || cells[0] == "id" || strings.HasPrefix(cells[0], "-") {
			continue
		}
		rows = append(rows, entry(cells))
	}
	return rows, closed, nil
}

// loadRaid reads the register from f, the rows of docs/raid.md and the files in raid/; neither: no rows.
func loadRaid(f sio.Files) ([]entry, map[string]bool, error) {
	filed, done, err := filedRaid(f)
	if err != nil {
		return nil, nil, err
	}
	b, err := f.Read(raidPath)
	if errors.Is(err, sio.ErrNotFound) {
		return filed, done, nil
	} else if err != nil {
		return nil, nil, err
	}
	rows, closed, err := readRaid(b)
	if err != nil {
		return nil, nil, err
	}
	maps.Copy(closed, done)
	return append(rows, filed...), closed, nil
}

// entryName is the name of a file that is an entry: R1, DEC14.
var entryName = regexp.MustCompile(`^[A-Z]+-?[0-9]+$`)

// filedRaid reads the entries that are a file each, raid/R1.md, and the ids of those that cannot come true any more. A
// file with another name, such as README.md, is none.
func filedRaid(f sio.Files) ([]entry, map[string]bool, error) {
	names, err := f.List(raidFolder)
	if errors.Is(err, sio.ErrNotFound) {
		return nil, nil, nil
	} else if err != nil {
		return nil, nil, err
	}
	var rows []entry
	closed := map[string]bool{}
	for _, name := range names {
		id, ok := strings.CutSuffix(name, ".md")
		if !ok {
			continue
		}
		p := raidFolder + "/" + name
		b, err := f.Read(p)
		if err != nil {
			return nil, nil, err
		}
		c, ok := keep.Cut(b)
		if !ok {
			if entryName.MatchString(id) { // it would count as no risk, and its number would be free
				return nil, nil, errors.New(p + " has no front matter; write its type and its state there, as the template se-std/item/raid has them")
			}
			continue
		}
		var v struct{ ID, Type, Probability, Impact, Tripwire, Fallback, From, Check, State string }
		if err := yaml.Unmarshal([]byte(c.Head), &v); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", p, err)
		}
		v.ID = cmp.Or(v.ID, id)
		text, _, _ := strings.Cut(strings.TrimSpace(keep.LF(c.Body)), "\n\n")
		rows = append(rows, entry{v.ID, v.Type, strings.Join(strings.Fields(text), " "), v.Probability, v.Impact, v.Tripwire,
			v.Fallback, v.From, v.Check})
		closed[v.ID] = v.State != "" && v.State != "open" && v.State != "accepted"
	}
	return rows, closed, nil
}

// cellsOf gives the cells of a Markdown table row, or none for another line. "\|" is a "|" in a cell.
func cellsOf(l string) []string {
	l = strings.TrimSpace(l)
	if len(l) < 2 || l[0] != '|' || l[len(l)-1] != '|' {
		return nil
	}
	var cells []string
	var cell strings.Builder
	for i := 1; i < len(l); i++ {
		switch {
		case l[i] == '\\' && i+1 < len(l) && l[i+1] == '|':
			cell.WriteByte('|')
			i++
		case l[i] == '|':
			cells = append(cells, strings.TrimSpace(cell.String()))
			cell.Reset()
		default:
			cell.WriteByte(l[i])
		}
	}
	return cells
}

// HighRisks gives the open high risks of the RAID register (C09) for the release report (E8): each risk with
// impact 4 or more that is not closed, as "R3 <entry> (P2 I4; tripwire: <sign>)". No register: none.
func HighRisks(f sio.Files) ([]string, error) {
	rows, closed, err := loadRaid(f)
	if err != nil {
		return nil, err
	}
	var high []string
	for _, r := range rows {
		if r[1] == "risk" && r.impact() >= highImpact && !closed[r[0]] {
			high = append(high, fmt.Sprintf("%s %s (P%s I%s; tripwire: %s)", r[0], r[2], r[3], r[4], r[5]))
		}
	}
	return high, nil
}

// cameTrue runs the check of each open entry of the register through sh (C09 use 1): exit 0 means the condition
// came true, "R1 <entry>" (F22). A check that cannot run is an error that names the entry.
func cameTrue(x sio.IO) ([]string, error) {
	rows, closed, err := loadRaid(x.Files)
	var out []string
	for _, r := range rows {
		if r[8] == "" || closed[r[0]] {
			continue
		}
		res, e := x.Programs.Run("sh", []string{"-c", r[8]}, "")
		if e != nil {
			err = errors.Join(err, fmt.Errorf("%s: %w", r[0], e))
		} else if res.Exit == 0 {
			out = append(out, r[0]+" "+r[2])
		}
	}
	return out, err
}
