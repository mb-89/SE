// se:template se/go-package 1.0.0

package overhaul

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// The coverage measurement (`se overhaul coverage`): where it is kept, the code it measures, and
// the share of the tests whose call runs a line that makes the line the harness's (a fixture's, a
// hook's), not any test's own. A test is a test function, its parametrized cases together.
const (
	CoverageDir  = ".se/overhaul/coverage"
	CoverageData = ".coverage"
	CoverageJSON = "coverage.json"
	JUnit        = "junit.xml"
	Source       = "scripts"
	Harness      = 0.5
	// Distinct is the mark a test keeps where it repeats another's lines yet asserts another answer.
	Distinct = "distinct"
	// Broad: a line this many tests run or more is run by an over-broad battery (broadLines).
	Broad = 200
)

// NotMeasured is what a report says where no measurement is kept.
var NotMeasured = "not measured: run `se overhaul coverage`, which keeps its run in " + CoverageDir

// Levels are the two levels of a rule's class; RepeatLevels the classes of the rule on tests that
// add no line of their own and CheckLevels those of the code check, each with its built-in level,
// which `[overhaul]` in se.toml sets.
var (
	Levels       = []string{"error", "warn"}
	RepeatLevels = map[string]string{"repeated_tests": "error", "subset_tests": "warn"}
	CheckLevels  = map[string]string{"duplicate_blocks": "error", "dead_code": "error"}
)

// levels is each class's level, `[overhaul]` of se.toml over defaults, each checked.
func levels(root string, table map[string]any, defaults map[string]string) (map[string]string, error) {
	given, _ := table["overhaul"].(map[string]any)
	found := map[string]string{}
	for _, key := range sortedKeys(defaults) {
		value, ok := given[key]
		if !ok {
			found[key] = defaults[key]
			continue
		}
		text, _ := value.(string)
		if text != "error" && text != "warn" {
			return nil, fmt.Errorf("overhaul.%s in %s must be one of %s; fix it or remove it for the built-in %s",
				key, filepath.Join(root, settingsFile), strings.Join(Levels, ", "), defaults[key])
		}
		found[key] = text
	}
	return found, nil
}

// line is one line of the measured code.
type line struct {
	file   string
	number int
}

// Measurement is one coverage run: each test's lines in its call, its seconds (setup, call and
// teardown), the tests that started a process, whose child's lines coverage does not see, and those
// whose every case was skipped, which ran none of their own.
type Measurement struct {
	Lines    map[string]map[line]bool
	Seconds  map[string]float64
	Spawning map[string]bool
	Skipped  map[string]bool
}

// testOf is the test function a pytest node id or coverage context names, its parametrized case
// and its phase dropped: `tests/test_x.py::test_y[a]|run` is `tests/test_x.py::test_y`.
func testOf(node string) string {
	node, _, _ = strings.Cut(node, "|")
	node, _, _ = strings.Cut(node, "[")
	return node
}

// callLines is each test's lines in its call phase (`<node id>|run`), from the JSON report of a
// coverage data file written with per-test contexts (`coverage json --show-contexts`).
func callLines(file string) (map[string]map[line]bool, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var report struct {
		Files map[string]struct {
			Contexts map[string][]string `json:"contexts"`
		} `json:"files"`
	}
	if err := json.Unmarshal(data, &report); err != nil {
		return nil, fmt.Errorf("%s is no coverage JSON report with contexts: %v", file, err)
	}
	found := map[string]map[line]bool{}
	for path, measured := range report.Files {
		for number, contexts := range measured.Contexts {
			n, err := strconv.Atoi(number)
			if err != nil {
				continue
			}
			for _, context := range contexts {
				if !strings.HasSuffix(context, "|run") {
					continue
				}
				test := testOf(context)
				if found[test] == nil {
					found[test] = map[line]bool{}
				}
				found[test][line{filepath.ToSlash(path), n}] = true
			}
		}
	}
	return found, nil
}

