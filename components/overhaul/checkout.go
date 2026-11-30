// se:template se/go-package 1.0.0

package overhaul

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/pelletier/go-toml/v2"
	"kern/v4/git"
	"se/components/checks"
)

// Checkout is what the facts read of a checkout: its code and tests by path, its authored text and
// templates, its tracked files with the last change of each, CI's seconds per test file, the
// coverage measurement and the rule's levels; what the checks find (components/checks): the files
// over the long-files bound with their reasons and the doors with their reaches; and what SE's
// Python answers where no Go implementation stands: the recorded overruns of a time budget.
type Checkout struct {
	Root        string
	Scripts     map[string]string
	Tests       map[string]string
	Go          map[string]string
	GoTests     map[string]string
	Authored    map[string]string
	Templates   map[string]string
	Tracked     []string
	Changed     map[string]int64
	Overruns    []string
	FileSeconds map[string]float64
	Coverage    *Measurement
	Levels      map[string]string
	Long        []LongFile
	Bound       int
	Components  map[string]map[string][]string
	Doors       []Door
}

// LongFile is a file over the long-files bound (components/checks, `se long-files`) with its line
// count and the reason se.toml states.
type LongFile struct {
	At     string `json:"at"`
	Lines  int    `json:"lines"`
	Reason string `json:"reason"`
}

// Door is a door the checkout declares, with its level, its contract tests and the reaches outside
// it the doors check finds (components/checks, `se doors --json`).
type Door = checks.DoorRow

// The checkout's paths the facts read.
const (
	settingsFile = "se.toml"
	fileSeconds  = "tests/file-seconds.json"
	templatesDir = "templates/"
)

// LongBound is the line bound of the long files the facts list: the long-files check's.
var LongBound = checks.LongLines

// defaultAuthored is the authored text where se.toml names none: every tracked Markdown file.
var defaultAuthored = []string{"**/*.md"}

// Run runs one program: its folder, the variables laid over the environment (NAME=value) and its
// argv; it answers stdout, stderr and the exit code, err where it did not start.
type Run func(ctx context.Context, dir string, env, argv []string) (stdout, stderr string, code int, err error)

// Python is how this component asks SE's Python for what it holds no implementation of: SE's
// checkout, whose scripts answer, and how a program runs.
type Python struct {
	SE  string
	Run Run
	// Syntax runs the Python syntax reader the doors check asks (components/checks); nil runs it on
	// the machine.
	Syntax checks.Run
}

func (p Python) syntax() checks.Run {
	if p.Syntax == nil {
		return checks.Program
	}
	return p.Syntax
}

func (p Python) argv(script string, args ...string) []string {
	return append([]string{"uv", "run", "--no-project", "python", filepath.Join(p.SE, "scripts", script)}, args...)
}

// ask runs one of SE's scripts and reads its JSON answer into into.
func (p Python) ask(ctx context.Context, dir string, into any, script string, args ...string) error {
	if p.SE == "" {
		return fmt.Errorf("%s answers what overhaul facts reads; name SE's checkout with --se", script)
	}
	stdout, stderr, code, err := p.Run(ctx, dir, nil, p.argv(script, args...))
	if err != nil {
		return fmt.Errorf("%s does not start: %v", script, err)
	}
	if code != 0 {
		return fmt.Errorf("%s %s failed with exit code %d: %s", script, strings.Join(args, " "), code, strings.TrimSpace(stderr+stdout))
	}
	if err := json.Unmarshal([]byte(stdout), into); err != nil {
		return fmt.Errorf("%s %s answered no JSON: %v", script, strings.Join(args, " "), err)
	}
	return nil
}

// globPattern is a tracked-path glob as se.toml writes it: `**/` any directories, `*` within one.
func globPattern(pattern string) *regexp.Regexp {
	var out strings.Builder
	for len(pattern) > 0 {
		switch {
		case strings.HasPrefix(pattern, "**/"):
			out.WriteString("(?:.*/)?")
			pattern = pattern[3:]
		case pattern[0] == '*':
			out.WriteString("[^/]*")
			pattern = pattern[1:]
		default:
			r, size := utf8.DecodeRuneInString(pattern)
			out.WriteString(regexp.QuoteMeta(string(r)))
			pattern = pattern[size:]
		}
	}
	return regexp.MustCompile("^(?:" + out.String() + ")$")
}

