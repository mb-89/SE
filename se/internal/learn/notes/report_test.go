package notes

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/private"
	"se/internal/testkit/hubkit"
)

// The notes of a worker in the report tests: the ids and sessions only, as notes/open holds them.
func workerNotes() []*msg.Note {
	return []*msg.Note{{ID: "n-3", Session: "w-12"}, {ID: "n-4", Session: "w-12"}, {ID: "n-5", Session: "w-12"}}
}

// fullReport gives the report of WP-12 with an entry for each of notes: a learning for the first, closed for the rest.
func fullReport(notes []*msg.Note) Report {
	r := Report{Package: "WP-12"}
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

// rules gives the rules of the findings, with the note each names, as "rule n-x".
func rules(fs []msg.Finding) []string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Rule+" "+f.ID)
	}
	return out
}

// L-T1, the card: every note accounted for. A report with two entries for three notes names the third.
func TestEveryNoteAccountedFor(t *testing.T) {
	notes := workerNotes()
	r := fullReport(notes)
	r.Entries = r.Entries[:2]
	fs := Check(r, notes)
	if len(fs) != 1 || fs[0].Rule != RuleIncomplete || !strings.Contains(fs[0].Cause, "n-5") ||
		fs[0].Severity != "error" {
		t.Fatalf("the findings %v; want one %s naming n-5", rules(fs), RuleIncomplete)
	}
	if fs := Check(fullReport(notes), notes); len(fs) != 0 {
		t.Errorf("a full report gives %v; want none", rules(fs))
	}
	r = fullReport(notes)
	r.Entries = append(r.Entries, Entry{Note: "n-9", Disposition: "applied", Fields: map[string]string{"reason": "done"}})
	if fs := Check(r, notes); len(fs) != 1 || !strings.Contains(fs[0].Cause, "n-9") {
		t.Errorf("an entry for no note gives %v; want one naming n-9", rules(fs))
	}
}

// L-T2, the card: learnings in the DEC-U29 format.
func TestLearningsInFormat(t *testing.T) {
	notes := workerNotes()[:1]
	r := fullReport(notes)
	r.Entries[0].Fields["owner"] = ""
	if fs := Check(r, notes); len(fs) != 1 || !strings.Contains(fs[0].Cause, "owner") {
		t.Errorf("a learning with no owner gives %v; want one naming owner", rules(fs))
	}
	r = fullReport(notes)
	r.Entries[0].Fields["state"] = "maybe"
	if fs := Check(r, notes); len(fs) != 1 || !strings.Contains(fs[0].Cause, "state") {
		t.Errorf("a learning in state maybe gives %v; want one naming state", rules(fs))
	}
	r = fullReport(notes)
	r.Entries[0] = Entry{Note: "n-3", Disposition: "forgotten", Fields: map[string]string{"reason": "x"}}
	if fs := Check(r, notes); len(fs) != 1 || !strings.Contains(fs[0].Cause, "disposition") {
		t.Errorf("a closed note with disposition forgotten gives %v; want one naming disposition", rules(fs))
	}
	// The file the agent fills reads back to the same report.
	full := fullReport(workerNotes())
	back, err := Parse(full.Render())
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if fs := Check(back, workerNotes()); len(fs) != 0 || back.Package != "WP-12" {
		t.Errorf("the parsed report gives %v, package %q; want none, WP-12", rules(fs), back.Package)
	}
}

