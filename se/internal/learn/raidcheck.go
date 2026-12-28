package learn

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"se/internal/api"
	"se/internal/cli"
	"se/internal/errid"
	"se/internal/sedoc"
	"se/std"
)

// This file holds an entry of the RAID register to its template, se-std/item/raid (PS2.8): for se raid add, and for the check
// of a register that somebody edited by hand (RaidProblems).

// RaidPath is the file of the register.
const RaidPath = raidPath

// Problem is one wrong thing in a stored file: the line, what is wrong and what to do.
type Problem struct {
	Line          int
	Cause, Remedy string
}

// raidForm gives the template of an entry.
func raidForm() (*sedoc.Template, error) { return sedoc.Load(std.FS, "item/raid") }

// fields gives for each column of the register the field of the template that it holds.
func fields() entry {
	return entry{"id", "type", "body", "probability", "impact", "tripwire", "fallback", "from", "check"}
}

// instance gives the entry as an instance of its template, with the state; "" for an open one. An empty cell is no field, but
// for the text and the type, which each entry has. A cell with a number is one.
func (e entry) instance(state string) map[string]any {
	inst := map[string]any{"type": e[1], "body": map[string]any{"lead": e[2]}} // a cell has no headings, also with a # in it
	for i, f := range fields() {
		if _, there := inst[f]; there || e[i] == "" {
			continue
		}
		inst[f] = e[i]
		if n, err := strconv.Atoi(e[i]); err == nil && (f == "probability" || f == "impact") {
			inst[f] = n
		}
	}
	if state != "" {
		inst["state"] = state
	}
	return inst
}

// refusedRaid gives the refusal of se raid add for the errors of the gate, in the words of the command.
func refusedRaid(e entry, errs []sedoc.Error) cli.Answer {
	at := func(missing bool, paths ...string) bool {
		return slices.ContainsFunc(errs, func(x sedoc.Error) bool {
			return (x.Rule == sedoc.RuleMissing) == missing && slices.Contains(paths, x.Path)
		})
	}
	for _, c := range []int{3, 4} {
		if at(false, "/"+fields()[c]) {
			return cli.Refuse(errid.LearnRaidEntry, columns()[c]+" "+e[c]+" is not 1 to 5", raidUsage)
		}
	}
	switch {
	case at(true, "/probability", "/impact"):
		return cli.Refuse(errid.LearnRaidEntry, "a risk needs its probability and impact (--p, --i)", raidUsage)
	case at(true, "/tripwire"):
		return cli.Refuse(errid.LearnRaidEntry, fmt.Sprintf("a risk with impact %d or more needs a tripwire", highImpact),
			`add --tripwire "<the sign that it comes true>"`)
	}
	return cli.Refuse(errid.LearnRaidEntry, "the entry has a wrong field: "+errs[0].Path+" is "+errs[0].Observed, raidUsage)
}

// closes is the start of a line that closes an entry, wherever it stands.
var closes = regexp.MustCompile(`^\s*[-*]\s+(\S+) closed\b`)

// closedLine is a line of the closed entries: "- R46 closed 2026-12-09 by person: <why>".
var closedLine = regexp.MustCompile(`^- (\S+) (?:closed|accepted) (\d{4}-\d{2}-\d{2}) by (\S.*?):(?:\s+(.*))?$`)

// ruleLine is the line between the head of a table and its rows.
var ruleLine = regexp.MustCompile(`^\|(\s*:?-+:?\s*\|)+$`)

// closing is a line of the closed or of the accepted entries.
type closing struct {
	id, why   string
	line, end int  // its first and its last line
	accepted  bool // it stays in force
}

func (c closing) word() string {
	if c.accepted {
		return "accepted"
	}
	return "closed"
}

