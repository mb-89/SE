package checks

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"path"
	"regexp"
	"slices"
	"strings"
)

// The requirements and the tests of a project as its files hold them. A project that SE did not make has them too: a
// requirement is a line, a table row or a section of a Markdown page that starts with an ID; a test names it in a
// comment line `serves: <id>`. An item of SE (front matter, kind requirement) is a requirement as well.

// Requirement is one requirement: its ID, where it is, and its text on one line. listed says that its place names it a
// requirement: the page, the heading above it or the kind of the item. Any other ID counts only when a test names it.
type Requirement struct {
	ID, Path string
	Line     int
	Text     string
	listed   bool
}

// ServingTest is one test: its id as se test gives it ("<file>::<name>"), the ids its comments name, and the hash of
// its own lines with the values and helpers of its file that it uses.
type ServingTest struct {
	ID, File, Name string
	Serves         []string
	Hash           string
}

const (
	idText = `[A-Z][A-Za-z]*(?:[-_][A-Z]+)*[-_]?\d+(?:[.-]\d+)*(?:\.?[a-z])?`
	// marks are the signs of Markdown around an ID: **R1**, [R1], `R1`
	marksText = "[*_`\\[(]*(" + idText + ")[*_`\\])]*"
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
	// noID are the names of standards that look like an ID.
	noID = regexp.MustCompile(`^(?:UTF|ISO|SHA|RFC|MD|IPv|IP|HTTP|AES|X|WCAG|IEEE|EN|DIN)[-_]?\d`)
)

