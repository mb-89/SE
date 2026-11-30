// se:template se/go-package 1.0.0

package overhaul

import (
	"context"
	"fmt"
	"path"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Facts are what an overhaul's pruning judgment starts from: the definitions nothing but tests
// reaches, duplicate and near-duplicate blocks, the lines of code and of tests per file, the
// longest functions, files and parameter lists, the files untouched longest, each script command
// no authored text names, what is slow, the tests that repeat another's lines, every file over the
// bound with its jobs, the doors, the spawn marks and the lines many tests run. They only read
// and judge nothing: the facts are candidates, the overhaul decides.
type Facts struct {
	Unreached      []Unreached  `json:"unreached"`
	Duplicates     []Duplicate  `json:"duplicates"`
	Helpers        [][]string   `json:"helpers"`
	Near           []Near       `json:"near"`
	Sizes          []Size       `json:"sizes"`
	LongFunctions  []Length     `json:"long_functions"`
	LongFiles      []FileLength `json:"long_files"`
	LongParameters []Width      `json:"long_parameters"`
	Untouched      []Touched    `json:"untouched"`
	Unnamed        []string     `json:"unnamed"`
	Slow           []string     `json:"slow"`
	Repeats        *Repeats     `json:"repeats"`
	LongFileJobs   []FileJobs   `json:"long_file_jobs"`
	Doors          []Door       `json:"doors"`
	SpawnMarks     []SpawnMark  `json:"spawn_marks"`
	BroadLines     []BroadLine  `json:"broad_lines"`
}

// FactNames are the JSON fields of Facts, the names a question's facts are.
func FactNames() map[string]bool {
	names := map[string]bool{}
	kind := reflect.TypeOf(Facts{})
	for i := 0; i < kind.NumField(); i++ {
		name, _, _ := strings.Cut(kind.Field(i).Tag.Get("json"), ",")
		names[name] = true
	}
	return names
}

// Size is one file's lines of code and of the tests that test it.
type Size struct {
	Script    string `json:"script"`
	Lines     int    `json:"lines"`
	TestLines int    `json:"test_lines"`
}

// Length is a function's lines.
type Length struct {
	At    string `json:"at"`
	What  string `json:"what"`
	Lines int    `json:"lines"`
}

// FileLength is a file's lines.
type FileLength struct {
	At    string `json:"at"`
	Lines int    `json:"lines"`
}

// Width is a function's parameters.
type Width struct {
	At         string `json:"at"`
	What       string `json:"what"`
	Parameters int    `json:"parameters"`
}

// Touched is a file's last change.
type Touched struct {
	At   string `json:"at"`
	Last string `json:"last"`
}

func itoa(n int) string { return strconv.Itoa(n) }

// codeLines counts a source's meaningful lines.
func codeLines(file, source string) int {
	count := 0
	for _, line := range splitLines(source) {
		if meaningful(line, isGo(file)) != "" {
			count++
		}
	}
	return count
}

// goTested is the file a Go test file tests: in its own folder, the file its name starts like.
func goTested(test string, code map[string]string) string {
	folder := path.Dir(test)
	stem := strings.TrimSuffix(path.Base(test), "_test.go")
	best, longest := "", -1
	for _, file := range sortedKeys(code) {
		if path.Dir(file) != folder {
			continue
		}
		name := strings.TrimSuffix(path.Base(file), ".go")
		common := 0
		for common < len(name) && common < len(stem) && name[common] == stem[common] {
			common++
		}
		if common > longest {
			best, longest = file, common
		}
	}
	return best
}

// sizes are each file's lines of code and of its tests, the longest first; the tests that test no
// file are one row, `(no script)`.
func sizes(c *Checkout, tests map[string]pyTree) []Size {
	stems := map[string]bool{}
	byStem := map[string]string{}
	for file := range c.Scripts {
		stem := strings.TrimSuffix(path.Base(file), ".py")
		stems[stem], byStem[stem] = true, file
	}
	testLines := map[string]int{}
	for file, source := range c.Tests {
		testLines[byStem[testedScript(file, tests[file], source, stems)]] += codeLines(file, source)
	}
	for file, source := range c.GoTests {
		testLines[goTested(file, c.Go)] += codeLines(file, source)
	}
	rows := []Size{}
	for _, files := range []map[string]string{c.Scripts, c.Go} {
		for file, source := range files {
			rows = append(rows, Size{Script: file, Lines: codeLines(file, source), TestLines: testLines[file]})
		}
	}
	if testLines[""] > 0 {
		rows = append(rows, Size{Script: "(no script)", TestLines: testLines[""]})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Lines != rows[j].Lines {
			return rows[i].Lines > rows[j].Lines
		}
		if rows[i].TestLines != rows[j].TestLines {
			return rows[i].TestLines > rows[j].TestLines
		}
		return rows[i].Script < rows[j].Script
	})
	return rows
}

