package data

import (
	"bytes"
	"html"
	"slices"
	"strings"
	"time"

	"se/internal/pages/frame"
)

// Marker is what marks a file as a static snapshot (D14): the page, the rule that chose its content, its ID and
// the clock's time when it was made.
type Marker struct {
	Page, Rule, ID string
	Made           time.Time
}

// Line is the visible line of the marker. It says what the reader needs to act on the page, and no more
// (DEC-U62): the rule and the ID are in the meta only.
func (m Marker) Line() string {
	return "Static snapshot of " + m.Page + ", " + m.Made.UTC().Format("2006-01-02 15:04") + " UTC"
}

// Meta is the marker as a meta element, for a reader that is not a person.
func (m Marker) Meta() string {
	return `<meta name="se-snapshot" content="` + html.EscapeString("page="+m.Page+"; rule="+m.Rule+"; id="+m.ID+
		"; made="+m.Made.UTC().Format(time.RFC3339)) + `">`
}

// Place puts the marker's line into the content of a vault page. With PlaceFile it is the marker's one slot (D14):
// today the first line of the first view, as an obs info callout. The page given is not changed.
func Place(m Marker, p frame.Page) frame.Page {
	if len(p.Views) == 0 {
		return p
	}
	p.Views = slices.Clone(p.Views)
	v := &p.Views[0]
	v.Body = "> [!info] " + m.Line() + "\n\n" + v.Body
	return p
}

// PlaceFile puts the marker into a finished HTML file: the meta into the head, the line first in the body. It is
// the slot of File pages, beside Place so that the two move together.
func PlaceFile(m Marker, page []byte) []byte {
	line := `<p data-se-snapshot>` + html.EscapeString(m.Line()) + `</p>`
	return stamp(m, after(page, "<body", line))
}

// stamp puts the marker's meta into a built page, right after its head tag.
func stamp(m Marker, page []byte) []byte { return after(page, "<head", m.Meta()) }

// after inserts text after the first tag that starts with open (any letter case), or at the start without one.
func after(page []byte, open, text string) []byte {
	lower := bytes.ToLower(page)
	at := 0
	if i := bytes.Index(lower, []byte(open)); i >= 0 {
		if j := bytes.IndexByte(page[i:], '>'); j >= 0 {
			at = i + j + 1
		}
	}
	var b strings.Builder
	b.Write(page[:at])
	b.WriteString(text)
	b.Write(page[at:])
	return []byte(b.String())
}
