package items

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"se/internal/hub"
	"se/internal/hub/fakehub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/git"
	"se/internal/io/osdoor"
	"se/internal/io/statedir"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/vc"
)

// world is a project on the git fake, the real bus on the fake machine, with the vc element answering vc/read
// and a log stand-in answering log/append. It records every ask.
type world struct {
	t     *testing.T
	tree  *files.Fake
	git   *git.Fake
	store *statedir.Fake
	port  sio.HubPort
	bus   *hub.Bus // IT1.2: a reader of items/changed opens its port here

	mu   sync.Mutex
	asks []*msg.Request
	logs []*msg.Log
}

func newWorld(t *testing.T) *world {
	t.Helper()
	return newWorldWith(t, files.Default())
}

// newWorldWith gives a world whose files fake has the owner table owners (IT1.2: the table of items/put).
func newWorldWith(t *testing.T, owners files.Owners) *world {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: owners, Repo: "/r"})
	g := git.NewFake(tree)
	g.Init("main")
	c := clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))
	b, err := hub.Open(hub.NewFake(c), c, "test", hub.Embedded(), hub.Options{Wait: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	w := &world{t: t, tree: tree, git: g, store: statedir.NewFake(), bus: b}
	if w.port, err = b.Port("items"); err != nil {
		t.Fatal(err)
	}
	vcPort, err := b.Port("vc")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := vcPort.Answer("vc/read", func(ask msg.Message) ([]msg.Message, error) {
		w.mu.Lock()
		w.asks = append(w.asks, ask.(*msg.Request))
		w.mu.Unlock()
		data, err := msg.Encode(ask)
		if err != nil {
			return nil, err
		}
		m, err := vc.Serve(g, data)
		if err != nil {
			return nil, err
		}
		return []msg.Message{m}, nil
	}); err != nil {
		t.Fatal(err)
	}
	logPort, err := b.Port("log")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := logPort.Answer("log/append", func(ask msg.Message) ([]msg.Message, error) {
		w.mu.Lock()
		w.logs = append(w.logs, ask.(*msg.Log))
		w.mu.Unlock()
		return []msg.Message{&msg.Answer{}}, nil
	}); err != nil {
		t.Fatal(err)
	}
	return w
}

func (w *world) opts() Options {
	return Options{Port: w.port, Tree: w.tree, Store: w.store, Root: "/r", Session: "s-41"}
}

func (w *world) seed(p, text string) {
	w.t.Helper()
	if err := w.tree.Seed(p, []byte(text)); err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) commit() string {
	w.t.Helper()
	id, err := w.git.CommitAll("change", false)
	if err != nil {
		w.t.Fatal(err)
	}
	return id
}

func (w *world) start() (*Index, Stats) {
	w.t.Helper()
	x, s, err := Start(w.opts())
	if err != nil {
		w.t.Fatalf("Start: %v", err)
	}
	return x, s
}

// reset forgets the asks so far.
func (w *world) reset() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.asks, w.logs = nil, nil
}

// ops gives the op of each vc/read ask so far.
func (w *world) ops() []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	var out []string
	for _, a := range w.asks {
		op, _ := a.Args["op"].(string)
		out = append(out, op)
	}
	return out
}

func count(ops []string, op string) int {
	n := 0
	for _, o := range ops {
		if o == op {
			n++
		}
	}
	return n
}

func item(id, title, more string) string {
	return "---\nid: " + id + "\ntitle: " + title + "\ntemplate: requirement\n---\n# " + id + "\n\n" + more + "\n"
}

