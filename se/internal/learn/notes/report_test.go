package notes

import (
	"reflect"
	"strings"
	"testing"

	"se/internal/msg"
)

// The notes of a worker in the report tests: the ids and sessions only, as notes/open holds them.
func workerNotes() []*msg.Note {
	return []*msg.Note{{ID: "n-3", Session: "w-12"}, {ID: "n-4", Session: "w-12"}, {ID: "n-5", Session: "w-12"}}
}

// fullReport gives the report of 3.2 with an entry for each of notes: a learning for the first, closed for the rest.
func fullReport(notes []*msg.Note) Report {
	r := Report{At: "3.2"}
	for i, n := range notes {
		e := Entry{Note: n.ID, Disposition: "dropped", Fields: map[string]string{"reason": "a duplicate of n-3"}}
		if i == 0 {
			e = Entry{Note: n.ID, Disposition: "learning", Fields: map[string]string{
				"wrong": "the rig needs a second sensor", "fix": "add the sensor to the rig card", "owner": "process",
				"place": "docs/rig.md", "state": "proposed"}}
		}
		r.Entries = append(r.Entries, e)
	}
	return r
}

// filled gives the file of r as the agent fills it, after the draft of SE.
func filled(r Report) string {
	s := string(draft(r.At, nil))
	for _, e := range r.Entries {
		s += "\n## " + e.Note + "\n\ndisposition: " + e.Disposition + "\n"
		for k, v := range e.Fields {
			s += k + ": " + v + "\n"
		}
	}
	return s
}

// L-T1, the card: every note accounted for. A report with two entries for three notes names the third.
func TestEveryNoteAccountedFor(t *testing.T) {
	notes := workerNotes()
	r := fullReport(notes)
	r.Entries = r.Entries[:2]
	fs := Check(r, notes, Dispositions())
	if len(fs) != 1 || !strings.Contains(fs[0], "n-5") {
		t.Fatalf("the findings %v; want one naming n-5", fs)
	}
	if fs := Check(fullReport(notes), notes, Dispositions()); len(fs) != 0 {
		t.Errorf("a full report gives %v; want none", fs)
	}
	r = fullReport(notes)
	r.Entries = append(r.Entries, Entry{Note: "n-9", Disposition: "applied", Fields: map[string]string{"reason": "done"}})
	if fs := Check(r, notes, Dispositions()); len(fs) != 1 || !strings.Contains(fs[0], "n-9") {
		t.Errorf("an entry for no note gives %v; want one naming n-9", fs)
	}
}

// L-T2, the card: learnings in the DEC-U29 format.
func TestLearningsInFormat(t *testing.T) {
	notes := workerNotes()[:1]
	r := fullReport(notes)
	r.Entries[0].Fields["owner"] = ""
	if fs := Check(r, notes, Dispositions()); len(fs) != 1 || !strings.Contains(fs[0], "owner") {
		t.Errorf("a learning with no owner gives %v; want one naming owner", fs)
	}
	r = fullReport(notes)
	r.Entries[0].Fields["state"] = "maybe"
	if fs := Check(r, notes, Dispositions()); len(fs) != 1 || !strings.Contains(fs[0], "state") {
		t.Errorf("a learning in state maybe gives %v; want one naming state", fs)
	}
	r = fullReport(notes)
	r.Entries[0] = Entry{Note: "n-3", Disposition: "forgotten", Fields: map[string]string{"reason": "x"}}
	if fs := Check(r, notes, Dispositions()); len(fs) != 1 || !strings.Contains(fs[0], "disposition") {
		t.Errorf("a closed note with disposition forgotten gives %v; want one naming disposition", fs)
	}
	// The file the agent fills reads back to the same report.
	full := fullReport(workerNotes())
	back, err := Parse(filled(full))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if fs := Check(back, workerNotes(), Dispositions()); len(fs) != 0 || back.At != "3.2" {
		t.Errorf("the parsed report gives %v, package %q; want none, 3.2", fs, back.At)
	}
}

