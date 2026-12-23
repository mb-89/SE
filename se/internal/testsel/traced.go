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

// sight is what a run saw: the text of each requirement that a test serves, the hash of each of these tests, and the hash of the
// code.
type sight struct {
	texts, tests map[string]string
	serves       map[string][]string // the requirements of each of these tests
	code         string
}

// sees gives what a run on the files as they are now sees. code is the hash of the code; "": it is read here.
func sees(x sio.IO, code string) (s sight, err error) {
	if s.texts, s.tests, s.serves, err = checks.Serving(x); err == nil && code == "" && s.texts != nil {
		code, err = Code(x)
	}
	s.code = code
	return s, err
}

// noted adds to the results what the run saw: its time, the hash of the code, the requirements and their tests. last are
// the results kept before for the same tree: the first time it was seen stays. Where r has the hash of the code before the run and
// the code is another one now, nobody knows which code a test ran on: the results hold for none.
func noted(x sio.IO, r Results, last Results, s *sight) (Results, error) {
	if s == nil {
		now, err := sees(x, "")
		if err != nil {
			return r, err
		}
		s = &now
	}
	r.Texts, r.Traced = s.texts, s.tests
	tables := reader{x: x, texts: map[string]string{}}
	for i, t := range r.Tests {
		if t.Cases != nil {
			r.Tests = slices.Clone(r.Tests)
			r.Tests[i].Cases = tables.casesOf(t, r.Traced)
		}
	}
	if r.Texts == nil {
		return r, nil
	}
	r.At = x.Clock.Now().UTC().Format(time.RFC3339Nano)
	if r.First = last.First; r.First == "" {
		r.First = r.At
	}
	if r.Code == "" || r.Code == s.code {
		r.Code = s.code
	} else {
		r.Code = movedCode
	}
	return r, nil
}

// movedCode stands for the hash of the code in the results of a run while which the code changed: it is no hash, so they hold for
// no code.
const movedCode = "changed while the tests ran"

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
// result holds while the code is the one it ran on. A Go test's pass holds for its own inputs too (F15). A case of a YAML
// table has the result that the tests which run the table give it: one fail wins, then one pass.
func HoldsCall(x sio.IO, args json.RawMessage) (any, error) {
	var a struct{ Tests []string }
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, fmt.Errorf("holds needs the ids of the tests")
	}
	code, err := Code(x)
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
				for id, res := range t.Cases {
					cases[id] = worse(cases[id], res)
				}
			}
		}
		for _, id := range r.Held {
			if _, ok := out[id]; ok {
				continue
			}
			out[id] = "pass"
			if err := keptCases(x, kept, Result{ID: id}, cases); err != nil { // the test that pytest-testmon left out
				return nil, err
			}
		}
	}
	var open []string // the Go tests whose pass can hold for their inputs
	wants := map[string]bool{}
	for _, id := range a.Tests {
		file, _, _ := strings.Cut(id, "::")
		wants[id] = checks.CaseOf(id) != "" && (cases[id] == "" || cases[id] == "skip")
		if out[id] == "" && language(file) == "go" {
			open = append(open, id)
		}
	}
	for _, r := range kept {
		for _, t := range r.Tests {
			file, _, _ := strings.Cut(t.ID, "::")
			if out[t.ID] == "" && language(file) == "go" && !slices.Contains(open, t.ID) && slices.ContainsFunc(slices.Collect(maps.Keys(t.Cases)), func(id string) bool { return wants[id] }) {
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
		if res := cases[id]; res != "" {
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
		if res := kept[i].Tests[j].Cases[id]; res != "" && kept[i].Traced[id] == sum {
			cases[id] = worse(cases[id], res)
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

// Code is the hash of the files a test can depend on: every file of the tree but the pages, which hold no code, and
// what the tools of the languages leave behind. A page among the tests is their data.
func Code(x sio.IO) (string, error) {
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

// servedLines gives what a run of named tests tells of the requirements that these tests serve: whether they passed here, and which of them
// have more tests, so that the run does not say where they stand. The look at every requirement takes longer than such a run: se check
// --trace has it, and a run with no name.
func (o Outcome) servedLines() []string {
	of := map[string][]string{} // requirement -> its tests
	for id, rs := range o.serves {
		for _, r := range rs {
			of[r] = append(of[r], id)
		}
	}
	result := map[string]string{}
	for _, t := range o.Tests {
		result[t.ID] = t.Result
	}
	var passed, failed, open []string
	for _, r := range slices.Sorted(maps.Keys(of)) {
		ran, pass, fail := 0, 0, 0
		for _, id := range of[r] {
			switch result[id] {
			case "pass":
				ran, pass = ran+1, pass+1
			case "fail":
				ran, fail = ran+1, fail+1
			case "":
			default:
				ran++
			}
		}
		switch {
		case ran == 0:
		case fail > 0:
			failed = append(failed, r)
		case pass == len(of[r]):
			passed = append(passed, r)
		default:
			open = append(open, fmt.Sprintf("%s (%d of %d passed here)", r, pass, len(of[r])))
		}
	}
	var out []string
	for _, l := range []struct {
		says string
		ids  []string
	}{{"requirements that failed: ", failed}, {"requirements with every test passed: ", passed}, {"requirements with more tests: ", open}} {
		if len(l.ids) > 0 {
			out = append(out, l.says+Brief(l.ids))
		}
	}
	if len(open) > 0 {
		out[len(out)-1] += "; se check --trace names where each stands"
	}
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
