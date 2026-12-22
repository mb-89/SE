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
	// Rest is the hash of the files of the tree that a Go test can read beside its inputs (treeHashes): a run of every
	// test needs a pass with the same rest.
	Rest string `json:"rest,omitempty"`
	line int    // the line of the test in its file, for its finding
	out  string // what a failed test printed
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
	// Held are the tests that the run left out and whose last pass holds (pytest-testmon).
	Held []string `json:"held,omitempty"`
	// What the run saw, for the verdict per requirement (traced.go): when it ran on this tree the first and the last time,
	// the hash of the code, the text of each requirement that a test serves, and the hash of each of these tests.
	First  string            `json:"first,omitempty"`
	At     string            `json:"at,omitempty"`
	Code   string            `json:"code,omitempty"`
	Texts  map[string]string `json:"texts,omitempty"`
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
// (C13). A pass kept before for the same tree stays when its test did not run now.
func keepResults(x sio.IO, r Results) error {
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
			if t.Result == "pass" && !now[t.ID] {
				r.Tests = append(slices.Clip(r.Tests), t)
			}
		}
	}
	if r, err = noted(x, r, last); err != nil {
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
// each with its rest and without. A result that failed on the same files counts no pass: they do not decide it.
func passed(f sio.Files) map[Result]bool {
	out := map[Result]bool{}
	var failed []Result
	names, _ := f.List(resultsDir)
	for _, n := range names {
		if path.Ext(n) != ".json" {
			continue
		}
		r, err := ResultsFor(f, strings.TrimSuffix(path.Base(n), ".json"))
		if err != nil {
			continue
		}
		for _, t := range r.Tests {
			alone := t
			alone.Rest = ""
			switch {
			case t.Inputs == "":
			case t.Result == "pass":
				out[t], out[alone] = true, true
			case t.Result == "fail":
				failed = append(failed, t, alone)
			}
		}
	}
	for _, t := range failed {
		t.Result = "pass"
		delete(out, t)
	}
	return out
}
