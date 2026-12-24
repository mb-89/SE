package items

// This file says what a page of the project defines: its text without the head, the IDs in it, and which pages count.

import (
	"path"
	"regexp"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/keep"
)

var (
	// rowID is the ID of a row (F31, F31a, DEC-U81), and sectionID the ID of two parts that a section starts with
	// (### DEC-U81 ...): "## Q4 results" and "### F31 crashes at start" define nothing.
	rowID     = regexp.MustCompile(`^[A-Z][A-Za-z]*(?:-[A-Z]*)?\d+(?:\.\d+)*[a-z]?$`)
	sectionID = regexp.MustCompile(`^([A-Z]+-[A-Z]*\d+(?:\.\d+)*[a-z]?)(?:[ \t:]|$)`)
	heading   = regexp.MustCompile(`^(#{1,6})\s+(.*)$`)
	fence     = regexp.MustCompile("^(?:```|~~~)")
	codeSpan  = regexp.MustCompile("``[^`](?:.*?[^`])?``|`[^`]*`")
	// facetText is the place where the text of an item names a facet: "a. Merge: ...".
	facetText = regexp.MustCompile(`(?:^|[^\w'’])([a-z])[.:)]\s`)
	// aRecord is a word that says that a page speaks about items and defines none: a list of bugs or of removed items.
	aRecord = regexp.MustCompile(`(?i)\b(removed|removals?|dropped|withdrawn|deleted|obsolete|superseded|bugs?|defects?)\b`)
)

// isIDColumn says whether the head of a table, its line l with the first cell first, says that each row defines the ID
// in it.
func isIDColumn(first, l string) bool {
	return strings.EqualFold(first, "id") && !aRecord.MatchString(l)
}

// Parts gives the IDs that the page of the item id ("" for none) defines beside id, each once, sorted: the rows of a
// table whose first column is headed ID, the sections that start with an ID of two parts, and the facets that the
// text of an item names (F31.a for "a. Merge: ...") or its front matter lists (facets.go), and the requirements of the page p (Requirements: also a line
// "- R1: ..."). Any other place only mentions an ID, and so do a list of bugs, a
// record of what was removed and a code fence: an item that is gone is not known because a page still names it.
func Parts(p, id string, b []byte) []string {
	var out []string
	for _, r := range Requirements(p, b) {
		if r.Listed && r.ID != id {
			out = append(out, r.ID)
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
	head, body, _ := Fenced(string(b))
	if _, fs := unitsOf(head); id != "" {
		for _, f := range fs {
			if f.Letter != "" {
				out = append(out, id+"."+f.Letter)
			}
		}
	}
	var under [7]bool // for each level of heading, whether the heading in force says that its text is a record
	section, code, table, defines := "", false, false, false
	for l := range strings.Lines(body) {
		l = strings.TrimSpace(l)
		if fence.MatchString(l) {
			code, table = !code, false
			continue
		}
		if code {
			continue
		}
		text := codeSpan.ReplaceAllString(l, " ")
		facets(id, text)
		if strings.HasPrefix(l, "|") {
			first, _, _ := strings.Cut(l[1:], "|")
			first = strings.Trim(first, " \t*`")
			row := section
			if !table { // the head of a table
				table = true
				defines = isIDColumn(first, l) && !slices.Contains(under[:], true)
			} else if defines && rowID.MatchString(first) {
				row = first
				out = append(out, row)
			}
			facets(row, text)
			continue
		}
		table = false
		if m := heading.FindStringSubmatch(l); m != nil {
			section = ""
			under[len(m[1])] = aRecord.MatchString(m[2])
			clear(under[len(m[1])+1:])
			if d := sectionID.FindStringSubmatch(m[2]); d != nil && !slices.Contains(under[:], true) {
				section = d[1]
				out = append(out, section)
			}
		}
		facets(section, text)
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

// Fenced gives the text between the two front matter rulers and the body after them. A text with no front matter
// gives its whole text as the body. Ported from quackitect (src/index/front.go).
func Fenced(text string) (head, body string, ok bool) {
	f, ok := keep.Cut([]byte(text))
	return strings.TrimSuffix(keep.LF(f.Head), "\n"), keep.Plain(f.Body), ok
}

// quotes are the marks of a quotation at the start of a line.
var quotes = regexp.MustCompile(`^(?:[ \t]*> ?)+`)

// Uncoded gives a Markdown text without its Fenced code, and with a space for each code span.
func Uncoded(body string) string {
	var out strings.Builder
	var fence keep.Fence
	for l := range strings.Lines(body) {
		if fence.In(quotes.ReplaceAllString(l, "")) { // also in a quotation
			continue
		}
		out.WriteString(codeSpan.ReplaceAllString(l, " "))
	}
	return out.String()
}
