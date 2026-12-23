package sheet

import (
	"strings"
	"testing"

	kit "se/tests/pages"
)

func sample() Page {
	return Page{Title: "A <title>", Under: []string{"2 out of date"}, Parts: []Part{
		{Slug: "one", Title: "One", Count: "2/3", Open: true, Rows: []Row{
			{Slug: "a", Name: "a", Text: "</script><b>", State: "green", Tone: OK, Body: Para("first\n\nsecond")},
			{Name: "b", Mark: "in work"}}},
		{Slug: "two", Title: "Two", Body: "<p>text</p>\n"}}}
}

// Text of the page never becomes markup, a row with more opens, and all rows of a part have the same columns.
func TestPage(t *testing.T) {
	got := string(sample().HTML())
	for _, want := range []string{"<h1>A &lt;title&gt;</h1>", "&lt;/script&gt;&lt;b&gt;", `<details class="part" id="one" open>`,
		`<details class="part" id="two">`, `<details class="item" id="a">`, "<p>first</p>\n<p>second</p>", `<span class="count">2/3</span>`,
		`<div class="row state">`, `data-tone="ok">green<`, `<span class="mark">in work</span>`} {
		if !strings.Contains(got, want) {
			t.Errorf("the page lacks %q", want)
		}
	}
	for _, f := range kit.Static([]byte(got), func(string) (bool, string) { return true, "" }) {
		t.Error(f)
	}
}
