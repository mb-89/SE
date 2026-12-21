package testsel

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"se/internal/checks"
	sio "se/internal/io"
	"se/internal/state"
)

const (
	resultsDir    = ".se/results/"
	resultsFormat = "results/1"
	owner         = checks.ModuleName
)

// Result is the result of one test (C10): its id (`<file>::<test>`, C19), "pass", "fail", "skip" or "pending" (not
// run), and the hash of its inputs where the
// selector gives one (Go: the files of the packages the test builds from). A test tool that keeps its own selection
// key (pytest-testmon, Jest) gives none (A9).
type Result struct {
	ID     string `json:"id"`
	Result string `json:"result"`
	Inputs string `json:"inputs,omitempty"`
	// Flaky marks a result that the kept results contradict on the same inputs (CK3.4 F3): a pass once and a fail
	// once. It stays with the result until the inputs change.
	Flaky bool    `json:"flaky,omitempty"`
	line  int     // the line of the test in its file, for its finding
	took  float64 // the seconds the test took (go test -json Elapsed), for results/tests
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
// (C13).
func keepResults(x sio.IO, r Results) error {
	if state.Mode(x) != "SE" {
		return nil
	}
	r.Format = resultsFormat
	if old, err := ResultsFor(x.Files, r.Tree); err == nil { // F4: a rewrite keeps the tests this run did not give
		for _, t := range old.Tests {
			if !slices.ContainsFunc(r.Tests, func(n Result) bool { return n.ID == t.ID }) {
				r.Tests = append(r.Tests, t)
			}
		}
	}
	b, err := json.MarshalIndent(r, "", " ")
	if err != nil {
		return err
	}
	return x.Files.Write(resultsDir+r.Tree+".json", append(b, '\n'), owner)
}

// ResultsCall is the call E7.results_for {tree} (C10).
func ResultsCall(x sio.IO, args json.RawMessage) (any, error) {
	var a struct{ Tree string }
	if err := json.Unmarshal(args, &a); err != nil || a.Tree == "" {
		return nil, fmt.Errorf("results_for needs a tree")
	}
	return ResultsFor(x.Files, a.Tree)
}

// passed gives the passed results with inputs of every tree kept in .se/results/ (F15: a release suite reuses them).
// A flaky test's pass is no pass: the test runs again until its inputs change (CK3.4 F3).
func passed(f sio.Files) map[Result]bool {
	out := map[Result]bool{}
	k := kept(f)
	names, _ := f.List(resultsDir)
	for _, n := range names {
		r, err := ResultsFor(f, strings.TrimSuffix(path.Base(n), ".json"))
		if err != nil {
			continue
		}
		for _, t := range r.Tests {
			if t.Result == "pass" && t.Inputs != "" && !k[[2]string{t.ID, t.Inputs}].flaky {
				out[t] = true
			}
		}
	}
	return out
}
