package testsel

import (
	"encoding/json"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"se/internal/checks"
	sio "se/internal/io"
	"se/internal/state"
)

// What the kept results say to the verdict per requirement (checks, chk-027): what each run saw (E7.seen), and which
// results hold for the files as they are now (E7.holds).

// runs gives the kept results of every tree, the newest first. A file from before the field at has no time: it comes last.
func runs(f sio.Files) []Results {
	names, _ := f.List(resultsDir)
	var out []Results
	for _, n := range names {
		if path.Ext(n) != ".json" {
			continue
		}
		if r, err := ResultsFor(f, strings.TrimSuffix(path.Base(n), ".json")); err == nil {
			out = append(out, r)
		}
	}
	slices.SortStableFunc(out, func(a, b Results) int { return strings.Compare(b.At, a.At) })
	return out
}

// noted adds to the results what the run saw: its time, the hash of the code, the requirements and their tests. last are
// the results kept before for the same tree: the first time it was seen stays.
func noted(x sio.IO, r Results, last Results) (Results, error) {
	var err error
	if r.Texts, r.Traced, err = checks.Served(x); err != nil || r.Texts == nil {
		return r, err
	}
	r.At = x.Clock.Now().UTC().Format(time.RFC3339Nano)
	if r.First = last.First; r.First == "" {
		r.First = r.At
	}
	r.Code, err = codeHash(x)
	return r, err
}

// SeenCall is the call E7.seen: what each kept run saw of the requirements, the newest first ([]checks.Seen).
func SeenCall(x sio.IO, _ json.RawMessage) (any, error) {
	var out []checks.Seen
	for _, r := range runs(x.Files) {
		if len(r.Traced) == 0 {
			continue
		}
		at, _ := time.Parse(time.RFC3339Nano, r.First)
		out = append(out, checks.Seen{Time: at, Texts: r.Texts, Tests: r.Traced})
	}
	slices.SortStableFunc(out, func(a, b checks.Seen) int { return b.Time.Compare(a.Time) })
	return out, nil
}

// HoldsCall is the call E7.holds {tests}: the result of each test that holds for the files as they are now, by its id. A
// result holds while the code is the one it ran on. A Go test's pass holds for its own inputs too (F15).
func HoldsCall(x sio.IO, args json.RawMessage) (any, error) {
	var a struct{ Tests []string }
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, fmt.Errorf("holds needs the ids of the tests")
	}
	code, err := codeHash(x)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, r := range runs(x.Files) {
		if r.Code != code {
			continue
		}
		for _, t := range r.Tests {
			if _, ok := out[t.ID]; !ok {
				out[t.ID] = t.Result
			}
		}
		for _, id := range r.Held {
			if _, ok := out[id]; !ok {
				out[id] = "pass"
			}
		}
	}
	if b, err := x.Files.Read(allGreen); err == nil && string(b) == code+"\n" { // the command names no test, and it runs them all
		for _, id := range a.Tests {
			if out[id] == "" {
				out[id] = "pass"
			}
		}
	}
	open := slices.DeleteFunc(slices.Clone(a.Tests), func(id string) bool {
		file, _, _ := strings.Cut(id, "::")
		return out[id] != "" || language(file) != "go"
	})
	if len(open) == 0 { // the usual case: go list is not needed
		return out, nil
	}
	r, err := goTests(x, selection{all: true, ask: Ask{Names: open}, fresh: true, work: true, dry: true, passed: passed(x.Files)})
	if err != nil {
		return out, nil // go does not run: its tests have no result
	}
	for id, why := range r.left {
		if _, ok := out[id]; !ok && why == ReasonPassed {
			out[id] = "pass"
		}
	}
	return out, nil
}

// codeHash is the hash of the files a test can depend on: every file of the tree but the pages, which hold no code, and
// what the tools of the languages leave behind, and the one-off scripts. A page among the tests is their data.
func codeHash(x sio.IO) (string, error) {
	tree, err := checks.Tree(x.VCS)
	if err != nil {
		return "", err
	}
	return filesHash(x.Files, slices.DeleteFunc(tree, func(p string) bool {
		if oneOff(p) {
			return true
		}
		for _, d := range strings.Split(p, "/") {
			if slices.Contains([]string{"__pycache__", ".pytest_cache", "node_modules", "coverage", ".coverage", ".se"}, d) ||
				strings.HasPrefix(d, ".testmondata") {
				return true
			}
		}
		return path.Ext(p) == ".md" && !strings.Contains("/"+p, "test")
	}))
}

// held gives the passes that hold after a run of pytest-testmon: it ran every test that the change touches and every
// test that failed, so a test it left out keeps its last pass.
func held(x sio.IO, now []Result) []string {
	ran := map[string]bool{}
	for _, t := range now {
		ran[t.ID] = true
	}
	var out []string
	known := map[string]bool{}
	for _, r := range runs(x.Files) {
		for _, t := range r.Tests {
			file, _, _ := strings.Cut(t.ID, "::")
			if known[t.ID] || language(file) != "python" {
				continue
			}
			known[t.ID] = true
			if _, err := x.Files.Read(file); err == nil && t.Result == "pass" && !ran[t.ID] {
				out = append(out, t.ID)
			}
		}
	}
	slices.Sort(out)
	return out
}

// traceLines gives what se test tells of the requirements, and keeps their findings (chk-027).
func traceLines(x sio.IO) ([]string, error) {
	if state.Mode(x) != "SE" {
		return nil, nil
	}
	lines, fs, err := checks.AfterTests(x)
	if err != nil {
		return nil, err
	}
	return lines, checks.Apply(x, fs)
}
