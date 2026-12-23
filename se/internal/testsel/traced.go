package testsel

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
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
	r.Texts, r.Traced, err = checks.Served(x)
	cases := map[string]bool{}
	for id := range r.Traced {
		cases[checks.CaseOf(id)] = true
	}
	for i, t := range r.Tests {
		if t.Cases != nil {
			r.Tests = slices.Clone(r.Tests)
			r.Tests[i].Cases = maps.Clone(t.Cases)
			maps.DeleteFunc(r.Tests[i].Cases, func(name, _ string) bool { return !cases[name] })
		}
	}
	if err != nil || r.Texts == nil {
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
// result holds while the code is the one it ran on. A Go test's pass holds for its own inputs too (F15). A case of a JSON
// table has the result that the Go tests give it: one fail wins, then one pass.
func HoldsCall(x sio.IO, args json.RawMessage) (any, error) {
	var a struct{ Tests []string }
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, fmt.Errorf("holds needs the ids of the tests")
	}
	code, err := codeHash(x)
	if err != nil {
		return nil, err
	}
	kept := runs(x.Files)
	out, cases := map[string]string{}, map[string]string{}
	for _, r := range kept {
		if r.Code != code {
			continue
		}
		for _, t := range r.Tests {
			if _, ok := out[t.ID]; !ok {
				out[t.ID] = t.Result
				for name, res := range t.Cases {
					cases[name] = worse(cases[name], res)
				}
			}
		}
		for _, id := range r.Held {
			if _, ok := out[id]; !ok {
				out[id] = "pass"
			}
		}
	}
	var open []string // the Go tests whose pass can hold for their inputs
	wants := map[string]bool{}
	for _, id := range a.Tests {
		file, _, _ := strings.Cut(id, "::")
		name := checks.CaseOf(id)
		wants[name] = name != "" && (cases[name] == "" || cases[name] == "skip")
		if out[id] == "" && language(file) == "go" {
			open = append(open, id)
		}
	}
	for _, r := range kept {
		for _, t := range r.Tests {
			if out[t.ID] == "" && !slices.Contains(open, t.ID) && slices.ContainsFunc(slices.Collect(maps.Keys(t.Cases)), func(name string) bool { return wants[name] }) {
				open = append(open, t.ID)
			}
		}
	}
	if len(open) > 0 { // else go list is not needed: the usual case
		r, err := goTests(x, selection{all: true, ask: Ask{Names: open}, reuse: true, work: true, dry: true, passed: passedIn(kept)})
		if err != nil {
			r.tests = nil // go does not run: its tests have no result
		}
		for _, t := range r.tests {
			if _, ok := out[t.ID]; ok || t.Result != "pass" {
				continue
			}
			out[t.ID] = "pass"
			if err := keptCases(x, kept, t, cases); err != nil {
				return nil, err
			}
		}
	}
	for _, id := range a.Tests {
		if res := cases[checks.CaseOf(id)]; res != "" {
			out[id] = res
		}
	}
	return out, nil
}

// keptCases adds to cases what the newest kept pass of the test t for its inputs says of them. The table of the cases is no
// input of the Go test, so a case that changed since has no result.
func keptCases(x sio.IO, kept []Results, t Result, cases map[string]string) error {
	i, j := -1, -1
	for n, r := range kept {
		if j = slices.IndexFunc(r.Tests, func(o Result) bool { return o.ID == t.ID && o.Inputs == t.Inputs && o.Result == "pass" }); j >= 0 {
			i = n
			break
		}
	}
	if i < 0 || len(kept[i].Tests[j].Cases) == 0 {
		return nil
	}
	_, now, err := checks.Served(x)
	if err != nil {
		return err
	}
	for id, sum := range now {
		if res := kept[i].Tests[j].Cases[checks.CaseOf(id)]; res != "" && kept[i].Traced[id] == sum {
			cases[checks.CaseOf(id)] = worse(cases[checks.CaseOf(id)], res)
		}
	}
	return nil
}

// worse gives the result of a case that two runs gave a result: a fail wins, and a skip says nothing beside a pass.
func worse(a, b string) string {
	for _, r := range []string{"fail", "pass"} {
		if a == r || b == r {
			return r
		}
	}
	return cmp.Or(a, b)
}

// codeHash is the hash of the files a test can depend on: every file of the tree but the pages, which hold no code, and
// what the tools of the languages leave behind. A page among the tests is their data.
func codeHash(x sio.IO) (string, error) {
	tree, err := checks.Tree(x.VCS)
	if err != nil {
		return "", err
	}
	return filesHash(x.Files, slices.DeleteFunc(tree, func(p string) bool {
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
