package lsp

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/testkit/hubkit"
)

const pumpItem = `template: {name: "pump", version: "1.0.0", home: "front-matter"}

#Pump: {
	id!: string & =~"^[A-Z]+[0-9]+$"
	title!: string & !=""
	template?: string
	verification!: "test" | "inspection"
}
`

const (
	good = "---\nid: F1\ntitle: Pump\nverification: test\ntemplate: pump\n---\n\nText.\n"
	bad  = "---\nid: F1\ntitle: 7\ncolor: red\ntemplate: pump\n---\n\nText.\n"
)

// world is a server with workspaces in memory, by their top folder.
type world struct {
	t     *testing.T
	s     *Server
	clock *clock.Fake
	hubs  map[string]*hubkit.Hub
	asks  []string // the folders that the server asked for
}

func newWorld(t *testing.T, tops ...string) *world {
	t.Helper()
	tree := projectTemplates(t)
	w := &world{t: t, clock: clock.NewFake(time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)), hubs: map[string]*hubkit.Hub{}}
	for _, top := range tops {
		w.hubs[top] = hubkit.New(t, "sentinel")
	}
	w.s = New(Options{Version: "9.9", Clock: w.clock, Catalog: names(t),
		At: func(dir string) (Place, bool, bool) {
			w.asks = append(w.asks, dir)
			for top, h := range w.hubs {
				if dir == top || strings.HasPrefix(dir, top+"/") {
					return Place{Top: top, Hub: h.Hub(), Files: tree}, true, true
				}
			}
			return Place{}, false, false
		}})
	t.Cleanup(w.s.Close)
	return w
}

// finds makes fs the findings that the element keeps in the workspace.
func (w *world) finds(top, name string, fs ...msg.Finding) {
	w.t.Helper()
	ms := make([]msg.Message, len(fs))
	for i := range fs {
		ms[i] = &fs[i]
	}
	w.hubs[top].GivenMessages(name, ms...)
}

func finding(rule, severity, p string, line int, cause string) msg.Finding {
	return msg.Finding{Type: "finding", V: msg.Version("finding"), ID: fmt.Sprintf("%s@%s:%d", rule, p, line), Rule: rule, Severity: severity, Path: p, Line: line,
		Cause: cause, Expectation: "e", Remedy: "do it", Link: "se help " + rule}
}

// editor is one editor with its session.
type editor struct {
	w  *world
	id string
}

// post sends one post and gives the answer. The wait is a hang guard.
func (e editor) post(wait, end bool, ms ...string) reply {
	e.w.t.Helper()
	raw := []json.RawMessage{}
	for _, m := range ms {
		raw = append(raw, json.RawMessage(m))
	}
	b, _ := json.Marshal(post{Messages: raw, Wait: wait, Close: end})
	got := make(chan []byte, 1)
	go func() { got <- e.w.s.Route(e.id, b, nil) }()
	var r reply
	select {
	case b := <-got:
		if err := json.Unmarshal(b, &r); err != nil {
			e.w.t.Fatalf("%s: %v", b, err)
		}
	case <-time.After(10 * time.Second):
		e.w.t.Fatalf("no answer to %v", ms)
	}
	return r
}

func text(m string, uri, text string, version int) string {
	doc := map[string]any{"uri": uri, "version": version}
	params := map[string]any{"textDocument": doc}
	switch m {
	case "didOpen":
		doc["languageId"], doc["text"] = "markdown", text
	case "didChange":
		params["contentChanges"] = []map[string]string{{"text": text}}
	}
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "method": "textDocument/" + m, "params": params})
	return string(b)
}

const ready = `{"jsonrpc":"2.0","method":"initialized","params":{}}`

func begin(folders ...string) string {
	var fs []map[string]string
	for _, f := range folders {
		fs = append(fs, map[string]string{"uri": f})
	}
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{"workspaceFolders": fs}})
	return string(b)
}

// open begins a session of an editor with the folders, and gives what the editor hears first.
func (w *world) open(id string, folders ...string) (editor, []string) {
	w.t.Helper()
	e := editor{w, id}
	r := e.post(true, false, begin(folders...), ready)
	if !r.Known || len(r.Messages) == 0 || !strings.Contains(string(r.Messages[0]), `"capabilities"`) {
		w.t.Fatalf("initialize: %+v", r)
	}
	return e, told(r)[1:]
}

// told gives each message as "<uri>: <severity> <line> <code>, ..."; any other message as it is.
func told(r reply) []string {
	var out []string
	for _, b := range r.Messages {
		var m struct {
			Method string
			Params struct {
				URI         string
				Diagnostics []diagnostic
			}
		}
		_ = json.Unmarshal(b, &m)
		if m.Method != "textDocument/publishDiagnostics" {
			out = append(out, string(b))
			continue
		}
		var ds []string
		for _, d := range m.Params.Diagnostics {
			ds = append(ds, fmt.Sprintf("%d %d %s", d.Severity, d.Range.Start.Line, d.Code))
		}
		out = append(out, m.Params.URI+": "+strings.Join(ds, ", "))
	}
	return out
}

