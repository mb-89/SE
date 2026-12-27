package testsel

import (
	"encoding/json"
	"path"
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

// counts gives the counts of the run. Where the run does not say whether the change is good, it gives none, with the
// reason: a chosen test that nobody ran must not look like a pass, nor a tool that is not here like a fault of the change.
func (o Outcome) counts(x sio.IO, changed []string) (c counts, unknown string) {
	broken := 0 // go is here and cannot read the module: the code does not build
	for _, s := range o.failed {
		if !s.broken {
			return c, s.lang + " tests did not run: " + s.cause
		}
		broken++
	}
	for _, l := range o.none {
		if o.files(x, changed, l) {
			return c, noRunnerFor + l
		}
	}
	c = counts{Ran: o.Passed + o.Failed + broken, Passed: o.Passed, Failed: o.Failed + broken, NotRun: o.Selected - o.Passed - o.Failed}
	switch {
	case c.Ran > 0:
		return c, ""
	case o.Selected > 0:
		return c, "no chosen test gave a result"
	case len(changed) == 0:
		return c, "no file changed"
	case slices.ContainsFunc(changed, isProgram):
		return c, "code changed, and no test was chosen for it"
	}
	c.Why = "SE finds no test that reads the changed files"
	return c, ""
}

// isProgram says whether the file p is code, that of a script too.
func isProgram(p string) bool {
	return language(p) != "" || trace.IsCode(p) || slices.Contains([]string{".cmd", ".bat", ".cjs", ".mjs"}, path.Ext(p))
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
	if c.Failed > 0 {
		a.Exit = exitFailed
	}
	b, err := json.Marshal(c)
	if err != nil {
		return a, err
	}
	return a, x.Files.Write(countsFile, append(b, '\n'), owner)
}
