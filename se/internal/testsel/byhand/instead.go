package byhand

import (
	"path"
	"regexp"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/io/programs/quote"
	"se/internal/testsel"
)

// valued are the flags whose value is the next word: those of go test, of pytest and of Jest.
const (
	goValued = "run skip bench benchtime blockprofile blockprofilerate covermode coverpkg coverprofile cpu cpuprofile count exec fuzz fuzztime " +
		"fuzzminimizetime list memprofile memprofilerate mutexprofile mutexprofilefraction o outputdir parallel shuffle timeout trace vet tags p mod " +
		"modfile overlay pgo asmflags gcflags ldflags gccgoflags buildmode compiler installsuffix pkgdir toolexec"
	pyValued   = "k m n p c W o  rootdir maxfail tb durations junitxml cov cov-report"
	jestValued = "t c w testNamePattern config maxWorkers testPathPattern coverageDirectory changedSince reporters shard"
)

// Instead gives the line of se test that does what the test command words does by hand in the folder dir of the repository ("": its top),
// ready to copy. For every test of the project it is se test, which takes what the change touches. "" where SE cannot tell: the command names what is not there, or it is no test command.
func Instead(x sio.IO, dir string, words []string) string {
	if len(words) == 0 {
		return ""
	}
	prog, args := words[0], words[1:]
	lang, known := "", ""
	switch {
	case prog == "go":
		for len(args) > 1 && args[0] == "-C" {
			dir, args = path.Join(dir, args[1]), args[2:]
		}
		if len(args) == 0 || args[0] != "test" {
			return ""
		}
		lang, known, args = "go", goValued, args[1:]
	case prog == "pytest":
		lang, known = "python", pyValued
	case prog == "npx" && len(args) > 0 && args[0] == "jest":
		lang, known, args = "javascript", jestValued, args[1:]
	default:
		return ""
	}
	var names, flags []string
	run, deep := "", false // deep: a folder with all below it
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "-") {
			p := path.Join(dir, strings.TrimSuffix(strings.TrimSuffix(a, "..."), "/"))
			if lang == "go" && !strings.HasPrefix(a, ".") || !stands(x, p) { // a package by its import path
				return ""
			}
			names, deep = append(names, p), deep || strings.HasSuffix(a, "...")
			continue
		}
		name, v, inline := strings.Cut(strings.TrimLeft(a, "-"), "=")
		value := []string{a}
		if !inline && slices.Contains(strings.Fields(known), name) && i+1 < len(args) {
			i++
			v, value = args[i], append(value, args[i])
		}
		switch {
		case name == "args" && lang == "go":
			flags, i = append(flags, args[i:]...), len(args)
		case name == "count" && v == "1", lang == "python" && (a == "-q" || a == "-rA"): // se test does it already
		case name == "run" && lang == "go":
			run = v
		default:
			flags = append(flags, value...)
		}
	}
	if len(names) == 0 {
		names = []string{path.Join(dir, ".")}
	}
	if run != "" {
		if t := testNamed(x, names, run); t != "" && !deep {
			names = append(names, t)
		} else {
			flags = append([]string{"-run", run}, flags...)
		}
	}
	if len(flags) == 0 && len(names) == 1 && names[0] == "." {
		return "se test" // what the change touches; the refusal says that se test --all runs every test
	}
	if len(names) == 1 && names[0] == "." && len(flags) == 1 && flags[0] == "-v" {
		return "se test -v"
	}
	line := "se test " + quote.Words(names)
	if i := slices.Index(flags, "-v"); i >= 0 && !slices.Contains(flags, "-args") {
		line, flags = line+" -v", slices.Delete(flags, i, i+1)
	}
	if len(flags) > 0 {
		var words []string
		for _, f := range flags {
			words = append(words, flagWord(f))
		}
		line += " -- " + strings.Join(words, " ")
	}
	return line
}

// unread is a part of a word that only the shell of the caller can fill in.
var unread = regexp.MustCompile("\\$[\\w{(@*#?$!-]|`")

// flagWord gives a word of the caller as one word of the line. What only their shell can read stays open for it: a variable, the answer of a
// command, and the home folder at the start.
func flagWord(w string) string {
	switch {
	case unread.MatchString(w):
		return `"` + strings.ReplaceAll(w, `"`, `\"`) + `"`
	case strings.HasPrefix(w, "~/") && quote.Word(w[2:]) == w[2:]:
		return w
	}
	return quote.Word(w)
}

// stands says whether the path of a test, a file or a folder is in the repository.
func stands(x sio.IO, p string) bool {
	p, _, _ = strings.Cut(p, "::")
	if _, err := x.Files.Read(p); err == nil {
		return true
	}
	_, err := x.Files.List(p)
	return err == nil
}

// testNamed gives the pattern run of go as the name of one test, with its cases, when it fits that one test alone in the files of the
// folders; "" else: TestA fits TestAlso too.
func testNamed(x sio.IO, folders []string, run string) string {
	test, sub, _ := strings.Cut(run, "/")
	fits, err := regexp.Compile(test)
	if err != nil {
		return ""
	}
	if sub != "" {
		sub = "/" + sub
	}
	one := ""
	for _, dir := range folders {
		for _, p := range testsel.GoFiles(x, dir) {
			if !strings.HasSuffix(p, "_test.go") {
				continue
			}
			b, _ := x.Files.Read(p)
			for _, m := range testFunc.FindAllSubmatch(b, -1) {
				name := string(m[1])
				if !fits.MatchString(name) || name == one {
					continue
				}
				if one != "" || !testsel.GoName.MatchString(name) {
					return ""
				}
				one = name
			}
		}
	}
	if one == "" {
		return ""
	}
	return one + sub
}

// testFunc finds the tests in a Go file.
var testFunc = regexp.MustCompile(`(?m)^func ((?:Test|Fuzz|Example)\w*)\(`)
