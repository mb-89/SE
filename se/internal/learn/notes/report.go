package notes

// This file is the field report of a done worker (LN1.3, F54.c, DEC-10b). SE drafts one entry per open note of the
// worker; the worker agent fills each entry; Check refuses a report that misses a note or has an empty field. A
// report that passes is scrubbed by the private check (PC1), written through items/put, added to the package issue
// when a forge is there, and its notes are deleted from the note stores and from notes/open.

import (
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/keep"
	"se/internal/msg"
	"se/internal/private"
)

// The rule of a report finding, the heading of the report on the package issue, and the names the reports call.
const (
	RuleIncomplete = string(errid.LearnReportIncomplete)
	ReportHeading  = "## Field report"
	PutName        = "items/put"
	IssuesName     = "host/issues"
)

// OpenPoint is the disposition of a note that stays open: its entry is an open point in the one shape (msg.OpenPoint).
const OpenPoint = "open point"

// Backlogged is the disposition of a note that goes into the backlog: each gate shows it there.
const Backlogged = "backlogged"

// ForRetro is the disposition of a note that no gate settles: it stays open, and the next retro takes it.
const ForRetro = "retro"

// ByField is the line of an entry that says who gave the answer. SE alone writes it (Signed).
const ByField = "by"

var ofForm = regexp.MustCompile(`^form \S+: \S`)

// OfForm says whether the note names a gap in the form of a step: "form <name>: <what it lacks>". Such a note is ForRetro, and nobody
// is asked.
func OfForm(text string) bool { return ofForm.MatchString(text) }

// Disposition is one row of the dispositions table: its name, what it says, the fields an entry of it needs, those it may
// have, and the values its field state takes (none: it has no state).
type Disposition struct {
	Name     string
	Says     string
	Needs    []string
	Optional []string
	States   []string
}

// Dispositions gives the dispositions table (LN1.4, the person's change at bless: "keep the possible dispositions
// dynamic"). A row added or removed here changes no other code. Every note gets one; only one that is ForRetro stays open.
func Dispositions() []Disposition {
	return []Disposition{
		{Name: "learning", Says: "a learning (DEC-U29)", Needs: []string{"wrong", "fix", "owner", "place", "state"},
			States: []string{"done", "proposed"}},
		{Name: "applied", Says: "done already", Needs: []string{"reason"}},
		{Name: "dropped", Says: "not worth doing", Needs: []string{"reason"}},
		{Name: Backlogged, Says: "parked in the backlog: each gate shows it (DEC-U74)", Needs: []string{"reason"}},
		{Name: ForRetro, Says: "it stays open, and the next retro reads it", Optional: []string{"reason"}},
		{Name: OpenPoint, Says: "what this work cannot settle; needs is decision, mechanism, access or design, criticality is high, medium or low, " +
			"goes_to is an issue (#12), a later chapter (chapter 6), backlog or person", Needs: []string{"point", "problem", "needs", "why_not", "proposal", "criticality"},
			Optional: []string{"goes_to"}},
	}
}

// Entry is the entry of one note in the report: its disposition and the fields the disposition needs.
type Entry struct {
	Note        string
	Disposition string
	Fields      map[string]string
}

// point gives the entry as an open point.
func (e Entry) point(id string) msg.OpenPoint {
	f := func(k string) string { return strings.TrimSpace(e.Fields[k]) }
	return msg.OpenPoint{ID: id, Point: f("point"), Problem: f("problem"), Needs: f("needs"), WhyNot: f("why_not"), Proposal: f("proposal"),
		Criticality: f("criticality"), Disposition: f("goes_to")}
}

// Points gives the open points of the report, OP1, OP2 and so on in the order of its entries.
func (r Report) Points() []msg.OpenPoint {
	var out []msg.OpenPoint
	for _, e := range r.Entries {
		if e.Disposition == OpenPoint {
			out = append(out, e.point(fmt.Sprintf("OP%d", len(out)+1)))
		}
	}
	return out
}

