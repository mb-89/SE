package testsel

import (
	"bytes"
	"errors"
	"maps"
	"slices"
	"strings"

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
	if Language(p) == "" {
		return false
	}
	b, err := x.Files.Read(p)
	return !errors.Is(err, sio.ErrNotFound) && (checks.IsTest(p) || Language(p) == "rust" && bytes.Contains(b, []byte("#[test]")))
}

// ranNothing gives the start of the first line of a run in which no test ran although the project has some; "" for every
// other run. The languages that SE could not run stand at the end of that line (silent).
func (o Outcome) ranNothing(x sio.IO, ask Ask, changed []string) string {
	switch {
	case o.silent() != "" || len(o.OverTime) > 0 || o.Passed+o.Failed > 0 || o.stillPassed() != "" || !o.any(x, changed):
		return ""
	case o.Skips != "":
		return "NO TEST RAN: each test skipped itself; "
	case len(changed) == 0 && ask.All && !ask.Every:
		return "NO TEST RAN: no file changed since HEAD, and se test takes what a change touches; se test --all runs every test; "
	case ask.All && !ask.Every && !o.left(ReasonSuiteOnly):
		return "NO TEST RAN: the change touches no test; "
	}
	return "NO TEST RAN: "
}

// stillPassed gives the end of the first line of a run with nothing to run, because each test it would run passed before
// on the same inputs; "" for every other run.
func (o Outcome) stillPassed() string {
	if o.Selected > 0 || !o.left(ReasonPassed) && !o.left(ReasonContract) {
		return ""
	}
	return ": each passed before on the same inputs"
}

// left says whether a test did not run for the reason.
func (o Outcome) left(reason string) bool {
	return slices.Contains(slices.Collect(maps.Values(o.Left)), reason)
}

// any says whether the project has a test: one the run met, or a test file.
func (o Outcome) any(x sio.IO, changed []string) bool { return o.Total > 0 || o.files(x, changed, "") }

// files says whether the project has a test file of the language; "" for any. Where Git does not say it, it has one.
func (o Outcome) files(x sio.IO, changed []string, lang string) bool {
	files, err := inTree(x, changed)
	return err != nil || slices.ContainsFunc(files, func(p string) bool {
		return (lang == "" || Language(p) == lang) && testFile(x, p)
	})
}

// exit gives the exit code of a run with no failed test, with tests.exit on.
func (o Outcome) exit(x sio.IO, ask Ask, changed []string) int {
	if len(o.failed) > 0 || o.ranNothing(x, ask, changed) != "" || slices.ContainsFunc(o.none, func(l string) bool { return o.files(x, changed, l) }) {
		return exitNotRun
	}
	return 0
}

// Passes says whether the test id passed in the run, or was needed and its pass was kept. The cases of a test with
// parameters ("<id>[1]") stand for it.
func (o Outcome) Passes(id string) bool {
	is := func(t string) bool { return t == id || strings.HasPrefix(t, id+"[") }
	ok := false
	for _, t := range o.Tests {
		if is(t.ID) {
			if t.Result != "pass" {
				return false
			}
			ok = true
		}
	}
	return ok || o.Left[id] == ReasonPassed || o.Left[id] == ReasonContract || slices.ContainsFunc(o.Held, is)
}