func (w *world) want(when string, got []string, want ...string) {
	w.t.Helper()
	if !slices.Equal(got, want) {
		w.t.Errorf("%s\n got  %q\n want %q", when, got, want)
	}
}

// L1 (F44.e): the file on disk is good, and the text in the editor has a wrong value, an unknown field and a missing one. L2:
// the good text clears them.
func TestBadItemShowsFindingBeforeSave(t *testing.T) {
	w := newWorld(t, "/w")
	e, _ := w.open("a", "file:///w")
	const uri = "file:///w/docs/F1.md"
	r := e.post(true, false, text("didOpen", uri, bad, 1))
	w.want("the bad text", told(r), uri+": 1 0 itm-007, 1 2 itm-005, 1 3 itm-006")
	if s := string(r.Messages[0]); !strings.Contains(s, `"version":1`) || !strings.Contains(s, `"source":"se"`) ||
		!strings.Contains(s, `"range":{"start":{"line":3,"character":0},"end":{"line":3,"character":10}}`) {
		t.Errorf("the form of a diagnostic: %s", s)
	}
	w.want("the good text", told(e.post(true, false, text("didChange", uri, good, 2))), uri+": ")
	w.want("no YAML", told(e.post(true, false, text("didChange", uri, "---\nid: [\n---\n", 3))), uri+": 1 0 itm-003")
	w.want("closed with no save", told(e.post(true, false, text("didClose", uri, "", 0))), uri+": ")
}

// L3: a finding that the daemon writes reaches the editor with no message from it, and goes in the same way.
func TestDaemonFindingShownAndClosed(t *testing.T) {
	w := newWorld(t, "/w")
	w.finds("/w", "findings/sentinel", finding("doc-001", "warning", "docs/a b.md", 3, "a"), finding("se-006", "warning", "se state", 0, "b"),
		finding("trc-001", "warning", "the code", 0, "c"))
	e, first := w.open("a", "file:///w")
	w.want("what stands already", first, "file:///w/docs/a%20b.md: 2 2 doc-001")
	w.finds("/w", "findings/sentinel", finding("doc-001", "warning", "docs/a b.md", 3, "a"), finding("trc-002", "error", "x.py", 1, "d"))
	r := e.post(true, false)
	w.want("one more", told(r), "file:///w/x.py: 1 0 trc-002")
	if s := string(r.Messages[0]); !strings.Contains(s, `"message":"d\ndo it"`) || !strings.Contains(s, `"character":2147483647`) {
		t.Errorf("the message: %s", s)
	}
	w.finds("/w", "findings/sentinel")
	w.want("none", told(e.post(true, false)), "file:///w/docs/a%20b.md: ", "file:///w/x.py: ")
}

// L4: the check of the text stands in place of the same check of the saved file; the other findings stay.
func TestTextReplacesSavedItemFindings(t *testing.T) {
	w := newWorld(t, "/w")
	w.finds("/w", "findings/sentinel", finding("doc-003", "info", "docs/F1.md", 7, "long"))
	w.finds("/w", "findings/items", finding("itm-007", "error", "docs/F1.md", 1, "gone"))
	const uri = "file:///w/docs/F1.md"
	e, first := w.open("a", "file:///w")
	w.want("the saved file", first, uri+": 1 0 itm-007, 3 6 doc-003")
	w.want("the text is good", told(e.post(true, false, text("didOpen", uri, good, 1))), uri+": 3 6 doc-003")
	w.want("closed again", told(e.post(true, false, text("didClose", uri, "", 0))), uri+": 1 0 itm-007, 3 6 doc-003")

	// The text check leaves an unknown template to the daemon, so what the daemon says of it stays while the file is open.
	w.finds("/w", "findings/items", finding("itm-004", "error", "docs/F1.md", 5, "pump"))
	const both = uri + ": 1 4 itm-004, 3 6 doc-003"
	w.want("a template that nobody knows", told(e.post(true, false)), both)
	w.want("the same, open", told(e.post(true, false, text("didOpen", uri, good, 1))), both)

	// A facet that is wrong in the saved file is wrong until the text says otherwise, and it is told once.
	w.finds("/w", "findings/items", finding("itm-025", "error", "docs/F1.md", 5, "facet"))
	w.want("a facet that the text has repaired", told(e.post(true, false)), uri+": 3 6 doc-003")
}