func sum(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// T5: a cold start indexes each Markdown file from Git, and the changed ones from the working tree.
func TestColdStartIndexesEachMarkdownFile(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/F12.md", item("F12", "Old title", "See [[F13]]."))
	w.seed("docs/F13.md", item("F13", "Links", "Back to [[docs/F12]]."))
	w.seed("docs/plain.md", "# Plain\n\nNo front matter, a link to [[F12]].\n")
	w.seed("docs/bad.md", "---\nid: [unclosed\n---\nbody\n")
	w.seed("main.go", "package main\n")
	w.commit()
	edited := item("F12", "New title", "See [[F13]] and [[F14]].")
	w.seed("docs/F12.md", edited)
	w.seed("docs/F14.md", item("F14", "Untracked", ""))
	w.seed(".se/sessions/s-41.md", item("S", "local", ""))

	x, s := w.start()
	if !s.Rebuilt || s.Items != 5 || x.Len() != 5 {
		t.Errorf("stats %+v, Len %d; want a build of 5 items", s, x.Len())
	}
	e, ok := x.Get("docs/F12.md")
	if !ok || e.Fields["title"] != "New title" || e.ID != "F12" || e.Template != "requirement" || e.Hash != sum(edited) {
		t.Errorf("docs/F12.md: %+v %v; want the edit of the working tree, id F12, template requirement, its hash", e, ok)
	}
	if want := []string{"F13", "F14"}; !reflect.DeepEqual(e.Links, want) {
		t.Errorf("links of docs/F12.md: %v; want %v", e.Links, want)
	}
	if !strings.Contains(e.Body, "# F12") || strings.Contains(e.Body, "title:") {
		t.Errorf("body of docs/F12.md: %q; want the text after the front matter", e.Body)
	}
	if e, ok := x.Get("docs/F14.md"); !ok || e.Fields["title"] != "Untracked" {
		t.Errorf("the untracked docs/F14.md: %+v %v", e, ok)
	}
	if e, ok := x.Get("docs/plain.md"); !ok || e.ID != "plain" || len(e.Fields) != 0 || !slices.Equal(e.Links, []string{"F12"}) {
		t.Errorf("docs/plain.md: %+v %v; want id plain, no fields, the link F12", e, ok)
	}
	if e, ok := x.Get("docs/bad.md"); !ok || e.Problem == "" || e.ID != "bad" {
		t.Errorf("docs/bad.md: %+v %v; want an item with the YAML problem", e, ok)
	}
	for _, p := range []string{"main.go", ".se/sessions/s-41.md"} {
		if _, ok := x.Get(p); ok {
			t.Errorf("%s is indexed", p)
		}
	}
	if e, ok := x.ByID("F13"); !ok || e.Path != "docs/F13.md" {
		t.Errorf("ByID(F13): %+v %v", e, ok)
	}
	ops := w.ops()
	if count(ops, "log") != 1 || count(ops, "files") != 1 || count(ops, "changed") != 1 || count(ops, "show") != 3 {
		t.Errorf("vc/read ops %v; want one log, files and changed, and a show per unchanged Markdown file (3)", ops)
	}
}

// T6: the index is saved in the state folder, never in the repository.
func TestSavedInTheStateFolder(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/F12.md", item("F12", "One", ""))
	head := w.commit()
	before := w.tree.Snapshot()
	w.start()
	if after := w.tree.Snapshot(); !reflect.DeepEqual(before, after) {
		t.Errorf("the start wrote into the repository: %d files before, %d after", len(before), len(after))
	}
	data, err := w.store.Read(File)
	if err != nil {
		t.Fatalf("the saved index: %v", err)
	}
	var saved struct {
		Version int     `json:"version"`
		Root    string  `json:"root"`
		Base    string  `json:"base"`
		Entries []Entry `json:"entries"`
	}
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if saved.Version != Version || saved.Root != "/r" || saved.Base != head || len(saved.Entries) != 1 {
		t.Errorf("saved: version %d root %q base %q, %d entries; want %d, /r, %s, 1", saved.Version, saved.Root,
			saved.Base, len(saved.Entries), Version, head)
	}
	o := osdoor.NewFake("linux")
	o.SetEnv("HOME", "/home/p")
	if got, err := Folder(o, "ws-1"); err != nil || got != "/home/p/.local/state/se/ws-1/items" {
		t.Errorf("Folder: %q %v", got, err)
	}
}

// T7 (the card): a restart reconciles: it rereads only what moved, and ends equal to a fresh build.
func TestRestartReconciles(t *testing.T) {
	w := newWorld(t)
	for i := range 10 {
		w.seed(fmt.Sprintf("docs/I%d.md", i), item(fmt.Sprintf("I%d", i), "Item", ""))
	}
	w.commit()
	w.start()

	w.reset()
	x, s := w.start()
	if s.Rebuilt || s.Read != 0 || x.Len() != 10 {
		t.Errorf("a restart with no change: %+v, Len %d; want a reconcile with 0 reads of 10 items", s, x.Len())
	}
	if ops := w.ops(); !slices.Equal(ops, []string{"changed"}) {
		t.Errorf("vc/read ops of a reconcile: %v; want [changed]", ops)
	}

	w.seed("docs/I0.md", item("I0", "Committed change", ""))
	w.tree.Delete("docs/I1.md")
	w.commit()
	w.seed("docs/I2.md", item("I2", "Edited, not committed", ""))
	w.seed("docs/new.md", item("N", "New", ""))
	w.tree.Delete("docs/I3.md")
	w.reset()
	x, s = w.start()
	if s.Rebuilt || s.Read != 5 {
		t.Errorf("a restart after five changes: %+v; want a reconcile with 5 reads", s)
	}
	if ops := w.ops(); count(ops, "show") != 0 || count(ops, "files") != 0 {
		t.Errorf("vc/read ops of a reconcile: %v; want no show and no files", ops)
	}
	equalFresh(t, w, x)

	// An edit put back: the saved working-tree path is read again, and the item is the committed one.
	w.seed("docs/I2.md", item("I2", "Item", ""))
	w.reset()
	x, s = w.start()
	if s.Rebuilt || s.Read != 5 {
		t.Errorf("a restart after an edit was put back: %+v; want a reconcile that rereads the 5 working-tree paths", s)
	}
	equalFresh(t, w, x)
}

// equalFresh checks that x equals a fresh build of the same tree.
func equalFresh(t *testing.T, w *world, x *Index) {
	t.Helper()
	o := w.opts()
	o.Store = statedir.NewFake()
	fresh, s, err := Start(o)
	if err != nil || !s.Rebuilt {
		t.Fatalf("the fresh build: %+v %v", s, err)
	}
	if got, want := x.All(), fresh.All(); !reflect.DeepEqual(got, want) {
		t.Errorf("the reconciled index differs from a fresh build:\n%v\nwant\n%v", paths(got), paths(want))
		for i := range min(len(got), len(want)) {
			if !reflect.DeepEqual(got[i], want[i]) {
				t.Errorf("first difference: %+v\nwant %+v", got[i], want[i])
				break
			}
		}
	}
}

func paths(es []Entry) []string {
	var out []string
	for _, e := range es {
		out = append(out, e.Path+" "+e.Hash[:min(8, len(e.Hash))])
	}
	return out
}

// T8: a restart rebuilds when the saved index cannot be trusted.
func TestRestartRebuilds(t *testing.T) {
	saved := func(version int, root, base string) string {
		b, _ := json.Marshal(map[string]any{"version": version, "root": root, "base": base, "entries": []Entry{}})
		return string(b)
	}
	cases := map[string]func(w *world, head string) string{
		"another version": func(_ *world, head string) string { return saved(Version+1, "/r", head) },
		"another root":    func(_ *world, head string) string { return saved(Version, "/other", head) },
		"broken bytes":    func(*world, string) string { return "{\"version\": 1, \"ent" },
		"the base is gone": func(*world, string) string {
			return saved(Version, "/r", "0000000000000000000000000000000000000000")
		},
	}
	for name, make := range cases {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.seed("docs/F12.md", item("F12", "One", ""))
			head := w.commit()
			if err := w.store.Write(File, []byte(make(w, head))); err != nil {
				t.Fatal(err)
			}
			x, s := w.start()
			if !s.Rebuilt || s.Reason == "" || x.Len() != 1 {
				t.Errorf("stats %+v, Len %d; want a rebuild with its reason and 1 item", s, x.Len())
			}
		})
	}
	t.Run("the working tree moved far from the base", func(t *testing.T) {
		w := newWorld(t)
		for i := range 100 {
			w.seed(fmt.Sprintf("docs/I%d.md", i), item(fmt.Sprintf("I%d", i), "Item", ""))
		}
		w.commit()
		w.start()
		for i := range 60 {
			w.seed(fmt.Sprintf("docs/I%d.md", i), item(fmt.Sprintf("I%d", i), "Edited", ""))
		}
		x, s := w.start()
		if s.Rebuilt || s.Read != 60 {
			t.Errorf("stats %+v; want a reconcile of the 60 edits", s)
		}
		equalFresh(t, w, x)
		w.commit()
		w.reset()
		if _, s := w.start(); s.Rebuilt || s.Read != 60 {
			t.Errorf("after the commit of the edits: %+v; want a reconcile of the 60 paths", s)
		}
		if ops := w.ops(); !slices.Equal(ops, []string{"changed", "log", "changed"}) {
			t.Errorf("vc/read ops: %v; want the reconcile and a new base: changed, log, changed", ops)
		}
		w.reset()
		if _, s := w.start(); s.Rebuilt || s.Read != 0 {
			t.Errorf("a restart on the new base: %+v; want no read", s)
		}
	})
}

