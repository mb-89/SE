package sedoc

import (
	"bytes"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/errid"
	"se/internal/msg"
	"se/std"
)

// testStd is a data module for the host's tests: se-std's vocabulary and tokens, a template memo whose layout holds
// a widget that no adapter knows (test/gizmo) and a widget whose template has an ancestor (test/card/special).
func testStd(t *testing.T) fs.FS {
	t.Helper()
	m := fstest.MapFS{}
	for _, p := range []string{"structure/structure.cue", "structure/adapter.cue", "style/tokens.json"} {
		b, err := fs.ReadFile(std.FS, p)
		if err != nil {
			t.Fatal(err)
		}
		m[p] = &fstest.MapFile{Data: b}
	}
	m["memo/content.cue"] = &fstest.MapFile{Data: []byte(`template: {name: "memo", version: "1.0.0", ancestry: []}
#Memo: close({
	title!: string & !=""
	gizmo?: {...}
	card?: {...}
})
`)}
	m["memo/layout.cue"] = &fstest.MapFile{Data: []byte(`layout: #Document & {
	node: "document", title: "/title"
	children: [
		{node: "widget", template: "test/gizmo", at: "/gizmo", label: "Gizmo"},
		{node: "widget", template: "test/card/special", at: "/card", label: "Card"},
	]
}
`)}
	m["card/special/content.cue"] = &fstest.MapFile{Data: []byte(`template: {name: "card/special", version: "1.0.0", ancestry: ["test/card", "test/fragment"]}
`)}
	return m
}

func memo(t *testing.T) (*Template, Doc) {
	t.Helper()
	tp, err := Load(testStd(t), "memo")
	if err != nil {
		t.Fatal(err)
	}
	inst := map[string]any{"title": "A memo", "gizmo": map[string]any{"speed": 3.0, "parts": []any{"a", "b"}},
		"card": map[string]any{"heading": "Special"}}
	return tp, Doc{Template: tp.Ref(), ID: "m", State: Draft, Instance: inst}
}

// testAdapter is an adapter of the tests with the coverage given; its natives write their match.
func testAdapter(name, direction string, cov ...Entry) *Adapter {
	a := &Adapter{Manifest: Manifest{Name: name, Output: "html", Direction: direction, Coverage: cov}, Native: map[string]Draw{},
		Table: func(b *bytes.Buffer, label string, rows []Row) { b.WriteString("[table " + label + "]") },
		Page:  func(_ *Template, _ Doc, body []byte, _ []Coverage) ([]byte, error) { return body, nil }}
	for _, e := range cov {
		match := e.Match
		a.Native[match] = func(b *bytes.Buffer, _ *Template, n Node, _ any) { b.WriteString("[" + match + " " + n.Node + "]") }
	}
	return a
}

// T1 (SET1.2, card): a widget that no adapter covers renders in HTML and in Markdown. HTML shows a table of its
// fields, and the report names it with fallback and field-table.
func TestUnknownWidgetFieldTable(t *testing.T) {
	tp, d := memo(t)
	as, err := Adapters(std.FS)
	if err != nil {
		t.Fatal(err)
	}
	page, report, err := tp.RenderWith(d, as["html"])
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`<caption>Gizmo</caption>`, `<tr data-pointer="/gizmo/speed"><td>speed</td><td>3</td></tr>`,
		`<tr data-pointer="/gizmo/parts/1"><td>parts / 2</td><td>b</td></tr>`, `/gizmo (test/gizmo): drawn as a field table`} {
		if !strings.Contains(string(page), want) {
			t.Errorf("the page has no %s:\n%s", want, page)
		}
	}
	got := false
	for _, c := range report {
		if c.Pointer == "/gizmo" && c.Template == "test/gizmo" && c.Level == Fallback && c.By == FieldTable {
			got = true
		}
	}
	if !got {
		t.Errorf("report %+v; want /gizmo as fallback by field-table", report)
	}
	md, report, err := tp.RenderWith(d, as["markdown"])
	if err != nil || len(report) != 0 || !strings.Contains(string(md), "speed: 3") {
		t.Errorf("markdown: %v, report %+v:\n%s", err, report, md)
	}
}

// T2 (SET1.2): a widget of test/card/special, whose ancestry is test/card, is drawn by the test/card renderer, and
// the report names the ancestor.
func TestAncestorFallback(t *testing.T) {
	tp, d := memo(t)
	a := testAdapter("t", "both", Entry{"se-std/structure/*", Native}, Entry{"test/card", Native})
	page, report, _ := tp.RenderWith(d, a)
	if !strings.Contains(string(page), "[test/card widget]") {
		t.Errorf("page %s; want the test/card renderer", page)
	}
	if !containsCoverage(report, Coverage{"/card", "test/card/special", Native, "test/card"}) {
		t.Errorf("report %+v; want /card drawn by test/card", report)
	}
}

