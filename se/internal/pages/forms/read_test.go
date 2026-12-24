package forms

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/errid"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/pages"
	"se/internal/pages/forms/widgets"
	"se/internal/resolve"
	"se/internal/sedoc"
	"se/internal/sedoc/part"
	"se/internal/testkit/hubkit"
	"se/internal/testkit/itemindex"
	"se/std"
)

// world is a project with the write gate and the items on a hub in memory.
type world struct {
	*Module
	t     *testing.T
	tree  *files.Fake
	pages *Workspace
	agent sio.HubPort // that of somebody who asks the pages
	learn sio.HubPort // that of the notes
	shell sio.HubPort // that of the command line
}

func newWorld(t *testing.T, project map[string]string) *world {
	t.Helper()
	table := resolve.BuiltinTable()
	owners := files.Owners(maps.Clone(table.Owners))
	maps.Copy(owners, table.Items)
	tree := files.NewFake(files.Rules{Owners: part.Owners(owners), Local: table.Local, Repo: "/r"})
	for p, s := range project {
		if err := tree.Seed(p, []byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	g := vcs.NewFake(tree)
	if err := g.Init("main"); err != nil {
		t.Fatal(err)
	}
	if len(project) > 0 {
		if _, err := g.Commit("start", nil, []string{"."}); err != nil {
			t.Fatal(err)
		}
	}
	now := clock.NewFake(time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC))
	bus, err := hubkit.Machine(t, now).Own(now, "test", hubkit.Contracts(t), hub.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(bus.Close)
	itemindex.Serve(t, bus, tree, g)
	port := func(module string) sio.HubPort {
		p, err := bus.Port(module)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	stop, err := (&part.Service{Service: sedoc.Service{Files: tree, Std: std.FS}, Clock: now}).Serve(port(sedoc.ModuleName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	w := &world{t: t, tree: tree, agent: port("agent"), learn: port("learn"), shell: port("shell"), pages: &Workspace{Port: port(pages.ModuleName), Files: tree, Clock: now}}
	if err := w.pages.load(); err != nil {
		t.Fatal(err)
	}
	w.Module = w.pages.reader(&msg.Request{Actor: "person", Proof: "typed command"})
	return w
}

// filled gives a form page of the template ref for the document was in the file home, with the answers as they came back.
func (w *world) filled(ref, home string, was, answers any) []byte {
	w.t.Helper()
	k, err := w.kind(ref)
	if err != nil {
		w.t.Fatal(err)
	}
	d, err := widgets.Form(k.Schema(), was, nil)
	if err != nil {
		w.t.Fatal(err)
	}
	b, _ := json.Marshal(answers)
	before, _, _ := strings.Cut(d.HTML, `id="se-answers">`)
	inst, _ := json.Marshal(was)
	return fmt.Appendf(nil, "<!doctype html>\n<html><head>\n<meta name=\"se-template\" content=\"%s\">\n<meta name=\"se-hash\" content=\"%s\">\n<meta name=\"se-home\" content=\"%s\">\n</head><body>\n%sid=\"se-answers\">%s</script>\n<script type=\"application/json\" id=\"se-instance\">%s</script></body></html>",
		ref, sedoc.Hash(was), home, before, b, inst)
}

// refOf gives the template of an item as a form names it.
func (w *world) refOf(name string) string { return w.pages.in.Items[name].Ref() }

func (w *world) read(page []byte, to string) Result {
	w.t.Helper()
	r, err := w.Read(page, to)
	if err != nil {
		w.t.Fatal(err)
	}
	return r
}

func (w *world) refused(page []byte, to string, id errid.ID) {
	w.t.Helper()
	before := w.text()
	_, err := w.Read(page, to)
	r, ok := err.(*msg.Refusal)
	if !ok || r.ID != id || r.Cause == "" || r.Expectation == "" || r.Remedy == "" {
		w.t.Errorf("%v; want the refusal %s", err, id)
	}
	if w.text() != before {
		w.t.Error("a refused form changed a file")
	}
}

// text gives the Markdown files that the tests write.
func (w *world) text() string {
	var out []string
	for _, p := range []string{"decisions/store.md", "docs/new.md", "docs/req/f1.md"} {
		b, _ := w.tree.Read(p)
		out = append(out, string(b))
	}
	return strings.Join(out, "\n====\n")
}

func (w *world) doc(path string) sedoc.Doc {
	w.t.Helper()
	b, err := w.tree.Read(path)
	if err != nil {
		w.t.Fatal(err)
	}
	d, err := sedoc.ReadHome(b)
	if err != nil {
		w.t.Fatal(err)
	}
	return d
}

func pugh(t *testing.T) map[string]any {
	t.Helper()
	b, err := fs.ReadFile(std.FS, "pugh/examples/valid/two-options.json")
	if err != nil {
		t.Fatal(err)
	}
	return object(t, string(b))
}

func object(t *testing.T, s string) map[string]any {
	t.Helper()
	var v map[string]any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func set(t *testing.T, doc any, path string, v any) map[string]any {
	t.Helper()
	op := sedoc.Op{Op: "add", Path: path, Value: v}
	if v == nil {
		op.Op = "remove"
	}
	out, err := sedoc.Apply(doc, []sedoc.Op{op}, "")
	if err != nil {
		t.Fatal(err)
	}
	return out.(map[string]any)
}

func ref(t *testing.T, name string) string {
	t.Helper()
	tp, err := sedoc.Load(std.FS, name)
	if err != nil {
		t.Fatal(err)
	}
	return tp.Ref()
}

func places(r Result) []string {
	var out []string
	for _, p := range r.Problems {
		out = append(out, p.Pointer)
	}
	return out
}

// PG2.2 (IF5.b): each kind of bad answer is one problem, alone and all together, in the order of the form.
func TestEachBadAnswerIsNamed(t *testing.T) {
	good := pugh(t)
	faults := []struct {
		at   string
		v    any
		says string
	}{ // in the order of the form
		{"/title", nil, "missing"},
		{"/criteria/0/weight", "ten", "whole"},
		{"/criteria/1/colour", "red", "no such field"},
		{"/candidates/1/marks/precision/mark", 7.0, "-2, -1, 0, 1, 2"},
		{"/datum", "rig-z", "rig-a"},
	}
	all := good
	var want []string
	for _, f := range faults {
		w := newWorld(t, nil)
		bad := set(t, good, f.at, f.v)
		r := w.read(w.filled(ref(t, "pugh"), "", map[string]any{}, bad), "decisions/store.md")
		if got := places(r); !slices.Equal(got, []string{f.at}) {
			t.Errorf("%s: %v", f.at, r.Problems)
		} else if f.says != "whole" && !strings.Contains(r.Problems[0].Text, f.says) {
			t.Errorf("%s says %q", f.at, r.Problems[0].Text)
		}
		all, want = set(t, all, f.at, f.v), append(want, f.at)
	}
	w := newWorld(t, nil)
	r := w.read(w.filled(ref(t, "pugh"), "", map[string]any{}, all), "decisions/store.md")
	if got := places(r); !slices.Equal(got, want) {
		t.Errorf("all together: %v; want %v", got, want)
	}
	if a := r.Answer(); len(a.Lines) != 5 || !strings.HasPrefix(a.Text, "Saved ") || !strings.HasPrefix(a.Lines[0], errid.PagesFormAnswer.String()+" title: ") {
		t.Errorf("the answer: %+v", a)
	}
	for name, c := range map[string]struct {
		field string
		v     any
	}{"a choice": {"kind", "guess"}, "a missing answer": {"kind", nil}, "an unknown field": {"colour", "red"}, "a text for a list": {"tags", "x"}} {
		w := newWorld(t, nil)
		it := aRequirement("F7")
		if c.v == nil {
			delete(it, c.field)
		} else {
			it[c.field] = c.v
		}
		r := w.read(w.filled(w.refOf("requirement"), "", map[string]any{}, it), "docs/req/f1.md")
		if got := places(r); !slices.Equal(got, []string{"/" + c.field}) {
			t.Errorf("an item with %s: %v", name, r.Problems)
		}
	}
}

// PG2.2 (IF5.b): beside a bad answer the good ones are taken, with their kinds; a new document with a gap stays a draft.
func TestGoodAnswersAreTaken(t *testing.T) {
	w := newWorld(t, nil)
	good := pugh(t)
	r := w.read(w.filled(ref(t, "pugh"), "", map[string]any{}, set(t, good, "/criteria/0/weight", "ten")), "decisions/store.md")
	d := w.doc("decisions/store.md")
	if r.Item != "decisions/store.md" || d.State != sedoc.Draft || sedoc.Hash(d.Instance) != sedoc.Hash(set(t, good, "/criteria/0/weight", nil)) {
		t.Fatalf("%+v: %+v", r, d)
	}
	// The form goes out again and comes back whole: the document is complete once a person says so.
	r = w.read(w.filled(d.Template, "decisions/store.md", d.Instance, good), "")
	if d = w.doc("decisions/store.md"); r.Saved != 1 || len(r.Problems) != 0 || sedoc.Hash(d.Instance) != sedoc.Hash(good) {
		t.Fatalf("%+v: %+v", r, d)
	}
	// A bad answer leaves the value from before, and the others go in.
	bad := set(t, set(t, good, "/title", "Another title"), "/criteria/0/weight", 9.0)
	r = w.read(w.filled(d.Template, "decisions/store.md", good, bad), "")
	if d = w.doc("decisions/store.md"); r.Saved != 1 || sedoc.Hash(d.Instance) != sedoc.Hash(set(t, good, "/title", "Another title")) {
		t.Fatalf("%+v: %+v", r, d)
	}
	// A complete one stays so while no answer is missing.
	w = newWorld(t, nil)
	w.read(w.filled(ref(t, "pugh"), "", map[string]any{}, good), "decisions/store.md")
	if d = w.doc("decisions/store.md"); d.State != sedoc.Complete {
		t.Errorf("a whole form is %s", d.State)
	}
	// No edit, no write.
	before := w.text()
	if r = w.read(w.filled(d.Template, "decisions/store.md", good, good), ""); r.Saved != 0 || w.text() != before {
		t.Errorf("an unchanged form: %+v", r)
	}
}

const requirement = "---\nid: F1\ntitle: Old\nstatement: SE shall do it\nkind: functional\nphases: [\"6\"]\nfacets: [{verification: {methods: [test], pass: \"Test: it does\"}}]\nwhy: it is so\ntraces: [UC1]\nadds: more\nstatus: review\ntemplate: requirement\n---\n\n## A chapter\n\nText.\n"

// aRequirement gives the answers of a whole requirement.
func aRequirement(id string) map[string]any {
	return map[string]any{"id": id, "title": "N", "status": "review", "statement": "SE shall do it", "kind": "functional", "phases": []any{"6"},
		"facets": []any{map[string]any{"verification": map[string]any{"methods": []any{"test"}, "pass": "Test: it does"}}}, "why": "it is so", "traces": []any{"UC1"}}
}

// PG2.2 (IF5.b): the answers go into an item, a cleared one goes out of it, and its chapters stay.
func TestAnItemTakesItsAnswers(t *testing.T) {
	w := newWorld(t, map[string]string{"docs/req/f1.md": requirement})
	a, err := w.Call("items/get", map[string]any{"path": "docs/req/f1.md"})
	if err != nil {
		t.Fatal(err)
	}
	was := Answers(a.(*msg.Item))
	now := maps.Clone(was)
	now["title"], now["status"] = "New", "old"
	delete(now, "adds")
	r := w.read(w.filled(w.refOf("requirement"), "docs/req/f1.md", was, now), "")
	b, _ := w.tree.Read("docs/req/f1.md")
	s := string(b)
	if !slices.Equal(places(r), []string{"/status"}) || r.Saved != 2 || !strings.Contains(s, "title: New") || !strings.Contains(s, "status: review") ||
		strings.Contains(s, "adds:") || !strings.Contains(s, "## A chapter\n\nText.") {
		t.Errorf("%+v\n%s", r, s)
	}
	now["title"] = "Another" // neither what the page showed nor what the file holds: somebody else could have written it
	if r := w.read(w.filled(w.refOf("requirement"), "docs/req/f1.md", was, now), ""); r.Saved != 0 || !slices.Contains(places(r), "/title") || w.fields()["title"] != "New" {
		t.Errorf("%+v: %v", r, w.fields())
	}
	w.read(w.filled(w.refOf("requirement"), "", map[string]any{}, aRequirement("F2")), "docs/new.md")
	if b, _ := w.tree.Read("docs/new.md"); !strings.Contains(string(b), "id: F2") {
		t.Errorf("no new item: %s", b)
	}
}

// PG2.2 (IF5.b): a page that is no form of this SE is refused, and nothing is written.
func TestWrongFormIsRefused(t *testing.T) {
	w := newWorld(t, nil)
	good := w.filled(ref(t, "pugh"), "", map[string]any{}, pugh(t))
	w.refused([]byte("<p>Hello</p>"), "decisions/store.md", errid.PagesFormNone)
	w.refused(good[:len(good)-60], "decisions/store.md", errid.PagesFormNone)
	w.refused([]byte(strings.Replace(string(good), sedoc.Hash(map[string]any{}), "0000", 1)), "decisions/store.md", errid.PagesFormNone)
	w.refused([]byte(strings.Replace(string(good), "se-std/pugh@", "se-std/pugs@", 1)), "decisions/store.md", errid.PagesFormTemplate)
	w.refused([]byte(strings.Replace(string(good), "se-std/pugh@1", "se-std/pugh@0", 1)), "decisions/store.md", errid.PagesFormTemplate)
	w.refused([]byte(strings.Replace(string(good), `id="se-answers">{`, `id="se-answers">[`, 1)), "decisions/store.md", errid.PagesFormNone)
	if r := w.read([]byte(strings.ReplaceAll(string(good), "\n", "\r\n")), "decisions/store.md"); len(r.Problems) != 0 {
		t.Errorf("other line ends: %+v", r)
	}
}

// Story 15: two people fill copies of the same form. The second copy brings what only it changed, a new row too. Where both
// changed one value, the first stays, and the answer names the place and both values. A comment comes along with its name.
func TestTheSecondCopyComesInToo(t *testing.T) {
	w := newWorld(t, nil)
	good := pugh(t)
	w.stored(good)
	copyOf := func(now map[string]any) []byte { return w.filled(ref(t, "pugh"), store, good, now) }
	w.read(copyOf(set(t, set(t, good, "/title", "From Ann"), "/criteria/0/weight", 5.0)), "")
	rows := good["criteria"].([]any)
	last := fmt.Sprintf("/criteria/%d/label", len(rows)-1)
	page := string(copyOf(set(t, set(t, good, "/title", "From Ben"), last, "Bens label"))) +
		`<textarea id="se-comment" rows="3">Too slow &amp; too dear.` + "\nBen</textarea><input id=\"se-who\" type=\"text\" value=\"Ben\">"
	kept, call := "", w.Module.Call
	w.Module.Call = func(name string, args map[string]any) (msg.Message, error) {
		if name == notesAdd {
			kept, _ = args["text"].(string)
			return &msg.Answer{Text: "noted"}, nil
		}
		return call(name, args)
	}
	r := w.read([]byte(page), "")
	if want := store + `: comment of Ben: Too slow & too dear. Ben`; kept != want {
		t.Errorf("the note %q, want %q", kept, want)
	}
	long := strings.Repeat("The pump is loud. ", 200) + "The last words."
	w.read([]byte(strings.Replace(page, "Too slow &amp; too dear.\nBen", long, 1)), "")
	if !strings.HasSuffix(kept, "The last words.") {
		t.Errorf("a long comment is cut: %d signs", len(kept))
	}
	kept = ""
	if _, err := w.Read([]byte(page), "docs/other.md"); err == nil || !strings.Contains(err.Error(), "a comment of Ben, which is not kept yet") || kept != "" {
		t.Errorf("a refused form: %v; kept %q", err, kept)
	}
	r.Comment, _, _ = strings.Cut(r.Comment, " It is kept")
	if r.Comment != "" {
		r.Comment += " It is kept as a note."
	}
	d, _ := w.doc(store).Instance.(map[string]any)
	if want := set(t, set(t, set(t, good, "/title", "From Ann"), "/criteria/0/weight", 5.0), last, "Bens label"); sedoc.Hash(d) != sedoc.Hash(want) {
		t.Errorf("the document: %v\nwant %v", d, want)
	}
	if !slices.Equal(places(r), []string{"/title"}) || !strings.Contains(r.Problems[0].Text, "From Ann") || !strings.Contains(r.Problems[0].Text, "From Ben") {
		t.Errorf("%+v; want the title with both values", r.Problems)
	}
	if want := `Saved 1 answer in ` + store + `. Comment of Ben: "Too slow & too dear. Ben". It is kept as a note. 1 answer needs a look:`; r.Text() != want {
		t.Errorf("%q, want %q", r.Text(), want)
	}
}

// PG2.2: no answer takes the place of a value that somebody changed since the form went out.
func TestAChangedValueStays(t *testing.T) {
	w := newWorld(t, nil)
	good := pugh(t)
	w.read(w.filled(ref(t, "pugh"), "", map[string]any{}, good), "decisions/store.md")
	form := w.filled(ref(t, "pugh"), "decisions/store.md", good, set(t, good, "/title", "Mine"))
	w.read(w.filled(ref(t, "pugh"), "decisions/store.md", good, set(t, good, "/title", "Theirs")), "")
	if r := w.read(form, ""); r.Saved != 0 || !slices.Equal(places(r), []string{"/title"}) || w.doc("decisions/store.md").Instance.(map[string]any)["title"] != "Theirs" {
		t.Errorf("%+v", r)
	}
}

// PG2.2: answers that are each right and do not go together write nothing, and are named.
func TestContradictionWritesNothing(t *testing.T) {
	w := newWorld(t, nil)
	good := pugh(t)
	w.read(w.filled(ref(t, "pugh"), "", map[string]any{}, good), "decisions/store.md")
	before := w.text()
	// rig-b becomes the datum, and its marks stay as they were: the marks of a datum are 0.
	r := w.read(w.filled(ref(t, "pugh"), "decisions/store.md", good, set(t, set(t, good, "/datum", "rig-b"), "/title", "New")), "")
	if r.Item != "" || r.Saved != 0 || len(r.Problems) != 2 || w.text() != before || !strings.HasPrefix(r.Text(), "Saved nothing.") {
		t.Errorf("%+v", r)
	}
}

// PG2.2: something new needs a file that SE may write.
func TestNewItemNeedsItsFile(t *testing.T) {
	w := newWorld(t, nil)
	doc := w.filled(ref(t, "pugh"), "", map[string]any{}, pugh(t))
	w.refused(doc, "", errid.PagesFormFile)
	w.refused(doc, "decisions/store.txt", errid.DocPath)
	it := w.filled(w.refOf("requirement"), "", map[string]any{}, aRequirement("F2"))
	w.refused(it, "", errid.PagesFormFile)
	if _, err := w.Read(it, "src/f2.md"); err == nil {
		t.Error("an item in a path that no element owns")
	}
}
