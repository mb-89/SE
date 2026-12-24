package notes

import (
	"encoding/json"
	"io/fs"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/private"
	"se/internal/testkit/hubkit"
)

// files is the project files the collector reads in the tests: path to text.
type files map[string]string

func (f files) read(p string) ([]byte, error) {
	s, ok := f[p]
	if !ok {
		return nil, fs.ErrNotExist
	}
	return []byte(s), nil
}

// collectorOn gives a test hub with the note capture and the collector served, and the project files f.
func collectorOn(t *testing.T, f files) *hubkit.Hub {
	t.Helper()
	h := learnOn(t)
	stop, err := NewCollector(Reporter{Port: h.Port(), List: private.Public()}, f.read).Serve()
	if err != nil {
		t.Fatalf("Serve the collector: %v", err)
	}
	t.Cleanup(stop)
	return h
}

// collectAsk is an ask of notes/collect from a gate step (at) or a worker (pkg).
func collectAsk(at, pkg, session string) *msg.Request {
	args := map[string]any{}
	if at != "" {
		args["at"] = at
	}
	if pkg != "" {
		args["package"] = pkg
	}
	return &msg.Request{Kind: CollectName, Args: args, Actor: "agent", Session: session}
}

// putAt is the scripted items/put of path, with the reply of the Items element.
func putAt(t *testing.T, path, template string) hubkit.Call {
	t.Helper()
	ask, _ := json.Marshal(map[string]any{"args": map[string]any{"path": path, "template": template}})
	reply, _ := json.Marshal(map[string]any{"answer": map[string]any{"type": "item", "v": 1, "path": path,
		"template": template, "hash": "b1", "fields": map[string]any{}, "body": ""}})
	return hubkit.Call{Name: "items/put", Ask: ask, Reply: reply}
}

// deletesOf are the scripted deletes of the note id of session from the store.
func deletesOf(t *testing.T, id, session string) []hubkit.Call {
	t.Helper()
	ask, _ := json.Marshal(map[string]any{"op": "delete", "id": id, "session": session})
	reply, _ := json.Marshal(map[string]any{"answer": map[string]any{"type": "note", "v": 1, "id": id,
		"session": session}})
	return []hubkit.Call{{Name: "notes/local", Ask: ask, Reply: reply}}
}

// collected asks notes/collect as caller and gives the text of the one answer.
func collected(t *testing.T, h *hubkit.Hub, caller string, ask *msg.Request) string {
	t.Helper()
	a, err := h.AskAs(caller, CollectName, ask)
	return textAnswer(t, a, err)
}

// textAnswer gives the text of the one answer of a collect.
func textAnswer(t *testing.T, a []msg.Message, err error) string {
	t.Helper()
	if err != nil || len(a) != 1 {
		t.Fatalf("collect: %v, %v", a, err)
	}
	ans, ok := a[0].(*msg.Answer)
	if !ok {
		t.Fatalf("collect answered a %T", a[0])
	}
	return ans.Text
}

// learning is a full learning entry of the note id.
func learning(id string) Entry {
	return Entry{Note: id, Disposition: "learning", Fields: map[string]string{"wrong": "the examples took long",
		"fix": "write the examples first", "owner": "process", "place": "docs/process.md", "state": "proposed"}}
}

