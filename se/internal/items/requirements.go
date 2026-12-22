package items

import (
	"regexp"
	"slices"
	"strings"

	"se/internal/vc"
)

// This file reads the requirements of the pages, with their texts. What defines an ID is one rule: partsOf (ids.go) takes
// the requirements from here, and both take the head of a table and the record from isIDColumn and aRecord.

// Requirement is one requirement: its ID, where it is, and its text on one line. Listed says that its place names it a
// requirement: the page, the heading above it or the kind of the item. Any other item of a page (a decision, a risk) is
// one only for the test that names it.
type Requirement struct {
	ID, Path string
	Line     int
	Text     string
	Listed   bool
}

const (
	// IDText is the form of the ID of a requirement.
	IDText = `[A-Z][A-Za-z]*(?:[-_][A-Z]+)*[-_]?\d+(?:[.-]\d+)*(?:\.?[a-z])?`
	// marks are the signs of Markdown around an ID: **R1**, [R1], `R1`
	marksText = "[*_`\\[(]*(" + IDText + ")[*_`\\])]*"
)

var (
	reqRow     = regexp.MustCompile(`^\s*\|\s*` + marksText + `\s*\|(.*)$`)
	reqHeading = regexp.MustCompile(`^(#+)\s+` + marksText + `(?:\s*[:.)|–—-])?(?:[*_]*\s+(.*))?$`)
	reqLine    = regexp.MustCompile(`^(\s*)((?:>\s*)?(?:[-*+]\s+|\d+[.)]\s+)?(?:\[[ xX]\]\s+)?)` + marksText + `(\s*[:.)–—]|\s+-)?[*_]*(?:\s+(.*))?$`)
	reqPage    = regexp.MustCompile(`(?i)requirement|(?:^|[/_.-])(?:reqs?|srs|specs?|specification)(?:[/_.-]|$)`)
	headingAt  = regexp.MustCompile(`^(#+)\s+(.*)$`)
	listAt     = regexp.MustCompile(`^(\s*)(?:[-*+]|\d+[.)])\s+`)
	ruleRow    = regexp.MustCompile(`^\s*\|?[\s:|-]*-[\s:|-]*$`)
	// asideName are the names of a column, or of a line below a requirement, that is about it and not its text.
	asideName = regexp.MustCompile(`(?i)^(?:status|state|tests?|tested by|verified by|verification|priority|prio|owner|source|traces?|serves)$`)
	asideLine = regexp.MustCompile(`(?i)^\s*(?:[-*+]\s+)?[*_]*(?:status|state|tests?|tested by|verified by|priority|prio|owner|source|traces?|serves)[*_]*\s*:`)
	// reqColumn is the head of the IDs of a table of requirements; isIDColumn is the one of any table.
	reqColumn = regexp.MustCompile(`(?i)^(?:req(?:uirement)?(?: ?id)?|nr|no\.?|#|key)$`)
	// noID are the names of standards that look like an ID.
	noID = regexp.MustCompile(`^(?:UTF|ISO|SHA|RFC|MD|IPv|IP|HTTP|AES|X|WCAG|IEEE|EN|DIN)[-_]?\d`)
)

