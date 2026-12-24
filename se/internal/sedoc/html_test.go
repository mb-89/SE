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
		t.Errorf("report %+v; want /gizmo as fallback by field-table", report)
	}
	if md, err := tp.Home(d); err != nil || !strings.Contains(string(md), "speed: 3") {
		t.Errorf("markdown: %v:\n%s", err, md)
	}
}

// T2, T3 (SET1.2): a widget is drawn by the function of its own template, else by that of its nearest ancestor that has one, and then
// the report names that one.
func TestAncestorFallback(t *testing.T) {
	say := func(id string) func(*bytes.Buffer, *Template, any) {
		return func(b *bytes.Buffer, _ *Template, _ any) { b.WriteString("[" + id + "]") }
	}
	for by, has := range map[string][]string{"test/card/special": {"test/fragment", "test/card", "test/card/special"}, "test/card": {"test/fragment", "test/card"}, "test/fragment": {"test/fragment"}} {
		tp, d := memo(t)
		for _, id := range has {
			tp.draws[id] = say(id)
		}
		page, report, _ := tp.Render(d)
		if !strings.Contains(string(page), "["+by+"]") {
			t.Errorf("page %s; want the function of %s", page, by)
		}
		if named := slices.Contains(report, Coverage{"/card", "test/card/special", by}); named != (by != "test/card/special") {
			t.Errorf("report %+v; /card is drawn by %s", report, by)
		}
	}
}

// A phone shows no title of a cell, so below a matrix each reason stands with the sign of its mark.
func TestAReasonStandsWithTheSignOfItsMark(t *testing.T) {
	tp := pugh(t)
	page, _, err := tp.Render(Doc{Template: tp.Ref(), ID: "m", State: Complete, Instance: tp.Valid["transport.json"]})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"+2 Cost: no fuel", "-2 Speed: an hour longer each way"} {
		if !strings.Contains(string(page), want) {
			t.Errorf("no %q in the page", want)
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
