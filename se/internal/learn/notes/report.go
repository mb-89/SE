package notes

// This file is the report of the notes that the preparation of a gate settles (F54.c, F61.g, DEC-10b). SE drafts one entry for
// each open note (With); the agent fills it; Check refuses a report that misses a note or has an empty field. What the gate does
// with a report that passes stands in se/internal/app/gateprep.go.

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/errid"
	"se/internal/keep"
	"se/internal/msg"
)

// OpenPoint is the disposition of a note that stays open: its entry is an open point in the one shape (msg.OpenPoint).
const OpenPoint = "open point"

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
// dynamic"). A row added or removed here changes no other code. Every note gets one; no note stays open.
func Dispositions() []Disposition {
	return []Disposition{
		{Name: "learning", Says: "a learning (DEC-U29)", Needs: []string{"wrong", "fix", "owner", "place", "state"},
			States: []string{"done", "proposed"}},
		{Name: "applied", Says: "done already", Needs: []string{"reason"}},
		{Name: "dropped", Says: "not worth doing", Needs: []string{"reason"}},
		{Name: "backlogged", Says: "parked in backlog.md (DEC-U74)", Needs: []string{"reason"}},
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

// Report is the report of the gate preparation At.
type Report struct {
	At      string
	Entries []Entry
}

// Check says what is missing, each as a sentence that names the note: a note with no entry, an entry for no note or a second one
// for a note, and an entry whose disposition is not in table (Dispositions) or whose fields do not meet its row.
func Check(r Report, notes []*msg.Note, table []Disposition) []string {
	var out []string
	want, seen := map[string]bool{}, map[string]bool{}
	for _, n := range notes {
		want[n.ID] = true
	}
	for _, e := range r.Entries {
		switch {
		case !want[e.Note]:
			out = append(out, "the entry "+e.Note+" is for no open note")
			continue
		case seen[e.Note]:
			out = append(out, "the note "+e.Note+" has two entries")
			continue
		}
		seen[e.Note] = true
		for _, p := range e.problems(table) {
			out = append(out, "the entry "+e.Note+" "+p)
		}
	}
	for _, n := range notes {
		if !seen[n.ID] {
			out = append(out, "the note "+n.ID+" has no entry")
		}
	}
	return out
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
		if strings.TrimSpace(e.Fields[k]) != "" && !slices.Contains(d.Needs, k) && !slices.Contains(d.Optional, k) {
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
	At    string   `yaml:"at,omitempty"`
	Notes []string `yaml:"notes"`
}

// draft gives the file of a report at the gate preparation at, with an empty entry for each note: front matter {at, notes}, a line
// per disposition of the table, then one section per note, headed by its id, with the line "disposition:" for the agent to fill and
// room for one "key: value" line per field. The file never holds the text of a note.
func draft(at string, ids []string) []byte {
	fm, _ := yaml.Marshal(front{At: at, Notes: ids})
	b := fmt.Appendf(nil, "---\n%s---\n\n# Notes report of %s\n\nGive each note one disposition and the fields it needs:\n\n", fm, at)
	for _, d := range Dispositions() {
		b = fmt.Appendf(b, "- %s (%s): %s", d.Name, d.Says, strings.Join(d.Needs, ", "))
		if len(d.Optional) > 0 {
			b = append(b, "; it may have "+strings.Join(d.Optional, ", ")...)
		}
		if len(d.States) > 0 {
			b = append(b, "; state "+strings.Join(d.States, " or ")...)
		}
		b = append(b, '\n')
	}
	for _, id := range ids {
		b = append(b, "\n## "+id+"\n\ndisposition:\n"...)
	}
	return b
}

// With gives the file of a report with an empty entry for each of the notes ids, before the table of the open points. All that
// stands in the file stays byte for byte; an empty file is the draft of r.
func (r Report) With(file []byte, ids []string) ([]byte, error) {
	if len(file) == 0 {
		return draft(r.At, ids), nil
	}
	f, _ := keep.Cut(file)
	var head yaml.Node
	if err := yaml.Unmarshal([]byte(f.Head), &head); err != nil || len(head.Content) != 1 || head.Content[0].Kind != yaml.MappingNode {
		return nil, parseRefusal(0, "has a front matter that is no map")
	}
	m := head.Content[0]
	i := 0
	for ; i < len(m.Content) && m.Content[i].Value != "notes"; i += 2 {
	}
	if i == len(m.Content) {
		m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "notes"}, nil)
	}
	list := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
	if n := m.Content[i+1]; n != nil && n.Kind == yaml.SequenceNode {
		list = n
	}
	text := ""
	for _, id := range ids {
		list.Content = append(list.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: id})
		text += "## " + id + "\n\ndisposition:\n\n"
	}
	m.Content[i+1] = list
	h, err := keep.YAML([]byte(f.Head), &head)
	if err != nil {
		return nil, err
	}
	f.Head = string(h)
	lines, eol := strings.SplitAfter(f.Body, "\n"), keep.EOL(f.Open)
	text = keep.Like(f.Open, text)
	if at := slices.IndexFunc(lines, func(l string) bool { return strings.TrimSpace(l) == "## "+msg.PointsHeading }); at >= 0 {
		f.Body = strings.Join(lines[:at], "") + text + strings.Join(lines[at:], "")
	} else {
		if f.Body != "" && !strings.HasSuffix(f.Body, "\n") {
			f.Body += eol
		}
		f.Body += eol + strings.TrimSuffix(text, eol)
	}
	return f.Bytes(), nil
}

// Parse reads a report file that SE drafted and the agent filled. A line under a note that is not "key: value"
// is refused.
func Parse(text string) (Report, error) {
	c, ok := keep.Cut([]byte(text))
	if !ok {
		return Report{}, parseRefusal(0, "has no front matter")
	}
	var f front
	if err := yaml.Unmarshal([]byte(c.Head), &f); err != nil {
		return Report{}, parseRefusal(0, "has a front matter that is not YAML")
	}
	r := Report{At: f.At}
	var cur *Entry
	for i, line := range strings.Split(keep.LF(c.Body), "\n") {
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
