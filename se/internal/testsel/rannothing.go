package testsel

import (
	"bytes"
	"regexp"
	"slices"

	"se/internal/checks"
	sio "se/internal/io"
)

// A run that ran nothing must not look like a pass: its first line starts with why, and with tests.exit on its exit code
// is not 0. A failed test gives 1, whatever tests.exit says.

// The exit codes of se test beside 0. 5 is pytest's own code for "no tests ran". 1 to 3 are the codes of an
// answer (cli.Kind): a failed test shares 1, as a CI job expects.
const (
	exitFailed = 1
	exitNotRun = 5
)

// tools gives the test tool of each language that SE runs through one.
func tools() map[string]string { return map[string]string{"python": "pytest", "javascript": "jest"} }

// testFile says whether the file p of the project holds tests: by its name or its folder, or a Rust file with a test in it.
func testFile(x sio.IO, p string) bool {
	if language(p) == "" {
		return false
	}
	b, err := x.Files.Read(p)
	return err == nil && (checks.IsTest(p) || language(p) == "rust" && bytes.Contains(b, []byte("#[test]")))
}

// ranNothing gives the start of the first line of a run in which no test ran although the project has some; "" for every
// other run. The languages that SE could not run stand at the end of that line (silent). since is the commit that the run
// compared with, as the caller wrote it.
func (o Outcome) ranNothing(x sio.IO, ask Ask, changed []string, since string) string {
	switch {
	case o.silent() != "" || len(o.OverTime) > 0 || o.Passed+o.Failed > 0 || o.stillPassed() != "" || !o.any(x, changed):
		return ""
	case o.Skips != "":
		return "NO TEST RAN: each test skipped itself; "
	case len(changed) == 0 && ask.All:
		return "NO TEST RAN: no file changed since " + since + ", and se test takes what a change touches; se test <test file> runs the tests of a file; "
	case ask.All && !slices.Contains(o.reasons(), ReasonSuiteOnly):
		return "NO TEST RAN: the change touches no test; "
	case foldersOnly(x, ask) && !slices.Contains(o.reasons(), ReasonSuiteOnly):
		return "NO TEST RAN: the change touches no test of " + ask.String() + "; se test <test file> runs the tests of a file; "
	}
	return "NO TEST RAN: "
}

// reasons gives the reasons of the tests left out.
func (o Outcome) reasons() []string {
	var out []string
	for _, r := range o.Left {
		out = append(out, r)
	}
	return out
}

// stillPassed gives the end of the first line of a run with nothing to run, because each test it would run passed before
// on the same inputs; "" for every other run.
func (o Outcome) stillPassed() string {
	rs := o.reasons()
	if o.Selected > 0 || !slices.Contains(rs, ReasonPassed) && !slices.Contains(rs, ReasonContract) {
		return ""
	}
	if slices.Contains(rs, ReasonContract) {
		return ": each passed before on the same inputs, or builds on a contract that still passes"
	}
	return ": each passed before on the same inputs"
}

// any says whether the project has a test: one the run met, or a test file.
func (o Outcome) any(x sio.IO, changed []string) bool { return o.Total > 0 || o.files(x, changed, "") }

// changedTest says whether a changed file holds a test of the language, also one that the runner of SE does not know by
// its name, such as a test of node. A helper in a test folder is none.
func changedTest(x sio.IO, changed []string, lang string) bool {
	return slices.ContainsFunc(changed, func(p string) bool {
		if language(p) != lang || !testFile(x, p) {
			return false
		}
		b, err := x.Files.Read(p)
		return err == nil && aTest.Match(b)
	})
}

// aTest is the sign of a test in a file of Python or JavaScript.
var aTest = regexp.MustCompile(`node:test|\b(?:test|it|describe)\s*\(|\bdef test_|\bunittest\b`)

// files says whether the project has a test file of the language; "" for any.
func (o Outcome) files(x sio.IO, changed []string, lang string) bool {
	committed, _ := x.VCS.Files("HEAD")
	return slices.ContainsFunc(slices.Concat(committed, changed), func(p string) bool {
		return (lang == "" || language(p) == lang) && testFile(x, p)
	})
}

// exit gives the exit code of a run with no failed test, with tests.exit on.
func (o Outcome) exit(x sio.IO, ask Ask, changed []string) int {
	switch {
	case len(o.failed) > 0 || o.ranNothing(x, ask, changed, "") != "":
		return exitNotRun
	case slices.ContainsFunc(o.none, func(l string) bool { return o.files(x, changed, l) }):
		return exitNotRun
	}
	return 0
}
