package testsel

import (
	"path"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/checks"
	sio "se/internal/io"
	"se/internal/msg"
)

// The test findings (CK3.4, F26.b, F26.c, DEC-U81): each has its own rule id, a cause, an expectation (the Checks
// rule list, checks.Expectation) and a remedy.
const (
	// TestRule is E7's rule of a test that failed (C05, F27): an error.
	TestRule = "tst-001"
	// AffectedRule is the rule of a test that a change reaches and that has no pass since (F26.b): an error.
	AffectedRule = "tst-004"
	// FlakyRule is the rule of a flaky test: on the same inputs it gave a pass once and a fail once (F26.c). It is a
	// note for the repository at level info, not an error (the change at CK3.4's bless).
	FlakyRule = "tst-005"
)

// twoResults ends the cause of the finding of a flaky test.
const twoResults = " gave a pass and a fail on the same inputs"

// findings gives the findings of the tests that ran: the three rules closed on each test file, then per test an
// error for a fail (tst-001) or for no pass since a change (tst-004, a pending test), and a note for a flaky
// result (tst-005).
func findings(tests []Result) []api.Finding {
	var out []api.Finding
	var files []string
	for _, t := range tests {
		if file, _, _ := strings.Cut(t.ID, "::"); !slices.Contains(files, file) {
			files = append(files, file)
			for _, r := range []string{TestRule, AffectedRule, FlakyRule} {
				out = append(out, api.Closed(r, file))
			}
		}
	}
	for _, t := range tests {
		file, name, _ := strings.Cut(t.ID, "::")
		switch t.Result {
		case "fail":
			out = append(out, api.Finding{Rule: TestRule, Path: file, Line: t.line, Severity: "error",
				Cause: name + failed, Remedy: "fix it, then se test"})
		case "pending":
			out = append(out, api.Finding{Rule: AffectedRule, Path: file, Line: t.line, Severity: "error",
				Cause: name + noPass, Remedy: "se test " + file})
		}
		if t.Flaky {
			out = append(out, api.Finding{Rule: FlakyRule, Path: file, Line: t.line, Severity: "info",
				Cause:  name + twoResults,
				Remedy: "make " + name + " give one result for its inputs; the note closes when its inputs change"})
		}
	}
	return out
}

// tally is what the kept results hold for one test and its inputs: a pass, a fail, a flaky mark.
type tally struct{ pass, fail, flaky bool }

// kept gives the tally of every test and inputs hash in .se/results/, over all trees (F3). Only pass and fail
// count; a skip and a pending test are no result (F5).
func kept(f sio.Files) map[[2]string]tally {
	out := map[[2]string]tally{}
	names, _ := f.List(resultsDir)
	for _, n := range names {
		r, err := ResultsFor(f, strings.TrimSuffix(path.Base(n), ".json"))
		if err != nil {
			continue
		}
		for _, t := range r.Tests {
			if t.Inputs == "" {
				continue
			}
			k := [2]string{t.ID, t.Inputs}
			c := out[k]
			c.pass, c.fail, c.flaky = c.pass || t.Result == "pass", c.fail || t.Result == "fail", c.flaky || t.Flaky
			out[k] = c
		}
	}
	return out
}

// markFlaky marks each pass or fail of tests that the kept results contradict on the same inputs, or that they
// hold as flaky already: the mark stays until the inputs change (F3). No test runs twice to find it.
func markFlaky(f sio.Files, tests []Result) {
	k := kept(f)
	for i, t := range tests {
		c := k[[2]string{t.ID, t.Inputs}]
		if t.Inputs != "" && (c.flaky || t.Result == "pass" && c.fail || t.Result == "fail" && c.pass) {
			tests[i].Flaky = true
		}
	}
}

// ResultsName is the hub value of the test results (contracts.cue, results/tests): a set keyed by test.
const ResultsName = "results/tests"

// PublishResults writes the results of a run as results/tests: one #Result per test that passed or failed, with
// its inputs hash and the seconds it took (F6). A skip and a pending test have no result there. The flaky mark has
// no field in #Result: the finding tst-005 carries it.
func PublishResults(port sio.HubPort, tests []Result) error {
	ms := []msg.Message{}
	for _, t := range tests {
		if t.Inputs == "" || t.Result != "pass" && t.Result != "fail" { // with no inputs known, it is a result of nothing
			continue
		}
		ms = append(ms, &msg.Result{Test: t.ID, Inputs: t.Inputs, Pass: t.Result == "pass", Duration: max(t.took, 0)})
	}
	return port.Write(ResultsName, ms...)
}

// publishRun writes the results of a run to results/tests on the hub, as the instance checks. With no hub there is
// nobody to tell and it does nothing.
func publishRun(x sio.IO, tests []Result) error {
	if x.Hub == nil {
		return nil
	}
	port, err := x.Hub.Port(checks.Instance)
	if err != nil {
		return err
	}
	return PublishResults(port, tests)
}