// T9 (IF3.a, IF3.b): a link check over a sample project.
func TestLinkCheck(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/a.md", "---\nid: A\nparent: \"[[B-1]]\"\n---\n"+
		"[[docs/b]] [[docs/b.md]] [[c]] [[docs/b#Heading]] [[docs/b|the b]] [[missing]] [[<name>]]\n")
	w.seed("docs/b.md", item("B-1", "B", ""))
	w.seed("notes/c.md", "# C\n")
	w.commit()
	x, _ := w.start()
	want := []Link{
		{"docs/a.md", "B-1", "docs/b.md"},
		{"docs/a.md", "docs/b", "docs/b.md"},
		{"docs/a.md", "docs/b.md", "docs/b.md"},
		{"docs/a.md", "c", "notes/c.md"},
		{"docs/a.md", "docs/b#Heading", "docs/b.md"},
		{"docs/a.md", "docs/b|the b", "docs/b.md"},
		{"docs/a.md", "missing", ""},
	}
	if got := x.Links("docs/a.md"); !reflect.DeepEqual(got, want) {
		t.Errorf("links of docs/a.md:\n%v\nwant\n%v", got, want)
	}
	if got := x.Broken(); !reflect.DeepEqual(got, []Link{{"docs/a.md", "missing", ""}}) {
		t.Errorf("broken links: %v; want the one to missing", got)
	}
	if got := x.Search("b-1"); !slices.Equal(got, []string{"docs/a.md", "docs/b.md"}) {
		t.Errorf("Search(b-1): %v", got)
	}
	if h, ok := x.Hash("notes/c.md"); !ok || h != sum("# C\n") {
		t.Errorf("Hash(notes/c.md): %q %v", h, ok)
	}
}

