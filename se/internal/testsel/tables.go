package testsel

import (
	"path"
	"strconv"
	"strings"
	"unicode"

	"se/internal/checks/trace"
	sio "se/internal/io"
	"se/internal/testsel/goreport"
)

// A table of cases is data (checks, cases.go), and a test of the project runs it: each case is a sub-test with the ID of the
// case. Many a sub-test has a common name, such as "empty". So a sub-test counts for a case only where its test reads the table:
// the table lies in the folder of the test or below it, or the code of the test names it.
// A limit stays: where two tests of one package can both read the table, a sub-test of the same name in either counts for the case.

// reader reads the code of the tests, each once.
type reader struct {
	x     sio.IO
	texts map[string]string
}

// casesOf gives the results of the cases that the test t ran, by the id of the case in tests ("<table>::<case>").
func (r reader) casesOf(t Result, tests map[string]string) map[string]string {
	var out map[string]string
	for id := range tests {
		name := trace.CaseOf(id)
		if name == "" {
			continue
		}
		res := t.Cases[id] // it is kept already
		if res == "" {
			if res = goreport.Worse(t.Cases[name], t.Cases[subtest(name)]); res == "" || !r.reads(t.ID, strings.TrimSuffix(id, "::"+name)) {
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
func (r reader) reads(test, table string) bool {
	file := fileOf(test)
	dir := path.Dir(file)
	if dir == "." || strings.HasPrefix(table, dir+"/") {
		return true
	}
	from := []string{file}
	if Language(file) == "go" { // the package shares its code
		from = GoFiles(r.x, dir)
	}
	for _, p := range from {
		text, ok := r.texts[p]
		if !ok {
			b, _ := r.x.Files.Read(p)
			text = string(b)
			r.texts[p] = text
		}
		if strings.Contains(text, path.Base(table)) {
			return true
		}
		for _, to := range outside(p, []byte(text)) {
			if like, _ := path.Match(to, table); like || to != "." && strings.HasPrefix(table, to+"/") {
				return true
			}
		}
	}
	return false
}

// GoFiles gives the Go files of the folder.
func GoFiles(x sio.IO, dir string) []string {
	names, _ := x.Files.List(dir)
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