// F44.e: a fault in the facets of a requirement is one of its text too: the finding of the saved file goes with its repair, and
// never stands beside the new one.
func TestTextReplacesTheSavedFacetFinding(t *testing.T) {
	w := newWorld(t, "/w")
	const uri, head = "file:///w/docs/F1.md", "---\nid: F1\ntitle: One\nstatement: 'SE shall:'\nfacets:\n"
	const tail = "template: requirement\nstatus: done\nkind: functional\nphases: [\"5a\"]\nwhy: So\ntraces: [every]\n---\n"
	w.finds("/w", "findings/items", finding("itm-025", "error", "docs/F1.md", 5, "the letter b after c"))
	e, first := w.open("a", "file:///w")
	w.want("the saved file", first, uri+": 1 4 itm-025")
	wrong := head + "  - {letter: b, name: B, text: one, verification: {methods: [test], pass: Test}}\n  - {letter: a, name: A, text: two, verification: {methods: [test], pass: Test}}\n" + tail
	w.want("still wrong", told(e.post(true, false, text("didOpen", uri, wrong, 1))), uri+": 1 4 itm-025")
	right := head + "  - {letter: a, name: A, text: one, verification: {methods: [test], pass: Test}}\n  - {letter: b, name: B, text: two, verification: {methods: [test], pass: Test}}\n" + tail
	w.want("repaired", told(e.post(true, false, text("didChange", uri, right, 2))), uri+": ")
}

// F44.e, chk-116: an entry of the register shows what is wrong while a person writes it. What the project had at its last push stays
// the warning that the saved file has.
func TestARiskShowsFindingBeforeSave(t *testing.T) {
	w := newWorld(t, "/w")
	const uri, head = "file:///w/raid/R1.md", "---\nid: R1\ntemplate: se-std/item/raid\ntype: risk\nprobability: 2\n"
	e, _ := w.open("a", "file:///w")
	w.want("a field less", told(e.post(true, false, text("didOpen", uri, head+"impact: 5\n---\n\nIt breaks\n", 1))), uri+": 1 0 chk-116")
	w.want("right", told(e.post(true, false, text("didChange", uri, head+"impact: 5\ntripwire: a sign\n---\n\nIt breaks\n", 2))), uri+": ")
	w.want("another folder", told(e.post(true, false, text("didOpen", "file:///w/a.md", head+"impact: 9\n---\n", 1),
		text("didOpen", uri, head+"impact: 9\ntripwire: a sign\n---\n\nIt breaks\n", 3))), uri+": 1 5 chk-116")
	saved := finding("chk-116", "warning", "raid/R1.md", 6, "the field impact is 9")
	w.finds("/w", "findings/sentinel", saved)
	w.want("it stood there at the last push", told(e.post(true, false)), uri+": 2 5 chk-116")
	w.want("one more", told(e.post(true, false, text("didChange", uri, strings.Replace(head, "2", "7", 1)+"impact: 9\ntripwire: a sign\n---\n\nIt breaks\n", 4))), uri+": 1 4 chk-116, 2 5 chk-116")
}

// L5: many editors with many folders: each hears of its own workspaces, also from a folder below the top. The end of one
// leaves the watch of the other.
func TestManySessionsAndWorkspaces(t *testing.T) {
	w := newWorld(t, "/a", "/b", "/c")
	a, _ := w.open("a", "file:///a", "file:///b/sub")
	b, _ := w.open("b", "file:///b", "file:///c", "file:///nowhere")
	w.finds("/b", "findings/sentinel", finding("doc-001", "warning", "x.md", 1, "b"))
	for name, e := range map[string]editor{"a": a, "b": b} {
		w.want("both show /b: "+name, told(e.post(true, false)), "file:///b/x.md: 2 0 doc-001")
	}
	a.post(false, true)
	if n := len(w.s.spaces); n != 2 {
		t.Errorf("%d workspaces after the end of a; want /b and /c", n)
	}
	w.finds("/b", "findings/sentinel")
	w.want("b goes on", told(b.post(true, false)), "file:///b/x.md: ")
	if r := a.post(true, false); r.Known {
		t.Error("the ended session is known")
	}
	if n := slices.Index(w.asks, "/nowhere"); n < 0 || slices.Contains(w.asks[n+1:], "/nowhere") {
		t.Errorf("the folder of no repository was asked for again: %v", w.asks)
	}
}

// L6: after a restart of the daemon the session is not known, and only initialize begins one.
func TestUnknownSession(t *testing.T) {
	w := newWorld(t, "/w")
	e := editor{w, "x"}
	if r := e.post(true, false, text("didOpen", "file:///w/a.md", bad, 1)); r.Known {
		t.Errorf("%+v", r)
	}
}