// settings is the checkout's se.toml as a table; none where it has none.
func settings(root string) (map[string]any, error) {
	file := filepath.Join(root, settingsFile)
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]any{}, nil
	}
	if err != nil {
		return nil, err
	}
	table := map[string]any{}
	if err := toml.Unmarshal(data, &table); err != nil {
		return nil, fmt.Errorf("cannot read %s: %v", file, err)
	}
	return table, nil
}

func authoredPatterns(table map[string]any) []string {
	project, _ := table["project"].(map[string]any)
	list, ok := project["authored_content"].([]any)
	if !ok {
		return defaultAuthored
	}
	var found []string
	for _, item := range list {
		if text, ok := item.(string); ok {
			found = append(found, text)
		}
	}
	return found
}

// gitRun runs git in root through kern's door.
func gitRun(ctx context.Context, root string, args ...string) (string, error) {
	return git.Run(ctx, root, args...)
}

// trackedFiles are the checkout's tracked files that exist; a copy of a tree without git (a commit
// check's copy of the index, commit_checks.py) holds only those, so there they are every file under
// root.
func trackedFiles(ctx context.Context, root string) ([]string, error) {
	var found []string
	if _, err := os.Stat(filepath.Join(root, ".git")); err == nil {
		out, err := gitRun(ctx, root, "ls-files", "-z")
		if err != nil {
			return nil, err
		}
		for _, file := range strings.Split(out, "\x00") {
			if file == "" {
				continue
			}
			if info, err := os.Stat(filepath.Join(root, filepath.FromSlash(file))); err == nil && info.Mode().IsRegular() {
				found = append(found, file)
			}
		}
		return found, nil
	}
	err := filepath.WalkDir(root, func(at string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Type().IsRegular() {
			relative, _ := filepath.Rel(root, at)
			found = append(found, filepath.ToSlash(relative))
		}
		return nil
	})
	sort.Strings(found)
	return found, err
}

// lastChanges is each path's newest change on HEAD as a Unix time, from one walk of the history.
func lastChanges(ctx context.Context, root string) (map[string]int64, error) {
	out, err := gitRun(ctx, root, "log", "--format=%x00%ct", "--name-only", "HEAD")
	if err != nil {
		return nil, err
	}
	changed := map[string]int64{}
	var when int64
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "\x00") {
			when, _ = strconv.ParseInt(strings.TrimSpace(line[1:]), 10, 64)
		} else if line != "" {
			if _, ok := changed[line]; !ok {
				changed[line] = when
			}
		}
	}
	return changed, nil
}

// readText reads a tracked file as UTF-8, an invalid byte replaced.
func readText(root, file string) string {
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
	if err != nil {
		return ""
	}
	return strings.ToValidUTF8(string(data), "�")
}

