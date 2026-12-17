package notes

// This file is the field report of a done worker (LN1.3, F54.c, DEC-10b). SE drafts one entry per open note of the
// worker; the worker agent fills each entry; Check refuses a report that misses a note or has an empty field. A
// report that passes is scrubbed by the private check (PC1), written through items/put, added to the package issue
// when a forge is there, and its notes are deleted from the note stores and from notes/open.

import (
	"fmt"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/private"
)

// The entry kinds, the rule of a report finding, and the heading of the report on the package issue.
const (
	KindLearning   = "learning" // a learning in the DEC-U29 format
	KindClosed     = "closed"   // a note closed with a disposition and a reason
	RuleIncomplete = "learn.report-incomplete"
	ReportHeading  = "## Field report"
	PutName        = "items/put"
	IssuesName     = "host/issues"
)

// States gives the states of a learning (DEC-U29).
func States() []string { return []string{"done", "proposed"} }

// Dispositions gives the dispositions of a closed note (#Note.disposition). A note in "open point" stays open for the
// collectors (LN1.4).
func Dispositions() []string { return []string{"applied", "dropped", "backlogged", OpenPoint} }

// OpenPoint is the disposition of a note that stays open after the report.
const OpenPoint = "open point"

// Entry is the entry of one note in the field report. A learning fills Wrong, Fix, Owner, Place and State; a closed
// note fills Disposition and Reason.
type Entry struct {
	Note        string
	Kind        string
	Wrong       string
	Fix         string
	Owner       string
	Place       string
	State       string
	Disposition string
	Reason      string
}

// Report is the field report of one package.
type Report struct {
	Package string
	Entries []Entry
}

// Path gives the path of the report: docs/findings/field-report-<package>.md.
func (r Report) Path() string { return "docs/findings/field-report-" + r.Package + ".md" }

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

