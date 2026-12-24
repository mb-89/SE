package sedoc

import (
	"bytes"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"se/std"
)

// testStd is a data module for the host's tests: se-std's vocabulary and tokens, a template memo whose layout holds
// a widget that no adapter knows (test/gizmo) and a widget whose template has an ancestor (test/card/special).
func testStd(t *testing.T) fs.FS {
	t.Helper()
	m := fstest.MapFS{}
	for _, p := range []string{"structure/structure.cue", "style/tokens.json"} {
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

// marks gives a renderer for each of the templates ids, which writes the name of its template.
func marks(ids ...string) map[string]Draw {
	out := map[string]Draw{}
	for _, id := range ids {
		out[id] = func(b *bytes.Buffer, _ *Template, n Node, _ any) { b.WriteString("[" + id + " " + n.Node + "]") }
	}
	return out
}

// T1 (SET1.2, card): a widget that no adapter covers renders in HTML and in Markdown. HTML shows a table of its
// fields, and the report names it with fallback and field-table.
func TestUnknownWidgetFieldTable(t *testing.T) {
	tp, d := memo(t)
	page, report, err := tp.Render(d)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`<caption>Gizmo</caption>`, `<tr data-pointer="/gizmo/speed"><td>speed</td><td>3</td></tr>`,
		`<tr data-pointer="/gizmo/parts/1"><td>parts / 2</td><td>b</td></tr>`, `/gizmo (test/gizmo): drawn as a field table`} {
		if !strings.Contains(string(page), want) {
			t.Errorf("the page has no %s:\n%s", want, page)
		}
	}
	if !slices.Contains(report, Coverage{"/gizmo", "test/gizmo", FieldTable}) {
		t.Errorf("report %+v; want /gizmo as a field table", report)
	}
}

// T2 (SET1.2): a widget of test/card/special, whose ancestry is test/card, is drawn by the test/card renderer, and
// the report names the ancestor.
func TestAncestorFallback(t *testing.T) {
	tp, d := memo(t)
	var page bytes.Buffer
	var report []Coverage
	tp.host(&page, marks("se-std/structure/document", "test/card"), tp.Layout, d.Instance, &report)
	if !strings.Contains(page.String(), "[test/card widget]") {
		t.Errorf("page %s; want the test/card renderer", page.String())
	}
	if !slices.Contains(report, Coverage{"/card", "test/card/special", "test/card"}) {
		t.Errorf("report %+v; want /card drawn by test/card", report)
	}
}

// A2 (SET1.2): the renderer of the template itself wins, then the one of the nearest ancestor; with none it is the field table.
func TestTheNearestRendererDraws(t *testing.T) {
	ids := []string{"test/card/special", "test/card", "test/fragment"}
	for want, have := range map[string][]string{"test/card/special": ids, "test/card": ids[1:], "test/fragment": ids[2:], FieldTable: {"test/other"}} {
		if draw, by := pick(marks(have...), ids...); by != want || (draw == nil) != (want == FieldTable) {
			t.Errorf("%v: drawn by %s; want %s", have, by, want)
		}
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
