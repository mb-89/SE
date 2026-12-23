package review

import (
	"strings"
	"testing"
)

// Story 15: a review copy stands alone. Its title is that of the document, its fields stand before the text, a link to another file
// shows its words, and what stands in a block of code stays as it is.
//
// serves: IF5.a
func TestADocumentStandsAloneInItsCopy(t *testing.T) {
	const text = "---\r\ntitle: \"The [big] pump\"\r\nowner: kim\r\n---\r\n\r\n# Pump\r\n\r\nSee [the need](need.md#r1), [[glossary|the words]], [[parts]], ![a sketch](pump.png) and [the site](https://example.org).\r\n\r\n```\r\ncat [a](b.md)\r\n```\r\n"
	p := Document("docs/pump.md", text)
	v := p.Views[0]
	if p.Title != "Pump" || v.Slug != "pump" || !strings.HasPrefix(v.Body, howTo) {
		t.Errorf("%q %q\n%s", p.Title, v.Slug, v.Body)
	}
	for _, want := range []string{"```yaml\ntitle: \"The [big] pump\"\nowner: kim\n```\n", "See the need, the words, parts, a sketch and [the site](https://example.org).", "cat [a](b.md)"} {
		if !strings.Contains(v.Body, want) {
			t.Errorf("the page lacks %q:\n%s", want, v.Body)
		}
	}
	if strings.Contains(v.Body, "# Pump") {
		t.Error("the title stands twice")
	}
	if p = Document("Manifest.md", "Only a line.\n"); p.Title != "Manifest" || p.Views[0].Slug != "document" {
		t.Errorf("a file with no title: %q %q", p.Title, p.Views[0].Slug)
	}
}
