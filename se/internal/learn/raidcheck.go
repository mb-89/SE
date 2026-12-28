package learn

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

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

// closedLine is a line of the closed entries: "- R46 closed 2026-12-09 by person: <why>".
var closedLine = regexp.MustCompile(`^- (\S+) closed (\d{4}-\d{2}-\d{2}) by (\S.*?):(?:\s+(.*))?$`)

// ruleLine is the line between the head of a table and its rows.
var ruleLine = regexp.MustCompile(`^\|(\s*:?-+:?\s*\|)+$`)

// RaidProblems gives what is wrong in the register b, by line: a row that its template does not allow, and what only the
// register can say. A file of another format gives none: the check of the format line names it.
func RaidProblems(b []byte) ([]Problem, error) {
	if _, _, err := readRaid(b); err != nil {
		return nil, nil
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
	type closing struct {
		id, why string
		line    int
	}
	var closings []closing
	unread := map[string]bool{} // the IDs of the rows with another number of cells
	inClosed, inTable := false, false
	for i, l := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		n, l := i+1, strings.TrimSpace(l)
		if strings.HasPrefix(l, "## ") {
			inClosed, inTable = l == closedHead, false
			continue
		}
		if inClosed {
			m := closedLine.FindStringSubmatch(l)
			switch {
			case l == "":
			case m == nil || !isDay(m[2]):
				add(n, "the line of a closed entry is not \"- <id> closed <YYYY-MM-DD> by <who>: <why>\", with a real day: "+short(l),
					"write it in that form, or take it out and run se raid close <id> --reason \"<why>\"")
			default:
				closings = append(closings, closing{m[1], strings.TrimSpace(m[4]), n})
			}
			continue
		}
		inTable = strings.Contains(l, "|") && (inTable || l[0] == '|')
		if !inTable { // text around the table
			continue
		}
		cells := cellsOf(l)
		if len(cells) > 0 && cells[0] == "id" || ruleLine.MatchString(l) {
			continue
		}
		if len(cells) == len(entry{})-1 { // a register from before the column check
			cells = append(cells, "")
		}
		if len(cells) != len(entry{}) {
			add(n, fmt.Sprintf("the row has %d cells and the register %d columns, so SE does not read it: %s", max(len(cells), strings.Count(l, "|")-1), len(entry{}), short(l)),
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
			add(c.line, "the entry "+c.id+" is closed, and the register has no row "+c.id, "correct the ID, or take the line out")
		}
		if c.why == "" {
			add(c.line, "the entry "+c.id+" is closed with no reason", "write the reason after the colon")
		}
		state[c.id] = "closed: " + cmp.Or(c.why, "?")
	}
	first := map[string]int{}
	for _, r := range rows {
		id, kind := r.entry[0], r.entry[1]
		name := "the entry " + cmp.Or(id, "with no ID")
		if prefix(kind) == "" {
			add(r.line, name+" has the type "+strconv.Quote(kind)+", which the register does not have", "use risk, assumption, issue or dependency")
			r.entry[0], r.entry[1] = "", "issue" // the type with no rule of its own: the other cells are read all the same
		} else if num, ok := strings.CutPrefix(id, prefix(kind)); !ok || !allDigits(num) {
			add(r.line, name+" is no "+prefix(kind)+" and a number, as the ID of a "+kind+" is", "give it the next free ID that starts with "+prefix(kind))
			r.entry[0] = ""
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
