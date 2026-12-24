package data

import (
	"bytes"
	"html"
	"regexp"
	"slices"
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

// Place puts the marker's line into the content of a vault page. It is the marker's one slot (D14):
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

var headTag = regexp.MustCompile(`(?i)<head[^>]*>`)

// stamp puts the marker's meta into a built page, right after its head tag, or at the start without one.
func stamp(m Marker, page []byte) []byte {
	at := 0
	if tag := headTag.FindIndex(page); tag != nil {
		at = tag[1]
	}
	return slices.Concat(page[:at], []byte(m.Meta()), page[at:])
}

// before inserts text before the last tag that starts with open, or at the end without one.
func before(page []byte, open, text string) []byte {
	at := len(page)
	if i := bytes.LastIndex(page, []byte(open)); i >= 0 {
		at = i
	}
	return slices.Concat(page[:at], []byte(text), page[at:])
}
