package testsel

import (
	"encoding/json"
	"path"
	"regexp"
	"slices"

	"se/internal/checks/trace"
	"se/internal/cli"
	sio "se/internal/io"
)

// countsFile holds the counts of the last `se test --counts` that said something of the change.
const countsFile = resultsDir + "counts.txt"

// counts is what a merge asks of a test run: the tests that ran, each one passed or failed, and the chosen ones that gave
// no result. Why stands where none ran and none had to.
type counts struct {
	Ran    int    `json:"ran"`
	Passed int    `json:"passed"`
	Failed int    `json:"failed"`
	NotRun int    `json:"not_run"`
	Why    string `json:"why,omitempty"`
}

// machine is the sign that the machine stopped a run, and not the code: a killed program, a full disk, no memory.
var machine = regexp.MustCompile(`(?m)^\s*(?:FAIL\s.*)?signal: (?:killed|terminated)|no space left on device|cannot allocate memory|fatal error: (?:runtime: )?(?:out of memory|cannot allocate)`)

// codePlace is the sign that go tells a fault of the code: a place in it, or its module file.
var codePlace = regexp.MustCompile(`\.go:\d+|go\.(?:mod|sum)\b|import cycle|is not in std`)

// noBuild says whether go says in the text that the code does not build.
func noBuild(text string) bool { return codePlace.MatchString(text) && !machine.MatchString(text) }

// counts gives the counts of the run. Where the run does not say whether the change is good, it gives none, with the
// reason: a chosen test that nobody ran must not look like a pass, nor a fault of the machine like one of the change. A
// test that failed says enough, whatever else did not run.
func (o Outcome) counts(x sio.IO, changed []string) (c counts, unknown string) {
	c.Passed = o.Passed
	stopped := 0 // failed, because the machine stopped it
	for _, t := range o.Tests {
		if t.Result == "fail" && machine.MatchString(t.out) {
			stopped++
		}
	}
	c.Failed = o.Failed - stopped
	for _, s := range o.failed {
		if s.broken { // go is here and cannot read the module
			c.Failed++
		} else if unknown == "" {
			unknown = s.lang + " tests did not run: " + s.cause
		}
	}
	for _, l := range o.none {
		if unknown == "" && o.files(x, changed, l) {
			unknown = noRunnerFor + l
		}
	}
	c.Ran, c.NotRun = c.Passed+c.Failed, o.Selected-o.Passed-o.Failed+stopped
	switch {
	case c.Failed > 0:
		return c, ""
	case unknown != "":
		return c, unknown
	case len(o.OverTime) > 0:
		return c, o.OverTime[0]
	case stopped > 0:
		return c, "the machine stopped a test (killed, no memory or a full disk)"
	case c.Ran > 0:
		return c, ""
	case o.Selected > 0:
		return c, "no chosen test gave a result"
	case slices.Contains(o.reasons(), ReasonSuiteOnly):
		return c, "only tests of the release suite read the changed files"
	case len(changed) == 0:
		return c, "no file changed"
	case slices.ContainsFunc(changed, isProgram):
		return c, "code changed, and no test was chosen for it"
	}
	c.Why = "SE finds no test that reads the changed files"
	return c, ""
}

// isProgram says whether the file p is code, that of a script, a page or a schema too.
func isProgram(p string) bool {
	return language(p) != "" || trace.IsCode(p) || slices.Contains([]string{".cmd", ".bat", ".cjs", ".mjs", ".html", ".cue"}, path.Ext(p))
}

// keepCounts writes the counts of the run to countsFile. A run with none keeps no file and does not end with 0.
func keepCounts(x sio.IO, a cli.Answer, o Outcome, changed []string) (cli.Answer, error) {
	c, unknown := o.counts(x, changed)
	if unknown != "" {
		if a.Exit == 0 {
			a.Exit = exitNotRun
		}
		return a.Warn("no counts: "+unknown, "nobody knows whether the change passes; run the tests that it needs by hand"), nil
	}
	a.Exit = 0 // the counts tell what tests.exit would
	if c.Failed > 0 {
		a.Exit = exitFailed
	}
	b, err := json.Marshal(c)
	if err != nil {
		return a, err
	}
	return a, x.Files.Write(countsFile, append(b, '\n'), owner)
}