// Check gives a finding of RuleIncomplete for each note with no entry, each entry for no note or a second entry for
// a note, and each entry with an empty or wrong field. A report that passes gives none.
func Check(r Report, notes []*msg.Note) []msg.Finding {
	var fs []msg.Finding
	add := func(id, cause, remedy string) {
		fs = append(fs, msg.Finding{ID: id, Rule: RuleIncomplete, Severity: "error", Path: r.Path(), Cause: cause,
			Expectation: "every note of the worker has one entry: a learning (wrong, fix, owner, place, state) or " +
				"a closed note (disposition, reason)",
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
			add(e.Note, "the entry "+e.Note+" is for no note of the worker", "remove the entry "+e.Note)
			continue
		case seen[e.Note]:
			add(e.Note, "the note "+e.Note+" has two entries", "keep one entry for "+e.Note)
			continue
		}
		seen[e.Note] = true
		for _, p := range e.problems() {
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

// problems gives what is wrong with e, as "has no owner".
func (e Entry) problems() []string {
	var out []string
	empty := func(name, v string) {
		if strings.TrimSpace(v) == "" {
			out = append(out, "has no "+name)
		}
	}
	switch e.Kind {
	case KindLearning:
		empty("wrong", e.Wrong)
		empty("fix", e.Fix)
		empty("owner", e.Owner)
		empty("place", e.Place)
		if !slices.Contains(States(), e.State) {
			out = append(out, fmt.Sprintf("has the state %q, not one of %s", e.State, strings.Join(States(), ", ")))
		}
	case KindClosed:
		if !slices.Contains(Dispositions(), e.Disposition) {
			out = append(out, fmt.Sprintf("has the disposition %q, not one of %s", e.Disposition,
				strings.Join(Dispositions(), ", ")))
		}
		empty("reason", e.Reason)
	default:
		out = append(out, fmt.Sprintf("has the kind %q, not %s or %s", e.Kind, KindLearning, KindClosed))
	}
	return out
}

// keys gives the fields of an entry in the file, in order.
func keys() []string {
	return []string{"kind", "wrong", "fix", "owner", "place", "state", "disposition", "reason"}
}

func (e *Entry) field(k string) *string {
	return map[string]*string{"kind": &e.Kind, "wrong": &e.Wrong, "fix": &e.Fix, "owner": &e.Owner,
		"place": &e.Place, "state": &e.State, "disposition": &e.Disposition, "reason": &e.Reason}[k]
}

// front is the front matter of the report file.
type front struct {
	Package string   `yaml:"package"`
	Notes   []string `yaml:"notes"`
}

// Render gives the file of r: front matter {package, notes}, then one section per entry, headed by the note id,
// with one "key: value" line per field. The agent fills the empty values of a draft.
func (r Report) Render() string {
	ids := make([]string, 0, len(r.Entries))
	for _, e := range r.Entries {
		ids = append(ids, e.Note)
	}
	fm, _ := yaml.Marshal(front{Package: r.Package, Notes: ids})
	var b strings.Builder
	b.WriteString("---\n" + string(fm) + "---\n\n# Field report of " + r.Package + "\n")
	b.WriteString("\nEach note is a learning (kind, wrong, fix, owner, place, state: done or proposed) or closed " +
		"(kind, disposition: " + strings.Join(Dispositions(), ", ") + "; reason).\n")
	for _, e := range r.Entries {
		b.WriteString("\n## " + e.Note + "\n\n")
		for _, k := range keys() {
			v := strings.TrimSpace(*e.field(k))
			if v == "" {
				b.WriteString(k + ":\n")
				continue
			}
			b.WriteString(k + ": " + v + "\n")
		}
	}
	return b.String()
}

// Parse reads a report file that Render wrote and the agent filled. A line that is no known field is refused.
func Parse(text string) (Report, error) {
	rest, ok := strings.CutPrefix(text, "---\n")
	fm, body, ok2 := strings.Cut(rest, "\n---\n")
	if !ok || !ok2 {
		return Report{}, parseRefusal(0, "has no front matter")
	}
	var f front
	if err := yaml.Unmarshal([]byte(fm), &f); err != nil {
		return Report{}, parseRefusal(0, "has a front matter that is not YAML")
	}
	r := Report{Package: f.Package}
	var cur *Entry
	for i, line := range strings.Split(body, "\n") {
		if id, ok := strings.CutPrefix(line, "## "); ok {
			r.Entries = append(r.Entries, Entry{Note: strings.TrimSpace(id)})
			cur = &r.Entries[len(r.Entries)-1]
			continue
		}
		if cur == nil || strings.TrimSpace(line) == "" {
			continue
		}
		k, v, _ := strings.Cut(line, ":")
		p := cur.field(strings.TrimSpace(k))
		if p == nil {
			return Report{}, parseRefusal(i+1, "has a line that is no field of an entry")
		}
		*p = strings.TrimSpace(v)
	}
	return r, nil
}

// parseRefusal refuses a report file. It names the line of the body, never its text.
func parseRefusal(line int, what string) error {
	where := "the field report"
	if line > 0 {
		where = fmt.Sprintf("line %d of the field report body", line)
	}
	return &msg.Refusal{Cause: where + " " + what, Expectation: "the file as SE drafted it, with the values filled",
		Remedy: "keep the headings and the field names of the draft; write each value after its colon"}
}

// Reporter files field reports on port. List is the private check (PC1); Learn, when set, loses the reported notes
// from notes/open.
type Reporter struct {
	Port  sio.HubPort
	List  *private.List
	Learn *Learn
}

// File checks r against the worker's notes. A report with findings is not written: File gives the findings. A
// report that passes is scrubbed and written through items/put, added to the issue issue (0: no forge), and each
// note that is not an open point is deleted. A session with no notes and no entries does nothing (DEC-10b).
func (rp Reporter) File(r Report, notes []*msg.Note, issue int) ([]msg.Finding, error) {
	if len(notes) == 0 && len(r.Entries) == 0 {
		return nil, nil
	}
	if fs := Check(r, notes); len(fs) > 0 {
		return fs, nil
	}
	body, _, err := rp.List.Check(private.KindFieldReport, r.Render())
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(r.Entries))
	for _, e := range r.Entries {
		ids = append(ids, e.Note)
	}
	if _, err := rp.Port.Call(PutName, &msg.Request{Kind: PutName, Actor: "worker", Args: map[string]any{
		"path": r.Path(), "template": "finding", "fields": map[string]any{"package": r.Package, "notes": ids},
		"body": body}}); err != nil {
		return nil, err
	}
	if issue > 0 {
		if err := rp.issue(issue, body); err != nil {
			return nil, err
		}
	}
	return nil, rp.close(r, notes)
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
		return &msg.Refusal{Cause: fmt.Sprintf("host/issues answered the read of issue %d with no item", number),
			Expectation: "host/issues answers a read with the issue", Remedy: "check the forge door (VC3.1)"}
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
	_, body, _ := strings.Cut(strings.TrimPrefix(file, "---\n"), "\n---\n")
	_, body, _ = strings.Cut(body, "\n# ")
	_, body, _ = strings.Cut(body, "\n")
	body = strings.ReplaceAll(strings.TrimSpace(body), "\n## ", "\n### ")
	return body + "\n"
}

// close deletes each reported note that is no open point from the notes artifact and from notes/local, then from
// notes/open. A session with no artifact tools does not stop the local delete.
func (rp Reporter) close(r Report, notes []*msg.Note) error {
	session := map[string]string{}
	for _, n := range notes {
		session[n.ID] = n.Session
	}
	var done []string
	for _, e := range r.Entries {
		if e.Kind == KindClosed && e.Disposition == OpenPoint {
			continue
		}
		del := &msg.Note{Op: "delete", ID: e.Note, Session: session[e.Note]}
		if _, err := rp.Port.Call(ArtifactName, del); err != nil {
			if rf, ok := err.(*msg.Refusal); !ok || rf.Cause != noArtifacts {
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