// T3 (SET1.2): an exact native entry wins over a native pattern, wherever it stands.
func TestExactBeatsPattern(t *testing.T) {
	a := testAdapter("t", "both", Entry{"test/card/*", Native}, Entry{"test/card/special", Native})
	if c := a.pick("test/card/special", []string{"test/card"}); c.by != "test/card/special" || !c.own {
		t.Errorf("picked %+v; want the exact entry", c)
	}
	if c := a.pick("test/card/other", nil); c.by != "test/card/*" || !c.own {
		t.Errorf("picked %+v; want the pattern", c)
	}
	b := testAdapter("t", "both", Entry{"test/card", Native}, Entry{"test/fragment", Native})
	if c := b.pick("test/card/special", []string{"test/card", "test/fragment"}); c.by != "test/card" {
		t.Errorf("picked %+v; want the nearest ancestor", c)
	}
}

// T4 (SET1.2): a none entry is not applicable; the next entry decides, and the field table last.
func TestNoneIsNotApplicable(t *testing.T) {
	a := testAdapter("t", "both", Entry{"test/card/special", None}, Entry{"test/card", Native})
	if c := a.pick("test/card/special", []string{"test/card"}); c.by != "test/card" || c.level != Native {
		t.Errorf("picked %+v; want the ancestor after none", c)
	}
	b := testAdapter("t", "both", Entry{"test/card/special", None})
	if c := b.pick("test/card/special", nil); c.by != FieldTable || c.level != Fallback {
		t.Errorf("picked %+v; want the field table", c)
	}
	f := testAdapter("t", "both", Entry{"test/card/*", Fallback}, Entry{"test/card", Native})
	if c := f.pick("test/card/special", []string{"test/card"}); c.by != FieldTable {
		t.Errorf("picked %+v; a fallback of the template itself ranks over the ancestor", c)
	}
}

// T5 (SET1.2): a pull through a push-only adapter is refused with doc.pull.pushonly; the HTML page pulls.
func TestPullPushOnlyRefused(t *testing.T) {
	s, _ := service(t)
	if _, err := s.Create(req(CreateName, map[string]any{"template": "pugh", "path": "docs/transport.md", "state": Complete, "instance": transport(t)})); err != nil {
		t.Fatal(err)
	}
	a, err := s.Render(req(RenderName, map[string]any{"path": "docs/transport.md", "adapter": "markdown"}))
	if err != nil || a.Link != "docs/transport.render.md" {
		t.Fatalf("markdown render: %+v %v", a, err)
	}
	_, err = s.Get(req(GetName, map[string]any{"from": "docs/transport.render.md"}))
	if r, ok := err.(*msg.Refusal); !ok || r.ID != errid.DocPullPushonly || r.Remedy != "edit the home file" {
		t.Errorf("pull of the markdown render: %v; want doc.pull.pushonly", err)
	}
	if _, err := s.Render(req(RenderName, map[string]any{"path": "docs/transport.md"})); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(req(GetName, map[string]any{"from": "docs/transport.html"})); err != nil {
		t.Errorf("pull of the HTML page: %v", err)
	}
}

// T6 (SET1.2): home to HTML with a fallback to home is byte for byte the same; the data block holds the whole
// instance.
func TestFieldTableRoundTrip(t *testing.T) {
	tp, d := memo(t)
	home, err := tp.Home(d)
	if err != nil {
		t.Fatal(err)
	}
	read, _ := ReadHome(home)
	page, report, err := tp.Render(read)
	if err != nil || len(report) == 0 {
		t.Fatalf("render: %v, report %+v", err, report)
	}
	back, err := Pull(page)
	if err != nil {
		t.Fatal(err)
	}
	if again, _ := tp.Home(back); !bytes.Equal(again, home) {
		t.Errorf("home to HTML to home differs:\n%s\n---\n%s", home, again)
	}
}

// T7 (SET1.2): a manifest with an unknown level or direction is refused at load, with its path.
func TestManifestChecked(t *testing.T) {
	for name, src := range map[string]string{
		"bad level":     `adapter: {name: "x", output: "html", direction: "both", tokens: [], coverage: [{match: "*", level: "partly"}]}`,
		"bad direction": `adapter: {name: "x", output: "html", direction: "sideways", tokens: [], coverage: []}`,
		"unknown field": `adapter: {name: "x", output: "html", direction: "push", tokens: [], coverage: [], colour: "red"}`,
	} {
		if _, err := LoadManifest(std.FS, "adapters/x.cue", []byte(src)); err == nil || !strings.Contains(err.Error(), "adapters/x.cue") {
			t.Errorf("%s: %v; want a refusal that names adapters/x.cue", name, err)
		}
	}
	if _, err := LoadManifest(std.FS, "adapters/ok.cue", []byte(`adapter: {name: "x", output: "html", direction: "push", tokens: [], coverage: [{match: "*", level: "native"}]}`)); err != nil {
		t.Errorf("a right manifest: %v", err)
	}
	if err := testAdapter("t", "both").check(); err != nil {
		t.Errorf("no coverage: %v", err)
	}
	a := testAdapter("t", "both", Entry{"x", Native})
	delete(a.Native, "x")
	if err := a.check(); err == nil {
		t.Error("a native entry with no renderer passed")
	}
}

func containsCoverage(cs []Coverage, want Coverage) bool {
	for _, c := range cs {
		if c == want {
			return true
		}
	}
	return false
}