// pointFields are the fields of an entry that is a right open point.
func pointFields() map[string]string {
	return map[string]string{"point": "Do the examples come first?", "problem": "Two orders are in use.", "needs": "decision",
		"why_not": "examples first or requirement first", "proposal": "examples first", "criticality": "medium"}
}

// T3 of PS2.12 (F61.g, F44.d, Q5): a note that stays open is an open point in the one shape. One with a fault is refused with
// the note, what is wrong and what to do; so is the old word for it.
func TestANoteThatStaysOpenIsAnOpenPoint(t *testing.T) {
	notes := []*msg.Note{{ID: "n-1", Session: "s-41"}}
	for what, c := range map[string]struct {
		disposition, key, value string
		says                    string // "" for a right entry
	}{
		"right":           {OpenPoint, "", "", ""},
		"with a place":    {OpenPoint, "goes_to", "chapter 6", ""},
		"no criticality":  {OpenPoint, "criticality", "", "has no criticality"},
		"a wrong level":   {OpenPoint, "criticality", "huge", `criticality "huge"`},
		"a wrong need":    {OpenPoint, "needs", "help", `needs "help"`},
		"to nowhere":      {OpenPoint, "goes_to", "later", `goes to "later"`},
		"a field of none": {OpenPoint, "state", "open", "the field state"},
		"the old word":    {"decision", "", "", `write "open point"`},
	} {
		fields := pointFields()
		if c.key != "" {
			fields[c.key] = c.value
		}
		r := Report{At: "5.2", Entries: []Entry{{Note: "n-1", Disposition: c.disposition, Fields: fields}}}
		fs := Check(r, notes, Dispositions())
		if c.says == "" {
			back, err := Parse(filled(r))
			if len(fs) != 0 || err != nil || len(back.Entries) != 1 || !reflect.DeepEqual(back.Entries, r.Entries) {
				t.Errorf("%s: %v %v %+v", what, fs, err, back)
			}
			continue
		}
		if len(fs) != 1 || !strings.Contains(fs[0], "n-1") || !strings.Contains(fs[0], c.says) {
			t.Errorf("%s: %+v; want one finding of n-1 that says %q", what, fs, c.says)
		}
	}
}

// The agent fills the draft with an editor of Windows: the report reads as the same one.
func TestReportWithWindowsLineEnds(t *testing.T) {
	file := filled(fullReport(workerNotes()))
	win := strings.ReplaceAll(file, "\n", "\r\n")
	was, err := Parse(file)
	if err != nil {
		t.Fatal(err)
	}
	if now, err := Parse(win); err != nil || !reflect.DeepEqual(now, was) {
		t.Errorf("the report is %+v, %v; want %+v", now, err, was)
	}
}

// C-T8: the dispositions are one table. A disposition not in it is refused; a row added is taken.
func TestDispositionsAreOneTable(t *testing.T) {
	notes := []*msg.Note{{ID: "n-1", Session: "s-41"}}
	r := Report{At: "3.2", Entries: []Entry{{Note: "n-1", Disposition: "escalated",
		Fields: map[string]string{"to": "the person"}}}}
	if fs := Check(r, notes, Dispositions()); len(fs) != 1 || !strings.Contains(fs[0], "escalated") {
		t.Errorf("an unknown disposition gives %v; want one naming it", fs)
	}
	table := append(Dispositions(), Disposition{Name: "escalated", Says: "the person decides", Needs: []string{"to"}})
	if fs := Check(r, notes, table); len(fs) != 0 {
		t.Errorf("with the row added: %v; want none", fs)
	}
	back, err := Parse(filled(r))
	if err != nil || back.Entries[0].Fields["to"] != "the person" {
		t.Errorf("a row's own field does not read back: %+v, %v", back, err)
	}
}