// junitCases are each test's seconds (setup, call and teardown), the tests that started a process
// (the spawn guard's `spawns` property) and those whose every case was skipped, from a JUnit report
// of the xunit1 family, which names each case's file.
func junitCases(file string) (map[string]float64, map[string]bool, map[string]bool, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, nil, nil, err
	}
	type property struct {
		Name  string `xml:"name,attr"`
		Value string `xml:"value,attr"`
	}
	type testcase struct {
		File       string     `xml:"file,attr"`
		Classname  string     `xml:"classname,attr"`
		Name       string     `xml:"name,attr"`
		Time       string     `xml:"time,attr"`
		Properties []property `xml:"properties>property"`
		Skipped    *struct{}  `xml:"skipped"`
	}
	seconds, spawning, ran := map[string]float64{}, map[string]bool{}, map[string]bool{}
	decoder := xml.NewDecoder(strings.NewReader(string(data)))
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, nil, nil, fmt.Errorf("%s is no JUnit report: %v", file, err)
		}
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "testcase" {
			continue
		}
		var c testcase
		if err := decoder.DecodeElement(&c, &start); err != nil {
			return nil, nil, nil, fmt.Errorf("%s is no JUnit report: %v", file, err)
		}
		path := strings.ReplaceAll(c.File, `\`, "/")
		module := strings.ReplaceAll(strings.TrimSuffix(path, ".py"), "/", ".")
		owner := strings.Trim(strings.TrimPrefix(c.Classname, module), ".")
		var parts []string
		for _, part := range []string{path, strings.ReplaceAll(owner, ".", "::"), c.Name} {
			if part != "" {
				parts = append(parts, part)
			}
		}
		name := testOf(strings.Join(parts, "::"))
		value, _ := strconv.ParseFloat(c.Time, 64)
		seconds[name] += value
		for _, item := range c.Properties {
			if item.Name == "spawns" {
				count, _, _ := strings.Cut(item.Value, ":")
				if count != "" && count != "0" {
					spawning[name] = true
				}
			}
		}
		if c.Skipped == nil {
			ran[name] = true
		}
	}
	skipped := map[string]bool{}
	for name := range seconds {
		if !ran[name] {
			skipped[name] = true
		}
	}
	return seconds, spawning, skipped, nil
}

// ReadMeasurement is the coverage run `se overhaul coverage` kept in folder, or none where none is
// kept.
func ReadMeasurement(folder string) (*Measurement, error) {
	report, junit := filepath.Join(folder, CoverageJSON), filepath.Join(folder, JUnit)
	for _, file := range []string{report, junit} {
		if _, err := os.Stat(file); errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
	}
	lines, err := callLines(report)
	if err != nil {
		return nil, err
	}
	seconds, spawning, skipped, err := junitCases(junit)
	if err != nil {
		return nil, err
	}
	return &Measurement{Lines: lines, Seconds: seconds, Spawning: spawning, Skipped: skipped}, nil
}

// Group is tests whose calls run exactly the same lines: the first kept, the others to prune.
type Group struct {
	Keep    string   `json:"keep"`
	Prune   []string `json:"prune"`
	Seconds float64  `json:"seconds"`
}

// Subset is a test whose lines another single test also runs, with that test.
type Subset struct {
	Test    string  `json:"test"`
	Within  string  `json:"within"`
	Seconds float64 `json:"seconds"`
}

// Repeats are the tests that add no line of their own, with the rule's levels.
type Repeats struct {
	Groups  []Group           `json:"groups"`
	Subsets []Subset          `json:"subsets"`
	Levels  map[string]string `json:"levels,omitempty"`
}

func round3(value float64) float64 { return math.Round(value*1000) / 1000 }

// repeats are the tests that add no line of their own: groups of tests whose calls run exactly the
// same lines, the first kept and the others to prune; and each test whose lines another single
// test also runs, with that test. Lines Harness of the tests run are left out, and so are tests
// that run none else, tests that started a process or were skipped, and tests marked Distinct.
// Each entry carries the seconds pruning it saves; both lists come slowest first.
func repeats(m *Measurement, distinct map[string]bool) Repeats {
	counts := map[line]int{}
	for _, lines := range m.Lines {
		for l := range lines {
			counts[l]++
		}
	}
	shared := map[line]bool{}
	for l, count := range counts {
		if float64(count) >= Harness*float64(len(m.Lines)) {
			shared[l] = true
		}
	}
	own := map[string]map[line]bool{}
	for name, lines := range m.Lines {
		if m.Spawning[name] || m.Skipped[name] || distinct[name] {
			continue
		}
		kept := map[line]bool{}
		for l := range lines {
			if !shared[l] {
				kept[l] = true
			}
		}
		if len(kept) > 0 {
			own[name] = kept
		}
	}
	took := func(names []string) float64 {
		total := 0.0
		for _, name := range names {
			total += m.Seconds[name]
		}
		return round3(total)
	}
	names := sortedKeys(own)
	alike := map[string][]string{}
	var order []string
	for _, name := range names {
		key := lineKey(own[name])
		if _, ok := alike[key]; !ok {
			order = append(order, key)
		}
		alike[key] = append(alike[key], name)
	}
	groups := []Group{}
	for _, key := range order {
		if found := alike[key]; len(found) > 1 {
			groups = append(groups, Group{Keep: found[0], Prune: found[1:], Seconds: took(found[1:])})
		}
	}
	holders := map[line][]string{}
	for _, name := range names {
		for l := range own[name] {
			holders[l] = append(holders[l], name)
		}
	}
	subsets := []Subset{}
	for _, name := range names {
		var rarest line
		first := true
		for _, l := range sortedLines(own[name]) {
			if first || len(holders[l]) < len(holders[rarest]) {
				rarest, first = l, false
			}
		}
		var wider []string
		for _, other := range holders[rarest] {
			if strictSubset(own[name], own[other]) {
				wider = append(wider, other)
			}
		}
		if len(wider) > 0 {
			sort.Strings(wider)
			subsets = append(subsets, Subset{Test: name, Within: wider[0], Seconds: took([]string{name})})
		}
	}
	sort.SliceStable(groups, func(i, j int) bool {
		if groups[i].Seconds != groups[j].Seconds {
			return groups[i].Seconds > groups[j].Seconds
		}
		return groups[i].Keep < groups[j].Keep
	})
	sort.SliceStable(subsets, func(i, j int) bool {
		if subsets[i].Seconds != subsets[j].Seconds {
			return subsets[i].Seconds > subsets[j].Seconds
		}
		return subsets[i].Test < subsets[j].Test
	})
	return Repeats{Groups: groups, Subsets: subsets}
}

func sortedLines(set map[line]bool) []line {
	found := make([]line, 0, len(set))
	for l := range set {
		found = append(found, l)
	}
	sort.Slice(found, func(i, j int) bool {
		if found[i].file != found[j].file {
			return found[i].file < found[j].file
		}
		return found[i].number < found[j].number
	})
	return found
}

func lineKey(set map[line]bool) string {
	var out strings.Builder
	for _, l := range sortedLines(set) {
		fmt.Fprintf(&out, "%s\x00%d\x00", l.file, l.number)
	}
	return out.String()
}

func strictSubset(a, b map[line]bool) bool {
	if len(a) >= len(b) {
		return false
	}
	for l := range a {
		if !b[l] {
			return false
		}
	}
	return true
}

// SubsetFile is the strict-subset tests of one file.
type SubsetFile struct {
	File    string  `json:"file"`
	Tests   int     `json:"tests"`
	Seconds float64 `json:"seconds"`
}

// subsetFiles are the strict-subset tests by file, the slowest file first: where pruning starts.
func subsetFiles(subsets []Subset) []SubsetFile {
	byFile := map[string]*SubsetFile{}
	var order []string
	for _, item := range subsets {
		file, _, _ := strings.Cut(item.Test, "::")
		if byFile[file] == nil {
			byFile[file] = &SubsetFile{File: file}
			order = append(order, file)
		}
		byFile[file].Tests++
		byFile[file].Seconds += item.Seconds
	}
	rows := make([]SubsetFile, 0, len(order))
	for _, file := range order {
		row := *byFile[file]
		row.Seconds = round3(row.Seconds)
		rows = append(rows, row)
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].Seconds != rows[j].Seconds {
			return rows[i].Seconds > rows[j].Seconds
		}
		return rows[i].File < rows[j].File
	})
	return rows
}

// repeatCounts are how many tests each class of the rule holds: those to prune from the groups, the
// subsets.
func repeatCounts(found Repeats) map[string]int {
	pruned := 0
	for _, group := range found.Groups {
		pruned += len(group.Prune)
	}
	return map[string]int{"repeated_tests": pruned, "subset_tests": len(found.Subsets)}
}

// BroadLine is one file's lines Broad tests or more run, with the most tests any of them runs in.
type BroadLine struct {
	File  string `json:"file"`
	Lines int    `json:"lines"`
	Most  int    `json:"most"`
}

// broadLines are the lines broad tests or more run in their calls, by file, the top with the most
// first: where an over-broad battery runs the same code again and again.
func broadLines(lines map[string]map[line]bool, top, broad int) []BroadLine {
	counts := map[line]int{}
	for _, held := range lines {
		for l := range held {
			counts[l]++
		}
	}
	byFile := map[string][]int{}
	for l, count := range counts {
		if count >= broad {
			byFile[l.file] = append(byFile[l.file], count)
		}
	}
	rows := []BroadLine{}
	for file, found := range byFile {
		row := BroadLine{File: file, Lines: len(found)}
		for _, count := range found {
			row.Most = max(row.Most, count)
		}
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Lines != rows[j].Lines {
			return rows[i].Lines > rows[j].Lines
		}
		return rows[i].File < rows[j].File
	})
	if len(rows) > top {
		rows = rows[:top]
	}
	return rows
}

// CoverageCommands are the suite under coverage with per-test contexts and a JUnit report that
// names each case's file and its whole time, then coverage's JSON report of the run with its
// contexts, all into folder; pytest-cov comes for this run only.
func CoverageCommands(folder, source string) [][]string {
	return [][]string{
		{"uv", "run", "--with", "pytest-cov", "pytest", "-q", "--cov=" + source, "--cov-context=test", "--cov-report=",
			"--junitxml=" + filepath.Join(folder, JUnit), "-o", "junit_family=xunit1", "-o", "junit_duration_report=total"},
		{"uv", "run", "--with", "pytest-cov", "coverage", "json", "--show-contexts", "-o", filepath.Join(folder, CoverageJSON)},
	}
}

// Coverage runs the suite of root once under coverage into its CoverageDir and answers the tests
// that add no line of their own, the lines it prints and whether a class at level error holds one.
// It answers an error where the levels do not read or the suite fails.
func Coverage(ctx context.Context, root, source string, run Run) (Repeats, []string, bool, error) {
	table, err := settings(root)
	if err != nil {
		return Repeats{}, nil, false, err
	}
	found, err := levels(root, table, RepeatLevels)
	if err != nil {
		return Repeats{}, nil, false, err
	}
	folder := filepath.Join(root, filepath.FromSlash(CoverageDir))
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return Repeats{}, nil, false, err
	}
	for _, name := range []string{CoverageData, CoverageJSON, JUnit} {
		_ = os.Remove(filepath.Join(folder, name))
	}
	env := []string{"COVERAGE_FILE=" + filepath.Join(folder, CoverageData)}
	for _, argv := range CoverageCommands(folder, source) {
		stdout, stderr, code, err := run(ctx, root, env, argv)
		if err != nil {
			return Repeats{}, nil, false, fmt.Errorf("%s does not start: %v", argv[0], err)
		}
		if code != 0 {
			return Repeats{}, nil, false, fmt.Errorf("the suite under coverage exited %d (%s); make it pass, then measure again%s",
				code, strings.Join(argv[4:6], " "), why(stdout, stderr))
		}
	}
	measured, err := ReadMeasurement(folder)
	if err != nil {
		return Repeats{}, nil, false, err
	}
	if measured == nil {
		return Repeats{}, nil, false, fmt.Errorf("the suite under coverage kept no measurement in %s; make it pass, then measure again", folder)
	}
	checkout, err := ReadCheckout(ctx, root, false, Python{})
	if err != nil {
		return Repeats{}, nil, false, err
	}
	result := repeats(measured, markedDistinct(parseAll(checkout.Tests)))
	result.Levels = found
	var said []string
	failed := false
	for _, key := range []string{"repeated_tests", "subset_tests"} {
		if count := repeatCounts(result)[key]; count > 0 {
			failed = failed || found[key] == "error"
			said = append(said, fmt.Sprintf("%s: %s: %d tests add no line of their own; prune each, or mark one that asserts another answer @pytest.mark.%s(\"<the answer>\")",
				found[key], key, count, Distinct))
		}
	}
	return result, said, failed, nil
}

// why is what a failed run said, as a clause: each test pytest names FAILED or ERROR and its last
// line, else the last line of its error output.
func why(stdout, stderr string) string {
	var said []string
	last := ""
	for _, line := range strings.Split(stdout, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "FAILED ") || strings.HasPrefix(line, "ERROR ") {
			said = append(said, line)
		}
		if line != "" {
			last = line
		}
	}
	if last == "" {
		lines := strings.Split(strings.TrimSpace(stderr), "\n")
		last = strings.TrimSpace(lines[len(lines)-1])
	}
	if last != "" {
		said = append(said, last)
	}
	if len(said) == 0 {
		return ""
	}
	return ": " + strings.Join(said, "; ")
}