// Report is the report of one package (Package, the field report) or of one gate or retro (At).
type Report struct {
	Package string
	At      string
	Entries []Entry
}

// Path gives the path of the report: docs/findings/field-report-<package>.md, or .se/retros/notes-<at>.md: what a
// retro or a gate says of the notes stays out of Git.
func (r Report) Path() string {
	if r.Package == "" {
		return ".se/retros/notes-" + r.At + ".md"
	}
	return "docs/findings/field-report-" + r.Package + ".md"
}

// notes gives the note ids of the entries of r, in their order.
func (r Report) notes() []string {
	ids := make([]string, 0, len(r.Entries))
	for _, e := range r.Entries {
		ids = append(ids, e.Note)
	}
	return ids
}

// name gives the package or the gate or retro of r, for the title.
func (r Report) name() string {
	if r.Package == "" {
		return r.At
	}
	return r.Package
}

// Draft gives the draft of the report of pkg: one empty entry per note, in note order. With no notes there is no
// report (DEC-10b): ok is false.
func Draft(pkg string, notes []*msg.Note) (r Report, ok bool) {
	if len(notes) == 0 {
		return Report{}, false
	}
	r = Report{Package: pkg}
	for _, n := range notes {
		r.Entries = append(r.Entries, Entry{Note: n.ID})
	}
	return r, true
}

// Check is CheckWith on the dispositions table.
func Check(r Report, notes []*msg.Note) []msg.Finding { return CheckWith(r, notes, Dispositions()) }

// CheckWith gives a finding of RuleIncomplete for each note with no entry, each entry for no note or a second entry
// for a note, and each entry whose disposition is not in table or whose fields do not meet its row. A report that
// passes gives none.
func CheckWith(r Report, notes []*msg.Note, table []Disposition) []msg.Finding {
	var fs []msg.Finding
	add := func(id, cause, remedy string) {
		fs = append(fs, msg.Finding{ID: id, Rule: RuleIncomplete, Severity: "error", Path: r.Path(), Cause: cause,
			Expectation: "every note has one entry with a disposition of the table (" + names(table) +
				") and the fields it needs",
			Remedy: remedy})
	}
	want := map[string]bool{}
	for _, n := range notes {
		want[n.ID] = true
	}
	seen := map[string]bool{}
	for _, e := range r.Entries {
		switch {
		case !want[e.Note]:
			add(e.Note, "the entry "+e.Note+" is for no open note", "remove the entry "+e.Note)
			continue
		case seen[e.Note]:
			add(e.Note, "the note "+e.Note+" has two entries", "keep one entry for "+e.Note)
			continue
		}
		seen[e.Note] = true
		for _, p := range e.problems(table) {
			add(e.Note, "the entry "+e.Note+" "+p, "fill the entry "+e.Note+" in "+r.Path())
		}
	}
	for _, n := range notes {
		if !seen[n.ID] {
			add(n.ID, "the note "+n.ID+" has no entry", "add an entry for "+n.ID+" to "+r.Path())
		}
	}
	return fs
}

// names gives the names of table, joined.
func names(table []Disposition) string {
	out := make([]string, 0, len(table))
	for _, d := range table {
		out = append(out, d.Name)
	}
	return strings.Join(out, ", ")
}

// problems gives what is wrong with e under table, as "has no owner".
func (e Entry) problems(table []Disposition) []string {
	i := slices.IndexFunc(table, func(d Disposition) bool { return d.Name == e.Disposition })
	if i < 0 && e.Disposition == "decision" { // the word for it until PS2.12
		return []string{`has the disposition "decision"; write "` + OpenPoint + `", with the fields it needs`}
	}
	if i < 0 {
		return []string{fmt.Sprintf("has the disposition %q, not one of %s", e.Disposition, names(table))}
	}
	d := table[i]
	var out []string
	for _, k := range d.Needs {
		if strings.TrimSpace(e.Fields[k]) == "" {
			out = append(out, "has no "+k)
		}
	}
	if v := e.Fields["state"]; len(d.States) > 0 && v != "" && !slices.Contains(d.States, v) {
		out = append(out, fmt.Sprintf("has the state %q, not one of %s", v, strings.Join(d.States, ", ")))
	}
	for _, k := range slices.Sorted(maps.Keys(e.Fields)) {
		if k != ByField && strings.TrimSpace(e.Fields[k]) != "" && !slices.Contains(d.Needs, k) && !slices.Contains(d.Optional, k) {
			out = append(out, fmt.Sprintf("has the field %s, which %s does not take", k, d.Name))
		}
	}
	if d.Name == OpenPoint && len(out) == 0 {
		out = e.point("OP1").Faults()
	}
	return out
}