// RaidProblems gives what is wrong in the register b, by line: a row that its template does not allow, and what only the
// register can say. A file whose format SE does not read gives one problem, for none of its entries counts.
func RaidProblems(b []byte) ([]Problem, error) {
	if _, _, err := readRaid(b); err != nil {
		_, cause, remedy, _ := api.AsRefusal(err)
		return []Problem{{1, "SE reads no entry of the register: " + cmp.Or(cause, err.Error()), cmp.Or(remedy, "write the front matter with the line format: "+raidFormat)}}, nil
	}
	form, err := raidForm()
	if err != nil {
		return nil, err
	}
	var out []Problem
	add := func(line int, cause, remedy string) { out = append(out, Problem{line, cause, remedy}) }
	type row struct {
		entry
		line int
	}
	var rows []row
	var closings []closing
	unread := map[string]bool{} // the IDs of the rows with another number of cells
	inAccepted := false
	inClosed, inTable, other := false, false, false // other: a table that is not the register
	width := 0                                      // the columns of the head of the register; 0: no head yet
	lines := strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
	for i, raw := range lines {
		n, l := i+1, strings.TrimSpace(raw)
		if strings.HasPrefix(raw, "## ") {
			inClosed, inTable = isClosedHead(raw), false
			if inAccepted = strings.TrimSpace(raw) == acceptedHead; inAccepted {
				inClosed = true
			}
			continue
		}
		if inClosed {
			m := closedLine.FindStringSubmatch(l)
			switch last := len(closings) - 1; {
			case l == "":
			case m == nil && last >= 0 && closings[last].end == n-1 && strings.HasPrefix(raw, "  "): // the reason goes on
				closings[last].why, closings[last].end = strings.TrimSpace(closings[last].why+" "+l), n
			case m == nil || !isDay(m[2]) || strings.HasPrefix(l, "- "+m[1]+" accepted") != inAccepted:
				word, act := "closed", "close"
				if inAccepted {
					word, act = "accepted", "accept"
				}
				add(n, "the line of "+map[bool]string{true: "an accepted", false: "a closed"}[inAccepted]+" entry is not \"- <id> "+word+" <YYYY-MM-DD> by <who>: <why>\", with a real day: "+short(l),
					"write it in that form, or take it out and run se raid "+act+" <id> --reason \"<why>\"")
			default:
				closings = append(closings, closing{m[1], strings.TrimSpace(m[4]), n, n, inAccepted})
			}
			continue
		}
		if m := closes.FindStringSubmatch(raw); m != nil {
			add(n, "the line closes the entry "+m[1]+" and does not stand below the line "+closedHead+", so SE takes the entry as open", "put it below the line "+closedHead)
			continue
		}
		cells, first := cellsOf(l), !inTable
		inTable = strings.Contains(l, "|") && (inTable || l[0] == '|') || strings.Count(l, "|") >= len(entry{})-2
		if !inTable { // text around the table
			continue
		}
		if first { // a small table of another kind, with its own head
			other = len(cells) > 0 && len(cells) < len(entry{})-1 && cells[0] != "id" && i+1 < len(lines) && ruleLine.MatchString(strings.TrimSpace(lines[i+1]))
		}
		if ruleLine.MatchString(l) || other && len(cells) < len(entry{})-1 {
			continue
		}
		if len(cells) > 0 && cells[0] == "id" && width == 0 {
			width = len(cells)
			if head := sliceOf(columns()); !slices.Equal(cells, head) && !slices.Equal(cells, head[:len(head)-1]) {
				add(n, "the head of the register has other columns, and SE reads the cells in the order "+strings.Join(head, ", ")+": "+short(l), "put the columns in that order, with their cells")
			}
			continue
		}
		if len(cells) == len(entry{})-1 && width != len(entry{}) { // a register from before the column check
			cells = append(cells, "")
		}
		if l[0] != '|' || l[len(l)-1] != '|' || strings.HasSuffix(l, `\|`) {
			add(n, "the row has no | at its start or at its end, so SE does not read it: "+short(l), "write a | before its first cell and behind its last one")
			id, _, _ := strings.Cut(strings.TrimPrefix(l, "|"), "|")
			unread[strings.TrimSpace(id)] = true
			continue
		}
		if len(cells) != len(entry{}) {
			add(n, fmt.Sprintf("the row has %d cells and the register %d columns, so SE does not read it: %s", len(cells), len(entry{}), short(l)),
				"give it a cell for each of "+strings.Join(sliceOf(columns()), ", ")+`, and write a | in a cell as \|`)
			id, _, _ := strings.Cut(strings.TrimPrefix(l, "|"), "|")
			unread[strings.TrimSpace(id)] = true
			continue
		}
		rows = append(rows, row{entry(cells), n})
	}
	state := map[string]string{}
	for _, c := range closings {
		if !unread[c.id] && !slices.ContainsFunc(rows, func(r row) bool { return r.entry[0] == c.id }) {
			add(c.line, "the entry "+c.id+" is "+c.word()+", and the register has no row "+c.id, "correct the ID, or take the line out")
		}
		if c.why == "" {
			add(c.line, "the entry "+c.id+" is "+c.word()+" with no reason", "write the reason after the colon")
		}
		switch m := livesOn.FindStringSubmatch(c.why); {
		case c.accepted && state[c.id] != "": // it was closed later
		case c.accepted:
			state[c.id] = "accepted"
		case m != nil:
			if !slices.ContainsFunc(rows, func(r row) bool { return r.entry[0] == m[2] }) {
				add(c.line, "the entry "+c.id+" is "+m[1]+" "+m[2]+", and the register has no row "+m[2], "correct the ID")
			}
			state[c.id] = m[1] + " " + m[2]
		default:
			state[c.id] = "closed: " + cmp.Or(c.why, "?")
		}
	}
	first := map[string]int{}
	for _, r := range rows {
		id, kind := r.entry[0], r.entry[1]
		name := "the entry " + cmp.Or(id, "with no ID")
		if prefix(kind) == "" {
			add(r.line, name+" has the type "+strconv.Quote(kind)+", which the register does not have", "use "+strings.Join(kinds, ", "))
			r.entry[0], r.entry[1] = "", "issue" // the type with no rule of its own: the other cells are read all the same
		} else if _, ok := numberOf(id, kind); !ok {
			add(r.line, name+" is no "+prefix(kind)+" and a number, as the ID of a "+kind+" is", "give it the next free ID that starts with "+prefix(kind))
			r.entry[0] = ""
		}
		if kind == "debt" && r.entry[2] != "" && !repays(r.entry[2]) {
			add(r.line, name+" is a debt and does not name its repayment", "write \"Repayment: <how and when>\" into the column entry")
		}
		if at := first[id]; id != "" && at > 0 {
			add(r.line, fmt.Sprintf("the ID %s stands on line %d too", id, at), "give one of the two the next free ID")
		} else {
			first[id] = r.line
		}
		for _, e := range form.Check(r.instance(state[id]), sedoc.Complete) {
			column, _, _ := strings.Cut(strings.TrimPrefix(e.Path, "/"), "/")
			if i := slices.Index(sliceOf(fields()), column); i >= 0 {
				column = columns()[i]
			}
			cause, remedy := name+": the column "+column+" is "+e.Observed, "the template allows "+e.Allowed
			switch {
			case column == "entry":
				cause, remedy = name+" has no text", "write what it is into the column entry"
			case e.Rule == sedoc.RuleMissing && column == "tripwire":
				cause, remedy = fmt.Sprintf("%s is a risk with impact %d or more and has no tripwire", name, highImpact), "write the sign that it comes true into the column tripwire"
			case e.Rule == sedoc.RuleMissing:
				cause, remedy = name+" is a risk with no "+column, "write a whole number from 1 to 5 into the column "+column
			case column == "probability" || column == "impact":
				remedy = "write a whole number from 1 to 5 into the column " + column
			}
			add(r.line, cause, remedy)
		}
	}
	slices.SortStableFunc(out, func(a, b Problem) int { return a.Line - b.Line })
	return out, nil
}

func sliceOf(e entry) []string { return e[:] }

func allDigits(s string) bool {
	return s != "" && strings.Trim(s, "0123456789") == ""
}

func isDay(s string) bool { _, err := time.Parse(time.DateOnly, s); return err == nil }

// short gives the line as a finding shows it.
func short(l string) string {
	if r := []rune(l); len(r) > 80 {
		return string(r[:79]) + "…"
	}
	return l
}
