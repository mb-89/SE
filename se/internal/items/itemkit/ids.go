package itemkit

import (
	"path"
	"regexp"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/keep"
)

// This file reads which IDs a page defines (Entry.Parts).

var (
	// rowID is the ID of a row (F31, F31a, DEC-U81), and sectionID the ID of two parts that a section starts with
	// (### DEC-U81 ...): "## Q4 results" and "### F31 crashes at start" define nothing.
	rowID     = regexp.MustCompile(`^[A-Z][A-Za-z]*(?:-[A-Z]*)?\d+(?:\.\d+)*[a-z]?$`)
	sectionID = regexp.MustCompile(`^([A-Z]+-[A-Z]*\d+(?:\.\d+)*[a-z]?)(?:[ \t:]|$)`)
	headingAt = regexp.MustCompile(`^(#+)\s+(.*)$`)
	// facetText is the place where the text of an item names a facet: "a. Merge: ...".
	facetText = regexp.MustCompile(`(?:^|[^\w'’])([a-z])[.:)]\s`)
	// aRecord is a word that says that a page speaks about items and defines none: a list of bugs or of removed items.
	aRecord = regexp.MustCompile(`(?i)\b(removed|removals?|dropped|withdrawn|deleted|obsolete|superseded|bugs?|defects?)\b`)
)

// section is a heading in force: its level, and what it says of the text below it.
type section struct {
	level  int
	kind   string // the kind of the things that its title says it lists
	id     string // the ID that it defines
	record bool   // its text is a record, of bugs or of what was removed
	item   int    // its place in the definitions of the page, 0 for none, else one more than the index
}

// sections are the headings in force, the deepest last.
type sections []section

// enter ends the sections that a heading of the level ends, which it gives, and begins its own.
func (s *sections) enter(level int, title string) (ended []section) {
	n := len(*s)
	for n > 0 && (*s)[n-1].level >= level {
		n--
	}
	ended = slices.Clone((*s)[n:])
	*s = append((*s)[:n], section{level: level, record: aRecord.MatchString(title)})
	return ended
}

func (s sections) record() bool {
	return slices.ContainsFunc(s, func(x section) bool { return x.record })
}

// isIDColumn says whether the head of a table, its line l with the first cell first, says that each row defines the ID
// in it.
func isIDColumn(first, l string) bool {
	return strings.EqualFold(first, "id") && !aRecord.MatchString(l)
}

// partsOf gives the IDs that the page p with the front matter h defines beside its own, each once, sorted: the rows of a
// table whose first column is headed ID, the sections that start with an ID of two parts, and the facets that the
// text of an item names (F31.a for "a. Merge: ...") or its front matter lists (facets.go), and the requirements of the page p (Requirements: also a line
// "- R1: ..."). Any other place only mentions an ID, and so do a list of bugs, a
// record of what was removed and a code fence: an item that is gone is not known because a page still names it.
func partsOf(p string, b []byte, h head) (out []string) {
	if h.state != Backlogged {
		for _, r := range definitions(p, b, h) {
			if r.Listed && r.ID != h.id {
				out = append(out, r.ID)
			}
		}
	}
	facets := func(id, text string) {
		if id == "" {
			return
		}
		for _, m := range facetText.FindAllStringSubmatch(text, -1) {
			out = append(out, id+"."+m[1])
		}
	}
	for _, f := range h.Facets {
		if h.id != "" && f.Letter != "" {
			out = append(out, h.id+"."+f.Letter)
		}
	}
	_, body, _ := fenced(string(b))
	var above sections
	var code keep.Fence
	here, table, defines := "", false, false // here is the ID of the section
	for l := range strings.Lines(body) {
		if code.In(l) {
			table = false
			continue
		}
		l = strings.TrimSpace(l)
		text := codeSpan.ReplaceAllString(l, " ")
		facets(h.id, text)
		if strings.HasPrefix(l, "|") {
			first, _, _ := strings.Cut(l[1:], "|")
			first = strings.Trim(first, " \t*`")
			row := here
			if !table { // the head of a table
				table = true
				defines = isIDColumn(first, l) && !above.record()
			} else if defines && rowID.MatchString(first) {
				row = first
				out = append(out, row)
			}
			facets(row, text)
			continue
		}
		table = false
		if m := headingAt.FindStringSubmatch(l); m != nil {
			here = ""
			above.enter(len(m[1]), m[2])
			if d := sectionID.FindStringSubmatch(m[2]); d != nil && !above.record() {
				here = d[1]
				out = append(out, here)
			}
		}
		facets(here, text)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// Planted says whether p is test data (a testdata/ folder): its text and its faults are planted for a test, so no
// rule of the project's own files reads it, and an ID in it is no item. A one-off script that SE keeps in docs/scripts/
// (F54.e) is the same: it stays as it ran.
func Planted(p string) bool {
	return strings.HasPrefix(p, sio.ScriptsDir) || slices.Contains(strings.Split(path.Dir(p), "/"), "testdata")
}

// Letters gives the letters that an ID starts with, which it shares with the IDs of its kind: F of F31.a, DEC of DEC-U81.
func Letters(id string) string {
	if i := strings.IndexAny(id, "-0123456789"); i >= 0 {
		id = id[:i]
	}
	return strings.TrimSpace(id)
}