// front is the front matter of the report file.
type front struct {
	Package string   `yaml:"package,omitempty"`
	At      string   `yaml:"at,omitempty"`
	Notes   []string `yaml:"notes"`
}

// Render gives the file of r: front matter {package or at, notes}, a line per disposition of the table, then one
// section per entry, headed by the note id, with the line "disposition:" and one "key: value" line per field. The
// agent fills the empty values of a draft. The open points stand at the end once more, as the table of the issues. The file never holds the text of a note.
func (r Report) Render() string {
	fm, _ := yaml.Marshal(front{Package: r.Package, At: r.At, Notes: r.notes()})
	var b strings.Builder
	b.WriteString("---\n" + string(fm) + "---\n\n# Notes report of " + r.name() + "\n\n")
	b.WriteString("Give each note one disposition and the fields it needs:\n\n")
	for _, d := range Dispositions() {
		b.WriteString("- " + d.Name + " (" + d.Says + "): " + cmp.Or(strings.Join(d.Needs, ", "), "no field"))
		if len(d.Optional) > 0 {
			b.WriteString("; it may have " + strings.Join(d.Optional, ", "))
		}
		if len(d.States) > 0 {
			b.WriteString("; state " + strings.Join(d.States, " or "))
		}
		b.WriteString("\n")
	}
	for _, e := range r.Entries {
		b.WriteString("\n## " + e.Note + "\n\ndisposition:")
		if e.Disposition != "" {
			b.WriteString(" " + e.Disposition)
		}
		b.WriteString("\n")
		for _, k := range fieldOrder(e) {
			b.WriteString(k + ": " + strings.TrimSpace(e.Fields[k]) + "\n")
		}
	}
	if ps := r.Points(); len(ps) > 0 {
		b.WriteString("\n## " + msg.PointsHeading + "\n\n" + msg.PointTable(ps))
	}
	return b.String()
}

// With gives the file of a report with an empty entry for each of the notes ids, before the table of the open points. All that
// stands in the file stays byte for byte; an empty file is the draft of r.
func (r Report) With(file []byte, ids []string) ([]byte, error) {
	if len(file) == 0 {
		for _, id := range ids {
			r.Entries = append(r.Entries, Entry{Note: id})
		}
		return []byte(r.Render()), nil
	}
	head, body, ok := strings.Cut(string(file), "\n---\n")
	var f front
	if !ok || yaml.Unmarshal([]byte(strings.TrimPrefix(head, "---\n")), &f) != nil {
		return nil, parseRefusal(0, "has no front matter")
	}
	lines := strings.Split(head, "\n")
	at := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, "notes:") })
	switch {
	case at < 0:
		at, lines = len(lines), append(lines, "notes:")
	case strings.TrimSpace(strings.TrimPrefix(lines[at], "notes:")) != "": // a list on one line, as [] or [n-1]
		lines[at] = "notes:"
		for i, id := range f.Notes {
			lines = slices.Insert(lines, at+1+i, "    - "+id)
		}
	}
	indent := "    "
	for at++; at < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[at]), "- "); at++ {
		indent, _, _ = strings.Cut(lines[at], "- ")
	}
	text := ""
	for i, id := range ids {
		lines = slices.Insert(lines, at+i, indent+"- "+id)
		text += "## " + id + "\n\ndisposition:\n\n"
	}
	rows := strings.SplitAfter(body, "\n")
	if i := slices.IndexFunc(rows, func(l string) bool { return strings.TrimSpace(l) == "## "+msg.PointsHeading }); i >= 0 {
		body = strings.Join(rows[:i], "") + text + strings.Join(rows[i:], "")
	} else {
		if body != "" && !strings.HasSuffix(body, "\n") {
			body += "\n"
		}
		body += "\n" + strings.TrimSuffix(text, "\n")
	}
	return []byte(strings.Join(lines, "\n") + "\n---\n" + body), nil
}

