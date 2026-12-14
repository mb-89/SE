package notes

import (
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/msg"
)

// The tests of AB7 (design input T1-T12). The agent and the artifact are fakes: fakeAgent sends each hinted call to
// fakeDB, which keeps versions and refuses as SP8 recorded. The link is made up.

const link = "https://claude.ai/artifact/made-up-notes-link"

// fakeDB is the artifact's database: documents of the collection notes by id.
type fakeDB struct{ docs map[string]doc }

type doc struct {
	version int
	data    map[string]any
}

func newDB() *fakeDB { return &fakeDB{docs: map[string]doc{}} }

// apply runs one ArtifactData call and gives its result text, in the words SP8 recorded.
func (d *fakeDB) apply(call map[string]any) string {
	switch call["action"] {
	case "batch":
		ws, _ := call["writes"].([]any)
		for _, w := range ws {
			e := w.(map[string]any)
			id := e["doc_id"].(string)
			cur, has := d.docs[id]
			pin, pinned := e["if_version"].(float64)
			switch {
			case e["op"] == "set" && has && !pinned:
				return "version_mismatch: notes/" + id + " already exists and this write carried no if_version — nothing was written"
			case e["op"] == "delete" && (!has || !pinned || int(pin) != cur.version):
				return fmt.Sprintf("version_mismatch: the document notes/%s is no longer at version %d — nothing was written", id, int(pin))
			}
		}
		for _, w := range ws {
			e := w.(map[string]any)
			id := e["doc_id"].(string)
			if e["op"] == "delete" {
				delete(d.docs, id)
				continue
			}
			data, _ := e["data"].(map[string]any)
			d.docs[id] = doc{version: d.docs[id].version + 1, data: data}
		}
		return "Database batch committed atomically — " + strconv.Itoa(len(ws)) + " writes"
	case "query", "get":
		var out []map[string]any
		ids := make([]string, 0, len(d.docs))
		for id := range d.docs {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			if call["action"] == "get" && call["doc_id"] != id {
				continue
			}
			x := d.docs[id]
			if q, ok := call["query"].(map[string]any); ok {
				if ws, ok := q["where"].([]any); ok && len(ws) == 1 {
					c := ws[0].([]any)
					if x.data[c[0].(string)] != c[2] {
						continue
					}
				}
			}
			out = append(out, map[string]any{"collection": "notes", "doc_id": id, "version": x.version, "data": x.data})
		}
		b, _ := json.Marshal(map[string]any{"documents": out})
		return string(b)
	}
	return "unknown action"
}

// fakeAgent does what a hint asks: it sends the hinted call to db and gives the PostToolUse event of the result.
// A hint with no call gives no event.
func fakeAgent(t *testing.T, db *fakeDB, chat, hint string) (sio.Event, bool) {
	t.Helper()
	i := strings.Index(hint, "{")
	if i < 0 {
		return sio.Event{}, false
	}
	var call map[string]any
	if err := json.Unmarshal([]byte(hint[i:]), &call); err != nil {
		t.Fatalf("the hint's call is no JSON: %v\n%s", err, hint)
	}
	if call["url"] != link {
		t.Fatalf("the hint's call goes to %v; want the notes artifact", call["url"])
	}
	return post(chat, "ArtifactData", hint[i:], db.apply(call)), true
}

// post gives a PostToolUse event of Claude Code with tool, its input and its result text.
func post(chat, tool, input, result string) sio.Event {
	raw, _ := json.Marshal(map[string]any{"hook_event_name": "PostToolUse", "session_id": chat, "tool_name": tool,
		"tool_input": json.RawMessage(input), "tool_response": result})
	return sio.Event{Dialect: "claude", Kind: "post-tool", Chat: chat, Name: tool, Args: input, Raw: raw}
}

func start(dialect, chat string) sio.Event {
	return sio.Event{Dialect: dialect, Kind: "session-start", Chat: chat}
}

func keep(t *testing.T, b *Binding, id, session, text string) ([]msg.Message, error) {
	t.Helper()
	return b.Answer(&msg.Note{Stamp: msg.Stamp{Type: "note", V: 1}, Op: "keep", ID: id, Session: session, Text: text})
}

func ask(t *testing.T, b *Binding, op, id string) ([]msg.Message, error) {
	t.Helper()
	return b.Answer(&msg.Note{Stamp: msg.Stamp{Type: "note", V: 1}, Op: op, ID: id})
}

// step gives the hint of ev and, when the fake agent acts on it, feeds the result back as the next event.
func step(t *testing.T, b *Binding, db *fakeDB, ev sio.Event) string {
	t.Helper()
	h := b.Hint(ev)
	if e, ok := fakeAgent(t, db, ev.Chat, h); ok {
		b.Seen(e)
	}
	return h
}

