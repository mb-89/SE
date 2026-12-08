package testsel

import (
	"encoding/json"
	"errors"
	"fmt"

	"se/internal/api"
	sio "se/internal/io"
	"se/internal/state"
)

const (
	resultsDir    = ".se/results/"
	resultsFormat = "results/1"
)

func init() { api.Registry["E7.results_for"] = resultsCall }

// Results are the test results of one tree (C10): a result is valid only for the tree it ran on.
type Results struct {
	Format            string `json:"format"`
	Passed            int    `json:"passed"`
	Failed            int    `json:"failed"`
	Selected          int    `json:"selected"`
	SkippedUnaffected int    `json:"skipped_unaffected"`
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

func resultsCall(x sio.IO, args json.RawMessage) (any, error) {
	var a struct{ Tree string }
	if err := json.Unmarshal(args, &a); err != nil || a.Tree == "" {
		return nil, fmt.Errorf("results_for needs a tree")
	}
	return ResultsFor(x.Files, a.Tree)
}