// ReadCheckout reads the checkout as the facts read it; without history, as the code check does,
// no git history, no coverage measurement, no levels of the coverage rule, and nothing SE's Python
// answers.
func ReadCheckout(ctx context.Context, root string, history bool, python Python) (*Checkout, error) {
	table, err := settings(root)
	if err != nil {
		return nil, err
	}
	tracked, err := trackedFiles(ctx, root)
	if err != nil {
		return nil, err
	}
	var patterns []*regexp.Regexp
	for _, pattern := range authoredPatterns(table) {
		patterns = append(patterns, globPattern(pattern))
	}
	c := &Checkout{Root: root, Scripts: map[string]string{}, Tests: map[string]string{}, Go: map[string]string{},
		GoTests: map[string]string{}, Authored: map[string]string{}, Templates: map[string]string{},
		Tracked: tracked, Changed: map[string]int64{}, FileSeconds: map[string]float64{},
		Components: map[string]map[string][]string{}}
	for _, file := range tracked {
		read := func() string { return readText(root, file) }
		switch {
		case isScript(file):
			c.Scripts[file] = read()
		case strings.HasPrefix(file, "tests/") && strings.HasSuffix(file, ".py"):
			c.Tests[file] = read()
		case isGo(file) && isGoTest(file):
			c.GoTests[file] = read()
		case isGo(file):
			c.Go[file] = read()
		}
		for _, pattern := range patterns {
			if pattern.MatchString(file) {
				c.Authored[file] = read()
				break
			}
		}
		if strings.HasPrefix(file, templatesDir) {
			c.Templates[file] = read()
		}
		if file == fileSeconds {
			var seconds map[string]any
			if json.Unmarshal([]byte(read()), &seconds) == nil {
				for test, value := range seconds {
					if number, ok := value.(float64); ok {
						c.FileSeconds[test] = number
					}
				}
			}
		}
	}
	if !history {
		c.Levels = map[string]string{}
		for key, level := range RepeatLevels {
			c.Levels[key] = level
		}
		return c, nil
	}
	if c.Changed, err = lastChanges(ctx, root); err != nil {
		return nil, err
	}
	if c.Levels, err = levels(root, table, RepeatLevels); err != nil {
		return nil, err
	}
	if c.Coverage, err = ReadMeasurement(filepath.Join(root, filepath.FromSlash(CoverageDir))); err != nil {
		return nil, err
	}
	if c.Components, err = componentsOf(root); err != nil {
		return nil, err
	}
	long, err := (&checks.Hygiene{Root: root}).LongFileFacts(LongBound)
	if err != nil {
		return nil, err
	}
	c.Bound = LongBound
	for _, file := range sortedKeys(long) {
		c.Long = append(c.Long, LongFile{file, long[file].Lines, long[file].Reason})
	}
	if folder := filepath.Join(root, "scripts", "doors"); (&checks.Hygiene{Root: root}).DoorsSkip() == "" {
		if c.Doors, err = checks.DoorRows(ctx, python.syntax(), python.SE, root, folder); err != nil {
			return nil, fmt.Errorf("doors: %v", err)
		}
	}
	if err := python.ask(ctx, root, &c.Overruns, "work_tickets.py", "metrics", "--overruns"); err != nil {
		return nil, err
	}
	return c, nil
}

// componentsOf is each script's commands by the component they attach as, read from the
// declarations `work_tickets.py docs` writes (`components/<name>/component.toml`), whose command
// keys are `<script>.py <words>`.
func componentsOf(root string) (map[string]map[string][]string, error) {
	found := map[string]map[string][]string{}
	declarations, _ := filepath.Glob(filepath.Join(root, "components", "*", "component.toml"))
	sort.Strings(declarations)
	for _, declaration := range declarations {
		data, err := os.ReadFile(declaration)
		if err != nil {
			return nil, fmt.Errorf("%s: %v", declaration, err)
		}
		var table struct {
			Name     string         `toml:"name"`
			Commands map[string]any `toml:"commands"`
		}
		if err := toml.Unmarshal(data, &table); err != nil {
			return nil, fmt.Errorf("%s: %v", declaration, err)
		}
		name := table.Name
		if name == "" {
			name = filepath.Base(filepath.Dir(declaration))
		}
		for _, key := range orderedKeys(data, table.Commands) {
			script, words, _ := strings.Cut(key, " ")
			file := "scripts/" + script
			if found[file] == nil {
				found[file] = map[string][]string{}
			}
			found[file][name] = append(found[file][name], words)
		}
	}
	return found, nil
}

// orderedKeys are a TOML table's command keys in the order the file writes them.
func orderedKeys(data []byte, commands map[string]any) []string {
	type at struct {
		key   string
		index int
	}
	var keys []at
	text := string(data)
	for key := range commands {
		index := strings.Index(text, "[commands."+strconv.Quote(key)+"]")
		if index < 0 {
			index = len(text)
		}
		keys = append(keys, at{key, index})
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].index != keys[j].index {
			return keys[i].index < keys[j].index
		}
		return keys[i].key < keys[j].key
	})
	found := make([]string, len(keys))
	for i, key := range keys {
		found[i] = key.key
	}
	return found
}