// assumeVcRead is the assume of vc/read (contracts.cue) and #Request, as Go checks.
func assumeVcRead(a *msg.Request) error {
	if a.Kind != "vc/read" {
		return fmt.Errorf("kind %q", a.Kind)
	}
	if !slices.Contains([]string{"person", "agent", "worker"}, a.Actor) || a.Session == "" {
		return fmt.Errorf("actor %q, session %q", a.Actor, a.Session)
	}
	for k, v := range a.Args {
		if s, ok := v.(string); !ok || s == "" || !slices.Contains([]string{"op", "ref", "path"}, k) {
			return fmt.Errorf("arg %s = %v", k, v)
		}
	}
	if !slices.Contains([]string{"log", "show", "files", "changed", "remotes"}, a.Args["op"].(string)) {
		return fmt.Errorf("op %v", a.Args["op"])
	}
	return nil
}

// T1: every vc/read ask of a build and of a reconcile meets assume.
func TestContractVcReadSendsWithinAssume(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/F12.md", item("F12", "One", ""))
	w.commit()
	w.start()
	w.seed("docs/F12.md", item("F12", "Two", ""))
	w.start()
	if len(w.asks) == 0 {
		t.Fatal("no vc/read ask")
	}
	for _, a := range w.asks {
		if err := assumeVcRead(a); err != nil {
			t.Errorf("vc/read ask %v is outside assume: %v", a.Args, err)
		}
		kit.Sends(t, a, "request/vc-read-the-remotes.yaml")
	}
}