// C-T1, the card: an open main-session note is collected by the next gate. The first collect drafts, the second
// files the filled report and deletes the note.
func TestOpenNoteCollectedByNextGate(t *testing.T) {
	f := files{}
	h := collectorOn(t, f)
	n := &msg.Note{ID: "n-1", Session: "s-41"}
	h.Script(holds(2, n)...)
	if err := Taken(h.Port(), nil); err != nil {
		t.Fatal(err)
	}
	path := ".se/retros/notes-3.2.md"
	h.Script(holds(1, n)...)
	h.Script(putAt(t, path, "finding"))
	text := collected(t, h, "process", collectAsk("3.2", "", "s-41"))
	if !strings.Contains(text, path) || !strings.Contains(text, "1 entry to fill") {
		t.Errorf("the first collect answered %q; want the path and 1 entry to fill", text)
	}
	if o := open(t, h); o["n-1"] == nil {
		t.Errorf("the draft deleted the note: %v", o)
	}
	f[path] = Report{At: "3.2", Entries: []Entry{learning("n-1")}}.Render()
	h.Script(holds(1, n)...)
	h.Script(putAt(t, path, "finding"))
	h.Script(deletesOf(t, "n-1", "s-41")...)
	h.Script(holds(2)...)
	text = collected(t, h, "process", collectAsk("3.2", "", "s-41"))
	if !strings.Contains(text, "collected 1 note") {
		t.Errorf("the second collect answered %q; want collected 1 note", text)
	}
	if o := open(t, h); len(o) != 0 {
		t.Errorf("notes/open after the collect: %v; want none", o)
	}
	h.Done()
}

// C-T2, the card: and by the next retro. A note added after the gate is collected by the retro; one that stays open is an
// open point: the note is deleted, the point is in the report, and in its table (PS2.12).
func TestNoteCollectedByNextRetro(t *testing.T) {
	f := files{}
	h := collectorOn(t, f)
	ask := askOf(t, examplesAsk)
	h.Script(keepCalls("s-41", textOf(ask))...)
	if _, err := h.AskAs("agent", AddName, ask); err != nil {
		t.Fatalf("notes/add: %v", err)
	}
	id := ID("s-41", textOf(ask))
	n := &msg.Note{ID: id, Session: "s-41"}
	path := ".se/retros/notes-retro-3.md"
	h.Script(holds(1, n)...)
	h.Script(putAt(t, path, "finding"))
	collected(t, h, "work", collectAsk("retro-3", "", "s-41"))
	f[path] = Report{At: "retro-3", Entries: []Entry{{Note: id, Disposition: OpenPoint, Fields: pointFields()}}}.Render()
	h.Script(holds(1, n)...)
	h.Script(putAt(t, path, "finding"))
	h.Script(deletesOf(t, id, "s-41")...)
	h.Script(holds(2)...)
	collected(t, h, "work", collectAsk("retro-3", "", "s-41"))
	if o := open(t, h); len(o) != 0 {
		t.Errorf("notes/open after the retro: %v; want none (no note is left after a collect)", o)
	}
	var body string
	for _, a := range sent(h, "items/put") {
		body, _ = a.Args["body"].(string)
	}
	if !strings.Contains(body, "disposition: open point") || !strings.Contains(body, "| OP1 | Do the examples come first? | Criticality: medium. Two orders are in use. | decision |") {
		t.Errorf("the filed report has no open point: %q", body)
	}
	h.Done()
}

// A collect whose report misses a note refuses, names the note and leaves every note.
func TestFailingCollectLeavesEveryNote(t *testing.T) {
	f := files{}
	h := collectorOn(t, f)
	two := []*msg.Note{{ID: "n-1", Session: "s-41"}, {ID: "n-2", Session: "s-41"}}
	h.Script(holds(2, two...)...)
	if err := Taken(h.Port(), nil); err != nil {
		t.Fatal(err)
	}
	path := ".se/retros/notes-3.2.md"
	h.Script(holds(1, two...)...)
	h.Script(putAt(t, path, "finding"))
	collected(t, h, "process", collectAsk("3.2", "", "s-41"))
	f[path] = Report{At: "3.2", Entries: []Entry{learning("n-1")}}.Render()
	h.Script(holds(1, two...)...)
	_, err := h.Ask(CollectName, collectAsk("3.2", "", "s-41"))
	if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Cause, "n-2") {
		t.Errorf("the refusal %q; want it to name n-2", r.Cause)
	}
	if o := open(t, h); len(o) != 2 {
		t.Errorf("notes/open: %v; want both notes", o)
	}
	h.Done()
}

