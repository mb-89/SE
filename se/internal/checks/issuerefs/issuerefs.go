// Package issuerefs is the check that keeps the repository and the issues apart (VC3.3, IF6): it warns where a
// Markdown document needs an issue to make sense. It is a pure function of one file: it reads no issue and calls no
// forge, so it works with no remote and no token (R7).
package issuerefs

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"se/internal/errid"
	"se/internal/msg"
)

// The two rules of the check. Both give warnings (R4).
const (
	// Defers is the rule of a sentence that sends the reader to an issue.
	Defers = string(errid.IssuerefsDefers)
	// Bare is the rule of a sentence, list item or table cell that says nothing once its references are out.
	Bare = string(errid.IssuerefsBare)
)

// minWords is the least count of words a sentence needs beside its references (R3).
const minWords = 3

// expectation is what both rules expect (IF6).
const expectation = "the repository reads without the issues (IF6)"

var (
	// refs are the issue references (R1) that are no #<n>: a forge URL of an issue or pull request,
	// and GH-<n>.
	refs = regexp.MustCompile(`https?://[^\s)>\]]+/(?:issues|pull)/\d+[^\s)>\]]*|\bGH-\d+\b`)
	// hashRef is #<n> not after a letter, a digit, a slash, a # or an ampersand, and <owner>/<repo>#<n> not inside a
	// path (a file anchor such as dir/file.md#3 is no issue); the group is the reference.
	hashRef = regexp.MustCompile(`(?:^|[^\w&/#])(#\d+\b)|(?:^|[^\w/.-])([\w-]+/[\w-]+#\d+\b)`)
	// codeSpan is an inline code span.
	codeSpan = regexp.MustCompile("`+[^`]*`+")
	// mdLink is a Markdown inline link or image; its text stays, its target goes.
	mdLink = regexp.MustCompile(`!?\[([^\]]*)\]\(\s*<?[^)\s>]*>?(?:\s+"[^"]*")?\s*\)`)
	// fence opens or closes a fenced code block.
	fence = regexp.MustCompile("^\\s{0,3}(```+|~~~+)")
	// marker is what opens a block line and is no text: a heading, a quote, a list marker, a task box. A heading is one to six # and a
	// space: a wrapped line that begins with a reference such as "#116561" is none.
	marker = regexp.MustCompile(`^\s*(?:>\s*)*(?:#{1,6}(?:\s+|$)|(?:[-*+]|\d+[.)])\s+(?:\[[ xX]\]\s+)?)?`)
	// deferral is a phrase that sends the reader away, then the reference (placeholder \x00) (R2).
	deferral = regexp.MustCompile(`(?i)\b(?:see(?:\s+also)?|cf\.?|per|as\s+in|as\s+discussed\s+in|details\s+in|described\s+in|from|tracked\s+in)[\s:]*[(\[]?\x00`)
	// abbrev ends in a full stop and does not end a sentence.
	abbrev = regexp.MustCompile(`(?i)(?:\b(?:cf|e\.g|i\.e|vs|etc|approx|no)|\b[a-z])\.$`)
)

// unit is one thing to read: a sentence, a list item or a table cell, with the lines its characters come from.
type unit struct {
	text  string
	lines []int // lines[i] is the line of text[i]
}

// Check gives the findings of the Markdown file p with the content data, in the order of their lines. Front
// matter, fenced code and code spans are skipped (R1). A sentence has at most one finding; a second finding of one
// rule on one line is left out, so that every id is unique.
func Check(p string, data []byte) []msg.Finding {
	var out []msg.Finding
	seen := map[string]bool{}
	for _, u := range units(string(data)) {
		loc := find(u.text)
		if len(loc) == 0 {
			continue
		}
		rule, cause := judge(u, loc)
		if rule == "" {
			continue
		}
		line := u.lines[loc[0][1]-1] // the line where the reference ends
		f := finding(rule, p, line, cause)
		if seen[f.ID] {
			continue
		}
		seen[f.ID] = true
		out = append(out, f)
	}
	slices.SortStableFunc(out, func(a, b msg.Finding) int { return a.Line - b.Line })
	return out
}

// judge says which rule a unit breaks, "" for none, and why. loc are the places of its references.
func judge(u unit, loc [][]int) (rule, cause string) {
	first := u.text[loc[0][0]:loc[0][1]]
	masked, at := "", 0 // the text with each reference as \x00
	for _, l := range loc {
		masked, at = masked+u.text[at:l[0]]+"\x00", l[1]
	}
	masked += u.text[at:]
	sentence := strings.TrimSpace(u.text)
	if deferral.MatchString(masked) {
		return Defers, fmt.Sprintf("the sentence %q sends the reader to %s", clip(sentence), first)
	}
	if words(strings.ReplaceAll(masked, "\x00", "")) < minWords {
		return Bare, fmt.Sprintf("the sentence %q says nothing without %s", clip(sentence), first)
	}
	return "", ""
}