// unnamedCommands are each script command no authored line names: a line that names `<script>.py`
// with the command's words after it, in order. A script without commands is one command, its name.
func unnamedCommands(code *codeModel, authored map[string]string) []string {
	var lines []string
	for _, text := range authored {
		for _, line := range splitLines(text) {
			if strings.Contains(line, ".py") {
				lines = append(lines, line)
			}
		}
	}
	missing := []string{}
	for _, file := range sortedKeys(code.python) {
		script := path.Base(file)
		commands := scriptCommands(code.python[file])
		if len(commands) == 0 {
			commands = []string{""}
		}
		for _, command := range commands {
			if !named(lines, script, strings.Fields(command)) {
				missing = append(missing, strings.TrimSpace(script+" "+command))
			}
		}
	}
	return missing
}

// named says whether a line names the script and then each word, in order, each word whole, the
// script's name not inside a longer word.
func named(lines []string, script string, words []string) bool {
	for _, line := range lines {
		at := 0
		for {
			index := strings.Index(line[at:], script)
			if index < 0 {
				break
			}
			start := at + index
			at = start + 1
			if start > 0 && (isWord(line[start-1]) || line[start-1] == '-') {
				continue
			}
			if wordsAfter(line[start+len(script):], words) {
				return true
			}
		}
	}
	return false
}

func isWord(b byte) bool {
	return b == '_' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= 0x80
}

// wordsAfter says whether text holds each word in order, each a whole word.
func wordsAfter(text string, words []string) bool {
	if len(words) == 0 {
		return true
	}
	word := words[0]
	for at := 0; ; {
		index := strings.Index(text[at:], word)
		if index < 0 {
			return false
		}
		start := at + index
		end := start + len(word)
		at = start + 1
		before := start == 0 || !isWord(text[start-1])
		after := end == len(text) || !isWord(text[end])
		if before && after && wordsAfter(text[end:], words[1:]) {
			return true
		}
	}
}

// formatG writes a number as Python's `{:g}` does.
func formatG(value float64) string {
	return strconv.FormatFloat(value, 'g', 6, 64)
}

// slowFacts are what is slow: the Top newest recorded overruns, then the Top slowest test files.
func slowFacts(c *Checkout) []string {
	found := []string{}
	for i, overrun := range c.Overruns {
		if i == Top {
			break
		}
		found = append(found, overrun)
	}
	files := sortedKeys(c.FileSeconds)
	sort.SliceStable(files, func(i, j int) bool { return c.FileSeconds[files[i]] > c.FileSeconds[files[j]] })
	for i, file := range files {
		if i == Top {
			break
		}
		if seconds := c.FileSeconds[file]; seconds > 0 {
			found = append(found, fmt.Sprintf("%s: %s s on CI (%s)", file, formatG(seconds), fileSeconds))
		}
	}
	return found
}