// C-T3: a note that was sent twice counts once.
func TestANoteSavedTwiceCountsOnce(t *testing.T) {
	h := collectorOn(t, files{})
	ask := askOf(t, examplesAsk)
	for range 2 {
		h.Script(keepCalls("s-41", textOf(ask))...)
		if _, err := h.AskAs("agent", AddName, ask); err != nil {
			t.Fatalf("notes/add: %v", err)
		}
	}
	h.Script(holds(1, &msg.Note{ID: ID("s-41", textOf(ask)), Session: "s-41"})...)
	h.Script(putAt(t, ".se/retros/notes-3.2.md", "finding"))
	if text := collected(t, h, "process", collectAsk("3.2", "", "s-41")); !strings.Contains(text,
		"1 entry to fill") {
		t.Errorf("the collect answered %q; want 1 entry to fill", text)
	}
	h.Done()
}

// C-T4: no open notes: no draft, no items/put.
func TestNoOpenNotesNoDraft(t *testing.T) {
	h := collectorOn(t, files{})
	h.Script(holds(1)...)
	if text := collected(t, h, "process", collectAsk("3.2", "", "s-41")); text != "no open notes" {
		t.Errorf("the collect answered %q; want no open notes", text)
	}
	if len(sent(h, "items/put")) != 0 {
		t.Errorf("a collect with no notes wrote a draft")
	}
}

// C-T5: notes/list gives the text only to a person; an agent is refused and nothing is read. The person's ask is
// the example "a click on N".
//
// Contract: CT.learn.notes/list.1
func TestListGivesTextOnlyToPerson(t *testing.T) {
	h := learnOn(t)
	_, err := h.AskAs("agent", ListName, &msg.Request{Kind: ListName, Args: map[string]any{}, Actor: "agent",
		Session: "s-41"})
	kit.Refused(t, err)
	if len(h.Made()) != 0 {
		t.Errorf("an agent's list made calls: %v", h.Made())
	}
	ask, _ := json.Marshal(map[string]any{"op": "return", "id": "n-1"})
	reply, _ := json.Marshal(map[string]any{"answer": map[string]any{"type": "note", "v": 1, "id": "n-1",
		"session": "s-41", "text": "check whether the cold start test needs a climate chamber"}})
	h.Script(local(map[string]any{"op": "list"}, []any{wire("n-1", "s-41")}), hubkit.Call{Name: "notes/local", Ask: ask, Reply: reply})
	a, err := h.AskAs("pages", ListName, &msg.Request{Kind: ListName, Args: map[string]any{}, Actor: "person",
		Proof: "page button"})
	if err != nil || len(a) != 1 {
		t.Fatalf("list: %v, %v", a, err)
	}
	if n, ok := a[0].(*msg.Note); !ok || n.ID != "n-1" || n.Text == "" {
		t.Errorf("the list answered %+v; want n-1 with its text", a[0])
	}
	h.Done()
}

// C-T7: a collect with a package is the worker's field report (LN1.3): only the worker's notes.
func TestPackageCollectIsFieldReport(t *testing.T) {
	f := files{}
	h := collectorOn(t, f)
	worker, main := &msg.Note{ID: "n-3", Session: "w-12"}, &msg.Note{ID: "n-7", Session: "s-41"}
	h.Script(holds(1, worker, main)...)
	r := Report{Package: "WP-12"}
	h.Script(putAt(t, r.Path(), "finding"))
	if text := collected(t, h, "work", collectAsk("", "WP-12", "w-12")); !strings.Contains(text,
		"1 entry to fill") {
		t.Errorf("the worker's collect answered %q; want 1 entry to fill", text)
	}
	r.Entries = []Entry{learning("n-3")}
	f[r.Path()] = r.Render()
	h.Script(holds(1, worker, main)...)
	h.Script(putAt(t, r.Path(), "finding"))
	h.Script(deletesOf(t, "n-3", "w-12")...)
	h.Script(holds(2, main)...)
	collected(t, h, "work", collectAsk("", "WP-12", "w-12"))
	if o := open(t, h); len(o) != 1 || o["n-7"] == nil {
		t.Errorf("notes/open: %v; want only the main session's n-7", o)
	}
	h.Done()
}