// T2: the answer of example "the remotes" does not fail the start.
func TestContractVcReadTakesTheRemotes(t *testing.T) {
	h := fakehub.New(t, "items")
	remotes, _ := json.Marshal(map[string]any{"answer": kit.Load(t, "item/the-remotes.yaml")[0]})
	h.Script(fakehub.Call{Name: "vc/read", Reply: remotes})
	x, s, err := Start(Options{Port: h.Port(), Tree: files.NewFake(files.Rules{}), Store: statedir.NewFake(), Root: "/r"})
	if err != nil || x == nil {
		t.Fatalf("Start on the answer \"the remotes\": %v", err)
	}
	if x.Len() != 0 || s.Reason == "" {
		t.Errorf("stats %+v, Len %d; want an empty index with its reason", s, x.Len())
	}
	h.Done()
}

// script is the vc/read answers of a project with one item, for the fake hub.
func script(t *testing.T, h *fakehub.Hub) {
	answer := func(fields map[string]any, body string) []byte {
		it, err := msg.Encode(&msg.Item{Path: "git:x", Template: "vc/x", Hash: "0", Fields: fields, Body: body})
		if err != nil {
			t.Fatal(err)
		}
		return []byte(`{"answer": ` + string(it) + `}`)
	}
	h.Script(
		fakehub.Call{Name: "vc/read", Ask: json.RawMessage(`{"args": {"op": "log", "ref": "HEAD"}}`),
			Reply: answer(map[string]any{"log": []any{map[string]any{"id": "c1"}}}, "")},
		fakehub.Call{Name: "vc/read", Ask: json.RawMessage(`{"args": {"op": "files", "ref": "c1"}}`),
			Reply: answer(map[string]any{"files": []any{"a.md", "b.txt"}}, "")},
		fakehub.Call{Name: "vc/read", Ask: json.RawMessage(`{"args": {"op": "changed", "ref": "c1"}}`),
			Reply: answer(map[string]any{"changed": []any{}}, "")},
		fakehub.Call{Name: "vc/read", Ask: json.RawMessage(`{"args": {"op": "show", "ref": "c1", "path": "a.md"}}`),
			Reply: answer(map[string]any{"ref": "c1", "path": "a.md"}, item("A", "One", ""))},
	)
}

// T3 and T4: the start sends one log/append within assume and takes the answer of example "an operation".
func TestContractLogAppend(t *testing.T) {
	h := fakehub.New(t, "items")
	script(t, h)
	appended, _ := json.Marshal(map[string]any{"answer": kit.Load(t, "answer/a-log-line-appended.yaml")[0]})
	h.Script(fakehub.Call{Name: "log/append", Ask: json.RawMessage(`{"session": "s-41", "kind": "operation"}`), Reply: appended})
	x, s, err := Start(Options{Port: h.Port(), Tree: files.NewFake(files.Rules{}), Store: statedir.NewFake(), Root: "/r", Session: "s-41"})
	if err != nil || x.Len() != 1 || s.Warning != "" {
		t.Fatalf("Start: %v, stats %+v; want 1 item and no warning", err, s)
	}
	h.Done()
	var logs []*msg.Log
	for _, c := range h.Made() {
		if c.Name != "log/append" {
			continue
		}
		m, err := msg.Decode(c.Ask)
		if err != nil {
			t.Fatalf("the log/append ask does not decode: %v", err)
		}
		l := m.(*msg.Log)
		if l.Session == "" || l.Text == "" || !slices.Contains([]string{"operation", "finding", "override", "note"}, l.Kind) {
			t.Errorf("the log/append ask %+v is outside assume", l)
		}
		logs = append(logs, l)
	}
	if len(logs) != 1 || !strings.Contains(logs[0].Text, "built 1 items") {
		t.Errorf("log/append asks %+v; want one that names the build of 1 item", logs)
	}

	t.Run("a refused log/append does not fail the start", func(t *testing.T) {
		h := fakehub.New(t, "items")
		script(t, h)
		h.Script(fakehub.Call{Name: "log/append", Reply: json.RawMessage(
			`{"refused": {"cause": "the disk is full", "expectation": "the log takes the line", "remedy": "free space"}}`)})
		x, s, err := Start(Options{Port: h.Port(), Tree: files.NewFake(files.Rules{}), Store: statedir.NewFake(), Root: "/r"})
		if err != nil || x.Len() != 1 || !strings.Contains(s.Warning, "the disk is full") {
			t.Errorf("Start: %v, stats %+v; want 1 item and a warning that names the cause", err, s)
		}
		h.Done()
	})
}