// L-T3, the card: no report for an empty session. No draft, no items/put, no issue write.
func TestNoReportForEmptySession(t *testing.T) {
	if _, ok := Draft("WP-12", nil); ok {
		t.Errorf("Draft with no notes gives a report; want none")
	}
	d, ok := Draft("WP-12", workerNotes())
	if !ok || len(d.Entries) != 3 || d.Entries[2].Note != "n-5" {
		t.Errorf("the draft %+v; want one entry per note, in note order", d)
	}
	if fs := Check(d, workerNotes()); len(fs) == 0 {
		t.Errorf("a draft with empty entries passes the check; want findings")
	}
	h := hubkit.New(t, instance)
	rp := Reporter{Port: h.Port(), List: private.Public()}
	fs, err := rp.File(Report{Package: "WP-12"}, nil)
	if err != nil || len(fs) != 0 {
		t.Errorf("File of an empty session: %v, %v; want nothing", rules(fs), err)
	}
	if len(h.Made()) != 0 {
		t.Errorf("an empty session made calls: %v", h.Made())
	}
}

// F54.c: a note that is left to the next retro needs no field, and the report that names it leaves it open.
// serves: F54.c
func TestANoteLeftToTheRetroIsNotDeleted(t *testing.T) {
	left := workerNotes()[:1]
	r, _ := Draft("WP-12", left)
	r.Entries[0].Disposition = ForRetro
	h := hubkit.New(t, instance)
	h.Script(putCall(t))
	if fs, err := (Reporter{Port: h.Port(), List: private.Public()}).File(r, left); err != nil || len(fs) != 0 {
		t.Fatalf("%v %v", rules(fs), err)
	}
	if got := sent(h, LocalName); len(got) != 0 {
		t.Errorf("the note is gone: %+v", got)
	}
	for text, want := range map[string]bool{"form form/context: no climate": true, "form pugh: no unit": true, "form a team": false, "form x:": false, "the form pugh: no unit": false} {
		if OfForm(text) != want {
			t.Errorf("%q: %v", text, !want)
		}
	}
}

// putCall is the scripted items/put of the field report of WP-12, with the reply of the Items element.
func putCall(t *testing.T) hubkit.Call {
	t.Helper()
	ask, _ := json.Marshal(map[string]any{"args": map[string]any{"path": "docs/findings/field-report-WP-12.md",
		"template": "finding", "fields": map[string]any{"package": "WP-12"}}})
	reply, _ := json.Marshal(map[string]any{"answer": map[string]any{"type": "item", "v": 1,
		"path": "docs/findings/field-report-WP-12.md", "template": "finding", "hash": "b1", "fields": map[string]any{},
		"body": ""}})
	return hubkit.Call{Name: "items/put", Ask: ask, Reply: reply}
}

// deleteCalls are the scripted deletes of a note from both stores.
func deleteCalls(t *testing.T, id string) []hubkit.Call {
	t.Helper()
	ask, _ := json.Marshal(map[string]any{"op": "delete", "id": id, "session": "w-12"})
	reply, _ := json.Marshal(map[string]any{"answer": map[string]any{"type": "note", "v": 1, "id": id,
		"session": "w-12"}})
	return []hubkit.Call{{Name: "notes/local", Ask: ask, Reply: reply}}
}

// sent gives the asks of the calls of name that h saw.
func sent(h *hubkit.Hub, name string) []*msg.Request {
	var out []*msg.Request
	for _, c := range h.Made() {
		if c.Name != name {
			continue
		}
		var r msg.Request
		if json.Unmarshal(c.Ask, &r) == nil {
			out = append(out, &r)
		}
	}
	return out
}

// L-T4: a private term never leaves. The written body holds the label, not the term.
func TestPrivateTermNeverLeaves(t *testing.T) {
	list, err := private.ParseList("Quokka Labs\n")
	if err != nil {
		t.Fatalf("ParseList: %v", err)
	}
	notes := workerNotes()[:1]
	r := fullReport(notes)
	r.Entries[0].Fields["wrong"] = "the rig of Quokka Labs needs a second sensor"
	h := hubkit.New(t, instance)
	h.Script(putCall(t))
	h.Script(deleteCalls(t, "n-3")...)
	rp := Reporter{Port: h.Port(), List: list}
	if fs, err := rp.File(r, notes); err != nil || len(fs) != 0 {
		t.Fatalf("File: %v, %v", rules(fs), err)
	}
	for _, a := range sent(h, "items/put") {
		body, _ := a.Args["body"].(string)
		if strings.Contains(body, "Quokka") {
			t.Error("items/put got the private term")
		}
		if !strings.Contains(body, "<"+private.LabelPrivate+">") {
			t.Errorf("the body has no label <%s>: %q", private.LabelPrivate, body)
		}
	}
	h.Done()
}