// Find computes the facts of a checkout.
func Find(c *Checkout) Facts {
	code := model(c.Scripts, c.Go, c.GoTests)
	tests := parseAll(c.Tests)
	type measured struct {
		at, name   string
		lines      int
		parameters int
	}
	var functions []measured
	for _, file := range sortedKeys(code.functions) {
		for _, fn := range code.functions[file] {
			functions = append(functions, measured{fmt.Sprintf("%s:%d", file, fn.line), fn.name, fn.end - fn.line + 1, fn.parameters})
		}
	}
	longest := append([]measured{}, functions...)
	sort.SliceStable(longest, func(i, j int) bool {
		if longest[i].lines != longest[j].lines {
			return longest[i].lines > longest[j].lines
		}
		return longest[i].at < longest[j].at
	})
	widest := append([]measured{}, functions...)
	sort.SliceStable(widest, func(i, j int) bool {
		if widest[i].parameters != widest[j].parameters {
			return widest[i].parameters > widest[j].parameters
		}
		return widest[i].at < widest[j].at
	})
	facts := Facts{
		Unreached: unreached(code, c.Tests, c.Authored, c.Templates), Duplicates: duplicateBlocks(code),
		Near: nearDuplicates(code), Sizes: sizes(c, tests), LongFunctions: []Length{}, LongFiles: []FileLength{},
		LongParameters: []Width{}, Untouched: []Touched{}, Unnamed: unnamedCommands(code, c.Authored),
		Slow: slowFacts(c), LongFileJobs: fileJobs(c, code), Doors: c.Doors, SpawnMarks: spawnMarks(c.Tests),
	}
	facts.Helpers = helpers(facts.Duplicates)
	for i, item := range longest {
		if i == Top {
			break
		}
		facts.LongFunctions = append(facts.LongFunctions, Length{item.at, item.name, item.lines})
	}
	for i, item := range widest {
		if i == Top {
			break
		}
		facts.LongParameters = append(facts.LongParameters, Width{item.at, item.name, item.parameters})
	}
	var files []FileLength
	for _, file := range sortedKeys(code.sources) {
		files = append(files, FileLength{file, len(splitLines(code.sources[file]))})
	}
	sort.SliceStable(files, func(i, j int) bool { return files[i].Lines > files[j].Lines })
	for i, file := range files {
		if i == Top {
			break
		}
		facts.LongFiles = append(facts.LongFiles, file)
	}
	var untouched []string
	for _, file := range c.Tracked {
		if _, ok := c.Changed[file]; ok {
			untouched = append(untouched, file)
		}
	}
	sort.SliceStable(untouched, func(i, j int) bool {
		if c.Changed[untouched[i]] != c.Changed[untouched[j]] {
			return c.Changed[untouched[i]] < c.Changed[untouched[j]]
		}
		return untouched[i] < untouched[j]
	})
	for i, file := range untouched {
		if i == Top {
			break
		}
		facts.Untouched = append(facts.Untouched, Touched{file, time.Unix(c.Changed[file], 0).UTC().Format("2006-01-02")})
	}
	if c.Coverage != nil {
		found := repeats(c.Coverage, markedDistinct(tests))
		found.Levels = c.Levels
		facts.Repeats = &found
		facts.BroadLines = broadLines(c.Coverage.Lines, Top, Broad)
	}
	if facts.Doors == nil {
		facts.Doors = []Door{}
	}
	if facts.Unreached == nil {
		facts.Unreached = []Unreached{}
	}
	if facts.Duplicates == nil {
		facts.Duplicates = []Duplicate{}
	}
	if facts.Near == nil {
		facts.Near = []Near{}
	}
	return facts
}

// Counts are the facts' sizes, which the next overhaul compares.
func (f Facts) Counts() map[string]int {
	lines, tested := 0, 0
	for _, row := range f.Sizes {
		lines += row.Lines
		tested += row.TestLines
	}
	counts := map[string]int{"unreached": len(f.Unreached), "duplicates": len(f.Duplicates), "near": len(f.Near),
		"lines": lines, "test_lines": tested, "unnamed": len(f.Unnamed), "slow": len(f.Slow)}
	if f.Repeats != nil {
		for key, count := range repeatCounts(*f.Repeats) {
			counts[key] = count
		}
	}
	return counts
}

// FindAt reads the checkout at root and computes its facts, checking that every question of the
// overhaul's own names its facts; it answers them with the questions and hygiene's bound of a long
// file.
func FindAt(ctx context.Context, root string, python Python) (Facts, []Question, int, error) {
	questions, err := Questions(python.SE)
	if err != nil {
		return Facts{}, nil, 0, err
	}
	var names []string
	for _, question := range questions {
		names = append(names, question.Name)
	}
	if problems := questionFactProblems(names, FactNames(), QuestionFacts); len(problems) > 0 {
		return Facts{}, nil, 0, fmt.Errorf("%s", strings.Join(problems, "\n"))
	}
	c, err := ReadCheckout(ctx, root, true, python)
	if err != nil {
		return Facts{}, nil, 0, err
	}
	return Find(c), questions, c.Bound, nil
}
