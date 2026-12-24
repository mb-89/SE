package testsel

import (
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
	sure   bool // a push or a release rests on the run: go is asked for the packages of this tree, whatever is kept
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

// GoName is the name of a Go test, with a pattern for its cases behind a slash.
var GoName = regexp.MustCompile(`^((?:Test|Fuzz|Example)[^a-z/.\s]\w*)(/.+)?$`)

// with gives the ask with one more word of the command: a test, a file or a folder by its path, or the name of a Go test, which stands
// for the tests of that name among the others that the ask names.
func (a Ask) with(x sio.IO, word string) Ask {
	b := Ask{Every: a.Every, Names: a.Names, Tests: a.Tests, Cases: a.Cases}
	if b.Cases == nil {
		b.Cases = map[string]string{}
	}
	file, name, isID := strings.Cut(word, "::")
	m := GoName.FindStringSubmatch(word)
	if isID && strings.HasSuffix(file, "_test.go") {
		m = GoName.FindStringSubmatch(name)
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
				Remedy: "se test " + t.ID + " -v names its cases"})
		}
	}
	return out
}
