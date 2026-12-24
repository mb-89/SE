// Package issuerefs is the check that keeps the repository and the issues apart (VC3.3, IF6): it warns where a
// Markdown document needs an issue to make sense. It is a pure function of one file: it reads no issue and calls no
// forge, so it works with no remote and no token (R7).
//
// traces: IF6, F32
package issuerefs

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode"

	"se/internal/errid"
	"se/internal/errid/register"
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
	// marker is what opens a block line and is no text: a heading, a quote, a list marker, a task box.
	marker = regexp.MustCompile(`^\s*(?:>\s*)*(?:#{1,6}\s+|(?:[-*+]|\d+[.)])\s+(?:\[[ xX]\]\s+)?)?`)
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
func Check(p string, data []byte) []msg.Finding { return check(p, string(data), find) }

// itemID is the ID of an item, a rule or a decision of SE: F32.d, chk-009, DEC-U22. An ID with no dot and no dash (R1, S3) is also a
// name of other things, so it is none here.
var itemID = regexp.MustCompile(`\b[A-Z]{1,4}\d+(?:\.\d+)*\.(?:\d+|[a-z])\b|\b(?:DEC|CR)-[A-Z]?\d+\w?\b|\b[a-z]{2,5}-\d{3}\b`)

// named gives the places of the references of a message in s: those of a document, and the IDs of SE.
func named(s string) [][]int {
	loc := find(s)
	for _, m := range itemID.FindAllStringIndex(s, -1) {
		if id := s[m[0]:m[1]]; id[0] >= 'a' && !slices.ContainsFunc(register.Entries(), func(e register.Entry) bool { return e.ID.String() == id }) {
			continue // sha-256
		}
		loc = append(loc, m)
	}
	return apart(loc)
}

// Refs gives the references of a text, each as it is written.
func Refs(text string) []string {
	var out []string
	for _, l := range named(text) {
		out = append(out, text[l[0]:l[1]])
	}
	return out
}

// meaning is what gives a reference its meaning right after it: "#12, the slow search" or "#12 (the slow search)".
var meaning = regexp.MustCompile(`(?i)^(?:,\s+(?:the|a|an|your|our)\s|\s\(\pL|:\s+\pL)`)

// Message gives the findings of a message of the agent to the person. An ID of SE is a reference there too. The person used those in
// known, so they say something alone, and so does one whose meaning stands elsewhere in the message.
func Message(text string, known []string) []msg.Finding {
	known = slices.Clone(known)
	for _, u := range units(text) {
		loc := named(u.text)
		rule, _ := judge(u, loc)
		for _, l := range loc {
			if rule == "" || meaning.MatchString(u.text[l[1]:]) {
				known = append(known, u.text[l[0]:l[1]])
			}
		}
	}
	return check("message", text, func(s string) [][]int {
		return slices.DeleteFunc(named(s), func(l []int) bool { return slices.Contains(known, s[l[0]:l[1]]) })
	})
}

func check(p, data string, find func(string) [][]int) []msg.Finding {
	var out []msg.Finding
	seen := map[string]bool{}
	for _, u := range units(data) {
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
	sort.SliceStable(out, func(i, j int) bool { return out[i].Line < out[j].Line })
	return out
}

// judge says which rule a unit breaks, "" for none, and why. loc are the places of its references.
func judge(u unit, loc [][]int) (rule, cause string) {
	if len(loc) == 0 {
		return "", ""
	}
	first := u.text[loc[0][0]:loc[0][1]]
	masked, bare := mask(u.text, loc)
	sentence := strings.TrimSpace(u.text)
	if deferral.MatchString(masked) {
		return Defers, fmt.Sprintf("the sentence %q sends the reader to %s", clip(sentence), first)
	}
	if words(bare) < minWords {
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
	return apart(loc)
}

// apart gives the places in order, without one that lies in an earlier one.
func apart(loc [][]int) [][]int {
	sort.Slice(loc, func(i, j int) bool { return loc[i][0] < loc[j][0] })
	var out [][]int
	for _, l := range loc {
		if len(out) == 0 || l[0] >= out[len(out)-1][1] { // a reference inside an earlier one is dropped
			out = append(out, l)
		}
	}
	return out
}

// mask gives the text with each reference as \x00 (to find a deferral), and with each reference cut out (to count
// the words that are left).
func mask(s string, loc [][]int) (masked, bare string) {
	var m, b strings.Builder
	at := 0
	for _, l := range loc {
		m.WriteString(s[at:l[0]])
		b.WriteString(s[at:l[0]])
		m.WriteByte(0)
		at = l[1]
	}
	m.WriteString(s[at:])
	b.WriteString(s[at:])
	return m.String(), b.String()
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
			if body != l || isBlockStart(l) {
				flush()
			}
			block = append(block, unit{text: strings.TrimSpace(body), lines: fill(len(strings.TrimSpace(body)), n)})
		}
	}
	flush()
	return out
}

// heading is a heading line: one to six # and a space. A wrapped line that begins with a reference such as
// "#116561" is no heading.
var heading = regexp.MustCompile(`^\s*#{1,6}(?:\s|$)`)

// isBlockStart tells whether a line begins its own block: a heading.
func isBlockStart(l string) bool { return heading.MatchString(l) }

// strip takes code spans out of a line (they are quoted, not prose; a span counts as one word) and turns links
// into their text.
func strip(l string) string {
	l = codeSpan.ReplaceAllString(l, "code")
	return mdLink.ReplaceAllString(l, "$1")
}

func fill(n, line int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = line
	}
	return out
}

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
			out = append(out, slice(u, from, i+1))
			from = i + 1
		}
	}
	if from < len(u.text) {
		out = append(out, slice(u, from, len(u.text)))
	}
	return out
}

func slice(u unit, a, b int) unit { return unit{text: u.text[a:b], lines: u.lines[a:b]} }
