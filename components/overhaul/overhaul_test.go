// se:template se/go-package 1.0.0

package overhaul

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	"kern/v4/git"
	"se/components/checks"
)

// The overhaul's facts and its code check on fixture checkouts: the cases the Python original's
// tests held, each answered by the Go port, and the Go code beside the Python.

// copied is a block written twice, in two scripts: the duplicate the facts must find.
const copied = `    total = 0
    for value in values:
        if value is None:
            continue
        total = total + value * weight
    average = total / max(len(values), 1)
    return round(average, places)
`

var app = `"""The fixture's application."""

import argparse

import lib


def used(values, weight, places):
` + copied + `

def tested_only():
    return helper_of_tested()


def helper_of_tested():
    return 1


def nothing_reaches():
    return 2


def documented():
    return 3


def run_ship(args):
    return lib.shared() + used([1], 2, 3)


def main(argv=None):
    parser = argparse.ArgumentParser()
    commands = parser.add_subparsers(dest="command", required=True)
    commands.add_parser("ship").set_defaults(handler=run_ship)
    commands.add_parser("forgotten")
    args = parser.parse_args(argv)
    return args.handler(args)


if __name__ == "__main__":
    main()
`

var lib = `"""The fixture's library."""


def shared():
    return used_again([1, 2], 3, 4)


def used_again(values, weight, places):
` + copied

const testApp = `import app


def test_tested_only():
    assert app.tested_only() == 1
`

const readme = "# Fixture\n\nRun `uv run python scripts/app.py ship` to ship; `documented` is the library's interface, and\n" +
	"`scripts/lib.py` holds the rest.\n"

// se is SE's checkout, whose templates hold the overhaul's questions.
var se, _ = filepath.Abs(filepath.Join("..", ".."))

// history is a checkout's git as the facts read it: its tracked files and each one's last change.
type history struct {
	root    string
	changed map[string]int64
}

// Run answers `ls-files -z` with the files on disk and `log` with each file's last change.
func (h *history) Run(_ context.Context, c git.Command) (string, error) {
	switch c.Args[0] {
	case "ls-files":
		var files []string
		_ = filepath.WalkDir(h.root, func(at string, entry os.DirEntry, _ error) error {
			if entry.IsDir() && entry.Name() == ".git" {
				return filepath.SkipDir
			}
			if entry.Type().IsRegular() {
				relative, _ := filepath.Rel(h.root, at)
				files = append(files, filepath.ToSlash(relative))
			}
			return nil
		})
		sort.Strings(files)
		return strings.Join(files, "\x00") + "\x00", nil
	case "log":
		byTime := map[int64][]string{}
		var times []int64
		for file, when := range h.changed {
			if byTime[when] == nil {
				times = append(times, when)
			}
			byTime[when] = append(byTime[when], file)
		}
		sort.Slice(times, func(i, j int) bool { return times[i] > times[j] })
		var out strings.Builder
		for _, when := range times {
			sort.Strings(byTime[when])
			fmt.Fprintf(&out, "\x00%d\n\n%s\n", when, strings.Join(byTime[when], "\n"))
		}
		return out.String(), nil
	}
	return "", fmt.Errorf("the fixture's git answers no %v", c.Args)
}

const (
	january = 1767225600 // 2026-01-01
	march   = 1772323200 // 2026-03-01
)