// Signed gives the file of a report with the line "by: <who>" in the entry of each of the notes ids, in place of any that stands there.
func Signed(file []byte, ids []string, who string) []byte {
	var out []string
	mine, points := false, false
	for _, l := range strings.Split(string(file), "\n") {
		if id, ok := strings.CutPrefix(l, "## "); ok {
			points = points || strings.TrimSpace(id) == msg.PointsHeading
			mine = !points && slices.Contains(ids, strings.TrimSpace(id))
		}
		k, _, _ := strings.Cut(l, ":")
		if mine && strings.TrimSpace(k) == ByField {
			continue
		}
		if out = append(out, l); mine && strings.TrimSpace(k) == "disposition" {
			out = append(out, ByField+": "+who)
		}
	}
	return []byte(strings.Join(out, "\n"))
}

// fieldOrder gives the fields of e: those its disposition needs, in the table's order, then the others, sorted.
func fieldOrder(e Entry) []string {
	var out []string
	for _, d := range Dispositions() {
		if d.Name == e.Disposition {
			for _, k := range slices.Concat(d.Needs, d.Optional) {
				if _, ok := e.Fields[k]; ok {
					out = append(out, k)
				}
			}
		}
	}
	for _, k := range slices.Sorted(maps.Keys(e.Fields)) {
		if !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	return out
}

// Parse reads a report file that Render wrote and the agent filled. A line under a note that is not "key: value"
// is refused.
func Parse(text string) (Report, error) {
	cut, ok := keep.Cut([]byte(text))
	if !ok {
		return Report{}, parseRefusal(0, "has no front matter")
	}
	var f front
	if err := yaml.Unmarshal([]byte(cut.Head), &f); err != nil {
		return Report{}, parseRefusal(0, "has a front matter that is not YAML")
	}
	r := Report{Package: f.Package, At: f.At}
	var cur *Entry
	for i, line := range strings.Split(keep.LF(cut.Body), "\n") {
		if strings.TrimSpace(line) == "## "+msg.PointsHeading { // SE makes this part from the entries
			break
		}
		if id, ok := strings.CutPrefix(line, "## "); ok {
			r.Entries = append(r.Entries, Entry{Note: strings.TrimSpace(id), Fields: map[string]string{}})
			cur = &r.Entries[len(r.Entries)-1]
			continue
		}
		if cur == nil || strings.TrimSpace(line) == "" {
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		k = strings.TrimSpace(k)
		if !ok || k == "" || strings.ContainsAny(k, " \t") {
			return Report{}, parseRefusal(i+1, "is not a line \"key: value\"")
		}
		if k == "disposition" {
			cur.Disposition = strings.TrimSpace(v)
			continue
		}
		cur.Fields[k] = strings.TrimSpace(v)
	}
	return r, nil
}

// parseRefusal refuses a report file. It names the line of the body, never its text.
func parseRefusal(line int, what string) error {
	where := "the notes report"
	if line > 0 {
		where = fmt.Sprintf("line %d of the notes report body", line)
	}
	return msg.Refuse(errid.NotesReportForm, where+" "+what, "the file as SE drafted it, with the values filled",
		"keep the headings of the draft; write one \"key: value\" line per field")
}

// Reporter files field reports on port. List is the private check (PC1); Learn, when set, loses the reported notes
// from notes/open.
type Reporter struct {
	Port  sio.HubPort
	List  *private.List
	Learn *Learn
}

// File checks r against the worker's notes. A report with findings is not written: File gives the findings. A
// report that passes is scrubbed and written through items/put, added to the issue issue (0: no forge), and every
// note is deleted. A session with no notes and no entries does nothing (DEC-10b).
func (rp Reporter) File(r Report, notes []*msg.Note, issue int) ([]msg.Finding, error) {
	if len(notes) == 0 && len(r.Entries) == 0 {
		return nil, nil
	}
	if fs := Check(r, notes); len(fs) > 0 {
		return fs, nil
	}
	body, err := rp.put(r)
	if err != nil {
		return nil, err
	}
	if issue > 0 {
		if err := rp.issue(issue, body); err != nil {
			return nil, err
		}
	}
	return nil, rp.close(r, notes)
}

// put scrubs the file of r with the private check (PC1) and writes it through items/put. It gives the clean body.
func (rp Reporter) put(r Report) (string, error) {
	body, _, err := rp.List.Check(private.KindFieldReport, r.Render())
	if err != nil {
		return "", err
	}
	fields := map[string]any{"notes": r.notes()}
	if r.Package != "" {
		fields["package"] = r.Package
	} else {
		fields["at"] = r.At
	}
	_, err = rp.Port.Call(PutName, &msg.Request{Kind: PutName, Actor: "worker", Args: map[string]any{
		"path": r.Path(), "template": "finding", "fields": fields, "body": body}})
	return body, err
}

// issue adds body to the package issue as its last section, in place of an earlier report. An issue that holds the
// same report is not written again.
func (rp Reporter) issue(number int, body string) error {
	a, err := rp.Port.Call(IssuesName, &msg.Request{Kind: IssuesName, Actor: "worker",
		Args: map[string]any{"op": "read", "number": number}})
	if err != nil {
		return err
	}
	it, ok := answerOf(a).(*msg.Item)
	if !ok {
		return msg.Refuse(errid.NotesReportIssue, fmt.Sprintf("host/issues answered the read of issue %d with no item", number),
			"host/issues answers a read with the issue", "check the forge door (VC3.1)")
	}
	old, _, _ := strings.Cut(it.Body, "\n\n"+ReportHeading+"\n")
	old = strings.TrimRight(old, "\n")
	next := old + "\n\n" + ReportHeading + "\n\n" + reportBody(body)
	if next == it.Body {
		return nil
	}
	_, err = rp.Port.Call(IssuesName, &msg.Request{Kind: IssuesName, Actor: "worker",
		Args: map[string]any{"op": "write", "number": number, "body": next, "hash": it.Hash}})
	return err
}

// reportBody gives the report for the issue: the file without its front matter and title, with each note heading
// one level down.
func reportBody(file string) string {
	f, _ := keep.Cut([]byte(file))
	_, body, _ := strings.Cut("\n"+keep.LF(f.Body), "\n# ")
	_, body, _ = strings.Cut(body, "\n")
	body = strings.ReplaceAll(strings.TrimSpace(body), "\n## ", "\n### ")
	return body + "\n"
}

// close deletes every reported note but those for the retro from the notes artifact and from notes/local, then from notes/open: no note
// is left (LN1.4). A session with no artifact tools does not stop the local delete.
func (rp Reporter) close(r Report, notes []*msg.Note) error {
	session := map[string]string{}
	for _, n := range notes {
		session[n.ID] = n.Session
	}
	var done []string
	for _, e := range r.Entries {
		if e.Disposition == ForRetro {
			continue
		}
		del := &msg.Note{Op: "delete", ID: e.Note, Session: session[e.Note]}
		if _, err := rp.Port.Call(ArtifactName, del); err != nil {
			if !msg.Is(err, errid.AgentArtifactNone) {
				return err
			}
		}
		if _, err := rp.Port.Call(LocalName, del); err != nil {
			return err
		}
		done = append(done, e.Note)
	}
	if rp.Learn != nil {
		return rp.Learn.Close(done...)
	}
	return nil
}

// Close removes the notes ids from notes/open and writes it.
func (l *Learn) Close(ids ...string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, id := range ids {
		delete(l.open, id)
	}
	return l.write()
}