// L-T7: reported notes are deleted from the store and from notes/open; a failing report deletes nothing.
func TestReportedNotesDeleted(t *testing.T) {
	notes := workerNotes()[:2]
	h := hubkit.New(t, instance)
	l := New(h.Port(), Local{Port: h.Port()}, []msg.Message{notes[0], notes[1], &msg.Note{ID: "n-7",
		Session: "s-41"}})
	stop, err := l.Serve()
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	t.Cleanup(stop)
	rp := Reporter{Port: h.Port(), List: private.Public(), Learn: l}
	bad := fullReport(notes)
	bad.Entries = bad.Entries[:1]
	if fs, err := rp.File(bad, notes); err != nil || len(fs) != 1 {
		t.Fatalf("File of a report that misses a note: %v, %v; want one finding", rules(fs), err)
	}
	if len(h.Made()) != 0 {
		t.Errorf("a failing report made calls: %v", h.Made())
	}
	h.Script(putCall(t))
	h.Script(deleteCalls(t, "n-3")...)
	h.Script(deleteCalls(t, "n-4")...)
	if fs, err := rp.File(fullReport(notes), notes); err != nil || len(fs) != 0 {
		t.Fatalf("File: %v, %v", rules(fs), err)
	}
	h.Done()
	if o := open(t, h); len(o) != 1 || o["n-7"] == nil {
		t.Errorf("notes/open: %v; want only the note of the main session, n-7", o)
	}
}

// pointFields are the fields of an entry that is a right open point.
func pointFields() map[string]string {
	return map[string]string{"point": "Do the examples come first?", "problem": "Two orders are in use.", "needs": "decision",
		"why_not": "examples first or requirement first", "proposal": "examples first", "criticality": "medium"}
}

// T3 of PS2.12 (F61.g, F44.d, Q5): a note that stays open is an open point in the one shape. One with a fault is refused with
// the note, what is wrong and what to do; so is the old word for it. The table at the end is made from the entries.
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
		fs := Check(r, notes)
		if c.says == "" {
			back, err := Parse(r.Render())
			if len(fs) != 0 || err != nil || len(back.Entries) != 1 || !reflect.DeepEqual(back.Points(), r.Points()) {
				t.Errorf("%s: %v %v %+v", what, fs, err, back)
			}
			continue
		}
		if len(fs) != 1 || fs[0].ID != "n-1" || !strings.Contains(fs[0].Cause, c.says) || fs[0].Expectation == "" || fs[0].Remedy == "" {
			t.Errorf("%s: %+v; want one finding of n-1 that says %q", what, fs, c.says)
		}
	}
	if text := (Report{At: "5.2", Entries: []Entry{{Note: "n-1", Disposition: "dropped", Fields: map[string]string{"reason": "r"}}}}).Render(); strings.Contains(text, "## "+msg.PointsHeading) {
		t.Errorf("a report with no open point has the table: %s", text)
	}
}

// The agent fills the draft with an editor of Windows: the report reads as the same one.
func TestReportWithWindowsLineEnds(t *testing.T) {
	file := fullReport(workerNotes()).Render()
	win := strings.ReplaceAll(file, "\n", "\r\n")
	was, err := Parse(file)
	if err != nil {
		t.Fatal(err)
	}
	if now, err := Parse(win); err != nil || !reflect.DeepEqual(now, was) {
		t.Errorf("the report is %+v, %v; want %+v", now, err, was)
	}
}