// write writes the files under root.
func write(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		at := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(at, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// checkout is the fixture checkout, its git the fixture's history.
func checkout(t *testing.T) (string, *history) {
	t.Helper()
	root := t.TempDir()
	write(t, root, map[string]string{".git/HEAD": "ref: refs/heads/main\n",
		"se.toml":        "[project]\nauthored_content = [\"README.md\"]\n",
		"scripts/lib.py": lib, "scripts/app.py": app, "tests/test_app.py": testApp, "README.md": readme})
	h := &history{root: root, changed: map[string]int64{"se.toml": january, "scripts/lib.py": january,
		"scripts/app.py": march, "tests/test_app.py": march, "README.md": march}}
	t.Cleanup(git.Use(h))
	return root, h
}

// python answers SE's Python as the fixture's: the overruns, and the Python syntax reader the doors
// check asks (components/checks), whose facts of each file are syntax's.
type python struct {
	overrun string
	syntax  map[string][]checks.Fact
	asked   [][]string
}

func (p *python) run(_ context.Context, _ string, _ []string, argv []string) (string, string, int, error) {
	p.asked = append(p.asked, argv)
	if filepath.Base(argv[4]) == "work_tickets.py" {
		if p.overrun == "" {
			return "[]", "", 0, nil
		}
		return p.overrun, "", 0, nil
	}
	return "", "no such script", 2, nil
}

func (p *python) facts(_ context.Context, _ string, argv []string, stdin string) (string, string, int, error) {
	p.asked = append(p.asked, argv)
	files := map[string]any{}
	for _, file := range strings.Fields(stdin) {
		features := [][]any{}
		for _, f := range p.syntax[file] {
			features = append(features, []any{f.Kind, f.Line, f.Value, f.Extra})
		}
		files[file] = map[string]any{"features": features}
	}
	data, _ := json.Marshal(map[string]any{"files": files})
	return string(data), "", 0, nil
}

func (p *python) python() Python { return Python{SE: se, Run: p.run, Syntax: p.facts} }

func facts(t *testing.T, root string, p *python) Facts {
	t.Helper()
	if p == nil {
		p = &python{}
	}
	found, _, _, err := FindAt(context.Background(), root, p.python())
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// rendered is the report of the fixture, SE's Python answered by p.
func rendered(t *testing.T, root string, p *python) string {
	t.Helper()
	if p == nil {
		p = &python{}
	}
	found, questions, bound, err := FindAt(context.Background(), root, p.python())
	if err != nil {
		t.Fatal(err)
	}
	return Render(found, bound, questions)
}

func TestFactsFindUnreachedCodeDuplicatesAndUnnamedCommands(t *testing.T) {
	root, _ := checkout(t)
	found := facts(t, root, nil)
	unreached := map[string]bool{}
	for _, item := range found.Unreached {
		unreached[item.What] = item.Tests
	}
	want := map[string]bool{"function tested_only": true, "function helper_of_tested": true, "function nothing_reaches": false}
	if !reflect.DeepEqual(unreached, want) {
		t.Fatalf("unreached %v, want %v", unreached, want)
	}
	if len(found.Duplicates) != 1 || found.Duplicates[0].Lines != 7 || !strings.HasPrefix(found.Duplicates[0].A, "scripts/app.py:") ||
		!strings.HasPrefix(found.Duplicates[0].B, "scripts/lib.py:") {
		t.Fatalf("duplicates %+v", found.Duplicates)
	}
	if len(found.Near) != 1 || !strings.HasSuffix(found.Near[0].A, " used") || !strings.HasSuffix(found.Near[0].B, " used_again") ||
		found.Near[0].Alike < NearAlike {
		t.Fatalf("near %+v", found.Near)
	}
	if !reflect.DeepEqual(found.Unnamed, []string{"app.py forgotten"}) {
		t.Fatalf("unnamed %v", found.Unnamed)
	}
	text := rendered(t, root, nil)
	for _, line := range []string{"- scripts/app.py:26 function nothing_reaches (not even tests)", "- app.py forgotten"} {
		if !strings.Contains(text, line+"\n") {
			t.Fatalf("the report lacks %q:\n%s", line, text)
		}
	}
}

// tree is every file under root with its text, what the facts must leave as it was.
func tree(t *testing.T, root string) map[string]string {
	t.Helper()
	found := map[string]string{}
	_ = filepath.WalkDir(root, func(at string, entry os.DirEntry, _ error) error {
		if entry.Type().IsRegular() {
			data, _ := os.ReadFile(at)
			found[at] = string(data)
		}
		return nil
	})
	return found
}

func TestFactsMeasureSizesLengthsAndTheUntouchedAndChangeNothing(t *testing.T) {
	root, _ := checkout(t)
	before := tree(t, root)
	found := facts(t, root, nil)
	if !reflect.DeepEqual(tree(t, root), before) {
		t.Fatal("the facts changed the checkout")
	}
	sizes := map[string][2]int{}
	for _, row := range found.Sizes {
		sizes[row.Script] = [2]int{row.Lines, row.TestLines}
	}
	if sizes["scripts/app.py"][1] != 3 || sizes["scripts/lib.py"][1] != 0 {
		t.Fatalf("sizes %v", sizes)
	}
	var longest []string
	for _, item := range found.LongFunctions[:3] {
		longest = append(longest, fmt.Sprintf("%s %d", item.What, item.Lines))
	}
	if strings.Join(longest, ", ") != "used 8, used_again 8, main 7" {
		t.Fatalf("longest functions %v", longest)
	}
	if found.LongFiles[0].At != "scripts/app.py" {
		t.Fatalf("longest files %v", found.LongFiles)
	}
	if found.LongParameters[0].What != "used" || found.LongParameters[0].Parameters != 3 || found.LongParameters[1].What != "used_again" {
		t.Fatalf("parameters %v", found.LongParameters)
	}
	if found.Untouched[0] != (Touched{"scripts/lib.py", "2026-01-01"}) {
		t.Fatalf("untouched %v", found.Untouched)
	}
}

// run is a coverage run of the fixture: each case's lines in its call, its seconds and whether it
// started a process or was skipped. Line 9 every test runs, the harness's, and the text tests run no
// other; case[a] and case[b] are one test, whose lines together hold those of only_five.
type ran struct {
	lines   []int
	seconds float64
	spawns  string
}

var coverageRun = map[string]ran{
	"tests/test_app.py::test_first":           {[]int{1, 2, 3, 9}, 0.5, ""},
	"tests/test_app.py::test_again":           {[]int{1, 2, 3, 9}, 0.25, ""},
	"tests/test_app.py::test_wider":           {[]int{1, 2, 3, 4, 9}, 1.0, ""},
	"tests/test_app.py::test_a_child_runs_it": {[]int{1, 2, 3, 9}, 2.0, "spawns"},
	"tests/test_app.py::test_skipped":         {[]int{1, 2, 3, 9}, 0.0, "skipped"},
	"tests/test_app.py::test_another_answer":  {[]int{1, 2, 3, 9}, 0.1, ""},
	"tests/test_app.py::test_case[a]":         {[]int{5, 9}, 0.2, ""},
	"tests/test_app.py::test_case[b]":         {[]int{6, 9}, 0.2, ""},
	"tests/test_app.py::test_only_five":       {[]int{5, 9}, 0.125, ""},
}

func init() {
	for n := 0; n < 6; n++ {
		coverageRun[fmt.Sprintf("tests/test_app.py::test_text_%d", n)] = ran{[]int{9}, 0.1, ""}
	}
}

const marked = `import pytest


@pytest.mark.distinct("asserts the other answer")
def test_another_answer():
    pass
`

// measured writes the run where `se overhaul coverage` keeps it: coverage's JSON report with
// per-test contexts and a JUnit report of the xunit1 family.
func measured(t *testing.T, root string, cases map[string]ran) {
	t.Helper()
	contexts := map[string][]string{}
	var junit strings.Builder
	junit.WriteString("<testsuites><testsuite>")
	for _, node := range sortedKeys(cases) {
		c := cases[node]
		contexts["7"] = append(contexts["7"], node+"|setup")
		for _, number := range c.lines {
			key := fmt.Sprint(number)
			contexts[key] = append(contexts[key], node+"|run")
		}
		spawns := 0
		if c.spawns == "spawns" {
			spawns = 1
		}
		skipped := ""
		if c.spawns == "skipped" {
			skipped = "<skipped />"
		}
		_, name, _ := strings.Cut(node, "::")
		fmt.Fprintf(&junit, `<testcase classname="tests.test_app" name="%s" file="tests/test_app.py" time="%g">`+
			`<properties><property name="spawns" value="%d:kept:0" /></properties>%s</testcase>`, name, c.seconds, spawns, skipped)
	}
	junit.WriteString("</testsuite></testsuites>")
	data, _ := json.Marshal(map[string]any{"files": map[string]any{"scripts/app.py": map[string]any{"contexts": contexts}}})
	write(t, root, map[string]string{path.Join(CoverageDir, CoverageJSON): string(data), path.Join(CoverageDir, JUnit): junit.String()})
}

func TestFactsNameTheTestsThatRepeatAnothersLinesWithTheirSeconds(t *testing.T) {
	root, _ := checkout(t)
	if text := rendered(t, root, nil); !strings.Contains(text, "not measured: run `se overhaul coverage`") {
		t.Fatalf("an unmeasured checkout says how to measure it:\n%s", text)
	}
	body := strings.SplitN(marked, "\n", 3)[2]
	blank := strings.ReplaceAll(strings.ReplaceAll(body, `"asserts the other answer"`, `" "`), "test_another_answer", "test_first")
	write(t, root, map[string]string{"tests/test_app.py": testApp + "\n\n" + body + "\n\n" + blank})
	measured(t, root, coverageRun)
	found := facts(t, root, nil).Repeats
	if !reflect.DeepEqual(found.Groups, []Group{{Keep: "tests/test_app.py::test_again", Prune: []string{"tests/test_app.py::test_first"}, Seconds: 0.5}}) {
		t.Fatalf("groups %+v", found.Groups)
	}
	want := []Subset{{"tests/test_app.py::test_first", "tests/test_app.py::test_wider", 0.5},
		{"tests/test_app.py::test_again", "tests/test_app.py::test_wider", 0.25},
		{"tests/test_app.py::test_only_five", "tests/test_app.py::test_case", 0.125}}
	if !reflect.DeepEqual(found.Subsets, want) {
		t.Fatalf("subsets %+v", found.Subsets)
	}
	if !reflect.DeepEqual(found.Levels, map[string]string{"repeated_tests": "error", "subset_tests": "warn"}) {
		t.Fatalf("levels %v", found.Levels)
	}
	tests := map[string]bool{}
	for node := range coverageRun {
		tests[testOf(node)] = true
	}
	measuredRun, err := ReadMeasurement(filepath.Join(root, CoverageDir))
	if err != nil {
		t.Fatal(err)
	}
	if got := broadLines(measuredRun.Lines, Top, len(tests)); !reflect.DeepEqual(got, []BroadLine{{"scripts/app.py", 1, len(tests)}}) {
		t.Fatalf("broad lines %+v", got)
	}
	text := rendered(t, root, nil)
	for _, part := range []string{"## Tests that run the same lines as another (1 in 1 groups, 0.5 s; repeated_tests: error)\n\n" +
		"- 0.50 s: keep tests/test_app.py::test_again, prune tests/test_app.py::test_first",
		"## Tests whose lines another test runs (3, 0.9 s; subset_tests: warn)\n\n- tests/test_app.py: 3 tests, 0.88 s"} {
		if !strings.Contains(text, part) {
			t.Fatalf("the report lacks %q:\n%s", part, text)
		}
	}
}

func TestTheLinesManyTestsRunAreCountedByFile(t *testing.T) {
	lines := map[string]map[line]bool{}
	for n := 0; n < 3; n++ {
		held := map[line]bool{{"scripts/app.py", 1}: true, {"scripts/app.py", 2}: true}
		if n < 2 {
			held[line{"2", 9}] = true
		}
		lines[fmt.Sprintf("t%d", n)] = held
	}
	want := []BroadLine{{"scripts/app.py", 2, 3}, {"2", 1, 2}}
	if got := broadLines(lines, 10, 2); !reflect.DeepEqual(got, want) {
		t.Fatalf("broad lines %+v, want %+v", got, want)
	}
}

func TestCoverageMeasuresTheSuiteOnceAndFailsWhereAClassIsAtError(t *testing.T) {
	root, _ := checkout(t)
	var asked [][]string
	var envs [][]string
	suite := func(_ context.Context, dir string, env, argv []string) (string, string, int, error) {
		asked, envs = append(asked, argv), append(envs, env)
		if argv[4] == "pytest" {
			measured(t, dir, coverageRun)
		}
		return "", "", 0, nil
	}
	found, said, failed, err := Coverage(context.Background(), root, Source, suite)
	if err != nil || !failed {
		t.Fatalf("a repeated test at error fails the run: %v %v", failed, err)
	}
	if strings.Join(asked[0][:5], " ") != "uv run --with pytest-cov pytest" || !contains(asked[0], "--cov=scripts") ||
		!contains(asked[0], "--cov-context=test") || strings.Join(asked[1][4:7], " ") != "coverage json --show-contexts" {
		t.Fatalf("the runs %v", asked)
	}
	if envs[0][0] != "COVERAGE_FILE="+filepath.Join(root, CoverageDir, CoverageData) {
		t.Fatalf("the environment %v", envs[0])
	}
	text := strings.Join(repeatSections(&found), "\n")
	if !strings.Contains(text, "keep tests/test_app.py::test_again, prune tests/test_app.py::test_another_answer, tests/test_app.py::test_first") {
		t.Fatalf("the sections:\n%s", text)
	}
	if strings.Join(said, "\n") != "error: repeated_tests: 2 tests add no line of their own; prune each, or mark one that asserts another answer @pytest.mark.distinct(\"<the answer>\")\n"+
		"warn: subset_tests: 4 tests add no line of their own; prune each, or mark one that asserts another answer @pytest.mark.distinct(\"<the answer>\")" {
		t.Fatalf("said %q", said)
	}
	write(t, root, map[string]string{"se.toml": "[overhaul]\nrepeated_tests = \"warn\"\n"})
	if _, said, failed, err = Coverage(context.Background(), root, Source, suite); err != nil || failed || !strings.HasPrefix(said[0], "warn: repeated_tests") {
		t.Fatalf("at warn the run passes: %v %v %v", said, failed, err)
	}
	write(t, root, map[string]string{"se.toml": "[overhaul]\nsubset_tests = \"off\"\n"})
	if _, _, _, err = Coverage(context.Background(), root, Source, suite); err == nil || !strings.Contains(err.Error(), "overhaul.subset_tests in") {
		t.Fatalf("a level that is none refuses: %v", err)
	}
	os.Remove(filepath.Join(root, "se.toml"))
	failing := func(context.Context, string, []string, []string) (string, string, int, error) {
		return "..F\nFAILED tests/test_app.py::test_first - assert 1 == 2\n1 failed, 2 passed in 0.10s\n", "Installed 7 packages\n", 1, nil
	}
	if _, _, _, err = Coverage(context.Background(), root, Source, failing); err == nil || !strings.HasSuffix(err.Error(),
		"the suite under coverage exited 1 (pytest -q); make it pass, then measure again: "+
			"FAILED tests/test_app.py::test_first - assert 1 == 2; 1 failed, 2 passed in 0.10s") {
		t.Fatalf("a failing suite refuses, naming what failed: %v", err)
	}
}

func contains(list []string, item string) bool {
	for _, value := range list {
		if value == item {
			return true
		}
	}
	return false
}

// edges are methods, decorators, a string over several lines and a body ending on a closing
// bracket's line: where a function's first and last lines hold tokens of its neighbours.
var edges = `import functools


@functools.cache
def decorated(values, weight, places):
` + copied + `
class Holder:
    def method(self, values, weight, places):
        text = """one
        two"""
` + copied + `
    async def waits(self, values, weight, places):
` + strings.ReplaceAll(copied, "    ", "        ") + `

def last(values, weight, places): return [value for value in values
                                          if value is not None and value * weight > places
                                          and len(values) > places + weight + 1 or not values]
`

func TestNearDuplicatesTakeEachFunctionsTokensByItsLines(t *testing.T) {
	code := model(map[string]string{"scripts/edges.py": edges, "scripts/app.py": app}, nil, nil)
	pairs := map[string]bool{}
	for _, pair := range nearDuplicates(code) {
		pairs[pair.A[strings.Index(pair.A, " ")+1:]+" "+pair.B[strings.Index(pair.B, " ")+1:]] = true
	}
	if !pairs["Holder.waits decorated"] {
		t.Fatalf("the near pairs %v", pairs)
	}
	var lines []string
	for _, fn := range code.functions["scripts/edges.py"] {
		lines = append(lines, fmt.Sprintf("%s %d-%d", fn.name, fn.line, fn.end))
	}
	if strings.Join(lines, ", ") != "decorated 5-12, Holder.method 15-17, Holder.waits 26-33, last 36-38" {
		t.Fatalf("the functions' lines %v", lines)
	}
}

// tokenized is Python 3.13's tokenize of shapeSource, as shape_tokens reduced it.
const shapeSource = "x = f\"a{y!r:>{width}}b\" + rb'\\x00' + 0x1F + 1_000.5e-3j\ndef f(a,\n      b):  # comment\n    \"\"\"doc\n    more\"\"\"\n" +
	"    if a \\\n            and b:\n        return {k: v for k, v in a.items()}\n    match = [1, 2]\n    return f'{a[\"k\"]=}' f\"{{literal}}\"\n"

const tokenized = "1 N | 1 = | 1 { | 1 N | 1 ! | 1 N | 1 : | 1 { | 1 N | 1 } | 1 } | 1 + | 1 S | 1 + | 1 0 | 1 + | 1 0 | 2 def | 2 N | 2 ( | 2 N | 2 , | " +
	"3 N | 3 ) | 3 : | 4 INDENT | 4 S | 6 if | 6 N | 7 and | 7 N | 7 : | 8 INDENT | 8 return | 8 { | 8 N | 8 : | 8 N | 8 for | 8 N | 8 , | 8 N | " +
	"8 in | 8 N | 8 . | 8 N | 8 ( | 8 ) | 8 } | 9 DEDENT | 9 N | 9 = | 9 [ | 9 0 | 9 , | 9 0 | 9 ] | 10 return | 10 { | 10 N | 10 [ | 10 S | " +
	"10 ] | 10 = | 10 } | 11 DEDENT"

func TestPythonShapesAreTokenizesOwn(t *testing.T) {
	var got []string
	for _, token := range pyShapes(shapeSource) {
		got = append(got, fmt.Sprintf("%d %s", token.line, token.text))
	}
	if strings.Join(got, " | ") != tokenized {
		t.Fatalf("the shapes\n%s\nwant\n%s", strings.Join(got, " | "), tokenized)
	}
	for _, broken := range []string{"x = 'open\n", "def f(:\n    pass\n  x = 1\n", "x = (1,\n"} {
		if pyShapes(broken) != nil {
			t.Fatalf("tokenize refuses %q, so it has no shape", broken)
		}
	}
}

// scrutiny is what the scrutiny reads beside the fixture's code: a reason for its long file, its
// commands' component, a door, two test files with spawn marks, and CI's seconds per test file.
var scrutiny = map[string]string{
	"components/app/component.toml": "# Code generated by work_tickets.py docs from scripts/app.py. DO NOT EDIT.\n" +
		"name = \"app\"\n[commands.\"app.py ship\"]\n[commands.\"app.py forgotten\"]\n",
	"scripts/doors/clock.toml": "door = \"clock\"\nlevel = \"warn\"\ncalls = [\"time.time\"]\ncontract_tests = [\"tests/test_clock.py\"]\n",
	"tests/test_clock.py":      "import time\n\nimport pytest\n\n\n\u0040pytest.mark.spawns(\"contract: the clock\")\ndef test_clock():\n    assert time.time()\n",
	"tests/test_slow.py": "import time\n\nimport pytest\n\n\n\u0040pytest.mark.spawns(\"shell: a shell\")\ndef test_slow():\n    time.time()\n\n\n" +
		"@pytest.mark.spawns(\"shell: another\")\ndef test_slower():\n    pass\n",
	"tests/file-seconds.json": `{"tests/test_app.py": 0.5, "tests/test_slow.py": 9.0, "tests/test_clock.py": 0.1}` + "\n",
}

func TestFactsScrutinizeTheLongFilesTheDoorsTheSpawnMarksAndTheSlowestFiles(t *testing.T) {
	root, _ := checkout(t)
	write(t, root, scrutiny)
	lines := len(splitLines(app))
	saved := LongBound
	LongBound = 30
	t.Cleanup(func() { LongBound = saved })
	write(t, root, map[string]string{"se.toml": readText(root, "se.toml") + "\n[long_files]\n\"scripts/app.py\" = \"the fixture's commands, one job each\"\n"})
	p := &python{syntax: map[string][]checks.Fact{"tests/test_slow.py": {{Kind: "call", Line: 8, Value: "time.time"}}}}
	found := facts(t, root, p)
	want := []FileJobs{{At: "scripts/app.py", Lines: lines, Reason: "the fixture's commands, one job each",
		Components: map[string][]string{"app": {"ship", "forgotten"}},
		Jobs:       []Job{{"ship", 1, 10}, {"forgotten", 1, 0}, {"no command", 0, 15}}}}
	if !reflect.DeepEqual(found.LongFileJobs, want) {
		t.Fatalf("long file jobs %+v", found.LongFileJobs)
	}
	if !reflect.DeepEqual(found.Doors, []Door{{Door: "clock", Level: "warn", ContractTests: []string{"tests/test_clock.py"}, Reaches: 1, Files: 1}}) {
		t.Fatalf("doors %+v", found.Doors)
	}
	asked := map[string][]string{}
	for _, argv := range p.asked {
		asked[filepath.Base(argv[4])] = argv[5:]
	}
	if strings.Join(asked["python_syntax.py"], " ") != "--root "+root || strings.Join(asked["work_tickets.py"], " ") != "metrics --overruns" || len(asked) != 2 {
		t.Fatalf("SE's Python was asked %v", asked)
	}
	if !reflect.DeepEqual(found.SpawnMarks, []SpawnMark{{"shell", 2, []string{"tests/test_slow.py"}}, {"contract", 1, []string{"tests/test_clock.py"}}}) {
		t.Fatalf("spawn marks %+v", found.SpawnMarks)
	}
	if strings.Join(found.Slow, "; ") != "tests/test_slow.py: 9 s on CI (tests/file-seconds.json); tests/test_app.py: 0.5 s on CI (tests/file-seconds.json); "+
		"tests/test_clock.py: 0.1 s on CI (tests/file-seconds.json)" {
		t.Fatalf("slow %v", found.Slow)
	}
	if found.BroadLines != nil {
		t.Fatalf("no measurement, no broad lines: %v", found.BroadLines)
	}
	text := rendered(t, root, p)
	for _, part := range []string{fmt.Sprintf("- scripts/app.py: %d lines; the fixture's commands, one job each; commands by component: app: ship, forgotten; "+
		"lines per job: ship 10, forgotten 0, no command 15", lines),
		"## Files over 30 lines and their jobs (1)",
		"- clock (warn): 1 reaches in 1 files outside; contract tests: tests/test_clock.py",
		"- Which test files are slowest, and what makes them slow? slow\n"} {
		if !strings.Contains(text, part) {
			t.Fatalf("the report lacks %q:\n%s", part, text)
		}
	}
}

func TestFactsCollectTheRecordedOverrunsAndTheSlowestTestFiles(t *testing.T) {
	root, _ := checkout(t)
	write(t, root, map[string]string{"tests/file-seconds.json": `{"tests/test_app.py": 4.5, "tests/test_lib.py": 9.0, "tests/test_idle.py": 0.0}`})
	p := &python{overrun: `["suite 2026-11-02: test tests.test_app::test_list measured 2.50 s over its budget 1 s", "integrate 2026-11-01: suite 130.0 s over its budget 120 s"]`}
	want := []string{"suite 2026-11-02: test tests.test_app::test_list measured 2.50 s over its budget 1 s",
		"integrate 2026-11-01: suite 130.0 s over its budget 120 s",
		"tests/test_lib.py: 9 s on CI (tests/file-seconds.json)", "tests/test_app.py: 4.5 s on CI (tests/file-seconds.json)"}
	if got := facts(t, root, p).Slow; !reflect.DeepEqual(got, want) {
		t.Fatalf("slow %v", got)
	}
	if !strings.Contains(rendered(t, root, p), "## Slow: recorded overruns and the slowest test files") {
		t.Fatal("the report has no slow section")
	}
}

func TestFactsRefuseAQuestionThatNamesNoFact(t *testing.T) {
	root, _ := checkout(t)
	saved := QuestionFacts["slowest_tests"]
	delete(QuestionFacts, "slowest_tests")
	_, _, _, err := FindAt(context.Background(), root, (&python{}).python())
	QuestionFacts["slowest_tests"] = saved
	if err == nil || !strings.Contains(err.Error(), "slowest_tests: the question names no fact") {
		t.Fatalf("a question with no fact refuses: %v", err)
	}
	got := questionFactProblems([]string{"doors", "voice", "empty"}, map[string]bool{"doors": true}, map[string]questionFact{
		"doors": {facts: []string{"doors", "gone"}}, "voice": {judgment: " "}, "empty": {facts: []string{}}, "stale": {facts: []string{"doors"}}})
	want := []string{`QuestionFacts["stale"]: no question of overhaul-questions; remove the entry`,
		`QuestionFacts["doors"]: gone is no field of the overhaul's Facts`,
		`QuestionFacts["empty"]: names no fact`,
		`QuestionFacts["voice"]: a judgment names its reason`}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("problems %q", got)
	}
	for name := range QuestionFacts {
		if named := QuestionFacts[name]; named.facts == nil && strings.TrimSpace(named.judgment) == "" {
			t.Fatalf("%s names neither facts nor a judgment", name)
		}
	}
}

// check runs the code check of root: what it prints, where, and its exit code.
func check(root string) (string, string, int) {
	return CheckText(context.Background(), &options{repo: root})
}

func TestCheckRefusesABlockWrittenTwiceAndCodeNothingReachesAndWarnsAtWarn(t *testing.T) {
	root, _ := checkout(t)
	out, errs, code := check(root)
	if code != 1 || out != "" {
		t.Fatalf("the check refuses: %d %q", code, out)
	}
	for _, part := range []string{"error: duplicate_blocks: 1 found; make one helper each place calls (des-005)",
		"error: dead_code: 1 found; delete each", "  scripts/app.py:26 function nothing_reaches\n"} {
		if !strings.Contains(errs, part) {
			t.Fatalf("the refusal lacks %q:\n%s", part, errs)
		}
	}
	if !regexp.MustCompile(`  7 lines: scripts/app\.py:\d+-\d+ and scripts/lib\.py:\d+-\d+`).MatchString(errs) {
		t.Fatalf("the refusal names the block:\n%s", errs)
	}
	settings := "[project]\nauthored_content = [\"README.md\"]\n\n[overhaul]\nduplicate_blocks = \"warn\"\ndead_code = \"warn\"\n"
	write(t, root, map[string]string{"se.toml": settings})
	if out, _, code = check(root); code != 0 || !strings.Contains(out, "warn: duplicate_blocks: 1 found") || !strings.Contains(out, "warn: dead_code: 1 found") {
		t.Fatalf("at warn the check names them and passes: %d %q", code, out)
	}
	write(t, root, map[string]string{"se.toml": "[overhaul]\ndead_code = \"off\"\n"})
	if _, errs, code = check(root); code != 2 || !strings.Contains(errs, "overhaul.dead_code") {
		t.Fatalf("a level that is none: %d %q", code, errs)
	}
}

func TestCheckRefusesADefinitionALaterOneOfTheSameNameShadows(t *testing.T) {
	root, _ := checkout(t)
	write(t, root, map[string]string{"scripts/twice.py": "def checked(root):\n    return root\n\n\n" +
		"def checked(door, number):\n    return door, number\n\n\n" +
		"class Holder:\n    def same(self):\n        return 1\n\n    def same(self):\n        return 2\n\n\n" +
		"print(checked(1, 2), Holder().same())\n"})
	found := map[string]Unreached{}
	for _, item := range facts(t, root, nil).Unreached {
		found[item.At] = item
	}
	if found["scripts/twice.py:1"] != (Unreached{"scripts/twice.py:1", "function checked", false}) {
		t.Fatalf("the shadowed function %+v", found["scripts/twice.py:1"])
	}
	if found["scripts/twice.py:10"].What != "method Holder.same" {
		t.Fatalf("the shadowed method %+v", found["scripts/twice.py:10"])
	}
	if _, ok := found["scripts/twice.py:5"]; ok {
		t.Fatal("the later definition is reached")
	}
	if _, ok := found["scripts/twice.py:13"]; ok {
		t.Fatal("the later method is reached")
	}
}

// sharedShape is two scripts that write alike only what no helper could share: their imports and
// the python-script template's entry.
const sharedShape = `import argparse
import json
import os
import re
import sys
from pathlib import Path
import se_script


def main(argv=None) -> int:
    return len(sys.argv) + len(json.dumps(os.environ.get("{name}", "")))


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
`

func TestCheckReadsATreeWithoutGitAndCountsNoImportsOrScriptEntryAsACopy(t *testing.T) {
	root := t.TempDir()
	t.Cleanup(git.Use(&history{root: root}))
	for _, name := range []string{"one", "two"} {
		write(t, root, map[string]string{"scripts/" + name + ".py": strings.ReplaceAll(sharedShape, "{name}", name)})
	}
	if out, errs, code := check(root); code != 0 || !strings.HasPrefix(out, "se overhaul check: passed: no duplicate block and no dead code") {
		t.Fatalf("a tree without git passes: %d %q %q", code, out, errs)
	}
}

const plugin = `"""A pytest plugin and the condition a template names."""


class Plugin:
    def pytest_configure(self, config):
        return configured()


def configured():
    return 1


def judged(value):
    return isinstance(value, dict)


PLUGIN = Plugin()
`

func TestAPytestHookAndATemplatesScriptReferenceReachTheirDefinitions(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{"scripts/plugin.py": plugin})
	if _, errs, code := check(root); code != 1 || strings.Join(strings.Split(strings.TrimSpace(errs), "\n")[1:], "\n") != "  scripts/plugin.py:13 function judged" {
		t.Fatalf("only the unreached condition is dead: %d %q", code, errs)
	}
	write(t, root, map[string]string{"templates/judged.md": "checks:\n  when: plugin:judged\n"})
	if _, errs, code := check(root); code != 0 {
		t.Fatalf("a template's reference reaches it: %q", errs)
	}
}

func TestHelpersGroupThePlacesTheirDuplicateBlocksJoin(t *testing.T) {
	blocks := []Duplicate{{6, "scripts/a.py:1-6", "scripts/b.py:3-8"}, {7, "scripts/a.py:2-8", "scripts/c.py:10-16"},
		{6, "scripts/d.py:1-6", "scripts/e.py:1-6"}}
	want := [][]string{{"scripts/a.py:1-6", "scripts/a.py:2-8", "scripts/b.py:3-8", "scripts/c.py:10-16"}, {"scripts/d.py:1-6", "scripts/e.py:1-6"}}
	if got := helpers(blocks); !reflect.DeepEqual(got, want) {
		t.Fatalf("helpers %v", got)
	}
	root, _ := checkout(t)
	if text := rendered(t, root, nil); !regexp.MustCompile(`- one helper for scripts/app\.py:\d+-\d+, scripts/lib\.py:\d+-\d+`).MatchString(text) {
		t.Fatalf("the report names the helper:\n%s", text)
	}
}

// goShared and its copy are Go files that write one block twice; goDead's function nothing calls.
const goShared = `package tool

import (
	"fmt"
	"strings"
)

// Report writes the values.
func Report(values []string) string {
	var out strings.Builder
	for index, value := range values {
		if strings.TrimSpace(value) == "" {
			continue
		}
		fmt.Fprintf(&out, "%d: %s\n", index, strings.ToUpper(value))
	}
	return out.String()
}
`

const goMain = `package main

import (
	"fmt"
	"strings"

	"example/tool"
)

func main() {
	fmt.Println(tool.Report(nil), again(nil), (&counter{}).Add(1))
}

func again(values []string) string {
	var out strings.Builder
	for index, value := range values {
		if strings.TrimSpace(value) == "" {
			continue
		}
		fmt.Fprintf(&out, "%d: %s\n", index, strings.ToUpper(value))
	}
	return out.String()
}

type counter struct{ n int }

// Add is reached through its type.
func (c *counter) Add(n int) int { c.n += n; return c.n }

func unused() int { return 1 }

func testedOnly() int { return 2 }
`

const goTest = `package main

import "testing"

func TestTestedOnly(t *testing.T) {
	if testedOnly() != 2 {
		t.Fatal("two")
	}
}
`

func TestTheCodeCheckReadsBothLanguages(t *testing.T) {
	root, _ := checkout(t)
	write(t, root, map[string]string{"tool/report.go": goShared, "cmd/tool/main.go": goMain, "cmd/tool/main_test.go": goTest,
		"tool/testdata/fixture.go": "package broken {"})
	out, errs, code := check(root)
	if code != 1 || out != "" {
		t.Fatalf("the check refuses: %d %q", code, out)
	}
	for _, part := range []string{"error: duplicate_blocks: 2 found", "error: dead_code: 2 found",
		"  scripts/app.py:26 function nothing_reaches\n", "  cmd/tool/main.go:30 function unused\n"} {
		if !strings.Contains(errs, part) {
			t.Fatalf("the refusal lacks %q:\n%s", part, errs)
		}
	}
	if !regexp.MustCompile(`  6 lines: cmd/tool/main\.go:15-20 and tool/report\.go:10-15`).MatchString(errs) {
		t.Fatalf("the refusal names the Go block:\n%s", errs)
	}
	if strings.Contains(errs, "testedOnly") || strings.Contains(errs, "Add") || strings.Contains(errs, "fixture") {
		t.Fatalf("a function a test reaches, a method of a reached type and testdata are no dead code:\n%s", errs)
	}
	found := facts(t, root, nil)
	unreached := map[string]bool{}
	for _, item := range found.Unreached {
		unreached[item.At+" "+item.What] = item.Tests
	}
	if tested, ok := unreached["cmd/tool/main.go:32 function testedOnly"]; !ok || !tested {
		t.Fatalf("the facts name the Go function only tests reach: %v", unreached)
	}
	sizes := map[string]Size{}
	for _, row := range found.Sizes {
		sizes[row.Script] = row
	}
	if sizes["cmd/tool/main.go"].TestLines != 7 || sizes["tool/report.go"].Lines == 0 {
		t.Fatalf("the Go files' sizes %+v", sizes)
	}
	write(t, root, map[string]string{"cmd/tool/broken.go": "package main\nfunc ("})
	if _, errs, code := check(root); code != 2 || !strings.Contains(errs, "cmd/tool/broken.go") {
		t.Fatalf("a Go file that does not parse stops the check: %d %q", code, errs)
	}
}

func TestTheVerbAnswersEachCommandAndRefusesAnother(t *testing.T) {
	root, _ := checkout(t)
	var out, errs strings.Builder
	if code := run(context.Background(), "check", &options{repo: root}, &out, &errs); code != 1 {
		t.Fatalf("check: %d", code)
	}
	out.Reset()
	errs.Reset()
	if code := run(context.Background(), "gone", &options{repo: root}, &out, &errs); code != 2 || !strings.Contains(errs.String(), "facts, check, coverage") {
		t.Fatalf("another command: %d %q", code, errs.String())
	}
	errs.Reset()
	if code := run(context.Background(), "facts", &options{repo: root, asJSON: true, draft: true}, &out, &errs); code != 2 {
		t.Fatalf("--json with --draft: %d", code)
	}
}

func TestFactsOfSEsOwnCodeHoldNoDuplicateAndNoDeadCode(t *testing.T) {
	root := t.TempDir()
	t.Cleanup(git.Use(&history{root: root}))
	for _, part := range []string{"scripts", "tests", "components", "templates", "docs", "src", "README.md", "AGENTS.md", "se.toml"} {
		copyTree(t, filepath.Join(se, part), filepath.Join(root, part))
	}
	c, err := ReadCheckout(context.Background(), root, false, Python{})
	if err != nil {
		t.Fatal(err)
	}
	found, err := CodeFindings(c)
	if err != nil {
		t.Fatal(err)
	}
	if len(found["duplicate_blocks"])+len(found["dead_code"]) > 0 {
		t.Fatalf("SE's own code holds the code check's classes at none:\n%s\n%s", strings.Join(found["duplicate_blocks"], "\n"),
			strings.Join(found["dead_code"], "\n"))
	}
}

// copyTree copies a file or a folder, Python's caches and SE's own folders left out.
func copyTree(t *testing.T, from, to string) {
	t.Helper()
	err := filepath.WalkDir(from, func(at string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && (entry.Name() == "__pycache__" || entry.Name() == ".se") {
			return filepath.SkipDir
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		relative, _ := filepath.Rel(from, at)
		data, err := os.ReadFile(at)
		if err != nil {
			return err
		}
		target := filepath.Join(to, relative)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}
