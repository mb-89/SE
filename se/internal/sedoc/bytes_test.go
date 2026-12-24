package sedoc

import (
	"fmt"
	"strings"
	"testing"

	"se/internal/testkit/wild"
	"se/std"
)

// Any text that is read as a document takes a change or refuses it, with each template: a page can name one of the other form.
func TestAnyBentDocumentTakesAChangeOrRefusesIt(t *testing.T) {
	card, err := Load(std.FS, "item/card")
	if err != nil {
		t.Fatal(err)
	}
	fenced := pugh(t)
	home, err := fenced.Home(Doc{Template: fenced.Ref(), ID: "D1", State: Complete, Instance: map[string]any{"title": "T", "criteria": []any{map[string]any{"key": "a"}}}})
	if err != nil {
		t.Fatal(err)
	}
	wild.Bytes(t, 14, 3000, []string{string(home), "---\nid: A1\ntemplate: " + card.Ref() + "\ntitle: x\ntraces: [F1]\n---\n\nlead\n\n## A\n\ntext\n### B\n```\n## x\n```\n## A\n"}, func(s string) {
		d, err := ReadHome([]byte(s))
		if err != nil {
			return
		}
		now := d
		now.State = Draft
		if m, ok := copied(d.Instance).(map[string]any); ok {
			m["title"] = "New"
			now.Instance = m
		}
		for _, tp := range []*Template{fenced, card} {
			_, _ = tp.Over([]byte(s), d, now)
		}
	})
}

// The work of a check does not grow with the square of the document: else one wrong field in a long item holds every other document, and SE
// takes the part for stuck. So it is with a heading that comes again and again.
func TestALongDocumentIsCheckedInTime(t *testing.T) {
	tp, err := Load(std.FS, "item/requirement")
	if err != nil {
		t.Fatal(err)
	}
	long := func(name any, n int) map[string]any {
		var fs []any
		for i := range n {
			fs = append(fs, map[string]any{"letter": string(rune('a' + i%26)), "name": name, "text": "x", "verification": map[string]any{"methods": []any{"test"}, "pass": "Test: x"}})
		}
		return map[string]any{"template": tp.Ref(), "id": "F1", "kind": "functional", "statement": "SE shall x", "facets": fs, "color": "red"}
	}
	var es []Error
	if mb := wild.Takes(func() { es = tp.Check(long("x", 100), Complete) }); mb > 100 || len(es) == 0 {
		t.Errorf("a wrong field: %d MB, %+v; want 100 MB at most", mb, es)
	}
	es = tp.Check(long(3.0, mostErrors+50), Complete)
	if last := es[len(es)-1]; len(es) != mostErrors+1 || last.Path != "" || !strings.Contains(last.Remedy, "SE then names the others") {
		t.Errorf("too many wrong fields: %d errors, the last %+v; want %d and a word about the others", len(es), last, mostErrors)
	}
	if mb := wild.Takes(func() { Parts(strings.Repeat("## Entry\nx\n", 5000)) }); mb > 100 {
		t.Errorf("%d MB for a heading that comes 5000 times", mb)
	}
	if p := Parts("## A\n## A (2)\n## A\n## A\n"); p["outline"] != "A\nA (2)\nA (3)\nA (4)" {
		t.Errorf("%q", fmt.Sprint(p["outline"]))
	}
}
