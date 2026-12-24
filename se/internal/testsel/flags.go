package testsel

import (
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
)

// The flags of a runner (se test <what> -- <flags>), and one case of a test. They reach go test, pytest or Jest as they are. Most of
// them change what the run says: a race build, a pattern, a benchmark. So a pass of such a run proves nothing for a requirement or a
// push, and SE keeps none. With -v and -count the run is the same one, and its pass counts.

// extra is what a caller adds to a run of the tests.
type extra struct {
	flags  []string
	partly bool // only cases of a test run
	sure   bool // a push or a release rests on the run: a kept list of the packages counts only where go would read the same again
}

// flagsOf cuts the arguments of se test at --: what stands behind it is the runner's. -v is short for it.
func flagsOf(args []string) (own []string, e extra) {
	if i := slices.Index(args, "--"); i >= 0 {
		args, e.flags = args[:i], slices.Clone(args[i+1:])
	}
	for _, a := range args {
		if a == "-v" {
			e.flags = append([]string{a}, e.flags...)
			continue
		}
		own = append(own, a)
	}
	return own, e
}

// changing gives the flags that change what the run says: all but -v and -count.
func (e extra) changing() []string {
	var out []string
	for i := 0; i < len(e.flags); i++ {
		switch name, _, valued := strings.Cut(strings.Replace(e.flags[i], "--", "-", 1), "="); {
		case name == "-count" && !valued:
			i++
		case name != "-count" && name != "-v":
			out = append(out, e.flags[i])
		}
	}
	return out
}

// proves says whether a pass of the run counts as the pass of its tests.
func (e extra) proves() bool { return !e.partly && len(e.changing()) == 0 }

// shows says whether the answer holds all that the runner printed.
func (e extra) shows() bool {
	return !e.proves() || slices.ContainsFunc(e.flags, func(f string) bool { return f == "-v" || f == "--v" || strings.HasPrefix(f, "-v=") })
}

// says tells that the run proves nothing, and what does.
func (e extra) says(ask Ask) string {
	why := "only a case of a test ran"
	if f := e.changing(); len(f) > 0 {
		why = "the run had " + strings.Join(f, " ")
	}
	line := "se test"
	if !ask.All {
		ask.Cases = nil
		line += " " + ask.String()
	}
	return "no pass is kept: " + why + "; " + line + " proves it"
}

// kinds gives the functions beside the tests that the flags run.
func (e extra) kinds() []string {
	if slices.ContainsFunc(e.flags, func(f string) bool { return strings.HasPrefix(strings.TrimLeft(f, "-"), "bench") }) {
		return []string{"Benchmark"}
	}
	return nil
}

// goName is the name of a Go test, with a pattern for its cases behind a slash.
var goName = regexp.MustCompile(`^((?:Test|Fuzz|Example)[^a-z/.\s]\w*)(/.+)?$`)

// with gives the ask with one more word of the command: a test, a file or a folder by its path, or the name of a Go test, which stands
// for the tests of that name among the others that the ask names.
func (a Ask) with(x sio.IO, word string) Ask {
	b := Ask{Every: a.Every, Names: a.Names, Tests: a.Tests, Cases: a.Cases}
	if b.Cases == nil {
		b.Cases = map[string]string{}
	}
	file, name, isID := strings.Cut(word, "::")
	m := goName.FindStringSubmatch(word)
	if isID && strings.HasSuffix(file, "_test.go") {
		m = goName.FindStringSubmatch(name)
	}
	if _, err := x.Files.List(word); m == nil || !isID && err == nil { // a folder can have such a name
		b.Names = append(b.Names, word)
		return b
	}
	if isID {
		b.Names = append(b.Names, file+"::"+m[1])
	} else {
		b.Tests = append(b.Tests, m[1])
	}
	if m[2] != "" {
		b.Cases[m[1]] = strings.TrimPrefix(b.Cases[m[1]]+"|^"+m[1]+"$"+m[2], "|")
	}
	return b
}

// casesOf gives the cases of the test that the ask names, each as it was written: "/one".
func (a Ask) casesOf(test string) []string {
	if a.Cases[test] == "" {
		return nil
	}
	return []string{strings.ReplaceAll(strings.TrimPrefix(a.Cases[test], "^"+test+"$"), "|^"+test+"$", " "+test)}
}

// noCase tells of each test that ran and has none of the cases that the ask names.
func (a Ask) noCase(tests []Result) []cli.Note {
	var out []cli.Note
	for _, t := range tests {
		_, name, _ := strings.Cut(t.ID, "::")
		if a.Cases[name] != "" && len(t.Cases) == 0 && t.Result != "fail" {
			out = append(out, cli.Note{Cause: name + " has no case " + strings.TrimPrefix(strings.Join(a.casesOf(name), ""), "/"),
				Remedy: "se test " + sio.PathWord(t.ID) + " -v names its cases"})
		}
	}
	return out
}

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
	line := "se test " + sio.Words(names)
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
	case strings.HasPrefix(w, "~/") && sio.Word(w[2:]) == w[2:]:
		return w
	}
	return sio.Word(w)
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
		for _, p := range goFiles(x, dir) {
			if !strings.HasSuffix(p, "_test.go") {
				continue
			}
			b, _ := x.Files.Read(p)
			for _, m := range testFunc.FindAllSubmatch(b, -1) {
				name := string(m[1])
				if !fits.MatchString(name) || name == one {
					continue
				}
				if one != "" || !goName.MatchString(name) {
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
