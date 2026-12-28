package notes

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/private"
	"se/internal/testkit/fakehub"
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
	fs := check(r, notes)
	if len(fs) != 1 || fs[0].Rule != RuleIncomplete || !strings.Contains(fs[0].Cause, "n-5") ||
		fs[0].Severity != "error" {
		t.Fatalf("the findings %v; want one %s naming n-5", rules(fs), RuleIncomplete)
	}
	if fs := check(fullReport(notes), notes); len(fs) != 0 {
		t.Errorf("a full report gives %v; want none", rules(fs))
	}
	r = fullReport(notes)
	r.Entries = append(r.Entries, Entry{Note: "n-9", Disposition: "applied", Fields: map[string]string{"reason": "done"}})
	if fs := check(r, notes); len(fs) != 1 || !strings.Contains(fs[0].Cause, "n-9") {
		t.Errorf("an entry for no note gives %v; want one naming n-9", rules(fs))
	}
}

// L-T2, the card: learnings in the DEC-U29 format.
func TestLearningsInFormat(t *testing.T) {
	notes := workerNotes()[:1]
	r := fullReport(notes)
	r.Entries[0].Fields["owner"] = ""
	if fs := check(r, notes); len(fs) != 1 || !strings.Contains(fs[0].Cause, "owner") {
		t.Errorf("a learning with no owner gives %v; want one naming owner", rules(fs))
	}
	r = fullReport(notes)
	r.Entries[0].Fields["state"] = "maybe"
	if fs := check(r, notes); len(fs) != 1 || !strings.Contains(fs[0].Cause, "state") {
		t.Errorf("a learning in state maybe gives %v; want one naming state", rules(fs))
	}
	r = fullReport(notes)
	r.Entries[0] = Entry{Note: "n-3", Disposition: "forgotten", Fields: map[string]string{"reason": "x"}}
	if fs := check(r, notes); len(fs) != 1 || !strings.Contains(fs[0].Cause, "disposition") {
		t.Errorf("a closed note with disposition forgotten gives %v; want one naming disposition", rules(fs))
	}
	// The file the agent fills reads back to the same report.
	full := fullReport(workerNotes())
	back, err := Parse(full.Render())
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if fs := check(back, workerNotes()); len(fs) != 0 || back.Package != "WP-12" {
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
	if fs := check(d, workerNotes()); len(fs) == 0 {
		t.Errorf("a draft with empty entries passes the check; want findings")
	}
	h := fakehub.New(t, instance)
	rp := Reporter{Port: h.Port(), List: private.Public()}
	fs, err := rp.File(Report{Package: "WP-12"}, nil, 12)
	if err != nil || len(fs) != 0 {
		t.Errorf("File of an empty session: %v, %v; want nothing", rules(fs), err)
	}
	if len(h.Made()) != 0 {
		t.Errorf("an empty session made calls: %v", h.Made())
	}
}

// putCall is the scripted items/put of the field report of WP-12, with the reply of the Items element.
func putCall(t *testing.T) fakehub.Call {
	t.Helper()
	ask, _ := json.Marshal(map[string]any{"args": map[string]any{"path": "docs/findings/field-report-WP-12.md",
		"template": "finding", "fields": map[string]any{"package": "WP-12"}}})
	reply, _ := json.Marshal(map[string]any{"answer": map[string]any{"type": "item", "v": 1,
		"path": "docs/findings/field-report-WP-12.md", "template": "finding", "hash": "b1", "fields": map[string]any{},
		"body": ""}})
	return fakehub.Call{Name: "items/put", Ask: ask, Reply: reply}
}

// issueRead is the scripted read of issue 12 with body.
func issueRead(t *testing.T, body string) fakehub.Call {
	t.Helper()
	ask, _ := json.Marshal(map[string]any{"args": map[string]any{"op": "read", "number": 12}})
	reply, _ := json.Marshal(map[string]any{"answer": map[string]any{"type": "item", "v": 1, "path": "issues/12",
		"template": "issue", "hash": "a1", "fields": map[string]any{}, "body": body}})
	return fakehub.Call{Name: "host/issues", Ask: ask, Reply: reply}
}

// issueWrite is the scripted write of issue 12 on the hash a1.
func issueWrite(t *testing.T) fakehub.Call {
	t.Helper()
	ask, _ := json.Marshal(map[string]any{"args": map[string]any{"op": "write", "number": 12, "hash": "a1"}})
	reply, _ := json.Marshal(map[string]any{"answer": map[string]any{"type": "item", "v": 1, "path": "issues/12",
		"template": "issue", "hash": "a2", "fields": map[string]any{}, "body": ""}})
	return fakehub.Call{Name: "host/issues", Ask: ask, Reply: reply}
}

// deleteCalls are the scripted deletes of a note from both stores.
func deleteCalls(t *testing.T, id string) []fakehub.Call {
	t.Helper()
	ask, _ := json.Marshal(map[string]any{"op": "delete", "id": id, "session": "w-12"})
	reply, _ := json.Marshal(map[string]any{"answer": map[string]any{"type": "note", "v": 1, "id": id,
		"session": "w-12"}})
	return []fakehub.Call{{Name: "notes/artifact", Ask: ask, Reply: reply}, {Name: "notes/local", Ask: ask, Reply: reply}}
}

// sent gives the asks of the calls of name that h saw.
func sent(h *fakehub.Hub, name string) []*msg.Request {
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

// L-T4: a private term never leaves. The written body and the issue body hold the label, not the term.
func TestPrivateTermNeverLeaves(t *testing.T) {
	list, err := private.ParseList("Quokka Labs\n")
	if err != nil {
		t.Fatalf("ParseList: %v", err)
	}
	notes := workerNotes()[:1]
	r := fullReport(notes)
	r.Entries[0].Fields["wrong"] = "the rig of Quokka Labs needs a second sensor"
	h := fakehub.New(t, instance)
	h.Script(putCall(t), issueRead(t, "the package"), issueWrite(t))
	h.Script(deleteCalls(t, "n-3")...)
	rp := Reporter{Port: h.Port(), List: list}
	if fs, err := rp.File(r, notes, 12); err != nil || len(fs) != 0 {
		t.Fatalf("File: %v, %v", rules(fs), err)
	}
	for _, name := range []string{"items/put", "host/issues"} {
		for _, a := range sent(h, name) {
			body, _ := a.Args["body"].(string)
			if strings.Contains(body, "Quokka") {
				t.Errorf("%s got the private term", name)
			}
			if a.Args["op"] != "read" && !strings.Contains(body, "<"+private.LabelPrivate+">") {
				t.Errorf("%s body has no label <%s>: %q", name, private.LabelPrivate, body)
			}
		}
	}
	h.Done()
}

// L-T5: the issue gets the report once. A second run finds the same report on the issue and writes nothing.
func TestIssueGetsReportOnce(t *testing.T) {
	notes := workerNotes()[:1]
	r := fullReport(notes)
	h := fakehub.New(t, instance)
	h.Script(putCall(t), issueRead(t, "the package"), issueWrite(t))
	h.Script(deleteCalls(t, "n-3")...)
	rp := Reporter{Port: h.Port(), List: private.Public()}
	if _, err := rp.File(r, notes, 12); err != nil {
		t.Fatalf("File: %v", err)
	}
	h.Done()
	ws := sent(h, "host/issues")
	if len(ws) == 0 {
		t.Fatalf("host/issues was not called")
	}
	written, _ := ws[len(ws)-1].Args["body"].(string)
	if !strings.HasPrefix(written, "the package") || strings.Count(written, ReportHeading) != 1 {
		t.Fatalf("the issue body %q; want the package body and one report section", written)
	}
	h2 := fakehub.New(t, instance)
	h2.Script(putCall(t), issueRead(t, written))
	h2.Script(deleteCalls(t, "n-3")...)
	rp.Port = h2.Port()
	if _, err := rp.File(r, notes, 12); err != nil {
		t.Fatalf("File again: %v", err)
	}
	h2.Done()
	for _, a := range sent(h2, "host/issues") {
		if a.Args["op"] == "write" {
			t.Errorf("the second run wrote the issue again")
		}
	}
}

// L-T6: no forge: the file alone. Issue number 0 means no forge.
func TestNoForgeFileAlone(t *testing.T) {
	notes := workerNotes()[:1]
	h := fakehub.New(t, instance)
	h.Script(putCall(t))
	h.Script(deleteCalls(t, "n-3")...)
	rp := Reporter{Port: h.Port(), List: private.Public()}
	if _, err := rp.File(fullReport(notes), notes, 0); err != nil {
		t.Fatalf("File: %v", err)
	}
	if len(sent(h, "host/issues")) != 0 {
		t.Errorf("host/issues was called with no forge")
	}
	h.Done()
}

// L-T7: reported notes are deleted from both stores and from notes/open; a failing report deletes nothing.
func TestReportedNotesDeleted(t *testing.T) {
	notes := workerNotes()[:2]
	h := fakehub.New(t, instance)
	l := NewWith(h.Port(), Local{Port: h.Port()}, []msg.Message{notes[0], notes[1], &msg.Note{ID: "n-7",
		Session: "s-41"}})
	stop, err := l.Serve()
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	t.Cleanup(stop)
	rp := Reporter{Port: h.Port(), List: private.Public(), Learn: l}
	bad := fullReport(notes)
	bad.Entries = bad.Entries[:1]
	if fs, err := rp.File(bad, notes, 0); err != nil || len(fs) != 1 {
		t.Fatalf("File of a report that misses a note: %v, %v; want one finding", rules(fs), err)
	}
	if len(h.Made()) != 0 {
		t.Errorf("a failing report made calls: %v", h.Made())
	}
	h.Script(putCall(t))
	h.Script(deleteCalls(t, "n-3")...)
	h.Script(deleteCalls(t, "n-4")...)
	if fs, err := rp.File(fullReport(notes), notes, 0); err != nil || len(fs) != 0 {
		t.Fatalf("File: %v, %v", rules(fs), err)
	}
	h.Done()
	if o := open(t, h); len(o) != 1 || o["n-7"] == nil {
		t.Errorf("notes/open: %v; want only the note of the main session, n-7", o)
	}
}

// A session with no artifact tools: the refusal of notes/artifact does not stop the local delete.
func TestNoArtifactsStillDeletesLocal(t *testing.T) {
	notes := workerNotes()[:1]
	h := fakehub.New(t, instance)
	h.Script(putCall(t))
	cs := deleteCalls(t, "n-3")
	cs[0].Reply, _ = json.Marshal(map[string]any{"refused": map[string]any{"id": refusedID(noArtifacts), "cause": noArtifacts,
		"expectation": "the harness has artifact tools", "remedy": "keep the note with notes/local"}})
	h.Script(cs...)
	rp := Reporter{Port: h.Port(), List: private.Public()}
	if _, err := rp.File(fullReport(notes), notes, 0); err != nil {
		t.Fatalf("File: %v", err)
	}
	h.Done()
}

// The agent fills the draft with an editor of Windows: the report reads as the same one, and its text for the issue is the same.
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
	if a, b := reportBody(file), reportBody(win); a != b || !strings.Contains(a, "### n-3") {
		t.Errorf("the text for the issue is %q; want %q", b, a)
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
		fs := check(r, notes)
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

// The dispositions are one table. A disposition not in it is refused; a row added is taken.
func TestDispositionsAreOneTable(t *testing.T) {
	notes := []*msg.Note{{ID: "n-1", Session: "s-41"}}
	r := Report{At: "3.2", Entries: []Entry{{Note: "n-1", Disposition: "escalated",
		Fields: map[string]string{"to": "the person"}}}}
	if fs := check(r, notes); len(fs) != 1 || !strings.Contains(fs[0].Cause, "escalated") {
		t.Errorf("an unknown disposition gives %v; want one naming it", rules(fs))
	}
	table := append(Dispositions(), Disposition{Name: "escalated", Says: "the person decides", Needs: []string{"to"}})
	if fs := CheckWith(r, notes, table); len(fs) != 0 {
		t.Errorf("with the row added: %v; want none", rules(fs))
	}
	back, err := Parse(r.Render())
	if err != nil || back.Entries[0].Fields["to"] != "the person" {
		t.Errorf("a row's own field does not read back: %+v, %v", back, err)
	}
}

// check is CheckWith on the dispositions table.
func check(r Report, notes []*msg.Note) []msg.Finding { return CheckWith(r, notes, Dispositions()) }