// C-T8: the dispositions are one table. A disposition not in it is refused; a row added is taken.
func TestDispositionsAreOneTable(t *testing.T) {
	notes := []*msg.Note{{ID: "n-1", Session: "s-41"}}
	r := Report{At: "3.2", Entries: []Entry{{Note: "n-1", Disposition: "escalated",
		Fields: map[string]string{"to": "the person"}}}}
	if fs := Check(r, notes); len(fs) != 1 || !strings.Contains(fs[0].Cause, "escalated") {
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

// The example "a worker finishes WP-12" of notes/collect: the calls are the scripted ones and the answer says what
// to fill.
//
// Contract: CT.learn.notes/collect.1
func TestContractCollectWorkerFinishes(t *testing.T) {
	h := collectorOn(t, files{})
	h.Script(holds(1, &msg.Note{ID: "n-3", Session: "w-12"})...)
	ask, _ := json.Marshal(map[string]any{"source": "learn", "args": map[string]any{
		"path": "docs/findings/field-report-WP-12.md", "template": "finding"}})
	reply, _ := json.Marshal(map[string]any{"answer": map[string]any{"type": "item", "v": 1,
		"path": "docs/findings/field-report-WP-12.md", "template": "finding", "hash": "b1", "fields": map[string]any{},
		"body": ""}})
	h.Script(hubkit.Call{Name: "items/put", Ask: ask, Reply: reply})
	a, err := h.AskAs("work", CollectName, &msg.Request{Kind: CollectName, Args: map[string]any{"package": "WP-12"},
		Actor: "worker", Session: "w-12"})
	if text := textAnswer(t, a, err); !strings.Contains(text, "to fill") {
		t.Errorf("the answer %q; want =~to fill", text)
	}
	h.Done()
}

// notes/collect and notes/list refuse an ask of a newer major version, with Q5 and no call.
//
// Contract: CT.learn.notes/collect.2 CT.learn.notes/list.2
func TestContractCollectAndListRefuseNewer(t *testing.T) {
	for _, name := range []string{CollectName, ListName} {
		h := collectorOn(t, files{})
		raw, _ := json.Marshal(map[string]any{"type": "request", "v": 2, "kind": name, "args": map[string]any{},
			"actor": "person", "proof": "page button", "session": "s-41"})
		_, err := h.AskRaw(name, raw)
		kit.Refused(t, err)
		if len(h.Made()) != 0 {
			t.Errorf("%s: a newer ask made calls: %v", name, h.Made())
		}
	}
}

// The example "two open notes" of notes/open and its default. An open note carries no text and no disposition.
//
// Contract: CT.learn.notes/open.1 CT.learn.notes/open.2
func TestContractOpenTwoNotes(t *testing.T) {
	h := learnOn(t)
	if o := open(t, h); len(o) != 0 {
		t.Errorf("the default notes/open: %v; want empty", o)
	}
	var two []*msg.Note
	for _, m := range kit.Load(t, "note/two-open-notes.yaml") {
		two = append(two, m.(*msg.Note))
	}
	h.Script(holds(2, two...)...)
	if err := Taken(h.Port(), nil); err != nil {
		t.Fatal(err)
	}
	o := open(t, h)
	if len(o) != 2 || o["n-1"] == nil || o["n-2"] == nil {
		t.Errorf("notes/open: %v; want n-1 and n-2", o)
	}
	for id, n := range o {
		if n.Text != "" || n.Disposition != "" || n.Op != "" {
			t.Errorf("notes/open %s carries text, disposition or op: %+v", id, n)
		}
	}
}