// A failed save keeps the index in memory and warns.
func TestSaveFailureWarns(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/F12.md", item("F12", "One", ""))
	w.commit()
	w.store.Fail(errors.New("disk full"))
	x, s := w.start()
	if x.Len() != 1 || !strings.Contains(s.Warning, "disk full") {
		t.Errorf("stats %+v, Len %d; want the item and a warning", s, x.Len())
	}
}

// T10 (the card, timed): 2,000 items index within the Q2.next share of Items, and a restart reads nothing.
func TestTwoThousandItems(t *testing.T) {
	const n = 2000
	// Budgets (ch5/i2/fit/budgets.md, Q2.next): Items has 13 s for a cold index of 2,000 items (Q18), and 0.2 s
	// when warm. The test asserts half the cold budget and the whole warm budget: half of 0.2 s failed under the
	// load of the full suite run twice (hub on and off). Time belongs to the overhaul tier: this only guards the margin.
	const cold, warm = 13 * time.Second / 2, 200 * time.Millisecond
	w := newWorld(t)
	for i := range n {
		w.seed(fmt.Sprintf("docs/r%02d/R%d.md", i%40, i), item(fmt.Sprintf("R%d", i), "Requirement",
			fmt.Sprintf("Traces to [[R%d]] and [[docs/r%02d/R%d]].\n\n%s", (i+1)%n, (i+7)%40, (i+7)%n,
				strings.Repeat("A line of prose for the size of a real item. ", 20))))
	}
	w.commit()

	t0 := time.Now()
	x, s := w.start()
	took := time.Since(t0)
	t.Logf("cold index of %d items: %v (assert %v, Q2.next share 13 s)", n, took, cold)
	if !s.Rebuilt || x.Len() != n || s.Read != n {
		t.Errorf("stats %+v; want a build that read %d items", s, n)
	}
	if took > cold && !raceOn {
		t.Errorf("the cold index took %v; want at most %v", took, cold)
	}
	if b := x.Broken(); len(b) != 0 {
		t.Errorf("%d broken links, first %v", len(b), b[0])
	}

	t0 = time.Now()
	x, s = w.start()
	took = time.Since(t0)
	t.Logf("restart of %d items: %v, %d read (assert %v, warm 0.2 s)", n, took, s.Read, warm)
	if s.Rebuilt || s.Read != 0 || x.Len() != n {
		t.Errorf("stats %+v; want a reconcile with no read", s)
	}
	if took > warm && !raceOn {
		t.Errorf("the restart took %v; want at most %v", took, warm)
	}
}

// T11 (Q21.a, Q21.c, timed): at 50,000 items a search, a link query and a hash query each answer within 100 ms.
func TestQueriesAtFiftyThousand(t *testing.T) {
	if testing.Short() {
		t.Skip("50,000 items: not in -short")
	}
	const n = 50000
	const budget = 100 * time.Millisecond
	es := make([]Entry, 0, n)
	for i := range n {
		es = append(es, parse(fmt.Sprintf("docs/R%d.md", i), []byte(item(fmt.Sprintf("R%d", i), "Requirement",
			fmt.Sprintf("Traces to [[R%d]]. %s", (i+1)%n, strings.Repeat("Prose of a real item. ", 10))))))
	}
	es[31337] = parse("docs/R31337.md", []byte(item("R31337", "Requirement", "The needle word is quokka.")))
	x := fromEntries(es)
	timed := func(name string, f func() bool) {
		t0 := time.Now()
		ok := f()
		took := time.Since(t0)
		t.Logf("%s at %d items: %v (budget %v)", name, n, took, budget)
		if !ok {
			t.Errorf("%s: wrong answer", name)
		}
		if took > budget && !raceOn {
			t.Errorf("%s took %v; want at most %v", name, took, budget)
		}
	}
	timed("search", func() bool { return slices.Equal(x.Search("QUOKKA"), []string{"docs/R31337.md"}) })
	timed("link query", func() bool {
		ls := x.Links("docs/R49999.md")
		return len(ls) == 1 && ls[0].To == "docs/R0.md"
	})
	timed("hash query", func() bool { h, ok := x.Hash("docs/R4242.md"); return ok && len(h) == 64 })
}
