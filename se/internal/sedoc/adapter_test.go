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

// testAdapter is an adapter of the tests with a renderer for each match; it writes the match.
func testAdapter(matches ...string) *Adapter {
	a := &Adapter{Native: map[string]Draw{},
		Table: func(b *bytes.Buffer, label string, rows []Row) { b.WriteString("[table " + label + "]") },
		Page:  func(_ *Template, _ Doc, body []byte, _ []Coverage) ([]byte, error) { return body, nil }}
	for _, match := range matches {
		a.Native[match] = func(b *bytes.Buffer, _ *Template, n Node, _ any) { b.WriteString("[" + match + " " + n.Node + "]") }
	}
	return a
}

// T1 (SET1.2, card): a widget that no adapter covers renders in HTML and in Markdown. HTML shows a table of its
// fields, and the report names it with fallback and field-table.
func TestUnknownWidgetFieldTable(t *testing.T) {
	tp, d := memo(t)
	as := Adapters()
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
	if !slices.Contains(report, Coverage{"/gizmo", "test/gizmo", FieldTable}) {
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
	a := testAdapter("se-std/structure/*", "test/card")
	page, report, _ := tp.RenderWith(d, a)
	if !strings.Contains(string(page), "[test/card widget]") {
		t.Errorf("page %s; want the test/card renderer", page)
	}
	if !slices.Contains(report, Coverage{"/card", "test/card/special", "test/card"}) {
		t.Errorf("report %+v; want /card drawn by test/card", report)
	}
}

// T3 and T4 (SET1.2): a renderer of the template itself wins over a pattern, a pattern over an ancestor, and the nearest
// ancestor over the next. The field table is last.
func TestTheNearestRendererDraws(t *testing.T) {
	for _, c := range []struct {
		has  []string
		id   string
		want string
		own  bool
	}{
		{[]string{"test/card/*", "test/card/special"}, "test/card/special", "test/card/special", true},
		{[]string{"test/card/*", "test/card/special"}, "test/card/other", "test/card/*", true},
		{[]string{"*", "test/*"}, "test/card/special", "test/*", true},
		{[]string{"*"}, "plain", "*", true},
		{[]string{"test/card/*", "test/card"}, "test/card/special", "test/card/*", true},
		{[]string{"test/fragment", "test/card"}, "test/card/special", "test/card", false},
		{[]string{"test/car/*", "test"}, "test/card/special", FieldTable, false},
	} {
		if by, draw, own := testAdapter(c.has...).pick(c.id, []string{"test/card", "test/fragment"}); by != c.want || own != c.own || (draw == nil) != (by == FieldTable) {
			t.Errorf("%s of %v is drawn by %s, own %v; want %s", c.id, c.has, by, own, c.want)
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