// L7: the protocol from its begin to its end; and a session whose editor is gone ends by itself.
func TestLifecycle(t *testing.T) {
	w := newWorld(t, "/w")
	e := editor{w, "a"}
	r := e.post(true, false, begin("file:///w"))
	if want := `{"jsonrpc":"2.0","id":1,"result":{"capabilities":{"textDocumentSync":{"openClose":true,"change":1,"save":true},"completionProvider":{"triggerCharacters":[" ","/",".","["]}},"serverInfo":{"name":"se","version":"9.9"}}}`; string(r.Messages[0]) != want {
		t.Errorf("initialize\n got  %s\n want %s", r.Messages[0], want)
	}
	for ask, want := range map[string]string{
		`{"jsonrpc":"2.0","id":"s","method":"shutdown"}`:           `{"jsonrpc":"2.0","id":"s","result":null}`,
		`{"jsonrpc":"2.0","id":7,"method":"textDocument/rename"}`:  `{"jsonrpc":"2.0","id":7,"error":{"code":-32601,"message":"SE's language server does not know textDocument/rename"}}`,
		`{"jsonrpc":"2.0","id":8,"method":"x","params":[1, 2, 3]}`: `{"jsonrpc":"2.0","id":8,"error":{"code":-32601,"message":"SE's language server does not know x"}}`,
	} {
		if r := e.post(true, false, `{"jsonrpc":"2.0","method":"$/unknown"}`, ask); len(r.Messages) != 1 || string(r.Messages[0]) != want {
			t.Errorf("%s\n got  %s\n want %s", ask, r.Messages, want)
		}
	}
	e.post(false, false, `{"jsonrpc":"2.0","method":"exit"}`)
	if r := e.post(false, false); r.Known {
		t.Error("known after exit")
	}

	quiet, _ := w.open("quiet", "file:///w")
	held := func() bool { w.s.mu.Lock(); defer w.s.mu.Unlock(); return w.s.sessions["quiet"] != nil }
	w.clock.Advance(Idle - time.Second)
	quiet.post(false, false)
	for range 50 { // the time of the session begins again with each post
		w.clock.Advance(time.Second)
		time.Sleep(time.Millisecond)
	}
	if !held() {
		t.Fatal("ended after a post")
	}
	for range 5000 {
		if !held() {
			return
		}
		w.clock.Advance(time.Second)
		time.Sleep(time.Millisecond)
	}
	t.Error("a session with no post did not end")
}

// L8: an item that names a template which SE does not have is not marked: se check does not mark it either.
func TestAnUnknownTemplateIsNotMarked(t *testing.T) {
	w := newWorld(t, "/w")
	e, _ := w.open("a", "file:///w")
	odd := strings.Replace(bad, "template: pump", "template: note", 1)
	e.post(false, false, text("didOpen", "file:///w/a.md", odd, 1))
	w.finds("/w", "findings/sentinel", finding("doc-001", "warning", "a.md", 2, "b"))
	w.want("the daemon's only", told(e.post(true, false)), "file:///w/a.md: 2 1 doc-001")
}

// The daemon ends: a post that waits hears it at once, so the door does not wait for it.
func TestCloseEndsTheWait(t *testing.T) {
	w := newWorld(t, "/w")
	e, _ := w.open("a", "file:///w")
	done := make(chan reply, 1)
	go func() { done <- e.post(true, false) }()
	time.Sleep(20 * time.Millisecond)
	w.s.Close()
	if r := <-done; r.Known {
		t.Errorf("%+v", r)
	}
	if r := e.post(false, false, begin("file:///w")); r.Known {
		t.Error("a session began after the end")
	}
}

// An editor writes the URI of a file in its own way: the file has one list of diagnostics under it.
func TestTheURIOfTheEditor(t *testing.T) {
	w := newWorld(t, "C:/Work")
	w.finds("C:/Work", "findings/sentinel", finding("doc-001", "warning", "a.md", 1, "a"))
	e, first := w.open("a", "file:///C%3A/Work")
	w.want("before it is open", first, "file:///C%3A/Work/a.md: 2 0 doc-001")
	w.want("open", told(e.post(true, false, text("didOpen", "file:///c%3A/work/a.md", "text\n", 1))), "file:///C%3A/Work/a.md: ", "file:///c%3A/work/a.md: 2 0 doc-001")
}

// The place of a file in its workspace: Windows takes a letter in any case.
func TestBelow(t *testing.T) {
	for _, c := range []struct{ top, file, want string }{{"/w", "/w/a.md", "a.md"}, {"/w", "/wx/a.md", ""}, {"/w", "/W/a.md", ""}, {"C:/w", "c:/W/a.md", "a.md"}, {"/w", "/w", ""}} {
		if got, ok := below(c.top, c.file); got != c.want || ok != (c.want != "") {
			t.Errorf("below(%s, %s) = %q %v", c.top, c.file, got, ok)
		}
	}
}