// requirementsIn gives the requirements of the Markdown page p, in their order.
func requirementsIn(p string, b []byte) []Requirement {
	lines := strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
	var out []Requirement
	first := 0 // the first line below the front matter
	page := reqPage.MatchString(p)
	it, isItem := itemOf(b)
	if isItem {
		for first = 1; first < len(lines) && !strings.HasPrefix(lines[first], "---"); first++ {
		}
		first++
		if it.state == "backlogged" {
			return nil
		}
		page = page && it.kind == ""
	}
	open := -1               // the requirement whose text goes on, an index of out
	level, indent := 0, 0    // of the open one: its heading level (0: a line), and the indent of its line
	gap := false             // a blank line came after the open one's text
	above := map[int]bool{}  // heading level -> its title says requirements
	fence, item := false, -1 // in a code block; the item itself, an index of out
	var asides map[int]bool  // the columns of the table that are no text
	add := func(id string, line int, text string) {
		listed := page || isItem && it.kind == "requirement"
		for _, is := range above {
			listed = listed || is
		}
		out = append(out, Requirement{ID: id, Path: p, Line: line + 1, Text: text, listed: listed})
	}
	if isItem && it.kind == "requirement" {
		at := first
		for at+1 < len(lines) && strings.TrimSpace(lines[at]) == "" {
			at++
		}
		add(it.id, at, "")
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
			above[len(h[1])] = strings.Contains(strings.ToLower(h[2]), "requirement")
			if open >= 0 && (level == 0 || len(h[1]) <= level) {
				open = -1
			}
			if m := reqHeading.FindStringSubmatch(l); m != nil && !noID.MatchString(m[2]) {
				add(m[2], i, m[3])
				open, level, gap = len(out)-1, len(m[1]), false
				continue
			}
		}
		may := strings.ContainsAny(l, "0123456789") // an ID has a digit
		if !strings.HasPrefix(strings.TrimSpace(l), "|") {
			asides = nil
		} else if i+1 < len(lines) && ruleRow.MatchString(lines[i+1]) && strings.Contains(lines[i+1], "|") {
			asides = map[int]bool{}
			for n, c := range cells(l) {
				asides[n] = asideName.MatchString(strings.Trim(c, "*_ "))
			}
			continue
		} else if m := partsOf(reqRow, l, may); m != nil {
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
		if m := partsOf(reqLine, l, may); m != nil && !noID.MatchString(m[3]) {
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

// partsOf gives the parts of the line that r reads, when it may: most lines of a page have no ID, and need no reading.
func partsOf(r *regexp.Regexp, l string, may bool) []string {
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

// textHash is the short hash of the text of a requirement, as a confirmation names it.
func textHash(text string) string { return hashOf(text)[:12] }

func hashOf(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

var (
	testPath = regexp.MustCompile(`(?i)(?:^|/)(?:tests?|specs?|__tests__)/|(?:^|[/_.-])(?:test|spec)[_.-]|[_.-](?:tests?|spec)\.\w+$`)
	namedEnd = regexp.MustCompile(`Tests?\.\w+$`) // FeeTest.java

	goTestAt = regexp.MustCompile(`^()func (Test\w*)\(\w+ \*testing\.T\)`)
	pyTestAt = regexp.MustCompile(`^(\s*)(?:async\s+)?def\s+(test\w*)\s*\(`)
	jsTestAt = regexp.MustCompile("^(\\s*)(?:test|it)(?:\\.\\w+)*(?:\\(.*\\))?\\s*\\(\\s*(?:'([^']*)'|\"([^\"]*)\"|`([^`]*)`)")
	pyClass  = regexp.MustCompile(`^class\s+(\w+)`)
	defined  = regexp.MustCompile(`^(?:export\s+)?(?:async\s+)?(?:def|class|func|function|type|var|const|let)\s+(\w+)|^(\w+)\s*(?::[^=]+)?=[^=]|^\s+(\w+)\s*(?:\w+\s*)?=[^=]`)
	word     = regexp.MustCompile(`\w+`)
)

// IsTest says whether the code file p holds tests, by its name or its folder.
func IsTest(p string) bool { return isCode(p) && (testPath.MatchString(p) || namedEnd.MatchString(p)) }

// testAt gives the reading of a test's first line for the language of p: the indent and the name; nil for a language
// whose tests SE cannot tell apart.
func testAt(p string) *regexp.Regexp {
	switch path.Ext(p) {
	case ".go":
		return goTestAt
	case ".py":
		return pyTestAt
	case ".js", ".jsx", ".ts", ".tsx":
		return jsTestAt
	}
	return nil
}

// span is a part of a file: its lines from to end (not in it).
type span struct {
	from, end int
	name      string
}

// testsIn gives the tests of the file p; none when it holds no test. A file in whose language SE does not see the
// single tests is one test.
func testsIn(p string, b []byte) []ServingTest {
	if !IsTest(p) {
		return nil
	}
	lines := strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
	marked := map[int][]string{} // line -> the ids it names
	for i, l := range lines {
		for _, v := range comments([]byte(l), "serves", "traces") {
			marked[i] = append(marked[i], ids(v)...)
		}
	}
	at := testAt(p)
	var tests []span
	for i := 0; at != nil && i < len(lines); i++ {
		if m := at.FindStringSubmatch(lines[i]); m != nil {
			s := testSpan(p, lines, i, len(m[1]), strings.Join(m[2:], ""))
			tests = append(tests, s)
			i = s.end - 1
		}
	}
	if len(tests) == 0 {
		var all []string
		for _, i := range sortedKeys(marked) {
			all = append(all, marked[i]...)
		}
		return []ServingTest{{ID: p, File: p, Serves: all, Hash: hashOf(string(b))}}
	}
	inTest := func(i int) bool {
		return slices.ContainsFunc(tests, func(s span) bool { return i >= s.from && i < s.end })
	}
	var file []string // the ids that stand outside every test: each test of the file serves them
	for _, i := range sortedKeys(marked) {
		if !inTest(i) {
			file = append(file, marked[i]...)
		}
	}
	parts := chunks(lines, inTest)
	var out []ServingTest
	for _, s := range tests {
		t := ServingTest{ID: p + "::" + s.name, File: p, Name: s.name, Serves: slices.Clone(file)}
		for i := s.from; i < s.end; i++ {
			t.Serves = append(t.Serves, marked[i]...)
		}
		own := solid(lines[s.from:s.end])
		words := map[string]bool{}
		for _, w := range word.FindAllString(own, -1) {
			words[w] = true
		}
		for _, c := range parts { // the values and helpers of the file it uses
			if slices.ContainsFunc(c.names, func(n string) bool { return words[n] }) {
				own += "\n" + c.text
			}
		}
		t.Hash = hashOf(own + "\n" + strings.Join(file, ","))
		out = append(out, t)
	}
	return out
}

// testSpan gives the test whose first line is at, with the comments and decorators above it.
func testSpan(p string, lines []string, at, indent int, name string) span {
	s := span{from: at, end: at + 1, name: name}
	depth := func(l string) int { return len(l) - len(strings.TrimLeft(l, " \t")) }
	for s.from > 0 {
		l := strings.TrimSpace(lines[s.from-1])
		if depth(lines[s.from-1]) != indent || l == "" || !slices.ContainsFunc([]string{"//", "#", "@", "*", "/*"}, func(m string) bool { return strings.HasPrefix(l, m) }) {
			break
		}
		s.from--
	}
	python := path.Ext(p) == ".py"
	if !python && strings.HasSuffix(strings.TrimRight(lines[at], "; \t"), map[bool]string{true: "}", false: ")"}[path.Ext(p) == ".go"]) {
		return s // a test on one line
	}
	for ; s.end < len(lines); s.end++ {
		l := lines[s.end]
		if strings.TrimSpace(l) == "" || depth(l) > indent {
			continue
		}
		closes := strings.ContainsAny(l[indent:indent+1], ")]}")
		if closes && !python {
			s.end++
			break
		}
		if !closes {
			break
		}
	}
	for s.end > at+1 && strings.TrimSpace(lines[s.end-1]) == "" {
		s.end--
	}
	if python {
		for i := at - 1; i >= 0 && indent > 0; i-- {
			if m := pyClass.FindStringSubmatch(lines[i]); m != nil {
				s.name = m[1] + "::" + name
				break
			}
		}
	}
	return s
}

// chunk is a part of a file at its top level that is no test, with the names it defines.
type chunk struct {
	names []string
	text  string
}

// chunks gives the parts of the lines at the top level outside the tests.
func chunks(lines []string, inTest func(int) bool) []chunk {
	var out []chunk
	var cur []string
	flush := func() {
		var c chunk
		for i, l := range cur {
			if m := defined.FindStringSubmatch(l); m != nil && (i == 0 || m[3] != "") {
				c.names = append(c.names, cmp.Or(m[1], m[2], m[3]))
			}
		}
		if len(c.names) > 0 {
			c.text = solid(cur)
			out = append(out, c)
		}
		cur = nil
	}
	for i, l := range lines {
		if inTest(i) {
			flush()
			continue
		}
		if l != "" && !strings.ContainsAny(l[:1], " \t)]}#/") {
			flush()
		}
		cur = append(cur, l)
	}
	flush()
	return out
}

// solid gives the lines without the blank ones and the blanks at their ends.
func solid(lines []string) string {
	var out []string
	for _, l := range lines {
		if l = strings.TrimRight(l, " \t"); l != "" {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

// sortedKeys gives the keys of m in order.
func sortedKeys(m map[int][]string) []int {
	var out []int
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// ran says whether the result of the test id belongs to t: its id, a case of it (pytest: "[...]"), or a name of Jest,
// which puts the names of the describe blocks before it and fills the marks of a table test.
func (t ServingTest) ran(id string) bool {
	if id == t.ID || strings.HasPrefix(id, t.ID+"[") {
		return true
	}
	name, ok := strings.CutPrefix(id, t.File+"::")
	if !ok || testAt(t.File) != jsTestAt {
		return ok && t.Name == "" // a file that is one test: each result of the file
	}
	if name == t.Name || strings.HasSuffix(name, " "+t.Name) {
		return true
	}
	if !strings.ContainsAny(t.Name, "%$") {
		return false
	}
	parts := regexp.MustCompile(`%\w|\$\{[^}]*\}|\$\w+`).Split(t.Name, -1)
	for i := range parts {
		parts[i] = regexp.QuoteMeta(parts[i])
	}
	ok, _ = regexp.MatchString(`(?:^| )`+strings.Join(parts, ".*")+`$`, name)
	return ok
}

var (
	reqID       = regexp.MustCompile(`^` + idText + `$`)
	contractUse = regexp.MustCompile(`\.[ue]\d+$`) // C19.u5, an entry of contracts.json (tst-002)
)
