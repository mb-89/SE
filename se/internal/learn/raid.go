package learn

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"se/internal/api"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/keep"
	"se/internal/sedoc"
)

const (
	raidPath    = "docs/raid.md" // the RAID register (C09)
	raidFormat  = "raid/1"       // C41
	raidUsage   = `se raid add <risk|assumption|issue|dependency|decision|debt> "<entry>" [--p 1-5 --i 1-5] [--tripwire "<sign>"] [--fallback "<plan>"] [--source "<where>"] [--check "<command>"]`
	changeUsage = `se raid change <id> ["<entry>"] [--p 1-5] [--i 1-5] [--tripwire "<sign>"] [--fallback "<plan>"] [--source "<where>"] [--check "<command>"]`
	closeUsage  = `se raid close <id> --reason "<why>"; an entry that lives on in another one: --reason "merged into <id>" or --reason "superseded by <id>"`
	acceptUsage = `se raid accept <id> --reason "<why>"`
	// acceptedHead heads the list of the accepted entries, which stay in force: "- R2 accepted 2026-12-09 by person: <why>".
	acceptedHead = "## Accepted"
	// closedHead heads the list of closed entries below the table: "- R46 closed 2026-12-09 by person: <why>".
	closedHead = "## Closed"
	// highImpact: a risk of this impact or more is a high risk for a release.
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

// kinds gives the types of an entry.
func kinds() []string {
	return []string{"risk", "assumption", "issue", "dependency", "decision", "debt"}
}

// prefix gives the id prefix of a type of entry; "" for no such type.
func prefix(kind string) string {
	return map[string]string{"risk": "R", "assumption": "A", "issue": "I", "dependency": "DEP", "decision": "DEC", "debt": "D"}[kind]
}

// numberOf gives the number of the id for an entry of the kind. A dependency of an older register has the letter D.
func numberOf(id, kind string) (int, bool) {
	num, ok := strings.CutPrefix(id, prefix(kind))
	if !ok && kind == "dependency" {
		num, ok = strings.CutPrefix(id, "D")
	}
	n, err := strconv.Atoi(num)
	return n, ok && allDigits(num) && err == nil
}

// repays says whether the text of a debt names its repayment.
func repays(text string) bool {
	_, how, ok := strings.Cut(strings.ToLower(text), "repayment:")
	return ok && strings.TrimSpace(how) != ""
}

// livesOn is the reason of an entry that goes on in another one.
var livesOn = regexp.MustCompile(`^(merged into|superseded by) ([A-Z]+[0-9]+)\b`)

// scales say what a probability and an impact mean. Each register carries them.
const scales = `Probability, per type: a risk, how likely it happens; an assumption, how likely it is wrong; an issue, it is happening (5); a dependency, how likely it fails us; a decision, how likely it was wrong; a debt, how likely it is not repaid. 1 below 10%, 2 below 30%, 3 below 50%, 4 below 80%, 5 above.

Impact, how bad that would be: 1 negligible, 2 hours of rework, 3 days, 4 weeks or a missed goal, 5 the project fails.`

// Raid is `se raid add <type> "<entry>" --p 3 --i 3 --tripwire "..."` (C09): it adds one row to docs/raid.md,
// with the next id of its type ("R46 added"). A risk names its probability and impact (1 to 5). The source is the caller's chat, else the person. Only in an SE project:
// outside one, foreign is the se new that makes the place one (state.NewRemedy); "" in an SE project.
func Raid(x sio.IO, args []string, foreign string) cli.Answer {
	if foreign != "" {
		return cli.Refuse(errid.StateForeign, "foreign project: SE keeps no RAID register here", foreign)
	}
	if len(args) > 0 && args[0] == "close" {
		return endRaid(x, args[1:], "closed", closedHead, closeUsage)
	}
	if len(args) > 0 && args[0] == "accept" {
		return endRaid(x, args[1:], "accepted", acceptedHead, acceptUsage)
	}
	if len(args) > 0 && args[0] == "change" {
		return changeRaid(x, args[1:])
	}
	if len(args) == 0 || args[0] != "add" {
		return cli.Refuse(errid.CliUsage, "se raid knows add, change, accept and close", raidUsage+"; "+changeUsage+"; "+acceptUsage+"; "+closeUsage)
	}
	e, a := parseRaid(x, args[1:])
	if a.Kind != cli.Done {
		return a
	}
	names, err := raidFiles(x.Files)
	if err != nil {
		return cli.Refuse(errid.LearnRaidEntry, err.Error(), "keep one of the two, then se raid again")
	}
	if len(names) > 0 {
		return addFile(x, names, e)
	}
	err = x.Files.Update(raidPath, owner, func(old []byte) ([]byte, error) {
		rows, _, err := readRaid(old)
		if err != nil {
			return nil, err
		}
		top := 0
		for _, r := range rows {
			if n, err := strconv.Atoi(strings.TrimPrefix(r[0], prefix(e[1]))); err == nil { // also of another type: an ID is never used again
				top = max(top, n)
			}
		}
		e[0] = fmt.Sprintf("%s%d", prefix(e[1]), top+1)
		if old == nil {
			old = []byte("---\nformat: " + raidFormat + "\n---\n\n# RAID register\n\n" + scales + "\n\n" + columns().row() + "\n" +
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
func parseRaid(x sio.IO, args []string) (entry, cli.Answer) {
	var e entry
	refuse := func(cause string) (entry, cli.Answer) { return e, cli.Refuse(errid.LearnRaidEntry, cause, raidUsage) }
	if len(args) == 0 {
		return refuse("se raid add needs a type and an entry")
	}
	if prefix(args[0]) == "" {
		near := cli.Closest(args[0], kinds())
		return e, cli.Refuse(errid.LearnRaidEntry, "no RAID type "+args[0], "use "+strings.Join(near, " or "))
	}
	e[1] = args[0]
	if cause := options(&e, args[1:]); cause != "" {
		return refuse(cause)
	}
	if e[2] == "" {
		return refuse("the entry has no text")
	}
	form, err := raidForm()
	if err != nil {
		return e, cli.Fail(errid.DocTemplate, "cannot read the template of a RAID entry ("+err.Error()+")", "RUNME setup repair")
	}
	if wrong := form.Check(e.instance(""), sedoc.Complete); len(wrong) > 0 {
		return e, refusedRaid(e, wrong)
	}
	if e[1] == "debt" && !repays(e[2]) {
		return refuse("a debt names its repayment when it is taken: write \"Repayment: <how and when>\" into its text")
	}
	if e[7] == "" {
		e[7] = source(x)
	}
	return e, cli.Result("")
}

// optionColumn gives the column of an option of the command, 0 for another word.
func optionColumn(name string) int {
	return map[string]int{"--p": 3, "--i": 4, "--tripwire": 5, "--fallback": 6, "--source": 7, "--check": 8}[name]
}

// options puts the text and the options of the command into the entry e, and gives why they cannot be read, or "". What the
// command does not name stays as it is.
func options(e *entry, args []string) (cause string) {
	var words []string
	for i := 0; i < len(args); i++ {
		name, value, eq := strings.Cut(args[i], "=")
		col := optionColumn(name)
		switch {
		case col > 0 && eq: // --p=3
		case col > 0 && i+1 < len(args):
			i++
			if value = args[i]; optionColumn(value) > 0 {
				return name + " needs a value"
			}
		case col > 0:
			return name + " needs a value"
		case strings.HasPrefix(args[i], "-"):
			return "unknown option " + name
		default:
			words = append(words, args[i])
			continue
		}
		e[col] = strings.Join(strings.Fields(value), " ")
	}
	if len(words) > 0 {
		e[2] = strings.Join(strings.Fields(strings.Join(words, " ")), " ")
	}
	return ""
}

// changeRaid is `se raid change <id> ...`: the row of the entry gets the new values, and what the command does not name stays.
func changeRaid(x sio.IO, args []string) cli.Answer {
	if len(args) < 2 {
		return cli.Refuse(errid.CliUsage, "se raid change takes an id and what changes", changeUsage)
	}
	id := args[0]
	form, err := raidForm()
	if err != nil {
		return cli.Fail(errid.DocTemplate, "cannot read the template of a RAID entry ("+err.Error()+")", "RUNME setup repair")
	}
	names, err := raidFiles(x.Files)
	if err != nil {
		return cli.Refuse(errid.LearnRaidEntry, err.Error(), "keep one of the two, then se raid again")
	}
	if len(names) > 0 {
		return updateFile(x, names, id, "change", id+" changed", func(e entry, _ string) (entry, string, *cli.Answer) {
			now, no := changed(e, args[1:], form)
			return now, "", no
		})
	}
	var refusal cli.Answer
	err = x.Files.Update(raidPath, owner, func(old []byte) ([]byte, error) {
		refusal = cli.Answer{}
		e, no, err := openEntry(old, id)
		if err != nil || no != nil {
			if no != nil {
				refusal = *no
			}
			return nil, err
		}
		now, no := changed(*e, args[1:], form)
		if no != nil {
			refusal = *no
			return nil, nil
		}
		return replaceRow(old, id, now.row()), nil
	})
	if id, cause, remedy, ok := api.AsRefusal(err); ok {
		return cli.Refuse(id, cause, remedy)
	}
	if err != nil {
		return cli.Fail(errid.StateWrite, "cannot change "+id+" in "+raidPath+" ("+err.Error()+")", "check "+raidPath+", then se raid change again")
	}
	if refusal.Kind == cli.Refusal {
		return refusal
	}
	return cli.Result(id + " changed")
}

// openEntry gives the entry id of the register old, or the refusal: no such entry, or one that is closed.
func openEntry(old []byte, id string) (e *entry, no *cli.Answer, err error) {
	rows, closed, err := readRaid(old)
	if err != nil {
		return nil, nil, err
	}
	e, no = open(rows, closed, id, raidPath)
	return e, no, nil
}

// open gives the entry id of the rows, or the refusal: no such entry in the register at place, or one that is closed.
func open(rows []entry, closed map[string]bool, id, place string) (*entry, *cli.Answer) {
	refuse := func(x errid.ID, cause, remedy string) (*entry, *cli.Answer) {
		a := cli.Refuse(x, cause, remedy)
		return nil, &a
	}
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r[0]
	}
	at := slices.Index(ids, id)
	switch {
	case at < 0 && len(ids) == 0:
		return refuse(errid.LearnRaidUnknown, "no entry "+id+" in "+place, "add it with se raid add")
	case at < 0:
		return refuse(errid.LearnRaidUnknown, "no entry "+id+" in "+place, "use "+strings.Join(cli.Closest(id, ids), " or "))
	case closed[id]:
		return refuse(errid.LearnRaidClosed, id+" is closed already", "nothing to do")
	}
	return &rows[at], nil
}

// replaceRow puts the row in the place of the one of the entry id. Every other byte stays.
func replaceRow(b []byte, id, row string) []byte {
	lines := strings.SplitAfter(string(b), "\n")
	read, _ := uncoded(lines)
	for i, l := range read {
		if e, ok := rowOf(l); ok && e[0] == id {
			end := lines[i][len(strings.TrimRight(lines[i], "\r\n")):]
			lines[i] = row + end
			break
		}
	}
	return []byte(strings.Join(lines, ""))
}

// source names the caller: its chat, or the session that started it, else the person.
func source(x sio.IO) string {
	if s := x.Harness.Starter(x.Env); s != "" {
		return "chat " + s
	}
	return x.Caller().Said()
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

// insertBelow puts the line of an entry behind the last one of the list below head, which is made at the end of the file when
// there is none.
func insertBelow(b []byte, head, l string) []byte {
	lines := strings.SplitAfter(string(b), "\n")
	read, _ := uncoded(lines)
	at := slices.IndexFunc(read, func(l string) bool { return strings.TrimSpace(l) == head })
	if at < 0 {
		for at = len(lines); at > 0 && strings.TrimSpace(lines[at-1]) == ""; at-- {
		}
		return insert(lines, at, "\n"+head+"\n\n"+l)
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

// endRaid is `se raid close` and `se raid accept <id> --reason "<why>"` (C09 error 2): the line with the date, the caller and the
// reason goes into the list below head. A closed risk is no longer a high risk; an accepted one still is. "merged into R1" and
// "superseded by DEC4" as the reason of a closed entry are its state.
func endRaid(x sio.IO, args []string, state, head, usage string) cli.Answer {
	if len(args) != 3 || args[1] != "--reason" || strings.TrimSpace(args[2]) == "" {
		return cli.Refuse(errid.CliUsage, "se raid "+map[bool]string{true: "close", false: "accept"}[state == "closed"]+" takes an id and a reason", usage)
	}
	id, why := args[0], strings.Join(strings.Fields(args[2]), " ")
	names, err := raidFiles(x.Files)
	if err != nil {
		return cli.Refuse(errid.LearnRaidEntry, err.Error(), "keep one of the two, then se raid again")
	}
	if len(names) > 0 {
		return endFile(x, names, id, state, why)
	}
	var refusal cli.Answer
	err = x.Files.Update(raidPath, owner, func(old []byte) ([]byte, error) {
		if _, no, err := openEntry(old, id); err != nil || no != nil {
			if no != nil {
				refusal = *no
			}
			return nil, err
		}
		if m := livesOn.FindStringSubmatch(why); m != nil && state == "closed" {
			if _, no, err := openEntry(old, m[2]); err != nil || no != nil || m[2] == id {
				refusal = cli.Refuse(errid.LearnRaidUnknown, id+" cannot be "+m[1]+" "+m[2]+": the register has no other open entry "+m[2], "name an entry that is open")
				return nil, err
			}
		}
		if read, _ := uncoded(strings.Split(string(old), "\n")); state == "accepted" && slices.ContainsFunc(read, func(l string) bool { return strings.HasPrefix(l, "- "+id+" accepted ") }) {
			refusal = cli.Refuse(errid.LearnRaidClosed, id+" is accepted already", "nothing to do")
			return nil, nil
		}
		return insertBelow(old, head, fmt.Sprintf("- %s %s %s by %s: %s", id, state, x.Clock.Now().UTC().Format(time.DateOnly), source(x), why)), nil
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
	return cli.Result(id + " " + state)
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
			inClosed = isClosedHead(l)
		}
		if f := strings.Fields(l); inClosed && len(f) > 2 && f[0] == "-" && f[2] == "closed" {
			closed[f[1]] = true
		}
		if e, ok := rowOf(l); ok {
			rows = append(rows, e)
		}
	}
	return rows, closed, nil
}

// rowOf gives the entry that the line l holds; false for the head of the table, a row of another table and any other line.
func rowOf(l string) (entry, bool) {
	cells := cellsOf(l)
	if len(cells) == len(entry{})-1 {
		cells = append(cells, "")
	}
	if len(cells) != len(entry{}) || cells[0] == "id" || strings.HasPrefix(cells[0], "-") {
		return entry{}, false
	}
	return entry(cells), true
}

// isClosedHead says whether the line l heads the list of the closed entries.
func isClosedHead(l string) bool {
	return strings.HasPrefix(l, "## ") && strings.TrimSpace(l) == closedHead
}

// loadRaid reads the register from f; no register: no rows.
func loadRaid(f sio.Files) ([]entry, map[string]bool, error) {
	if names, err := raidFiles(f); err != nil || len(names) > 0 {
		if err != nil {
			return nil, nil, err
		}
		return loadFiles(f, names)
	}
	b, err := f.Read(raidPath)
	if errors.Is(err, sio.ErrNotFound) {
		return nil, nil, nil
	} else if err != nil {
		return nil, nil, err
	}
	return readRaid(b)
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
			high = append(high, fmt.Sprintf("%s %s (P%s I%s; tripwire: %s)", r[0], r[2], r[3], r[4], cmp.Or(r[5], "none")))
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