// find gives the places [from, to) of the references in s, in order.
func find(s string) [][]int {
	loc := refs.FindAllStringIndex(s, -1)
	for _, m := range hashRef.FindAllStringSubmatchIndex(s, -1) {
		if m[2] >= 0 {
			loc = append(loc, m[2:4])
		} else {
			loc = append(loc, m[4:6])
		}
	}
	slices.SortFunc(loc, func(a, b []int) int { return a[0] - b[0] })
	var out [][]int
	for _, l := range loc {
		if len(out) == 0 || l[0] >= out[len(out)-1][1] { // a reference inside an earlier one is dropped
			out = append(out, l)
		}
	}
	return out
}

// words counts the words of s: runs with a letter or a digit.
func words(s string) int {
	n := 0
	for _, w := range strings.Fields(s) {
		if strings.IndexFunc(w, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) >= 0 {
			n++
		}
	}
	return n
}

// clip shortens a sentence for a cause.
func clip(s string) string {
	r := []rune(s)
	if len(r) > 80 {
		return string(r[:77]) + "..."
	}
	return s
}

// finding gives one finding in the shape of CK1.1: its id is <rule>@<path>:<line>.
func finding(rule, p string, line int, cause string) msg.Finding {
	return msg.Finding{
		Type: "finding", V: msg.Version("finding"),
		ID:          fmt.Sprintf("%s@%s:%d", rule, p, line),
		Rule:        rule,
		Severity:    "warning",
		Path:        p,
		Line:        line,
		Cause:       cause,
		Expectation: expectation,
		Remedy: "say in the sentence what the issue says, and keep the reference only as a pointer; " +
			"write a step as \"step 3\", with no #",
		Link: "se help " + rule,
	}
}

// units cuts the document into the things to read, with front matter, fenced code and code spans taken out.
func units(doc string) []unit {
	lines := strings.Split(strings.ReplaceAll(doc, "\r\n", "\n"), "\n")
	var out []unit
	var block []unit // the lines of the paragraph that is open, as units of one line
	flush := func() {
		if len(block) > 0 {
			out = append(out, sentences(join(block))...)
		}
		block = nil
	}
	start := 0
	if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		for i := 1; i < len(lines); i++ {
			if strings.TrimSpace(lines[i]) == "---" {
				start = i + 1
				break
			}
		}
	}
	var open string // the fence that is open
	for i := start; i < len(lines); i++ {
		l, n := lines[i], i+1
		if m := fence.FindStringSubmatch(l); m != nil {
			switch {
			case open == "":
				flush()
				open = m[1][:1]
			case m[1][:1] == open:
				open = ""
			}
			continue
		}
		if open != "" {
			continue
		}
		l = strip(l)
		t := strings.TrimSpace(l)
		switch {
		case t == "":
			flush()
		case strings.HasPrefix(t, "|"):
			flush()
			out = append(out, cells(t, n)...)
		default:
			body := marker.ReplaceAllString(l, "")
			if body != l {
				flush()
			}
			body = strings.TrimSpace(body)
			block = append(block, unit{text: body, lines: fill(len(body), n)})
		}
	}
	flush()
	return out
}

// strip takes code spans out of a line (they are quoted, not prose; a span counts as one word) and turns links
// into their text.
func strip(l string) string {
	l = codeSpan.ReplaceAllString(l, "code")
	return mdLink.ReplaceAllString(l, "$1")
}

func fill(n, line int) []int { return slices.Repeat([]int{line}, n) }

// cells gives the cells of a table row at line n; the separator row gives none.
func cells(t string, n int) []unit {
	var out []unit
	for _, c := range strings.Split(strings.Trim(t, "|"), "|") {
		c = strings.TrimSpace(c)
		if strings.Trim(c, "-: ") == "" {
			continue
		}
		out = append(out, unit{text: c, lines: fill(len(c), n)})
	}
	return out
}

// join makes one unit of the lines of a paragraph.
func join(b []unit) unit {
	var u unit
	for i, x := range b {
		if i > 0 {
			u.text += " "
			u.lines = append(u.lines, x.lines[0])
		}
		u.text += x.text
		u.lines = append(u.lines, x.lines...)
	}
	return u
}

// sentences cuts a unit at each full stop, question mark or exclamation mark that ends a sentence.
func sentences(u unit) []unit {
	var out []unit
	from := 0
	for i := 0; i < len(u.text); i++ {
		c := u.text[i]
		if (c == '.' || c == '!' || c == '?') && (i+1 == len(u.text) || u.text[i+1] == ' ') &&
			!abbrev.MatchString(u.text[from:i+1]) {
			out = append(out, unit{u.text[from : i+1], u.lines[from : i+1]})
			from = i + 1
		}
	}
	if from < len(u.text) {
		out = append(out, unit{u.text[from:], u.lines[from:]})
	}
	return out
}
