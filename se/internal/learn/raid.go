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
	"time"

	"go.yaml.in/yaml/v3"

	"se/internal/api"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/keep"
)

const (
	raidPath   = "docs/raid.md" // the RAID register (C09)
	raidFormat = "raid/1"       // C41
	raidFolder = "raid"         // the entries that are a file each, from the template se-std/item/raid
	raidUsage  = `se raid add <risk|assumption|issue|dependency> "<entry>" [--p 1-5 --i 1-5] [--tripwire "<sign>"] [--fallback "<plan>"] [--source "<where>"] [--check "<command>"]`
	closeUsage = `se raid close <id> --reason "<why>"`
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

// Raid is `se raid add <type> "<entry>" --p 3 --i 3 --tripwire "..."` (C09): it adds one row to docs/raid.md,
// with the next id of its type ("R46 added"), after the rows there and the files in raid/. A risk names its probability and impact (1 to 5); a risk with
// impact 4 or more needs a tripwire. The source is the caller's chat, else the person. Only in an SE project:
// outside one, foreign is the se new that makes the place one (state.NewRemedy); "" in an SE project.
func Raid(x sio.IO, args []string, foreign string, gate Gate) cli.Answer {
	if foreign != "" {
		return cli.Refuse(errid.StateForeign, "foreign project: SE keeps no RAID register here", foreign)
	}
	if len(args) > 0 && args[0] == "close" {
		return closeRaid(x, args[1:])
	}
	if len(args) == 0 || args[0] != "add" {
		return cli.Refuse(errid.CliUsage, "se raid knows add and close", raidUsage+"; "+closeUsage)
	}
	e, a := parseRaid(x, args[1:], gate)
	if a.Kind != cli.Done {
		return a
	}
	filed, _, err := filedRaid(x.Files)
	if err != nil {
		return cli.Fail(errid.StateWrite, "cannot give the entry a number ("+err.Error()+")", "check the files in "+raidFolder+"/, then se raid add again")
	}
	err = x.Files.Update(raidPath, owner, func(old []byte) ([]byte, error) {
		rows, _, err := readRaid(old)
		if err != nil {
			return nil, err
		}
		top := 0
		for _, r := range append(rows, filed...) { // a number that a file has is taken too
			if n, err := strconv.Atoi(strings.TrimPrefix(r[0], prefix(e[1]))); err == nil {
				top = max(top, n)
			}
		}
		e[0] = fmt.Sprintf("%s%d", prefix(e[1]), top+1)
		if old == nil {
			old = []byte("---\nformat: " + raidFormat + "\n---\n\n# RAID register\n\n" + columns().row() + "\n" +
				strings.Repeat("|---", len(e)) + "|\n")
		}
		return insertRow(old, e.row()), nil
	})
	if id, cause, remedy, ok := api.AsRefusal(err); ok {
		return cli.Refuse(id, cause, remedy)
	}
	if err != nil {
		return cli.Fail(errid.StateWrite, "cannot add to "+raidPath+" ("+err.Error()+")", "check "+raidPath+", then se raid add again")
	}
	return cli.Result(e[0] + " added")
}

// parseRaid reads the type, the entry and the options of `se raid add`, or answers the refusal.
func parseRaid(x sio.IO, args []string, gate Gate) (entry, cli.Answer) {
	var e entry
	refuse := func(cause string) (entry, cli.Answer) { return e, cli.Refuse(errid.LearnRaidEntry, cause, raidUsage) }
	if len(args) == 0 {
		return refuse("se raid add needs a type and an entry")
	}
	if prefix(args[0]) == "" {
		near := cli.Closest(args[0], []string{"assumption", "dependency", "issue", "risk"})
		return e, cli.Refuse(errid.LearnRaidEntry, "no RAID type "+args[0], "use "+strings.Join(near, " or "))
	}
	e[1] = args[0]
	var words []string
	for i := 1; i < len(args); i++ {
		name, value, eq := strings.Cut(args[i], "=")
		col := map[string]int{"--p": 3, "--i": 4, "--tripwire": 5, "--fallback": 6, "--source": 7, "--check": 8}[name]
		switch {
		case col > 0 && eq: // --p=3
		case col > 0 && i+1 < len(args):
			i++
			value = args[i]
		case col > 0:
			return refuse(name + " needs a value")
		case strings.HasPrefix(args[i], "-"):
			return refuse("unknown option " + name)
		default:
			words = append(words, args[i])
			continue
		}
		e[col] = strings.Join(strings.Fields(value), " ")
	}
	e[2] = strings.Join(strings.Fields(strings.Join(words, " ")), " ")
	if e[2] == "" {
		return refuse("the entry has no text")
	}
	wrong, err := gate(e.instance(""))
	if err != nil {
		return e, cli.Fail(errid.LearnRaidTemplate, "cannot read the template of a RAID entry ("+err.Error()+")", "RUNME setup repair")
	}
	if len(wrong) > 0 {
		return e, refusedRaid(e, wrong)
	}
	if e[7] == "" {
		e[7] = source(x)
	}
	return e, cli.Result("")
}

// source names the caller: its chat, or the session that started it, else the person.
func source(x sio.IO) string {
	if s := x.Harness.Starter(x.Env); s != "" {
		return "chat " + s
	}
	return x.Harness.Caller(x.Env).Said()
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

// insertRow puts the row after the last line of the table, so a list of closed entries below it stays below.
func insertRow(b []byte, row string) []byte {
	lines := strings.SplitAfter(string(b), "\n")
	at := len(lines)
	read, _ := uncoded(lines)
	for i := len(lines) - 1; i >= 0; i-- {
		if n := len(cellsOf(read[i])); n == len(entry{}) || n == len(entry{})-1 {
			at = i + 1
			break
		}
	}
	return insert(lines, at, row)
}

// insert puts the line l before lines[at] and changes nothing else: l has the line end of the file, and a file with none at
// its end keeps none.
func insert(lines []string, at int, l string) []byte {
	eol := keep.EOL(strings.Join(lines, ""))
	if at > 0 && !strings.HasSuffix(lines[at-1], "\n") { // behind the last line
		l = eol + strings.ReplaceAll(l, "\n", eol)
	} else {
		l = strings.ReplaceAll(l, "\n", eol) + eol
	}
	return []byte(strings.Join(lines[:at], "") + l + strings.Join(lines[at:], ""))
}

// insertClosed puts the line of a closed entry behind the last one of the list of closed entries, which is made at the end
// of the file when there is none.
func insertClosed(b []byte, l string) []byte {
	lines := strings.SplitAfter(string(b), "\n")
	read, _ := uncoded(lines)
	at := slices.IndexFunc(read, func(l string) bool { return strings.TrimSpace(l) == closedHead })
	if at < 0 {
		for at = len(lines); at > 0 && strings.TrimSpace(lines[at-1]) == ""; at-- {
		}
		return insert(lines, at, "\n"+closedHead+"\n\n"+l)
	}
	last := -1
	for i := at + 1; i < len(lines) && !strings.HasPrefix(read[i], "## "); i++ {
		if strings.HasPrefix(read[i], "- ") || last >= 0 && strings.HasPrefix(read[i], "  ") { // an entry, or its next line
			last = i
		}
	}
	if last < 0 {
		return insert(lines, at+1, "\n"+l)
	}
	return insert(lines, last+1, l)
}

// closeRaid is `se raid close <id> --reason "<why>"` (C09 error 2): the entry is closed, with the date, the caller
// and the reason in the list of closed entries below the table. A closed risk is no longer a high risk.
func closeRaid(x sio.IO, args []string) cli.Answer {
	if len(args) != 3 || args[1] != "--reason" || strings.TrimSpace(args[2]) == "" {
		return cli.Refuse(errid.CliUsage, "se raid close takes an id and a reason", closeUsage)
	}
	id, why := args[0], strings.Join(strings.Fields(args[2]), " ")
	if b, err := x.Files.Read(raidFolder + "/" + id + ".md"); err == nil && b != nil {
		return cli.Refuse(errid.LearnRaidUnknown, id+" is a file of its own, no row of "+raidPath,
			"write in "+raidFolder+"/"+id+".md: state: 'closed: "+strings.ReplaceAll(why, "'", "''")+"'")
	}
	var refusal cli.Answer
	err := x.Files.Update(raidPath, owner, func(old []byte) ([]byte, error) {
		rows, closed, err := readRaid(old)
		if err != nil {
			return nil, err
		}
		ids := make([]string, len(rows))
		for i, r := range rows {
			ids[i] = r[0]
		}
		switch {
		case !slices.Contains(ids, id) && len(ids) == 0:
			refusal = cli.Refuse(errid.LearnRaidUnknown, "no entry "+id+" in "+raidPath, "add it with se raid add")
			return nil, nil
		case !slices.Contains(ids, id):
			refusal = cli.Refuse(errid.LearnRaidUnknown, "no entry "+id+" in "+raidPath, "use "+strings.Join(cli.Closest(id, ids), " or "))
			return nil, nil
		case closed[id]:
			refusal = cli.Refuse(errid.LearnRaidClosed, id+" is closed already", "nothing to do")
			return nil, nil
		}
		return insertClosed(old, fmt.Sprintf("- %s closed %s by %s: %s", id, x.Clock.Now().UTC().Format(time.DateOnly), source(x), why)), nil
	})
	if id, cause, remedy, ok := api.AsRefusal(err); ok {
		return cli.Refuse(id, cause, remedy)
	}
	if err != nil {
		return cli.Fail(errid.StateWrite, "cannot close "+id+" in "+raidPath+" ("+err.Error()+")", "check "+raidPath+", then se raid close again")
	}
	if refusal.Kind == cli.Refusal {
		return refusal
	}
	return cli.Result(id + " closed")
}

// row is the entry as one Markdown table row; a "|" in a cell is escaped.
func (e entry) row() string {
	out := make([]string, len(e))
	for i, c := range e {
		out[i] = strings.ReplaceAll(c, "|", `\|`)
	}
	return "| " + strings.Join(out, " | ") + " |"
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
