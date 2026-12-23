package notes

import (
	"encoding/json"
	"io/fs"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/private"
	"se/internal/testkit/fakehub"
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

// collectorOn gives a fake hub with the note capture and the collectors served, the open notes saved, and the
// project files f.
func collectorOn(t *testing.T, f files, saved ...msg.Message) (*fakehub.Hub, *Learn) {
	t.Helper()
	h := fakehub.New(t, instance)
	l := NewWith(h.Port(), Local{Port: h.Port()}, saved)
	stop, err := l.Serve()
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	t.Cleanup(stop)
	c := NewCollector(l, Reporter{Port: h.Port(), List: private.Public()}, f.read)
	stopC, err := c.Serve()
	if err != nil {
		t.Fatalf("Serve the collectors: %v", err)
	}
	t.Cleanup(stopC)
	return h, l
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
func putAt(t *testing.T, path, template string) fakehub.Call {
	t.Helper()
	ask, _ := json.Marshal(map[string]any{"args": map[string]any{"path": path, "template": template}})
	reply, _ := json.Marshal(map[string]any{"answer": map[string]any{"type": "item", "v": 1, "path": path,
		"template": template, "hash": "b1", "fields": map[string]any{}, "body": ""}})
	return fakehub.Call{Name: "items/put", Ask: ask, Reply: reply}
}

// deletesOf are the scripted deletes of the note id of session from both stores.
func deletesOf(t *testing.T, id, session string) []fakehub.Call {
	t.Helper()
	ask, _ := json.Marshal(map[string]any{"op": "delete", "id": id, "session": session})
	reply, _ := json.Marshal(map[string]any{"answer": map[string]any{"type": "note", "v": 1, "id": id,
		"session": session}})
	return []fakehub.Call{{Name: "notes/artifact", Ask: ask, Reply: reply}, {Name: "notes/local", Ask: ask, Reply: reply}}
}

// collected asks notes/collect as caller and gives the text of the one answer.
func collected(t *testing.T, h *fakehub.Hub, caller string, ask *msg.Request) string {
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
	h, _ := collectorOn(t, f, &msg.Note{ID: "n-1", Session: "s-41"})
	path := "docs/retro/notes-3.2.md"
	h.Script(putAt(t, path, "finding"))
	text := collected(t, h, "process", collectAsk("3.2", "", "s-41"))
	if !strings.Contains(text, path) || !strings.Contains(text, "1 entry to fill") {
		t.Errorf("the first collect answered %q; want the path and 1 entry to fill", text)
	}
	if o := open(t, h); o["n-1"] == nil {
		t.Errorf("the draft deleted the note: %v", o)
	}
	f[path] = Report{At: "3.2", Entries: []Entry{learning("n-1")}}.Render()
	h.Script(putAt(t, path, "finding"))
	h.Script(deletesOf(t, "n-1", "s-41")...)
	text = collected(t, h, "process", collectAsk("3.2", "", "s-41"))
	if !strings.Contains(text, "collected 1 note") {
		t.Errorf("the second collect answered %q; want collected 1 note", text)
	}
	if o := open(t, h); len(o) != 0 {
		t.Errorf("notes/open after the collect: %v; want none", o)
	}
	h.Done()
}

// C-T2, the card: and by the next retro. A note added after the gate is collected by the retro; an open point is a
// decision with state open: the note is deleted, the decision is in the report.
func TestNoteCollectedByNextRetro(t *testing.T) {
	f := files{}
	h, _ := collectorOn(t, f)
	ask := askOf(t, examplesAsk)
	h.Script(keepCall(t, "s-41", textOf(ask)))
	if _, err := h.AskAs("agent", AddName, ask); err != nil {
		t.Fatalf("notes/add: %v", err)
	}
	id := ID("s-41", textOf(ask))
	path := "docs/retro/notes-retro-3.md"
	h.Script(putAt(t, path, "finding"))
	collected(t, h, "work", collectAsk("retro-3", "", "s-41"))
	f[path] = Report{At: "retro-3", Entries: []Entry{{Note: id, Disposition: "decision",
		Fields: map[string]string{"question": "do the examples come before the requirement?", "state": "open"}}}}.Render()
	h.Script(putAt(t, path, "finding"))
	h.Script(deletesOf(t, id, "s-41")...)
	collected(t, h, "work", collectAsk("retro-3", "", "s-41"))
	if o := open(t, h); len(o) != 0 {
		t.Errorf("notes/open after the retro: %v; want none (no note is left after a collect)", o)
	}
	var body string
	for _, a := range sent(h, "items/put") {
		body, _ = a.Args["body"].(string)
	}
	if !strings.Contains(body, "disposition: decision") || !strings.Contains(body, "state: open") {
		t.Errorf("the filed report has no open decision: %q", body)
	}
	h.Done()
}

// A collect whose report misses a note refuses, names the note and leaves every note.
func TestFailingCollectLeavesEveryNote(t *testing.T) {
	f := files{}
	h, _ := collectorOn(t, f, &msg.Note{ID: "n-1", Session: "s-41"}, &msg.Note{ID: "n-2", Session: "s-41"})
	path := "docs/retro/notes-3.2.md"
	h.Script(putAt(t, path, "finding"))
	collected(t, h, "process", collectAsk("3.2", "", "s-41"))
	f[path] = Report{At: "3.2", Entries: []Entry{learning("n-1")}}.Render()
	_, err := h.Ask(CollectName, collectAsk("3.2", "", "s-41"))
	if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Cause, "n-2") {
		t.Errorf("the refusal %q; want it to name n-2", r.Cause)
	}
	if o := open(t, h); len(o) != 2 {
		t.Errorf("notes/open: %v; want both notes", o)
	}
	h.Done()
}

// C-T3: a note in both stores counts once.
func TestNoteInBothStoresCountsOnce(t *testing.T) {
	h, _ := collectorOn(t, files{}, &msg.Note{ID: "n-1", Session: "s-41"}, &msg.Note{ID: "n-1", Session: "s-41"})
	h.Script(putAt(t, "docs/retro/notes-3.2.md", "finding"))
	if text := collected(t, h, "process", collectAsk("3.2", "", "s-41")); !strings.Contains(text,
		"1 entry to fill") {
		t.Errorf("the collect answered %q; want 1 entry to fill", text)
	}
	h.Done()
}

// C-T4: no open notes: no draft, no items/put.
func TestNoOpenNotesNoDraft(t *testing.T) {
	h, _ := collectorOn(t, files{})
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
	h, _ := collectorOn(t, files{}, &msg.Note{ID: "n-1", Session: "s-41"})
	_, err := h.AskAs("agent", ListName, &msg.Request{Kind: ListName, Args: map[string]any{}, Actor: "agent",
		Session: "s-41"})
	kit.Refused(t, err)
	if len(h.Made()) != 0 {
		t.Errorf("an agent's list made calls: %v", h.Made())
	}
	ask, _ := json.Marshal(map[string]any{"op": "return", "id": "n-1"})
	reply, _ := json.Marshal(map[string]any{"answer": map[string]any{"type": "note", "v": 1, "id": "n-1",
		"session": "s-41", "text": "check whether the cold start test needs a climate chamber"}})
	h.Script(fakehub.Call{Name: "notes/artifact", Ask: ask, Reply: reply})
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

// A note that the artifact does not hold is read from the local store.
func TestListFallsBackToLocal(t *testing.T) {
	h, _ := collectorOn(t, files{}, &msg.Note{ID: "n-1", Session: "s-41"})
	ask, _ := json.Marshal(map[string]any{"op": "return", "id": "n-1"})
	refused, _ := json.Marshal(map[string]any{"refused": map[string]any{"id": refusedID(noArtifacts), "cause": noArtifacts,
		"expectation": "the harness has artifact tools", "remedy": "keep the note with notes/local"}})
	reply, _ := json.Marshal(map[string]any{"answer": map[string]any{"type": "note", "v": 1, "id": "n-1",
		"session": "s-41", "text": "the local text"}})
	h.Script(fakehub.Call{Name: "notes/artifact", Ask: ask, Reply: refused},
		fakehub.Call{Name: "notes/local", Ask: ask, Reply: reply})
	a, err := h.AskAs("pages", ListName, &msg.Request{Kind: ListName, Args: map[string]any{}, Actor: "person",
		Proof: "page button"})
	if err != nil || len(a) != 1 || a[0].(*msg.Note).Text != "the local text" {
		t.Errorf("list: %v, %v; want the local text", a, err)
	}
	h.Done()
}

// C-T7: a collect with a package is the worker's field report (LN1.3): only the worker's notes, the issue found by
// its title.
func TestPackageCollectIsFieldReport(t *testing.T) {
	f := files{}
	h, _ := collectorOn(t, f, &msg.Note{ID: "n-3", Session: "w-12"}, &msg.Note{ID: "n-7", Session: "s-41"})
	r := Report{Package: "WP-12"}
	h.Script(putAt(t, r.Path(), "finding"))
	if text := collected(t, h, "work", collectAsk("", "WP-12", "w-12")); !strings.Contains(text,
		"1 entry to fill") {
		t.Errorf("the worker's collect answered %q; want 1 entry to fill", text)
	}
	r.Entries = []Entry{learning("n-3")}
	f[r.Path()] = r.Render()
	list, _ := json.Marshal(map[string]any{"args": map[string]any{"op": "read"}})
	issues, _ := json.Marshal(map[string]any{"answer": []map[string]any{
		{"type": "item", "v": 1, "path": "issues/11", "template": "issue", "hash": "x", "body": "",
			"fields": map[string]any{"number": 11, "title": "WP-11 Other"}},
		{"type": "item", "v": 1, "path": "issues/12", "template": "issue", "hash": "a1", "body": "the package",
			"fields": map[string]any{"number": 12, "title": "WP-12 Rig"}}}})
	h.Script(fakehub.Call{Name: "host/issues", Ask: list, Reply: issues}, putAt(t, r.Path(), "finding"),
		issueRead(t, "the package"), issueWrite(t))
	h.Script(deletesOf(t, "n-3", "w-12")...)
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
	for _, d := range Dispositions() {
		if d.Name == "open point" {
			t.Errorf("the table holds open point; an open point is a decision with state open")
		}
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
	h, _ := collectorOn(t, files{}, &msg.Note{ID: "n-3", Session: "w-12"})
	ask, _ := json.Marshal(map[string]any{"source": "learn", "args": map[string]any{
		"path": "docs/findings/field-report-WP-12.md", "template": "finding"}})
	reply, _ := json.Marshal(map[string]any{"answer": map[string]any{"type": "item", "v": 1,
		"path": "docs/findings/field-report-WP-12.md", "template": "finding", "hash": "b1", "fields": map[string]any{},
		"body": ""}})
	h.Script(fakehub.Call{Name: "items/put", Ask: ask, Reply: reply})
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
		h, _ := collectorOn(t, files{}, &msg.Note{ID: "n-1", Session: "s-41"})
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
	saved := kit.Load(t, "note/two-open-notes.yaml")
	h, _ := collectorOn(t, files{}, saved...)
	o := open(t, h)
	if len(o) != 2 || o["n-1"] == nil || o["n-2"] == nil {
		t.Errorf("notes/open: %v; want n-1 and n-2", o)
	}
	for id, n := range o {
		if n.Text != "" || n.Disposition != "" || n.Op != "" {
			t.Errorf("notes/open %s carries text, disposition or op: %+v", id, n)
		}
	}
	h2, _ := collectorOn(t, files{})
	if o := open(t, h2); len(o) != 0 {
		t.Errorf("the default notes/open: %v; want empty", o)
	}
}
