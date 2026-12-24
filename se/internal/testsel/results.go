package testsel

import (
	"encoding/json"
	"errors"
	"fmt"
	"se/internal/sentinel/sentinelname"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/state"
)

const (
	resultsDir    = ".se/results/"
	resultsFormat = "results/1"
	owner         = sentinelname.ModuleName
)

// Result is the result of one test (C10): its id (`<file>::<test>`, C19), "pass", "fail", "skip", "pending" (not
// run) or "stopped" (go stopped its package at the time limit before the test ended), and the hash of its inputs where the
// selector gives one (Go: the files of the packages the test builds from). A test tool that keeps its own selection
// key (pytest-testmon, Jest) gives none (A9).
type Result struct {
	ID     string `json:"id"`
	Result string `json:"result"`
	Inputs string `json:"inputs,omitempty"`
	// Rest is the hash of the files of the tree that a Go test can read beside its inputs (treeHashes): a run of every
	// test needs a pass with the same rest.
	Rest string `json:"rest,omitempty"`
	// Flaky says that the test gave a pass and a fail on these inputs (CK3.4).
	Flaky bool `json:"flaky,omitempty"`
	// Suite says in which environment the suite of a release gave the result (selection.suite); "" for another run.
	Suite string `json:"suite,omitempty"`
	// Part says that a case of the test skipped itself: the pass is of the other cases, and it holds in this checkout alone.
	Part bool `json:"part,omitempty"`
	// Cases are the results of the cases that the test ran: "pass", "fail" or "skip". A runner gives them by the name of the
	// sub-test. Only a case that serves a requirement is kept, by its id "<table>::<case>" (casesOf).
	Cases map[string]string `json:"cases,omitempty"`
	line  int               // the line of the test in its file, for its finding
	out   string            // what a failed test printed
	took  float64           // the seconds that go gives for it
	over  string            // the budgets of cost that it is over, "; " between them: what it counted, and the budget
}

// Results are the test results of one tree (C10): a result is valid only for the tree it ran on.
type Results struct {
	Format            string   `json:"format"`
	Tree              string   `json:"tree,omitempty"`
	Passed            int      `json:"passed"`
	Failed            int      `json:"failed"`
	Selected          int      `json:"selected"`
	SkippedUnaffected int      `json:"skipped_unaffected"`
	Tests             []Result `json:"tests,omitempty"`
	// Held are the tests that the run left out and whose last pass holds (pytest-testmon), and those that the test command of
	// the project passed (AllPass).
	Held []string `json:"held,omitempty"`
	// What the run saw, for the verdict per requirement (traced.go): when it ran, the hash of the code, and the
	// hash of each test that serves a requirement.
	At     string            `json:"at,omitempty"`
	Code   string            `json:"code,omitempty"`
	Traced map[string]string `json:"traced,omitempty"`
}

// ResultsFor gives the results of the tree, kept in `.se/results/<tree>.json` (C41 results/1). A newer major is
// refused (state.Newer); an older major, or a file with no format line, is read as it is.
func ResultsFor(f sio.Files, tree string) (Results, error) {
	p := resultsDir + tree + ".json"
	b, err := f.Read(p)
	if errors.Is(err, sio.ErrNotFound) {
		return Results{}, fmt.Errorf("no results for %s; run se test", tree)
	}
	if err != nil {
		return Results{}, err
	}
	var r Results
	if err := json.Unmarshal(b, &r); err != nil {
		return Results{}, fmt.Errorf("%s: %w", p, err)
	}
	if r.Format != "" {
		if err := state.CheckFormat(r.Format, resultsFormat); err != nil {
			return Results{}, fmt.Errorf("%s: %w", p, err)
		}
	}
	return r, nil
}

// keepResults writes the results of their tree to `.se/results/<tree>.json` (C10, C41), only in an SE project
// (C13). A pass or a fail kept before for the same tree stays when its test did not run now, and so does a pass that holds: the next result of the test
// is held against it (markFlaky). A result with no hash of its inputs can say so of a pass only.
func keepResults(x sio.IO, r Results) error { return keepSeen(x, r, nil) }

// keepSeen is keepResults for a caller that knows already what the run saw (sees); nil: it is read here.
func keepSeen(x sio.IO, r Results, s *sight) error {
	if state.Mode(x) != "SE" {
		return nil
	}
	now := map[string]bool{}
	for _, t := range r.Tests {
		now[t.ID] = true
	}
	last, err := ResultsFor(x.Files, r.Tree)
	if err == nil {
		for _, t := range last.Tests {
			if (t.Result == "pass" || t.Result == "fail" && t.Inputs != "") && !now[t.ID] {
				r.Tests = append(slices.Clip(r.Tests), t)
			}
		}
		for _, id := range last.Held {
			if !now[id] && !slices.Contains(r.Held, id) {
				r.Held = append(slices.Clip(r.Held), id)
			}
		}
	}
	if r, err = noted(x, r, s); err != nil {
		return err
	}
	r.Format = resultsFormat
	b, err := json.MarshalIndent(r, "", " ")
	if err != nil {
		return err
	}
	return x.Files.Write(resultsDir+r.Tree+".json", append(b, '\n'), owner)
}

// keepOutput writes what the failed tests printed to `.se/results/<tree>.failed.txt`, only in an SE project (C13),
// and gives the path; "" when nothing was kept.
func keepOutput(x sio.IO, r Results) (string, error) {
	var b strings.Builder
	for _, t := range r.Tests {
		if t.out != "" {
			fmt.Fprintf(&b, "%s\n%s\n", t.ID, t.out)
		}
	}
	if b.Len() == 0 || state.Mode(x) != "SE" {
		return "", nil
	}
	p := resultsDir + r.Tree + ".failed.txt"
	return p, x.Files.Write(p, []byte(b.String()), owner)
}

// ResultsCall is the call E7.results_for {tree} (C10).
func ResultsCall(x sio.IO, args json.RawMessage) (any, error) {
	var a struct{ Tree string }
	if err := json.Unmarshal(args, &a); err != nil || a.Tree == "" {
		return nil, fmt.Errorf("results_for needs a tree")
	}
	return ResultsFor(x.Files, a.Tree)
}

// passed gives the passed results with inputs of every tree kept in .se/results/ (F15: a release suite reuses them),
// each with its rest and without. A result that failed on the same files counts no pass, and a flaky one neither: the files
// do not decide it.
func passed(f sio.Files) map[pass]bool { return passedIn(runs(f), "") }

// pass is the pass of a test for its inputs, and with rest for the rest of the tree too.
type pass struct{ id, inputs, rest string }

// passedIn is passed of the kept runs; with a suite only the whole passes that it gave.
func passedIn(kept []Results, suite string) map[pass]bool {
	out := map[pass]bool{}
	var failed []pass
	for _, r := range kept {
		for _, t := range r.Tests {
			p := pass{t.ID, t.Inputs, t.Rest}
			alone := pass{id: t.ID, inputs: t.Inputs}
			switch {
			case t.Inputs == "":
			case t.Result == "fail" || t.Flaky:
				failed = append(failed, p, alone)
			case t.Result == "pass" && (suite == "" || t.Suite == suite && !t.Part):
				out[p], out[alone] = true, true
			}
		}
	}
	for _, p := range failed {
		delete(out, p)
	}
	return out
}