// Requirements gives the requirements of the Markdown page p, in their order.
func Requirements(p string, b []byte) []Requirement {
	lines := strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
	var out []Requirement
	first := 0 // the first line below the front matter
	page := reqPage.MatchString(p)
	id, kind, state := itemHead(b)
	if id != "" {
		for first = 1; first < len(lines) && !strings.HasPrefix(lines[first], "---"); first++ {
		}
		first++
		if state == "backlogged" {
			return nil
		}
		page = page && kind == ""
	}
	open := -1               // the requirement whose text goes on, an index of out
	level, indent := 0, 0    // of the open one: its heading level (0: a line), and the indent of its line
	gap := false             // a blank line came after the open one's text
	above := map[int]bool{}  // heading level -> its title says requirements
	fence, item := false, -1 // in a code block; the item itself, an index of out
	var asides map[int]bool  // the columns of the table that are no text
	defines := false         // the head of the table says that its first column holds the IDs of its rows
	var record [7]bool       // heading level -> its text is a record, of bugs or of what was removed
	listed := func() bool {
		for _, is := range above {
			if is {
				return true
			}
		}
		return page || kind == "requirement"
	}
	add := func(id string, line int, text string) {
		out = append(out, Requirement{ID: id, Path: p, Line: line + 1, Text: text, Listed: listed()})
	}
	if kind == "requirement" {
		at := first
		for at+1 < len(lines) && strings.TrimSpace(lines[at]) == "" {
			at++
		}
		add(id, at, "")
		item = 0
	}
	for i := first; i < len(lines); i++ {
		l := lines[i]
		if t := strings.TrimSpace(l); strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			fence = !fence
			continue
		}
		if fence {
			continue
		}
		blank := strings.TrimSpace(l) == ""
		if h := headingAt.FindStringSubmatch(l); h != nil {
			for lv := range above {
				if lv >= len(h[1]) {
					delete(above, lv)
				}
			}
			if n := len(h[1]); n < len(record) {
				record[n] = aRecord.MatchString(h[2])
				clear(record[n+1:])
			}
			above[len(h[1])] = strings.Contains(strings.ToLower(h[2]), "requirement")
			if open >= 0 && (level == 0 || len(h[1]) <= level) {
				open = -1
			}
			if m := reqHeading.FindStringSubmatch(l); m != nil && !noID.MatchString(m[2]) && !slices.Contains(record[:], true) &&
				(listed() || sectionID.MatchString(h[2])) {
				add(m[2], i, m[3])
				open, level, gap = len(out)-1, len(m[1]), false
				continue
			}
		}
		may := strings.ContainsAny(l, "0123456789") // an ID has a digit
		if !strings.HasPrefix(strings.TrimSpace(l), "|") {
			asides = nil
			defines = listed() && !slices.Contains(record[:], true) // a table with no head
		} else if i+1 < len(lines) && ruleRow.MatchString(lines[i+1]) && strings.Contains(lines[i+1], "|") {
			asides = map[int]bool{}
			first := strings.Trim(cells(l)[0], "*_` ")
			defines = isIDColumn(first, l) || listed() && reqColumn.MatchString(first) && !aRecord.MatchString(l)
			defines = defines && !slices.Contains(record[:], true)
			for n, c := range cells(l) {
				asides[n] = asideName.MatchString(strings.Trim(c, "*_ "))
			}
			continue
		} else if m := readBy(reqRow, l, may && defines); m != nil {
			var text []string
			for n, c := range cells(l) {
				if n > 0 && !asides[n] {
					text = append(text, c)
				}
			}
			add(m[1], i, strings.Join(text, " "))
			if level == 0 {
				open = -1
			}
			continue
		}
		if m := readBy(reqLine, l, may && listed() && !slices.Contains(record[:], true)); m != nil && !noID.MatchString(m[3]) {
			fresh := i == first || strings.TrimSpace(lines[i-1]) == "" || headingAt.MatchString(lines[i-1]) || open >= 0 && level == 0 && !gap
			if m[2] != "" || m[4] != "" && fresh {
				add(m[3], i, m[5])
				open, level, indent, gap = len(out)-1, 0, len(m[1]), false
				continue
			}
		}
		switch {
		case blank:
			gap = true
			continue
		case open >= 0 && level == 0:
			deep := len(l)-len(strings.TrimLeft(l, " \t")) > indent
			if gap && !deep || !deep && listAt.MatchString(l) {
				open = -1
			}
		}
		if at := max(open, item); at >= 0 && !asideLine.MatchString(l) {
			out[at].Text += " " + l
		}
	}
	for i := range out {
		out[i].Text = plain(out[i].Text)
	}
	return out
}

// readBy gives the parts of the line that r reads, when it may: most lines of a page have no ID, and need no reading.
func readBy(r *regexp.Regexp, l string, may bool) []string {
	if !may {
		return nil
	}
	return r.FindStringSubmatch(l)
}

// cells gives the cells of a table row.
func cells(l string) []string {
	cs := strings.Split(strings.Trim(strings.TrimSpace(l), "|"), "|")
	for i := range cs {
		cs[i] = strings.TrimSpace(cs[i])
	}
	return cs
}

// plain gives a text on one line without the signs of Markdown for bold and code: a new wrap is no change of it.
func plain(s string) string {
	return strings.Join(strings.Fields(strings.NewReplacer("*", "", "`", "").Replace(s)), " ")
}

// itemHead gives the ID, the kind and the state that the front matter of a page names; "" for none.
func itemHead(b []byte) (id, kind, state string) {
	head, _, _ := fenced(string(b))
	for l := range strings.Lines(head) {
		k, v, _ := strings.Cut(l, ":")
		switch v = strings.Trim(strings.TrimSpace(v), `"'`); k {
		case "kind":
			kind = v
		case "state":
			state = v
		}
	}
	return vc.ItemID(b), kind, state
}