// T1, the card: a note outlives its session; a retro on another machine collects and deletes it.
func TestANoteOutlivesItsSession(t *testing.T) {
	db := newDB()
	a := New("brake-test-rig", link)
	if _, err := keep(t, a, "n-000000000001", "s-41", "the rig needs a second sensor"); err != nil {
		t.Fatalf("keep: %v", err)
	}
	step(t, a, db, start("claude", "s-41"))
	if db.docs["n-000000000001"].data["text"] != "the rig needs a second sensor" {
		t.Fatalf("the artifact holds %+v; want the note", db.docs)
	}
	if db.docs["n-000000000001"].data["project"] != "brake-test-rig" {
		t.Errorf("the note carries no project: %+v", db.docs["n-000000000001"].data)
	}
	// Session s-41 ends; machine A is gone. A retro on machine B reads the artifact.
	b := New("brake-test-rig", link)
	b.Refresh()
	step(t, b, db, start("claude", "s-77"))
	r, err := ask(t, b, "return", "n-000000000001")
	if err != nil || r[0].(*msg.Note).Text != "the rig needs a second sensor" || r[0].(*msg.Note).Session != "s-41" {
		t.Fatalf("return on machine B: %v %v; want the note of s-41", r, err)
	}
	if _, err := ask(t, b, "delete", "n-000000000001"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	step(t, b, db, post("s-77", "Bash", `{"command":"go test ./..."}`, "ok"))
	if len(db.docs) != 0 {
		t.Errorf("the artifact still holds %d notes; want none after the retro", len(db.docs))
	}
}

// T2: seven queued notes give one hint with one batch of seven creates, and no second hint in the same step.
func TestOneHintOneBatch(t *testing.T) {
	b := New("p", link)
	b.Hint(start("claude", "s-1"))
	for i := range 7 {
		if _, err := keep(t, b, fmt.Sprintf("n-00000000000%d", i), "s-1", fmt.Sprintf("note %d", i)); err != nil {
			t.Fatal(err)
		}
	}
	h := b.Hint(post("s-1", "Bash", `{"command":"ls"}`, "ok"))
	var call struct {
		Action string           `json:"action"`
		Writes []map[string]any `json:"writes"`
	}
	if err := json.Unmarshal([]byte(h[strings.Index(h+"{", "{"):]), &call); err != nil {
		t.Fatalf("no call in the hint %q: %v", h, err)
	}
	if call.Action != "batch" || len(call.Writes) != 7 {
		t.Fatalf("the call: %s with %d writes; want one batch of 7", call.Action, len(call.Writes))
	}
	for _, w := range call.Writes {
		if w["op"] != "set" || w["if_version"] != nil || w["collection"] != "notes" {
			t.Errorf("a write %v; want a set of a new document in notes, with no pin", w)
		}
	}
	if h2 := b.Hint(sio.Event{Dialect: "claude", Kind: "prompt", Chat: "s-1"}); h2 != "" {
		t.Errorf("a second hint before the agent acted: %q", h2)
	}
}

// T3: a committed batch puts each note into the mirror; return gives its text.
func TestCommittedMarksStored(t *testing.T) {
	db := newDB()
	b := New("p", link)
	keep(t, b, "n-000000000001", "s-1", "one")
	if _, err := ask(t, b, "return", "n-000000000001"); err == nil {
		t.Errorf("return of a queued note answered; want the refusal \"not seen in the notes artifact yet\"")
	}
	step(t, b, db, start("claude", "s-1"))
	r, err := ask(t, b, "return", "n-000000000001")
	if err != nil || r[0].(*msg.Note).Text != "one" {
		t.Errorf("return: %v %v; want the note's text", r, err)
	}
}

// T4: a note the artifact already holds is not written twice; the rest goes in the next hint.
func TestADuplicateIsNotWrittenTwice(t *testing.T) {
	db := newDB()
	db.docs["n-000000000001"] = doc{version: 1, data: map[string]any{"text": "one", "project": "p", "session": "s-1"}}
	b := New("p", link)
	keep(t, b, "n-000000000001", "s-1", "one")
	keep(t, b, "n-000000000002", "s-1", "two")
	step(t, b, db, start("claude", "s-1"))
	if len(db.docs) != 1 {
		t.Fatalf("the refused batch wrote: %v", db.docs)
	}
	h := step(t, b, db, post("s-1", "Bash", `{}`, "ok"))
	if strings.Contains(h, "n-000000000001") || !strings.Contains(h, "n-000000000002") {
		t.Errorf("the next hint %q; want only n-000000000002", h)
	}
	if len(db.docs) != 2 || db.docs["n-000000000001"].version != 1 {
		t.Errorf("the artifact: %v; want both notes, the first unchanged", db.docs)
	}
}

// T5: a delete carries the mirror's version; a stale pin gives a Q5 refusal and the note stays.
func TestDeleteIsPinned(t *testing.T) {
	db := newDB()
	b := New("p", link)
	keep(t, b, "n-000000000001", "s-1", "one")
	step(t, b, db, start("claude", "s-1"))
	db.docs["n-000000000001"] = doc{version: 2, data: db.docs["n-000000000001"].data} // another session changed it
	if _, err := ask(t, b, "delete", "n-000000000001"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	h := step(t, b, db, post("s-1", "Bash", `{}`, "ok"))
	if !strings.Contains(h, `"if_version":1`) {
		t.Errorf("the delete %q; want it pinned to version 1", h)
	}
	if _, ok := db.docs["n-000000000001"]; !ok {
		t.Fatalf("a stale pin deleted the note")
	}
	_, err := ask(t, b, "delete", "n-000000000001")
	var r *msg.Refusal
	if !asRefusal(err, &r) || !strings.Contains(r.Cause, "changed") || r.Remedy == "" {
		t.Errorf("the next delete: %v; want a Q5 refusal that the note changed", err)
	}
}

// T6: no link, or a harness that is not Claude Code: keep is refused "no artifacts here".
func TestNoArtifactRefuses(t *testing.T) {
	b := New("p", "")
	b.Hint(start("claude", "s-1"))
	b.Hint(post("s-1", "Bash", `{}`, "ok"))
	b.Hint(post("s-1", "Bash", `{}`, "ok"))
	b.Hint(post("s-1", "Bash", `{}`, "ok"))
	_, err := keep(t, b, "n-000000000001", "s-1", "one")
	var r *msg.Refusal
	if !asRefusal(err, &r) || r.Cause != "no artifacts here" || r.Remedy != "keep the note with notes/local" {
		t.Errorf("keep with no link found: %v; want the contract's refusal", err)
	}
}

// T7: a probe the agent does not act on marks the session local; no further hint.
func TestIgnoredHintsMarkLocal(t *testing.T) {
	b := New("p", link)
	keep(t, b, "n-000000000001", "s-1", "one")
	if h := b.Hint(start("claude", "s-1")); h == "" {
		t.Fatalf("no probe at the start")
	}
	for range 3 {
		b.Hint(post("s-1", "Bash", `{}`, "ok"))
	}
	keep(t, b, "n-000000000002", "s-1", "two")
	for range 5 {
		if h := b.Hint(post("s-1", "Bash", `{}`, "ok")); h != "" {
			t.Fatalf("a hint after the ignored probe: %q", h)
		}
	}
}

// T8: the artifact is found by its title; with two, nothing is saved and the person is told once.
func TestFindTheArtifactByTitle(t *testing.T) {
	var saved []string
	b := New("p", "")
	b.OnLink = func(l string) { saved = append(saved, l) }
	h := b.Hint(start("claude", "s-1"))
	if !strings.Contains(h, `"action":"list"`) {
		t.Fatalf("the first hint %q; want an Artifact list", h)
	}
	b.Seen(post("s-1", "Artifact", `{"action":"list"}`,
		"1. SE notes — "+link+" — updated today\n2. Brake rig plan — https://claude.ai/artifact/other — updated today"))
	if len(saved) != 1 || saved[0] != link || b.Link() != link {
		t.Errorf("saved %v, link %q; want the one SE notes link", saved, b.Link())
	}

	c := New("p", "")
	c.OnLink = func(l string) { saved = append(saved, l) }
	c.Hint(start("claude", "s-2"))
	c.Seen(post("s-2", "Artifact", `{"action":"list"}`,
		"1. SE notes — https://claude.ai/artifact/a1\n2. SE notes — https://claude.ai/artifact/a2"))
	if len(saved) != 1 || c.Link() != "" {
		t.Errorf("two SE notes artifacts: saved %v, link %q; want nothing saved", saved, c.Link())
	}
	told := 0
	for range 4 {
		if strings.Contains(c.Hint(post("s-2", "Bash", `{}`, "ok")), "two artifacts") {
			told++
		}
	}
	if told != 1 {
		t.Errorf("told the person %d times; want once", told)
	}
}

// T9: a hint holds only notes of the session's own project.
func TestAHintHoldsOneProject(t *testing.T) {
	b := New("p", link)
	keep(t, b, "n-000000000001", "s-1", "a note of p")
	h := b.Hint(start("claude", "s-1"))
	if !strings.Contains(h, `"project":"p"`) || strings.Contains(h, `"project":"q"`) {
		t.Errorf("the hint %q; want only project p", h)
	}
}

// T10: the hint for five notes of 80 characters is at most 450 tokens (characters / 4).
func TestHintCost(t *testing.T) {
	b := New("brake-test-rig", link)
	for i := range 5 {
		keep(t, b, fmt.Sprintf("n-00000000000%d", i), "s-41", strings.Repeat("x", 79)+strconv.Itoa(i))
	}
	h := b.Hint(start("claude", "s-41"))
	if tokens := len(h) / 4; tokens > 450 || tokens == 0 {
		t.Errorf("the hint costs about %d tokens; want 1 to 450\n%s", tokens, h)
	}
}

// T11: the package writes no file: it imports no door to the disk.
func TestNoTextOnDisk(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		pf, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, im := range pf.Imports {
			p, _ := strconv.Unquote(im.Path.Value)
			if p == "os" || p == "io/ioutil" || strings.HasPrefix(p, "se/internal/io/") {
				t.Errorf("%s imports %s: the notes would reach the disk", f, p)
			}
		}
	}
	_ = os.Getenv
}

// T12 (bless): no artifact tools degrade to local, with no hint, no error and no message to the person.
func TestNoArtifactToolsDegrades(t *testing.T) {
	b := New("p", link)
	if h := b.Hint(start("copilot", "c-1")); h != "" {
		t.Errorf("a Copilot session got a hint: %q", h)
	}
	_, err := keep(t, b, "n-000000000001", "c-1", "one")
	var r *msg.Refusal
	if !asRefusal(err, &r) || r.Cause != "no artifacts here" {
		t.Errorf("keep in a Copilot session: %v; want \"no artifacts here\"", err)
	}
	if h := b.Hint(sio.Event{Dialect: "copilot", Kind: "post-tool", Chat: "c-1", Name: "bash"}); h != "" {
		t.Errorf("a Copilot session got a hint later: %q", h)
	}

	// Claude Code with no artifact tools: the probe is ignored; after three tool results the session is local.
	keep(t, b, "n-000000000002", "s-2", "two")
	if h := b.Hint(start("claude", "s-2")); h == "" {
		t.Fatalf("no probe")
	}
	for range 3 {
		if h := b.Hint(post("s-2", "Bash", `{}`, "ok")); h != "" {
			t.Fatalf("a second hint: %q", h)
		}
	}
	_, err = keep(t, b, "n-000000000003", "s-2", "three")
	if !asRefusal(err, &r) || r.Cause != "no artifacts here" {
		t.Errorf("keep after the ignored probe: %v; want \"no artifacts here\"", err)
	}
	for range 3 {
		if h := b.Hint(post("s-2", "Bash", `{}`, "ok")); h != "" {
			t.Errorf("a hint after the session went local: %q", h)
		}
	}
}

// TestALocalNoteMovesThroughAnotherSession: a note of a Copilot session is queued once a Claude Code session is
// open, and that session writes it (LN1.2 S4).
func TestALocalNoteMovesThroughAnotherSession(t *testing.T) {
	db := newDB()
	b := New("p", link)
	b.Hint(start("copilot", "c-1"))
	b.Hint(start("claude", "s-2"))
	if _, err := keep(t, b, "n-000000000001", "c-1", "one"); err != nil {
		t.Fatalf("keep of the Copilot note with a Claude Code session open: %v", err)
	}
	step(t, b, db, post("s-2", "Bash", `{}`, "ok"))
	if db.docs["n-000000000001"].data["session"] != "c-1" {
		t.Errorf("the artifact holds %v; want the note of c-1", db.docs)
	}
}

// TestLinkFrom: the environment wins over the user setting; neither gives "".
func TestLinkFrom(t *testing.T) {
	set := []msg.Message{&msg.Settings{Key: LinkSetting, Value: "https://claude.ai/artifact/from-settings"}}
	if l := LinkFrom(map[string]string{LinkVar: link}, set); l != link {
		t.Errorf("env and setting: %q; want the env", l)
	}
	if l := LinkFrom(nil, set); l != "https://claude.ai/artifact/from-settings" {
		t.Errorf("setting only: %q", l)
	}
	if l := LinkFrom(nil, nil); l != "" {
		t.Errorf("neither: %q; want none", l)
	}
}

func asRefusal(err error, r **msg.Refusal) bool {
	x, ok := err.(*msg.Refusal)
	*r = x
	return ok
}
