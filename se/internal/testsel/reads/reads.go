// Package reads says what a file of a project is written in, and what the code of a test names outside its own folder: that much is known of
// what a test reads.
package reads

import (
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"se/internal/checks"
	sio "se/internal/io"
	"se/internal/testsel/events"
)

// Language gives the language of the file p, or "". go.mod and go.sum are Go's. A one-off script that SE keeps has none: it
// is no code of the project.
func Language(p string) string {
	if strings.HasPrefix(p, sio.ScriptsDir) {
		return ""
	}
	if b := path.Base(p); b == "go.mod" || b == "go.sum" {
		return "go"
	}
	return map[string]string{
		".go": "go", ".py": "python", ".js": "javascript", ".jsx": "javascript", ".ts": "javascript", ".tsx": "javascript",
		".rs": "rust", ".java": "java", ".kt": "kotlin", ".c": "c", ".h": "c", ".cpp": "c++", ".cs": "c#", ".rb": "ruby",
		".swift": "swift", ".php": "php",
	}[path.Ext(p)]
}

// climbs is a path in the code that leads out of its folder: "../../stories", or the parts of a Join: "..", "..", "stories".
var climbs = regexp.MustCompile("[\"`]\\.\\.(?:/[^\"`\n]*)?[\"`](?:\\s*,\\s*[\"`][^\"`\n]*[\"`])*")

var aText = regexp.MustCompile("[\"`]([^\"`\n]*)[\"`]")

// Outside gives the folders outside its own, and the patterns of files, that the code b of the file p names, from the top of the
// repository; "." is the whole tree.
func Outside(p string, b []byte) []string {
	var out []string
	for _, l := range climbs.FindAllString(string(b), -1) {
		var parts []string
		for _, m := range aText.FindAllStringSubmatch(l, -1) {
			parts = append(parts, m[1])
		}
		to := parts[0]
		if to == ".." {
			to = path.Join(parts...)
		}
		if to = path.Join(path.Dir(p), to); to != ".." && !strings.HasPrefix(to, "../") && !slices.Contains(out, to) {
			out = append(out, to)
		}
	}
	return out
}

// A table of cases is data (checks, cases.go), and a test of the project runs it: each case is a sub-test with the ID of the
// case. Many a sub-test has a common name, such as "empty". So a sub-test counts for a case only where its test reads the table:
// the table lies in the folder of the test or below it, or the code of the test names it.
// A limit stays: where two tests of one package can both read the table, a sub-test of the same name in either counts for the case.

// Tables reads the code of the tests, each file once.
type Tables struct {
	files sio.Files
	texts map[string]string
}

// In gives the reader of the tests in files.
func In(files sio.Files) Tables { return Tables{files, map[string]string{}} }

// Cases gives the results of the cases that a test ran, by the id of the case in tests ("<table>::<case>"). ran has the results by the name
// of the sub-test, or by that id when they are kept already.
func (r Tables) Cases(test string, ran, tests map[string]string) map[string]string {
	var out map[string]string
	for id := range tests {
		name := checks.CaseOf(id)
		if name == "" {
			continue
		}
		res := ran[id] // it is kept already
		if res == "" {
			if res = events.Worse(ran[name], ran[subtest(name)]); res == "" || !r.reads(test, strings.TrimSuffix(id, "::"+name)) {
				continue
			}
		}
		if out == nil {
			out = map[string]string{}
		}
		out[id] = res
	}
	return out
}

// reads says whether the code of the test names the table, or lies above it.
func (r Tables) reads(test, table string) bool {
	file, _, _ := strings.Cut(test, "::")
	dir := path.Dir(file)
	if dir == "." || strings.HasPrefix(table, dir+"/") {
		return true
	}
	from := []string{file}
	if Language(file) == "go" { // the package shares its code
		from = GoFiles(r.files, dir)
	}
	for _, p := range from {
		text, ok := r.texts[p]
		if !ok {
			b, _ := r.files.Read(p)
			text = string(b)
			r.texts[p] = text
		}
		if strings.Contains(text, path.Base(table)) {
			return true
		}
		for _, to := range Outside(p, []byte(text)) {
			if like, _ := path.Match(to, table); like || to != "." && strings.HasPrefix(table, to+"/") {
				return true
			}
		}
	}
	return false
}

// GoFiles gives the Go files of the folder.
func GoFiles(files sio.Files, dir string) []string {
	names, _ := files.List(dir)
	var out []string
	for _, n := range names {
		if path.Ext(n) == ".go" {
			out = append(out, path.Join(dir, path.Base(n)))
		}
	}
	return out
}

// subtest gives the name that Go gives a sub-test (testing.T.Run): a blank becomes _, and what does not print its escape.
func subtest(name string) string {
	var b strings.Builder
	for _, r := range name {
		switch {
		case unicode.IsSpace(r):
			b.WriteByte('_')
		case !strconv.IsPrint(r):
			s := strconv.QuoteRune(r)
			b.WriteString(s[1 : len(s)-1])
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
