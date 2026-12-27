package checks

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/items"
)

// The tests of a project as its files hold them. A project that SE did not make has them too: a test names the
// requirement it checks in a comment line `serves: <id>`. The requirements themselves the Items element reads
// (items.Requirements), which holds the one rule of what defines an ID.

// Requirement is one requirement as the Items element reads it.
type Requirement = items.Requirement

// ServingTest is one test: its id as se test gives it ("<file>::<name>"), the ids its comments name, and the hash of
// its own lines with the values and helpers of its file that it uses.
type ServingTest struct {
	ID, File, Name string
	Line           int
	Serves         []string
	Hash           string
}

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
		t := ServingTest{ID: p + "::" + s.name, File: p, Name: s.name, Line: s.from + 1, Serves: slices.Clone(file)}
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

// decorator gives the first line of a decorator over several lines that ends above the line below; -1 for none.
func decorator(lines []string, below, indent int, depth func(string) int) int {
	for i := below - 1; i >= 0; i-- {
		l := strings.TrimSpace(lines[i])
		switch {
		case l == "":
			return -1
		case depth(lines[i]) > indent || strings.ContainsAny(l[:1], ")]}"):
		case strings.HasPrefix(l, "@"):
			return i
		default:
			return -1
		}
	}
	return -1
}

// testSpan gives the test whose first line is at, with the comments and decorators above it.
func testSpan(p string, lines []string, at, indent int, name string) span {
	s := span{from: at, end: at + 1, name: name}
	depth := func(l string) int { return len(l) - len(strings.TrimLeft(l, " \t")) }
	for s.from > 0 {
		l := strings.TrimSpace(lines[s.from-1])
		if depth(lines[s.from-1]) != indent || l == "" || !slices.ContainsFunc([]string{"//", "#", "@", "*", "/*"}, func(m string) bool { return strings.HasPrefix(l, m) }) {
			if d := decorator(lines, s.from, indent, depth); d >= 0 {
				s.from = d
				continue
			}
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
func (t Node) ran(id string) bool {
	if id == t.ID || strings.HasPrefix(id, t.ID+"[") {
		return true
	}
	name, ok := strings.CutPrefix(id, t.Path+"::")
	if !ok || testAt(t.Path) != jsTestAt {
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
	reqID       = regexp.MustCompile(`^` + items.IDText + `$`)
	contractUse = regexp.MustCompile(`\.[ue]\d+$`) // C19.u5, an entry of contracts.json (chk-035)
)
