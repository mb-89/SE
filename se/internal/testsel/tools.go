package testsel

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"se/internal/checks/worktree"
	sio "se/internal/io"
	"se/internal/testsel/words"
)

// pyTests is the Python adapter (C19 standard: pytest-testmon 2.x). testmon keeps its own selection key: it runs the
// tests whose code changed since its last run. Every test runs with plain pytest. The ids are pytest's node ids.
func pyTests(x sio.IO, s selection) (Outcome, error) {
	args := []string{"-q", "-rA"}
	if !s.all {
		args = append([]string{"--testmon"}, args...)
	}
	if _, err := x.Files.List(sio.ScriptsDir); err == nil { // a one-off script may have the name of a test
		args = append(args, "--ignore="+sio.ScriptsDir)
	}
	names, ok := askedFor(s.ask, "python")
	if !ok || len(s.flags) > 0 && !hasTests(x, s, "python") { // the flags are those of another runner
		return Outcome{}, nil
	}
	r, err := x.Programs.Run("pytest", slices.Concat(args, s.flags, names), "")
	if err := pytestStopped(r, err); err != nil {
		return Outcome{}, err
	}
	out := pytestRan(r.Stdout)
	if s.shows() {
		out.Printed = r.Stdout + r.Stderr
	}
	return out, unnamed("pytest", r.Exit, r.Stdout+"\n"+r.Stderr, out)
}

// pytestStopped gives why pytest ran no test: err, a missing plugin, or a stop of its own; nil for a run.
func pytestStopped(r sio.Result, err error) error {
	switch {
	case err != nil:
		return err
	case r.Exit == 4 && strings.Contains(r.Stderr, "unrecognized arguments: --testmon"):
		return fmt.Errorf("pytest-testmon %w; remedy: se test --all runs every test without it; or pip install pytest-testmon", sio.ErrNotInstalled)
	case r.Exit != 0 && r.Exit != 1 && r.Exit != 5: // 1: tests failed, 5: no test
		said := words.LastLine(r.Stdout + "\n" + r.Stderr)
		if m := pytestError.FindStringSubmatch(r.Stdout + "\n" + r.Stderr); m != nil { // it could not load the tests
			return fmt.Errorf("pytest stopped with exit %d: %s (%s); remedy: install what the tests import, or repair what the error names", r.Exit, m[1], said)
		}
		return fmt.Errorf("pytest stopped with exit %d: %s", r.Exit, said)
	}
	return nil
}

// pytestError is the line of an error in pytest's report: "E   ModuleNotFoundError: No module named 'flask'".
var pytestError = regexp.MustCompile(`(?m)^E\s+(\w*(?:Error|Exception)\b.*?)\s*$`)

// pytestRan reads the short test summary of `pytest -rA`: one line per test ("PASSED tests/test_y.py::test_f",
// "FAILED ... - why", "SKIPPED [1] tests/test_s.py:3: why"), and the deselected and skipped counts of its last line.
func pytestRan(stdout string) Outcome {
	out := Outcome{skipped: map[string]string{}}
	results := map[string]string{"PASSED": "pass", "XFAIL": "pass", "XPASS": "pass", "FAILED": "fail", "ERROR": "fail"}
	for _, l := range strings.Split(stdout, "\n") {
		word, id, ok := strings.Cut(strings.TrimSpace(l), " ")
		if res := results[word]; ok && res != "" && strings.Contains(id, "::") {
			id, why, _ := strings.Cut(id, " - ")
			if res != "fail" {
				why = ""
			}
			t := Result{ID: id, Result: res, out: why}
			if _, name, ok := strings.Cut(id, "["); ok { // the ID of its parameters: "test_case[empty]"
				t.Cases = map[string]string{strings.TrimSuffix(name, "]"): res}
			}
			out.Tests = append(out.Tests, t)
		} else if word == "SKIPPED" {
			place, why, _ := strings.Cut(id, ": ")
			_, place, _ = strings.Cut(place, "] ") // "[1] tests/test_s.py:3"
			out.skipped[place] = why
		}
	}
	out.Total = len(out.Tests)
	summary := regexp.MustCompile(`(\d+) (deselected|skipped)`) // "1 failed, 2 passed, 3 deselected in 0.03s"
	for _, m := range summary.FindAllStringSubmatch(words.LastLine(stdout), -1) {
		n, _ := strconv.Atoi(m[1])
		out.Total += n
	}
	return out
}

// unnamed is the error of a tool that says by its exit code that a test failed, and names none that SE can read.
func unnamed(tool string, exit int, printed string, out Outcome) error {
	if exit == 1 && !slices.ContainsFunc(out.Tests, func(t Result) bool { return t.Result == "fail" }) {
		return fmt.Errorf("%s says that it failed (exit 1) and names no failed test: %s", tool, words.LastLine(printed))
	}
	return nil
}

// jestTests is the JavaScript adapter (C19 standard: Jest `--changedSince`): Jest finds the tests related to the
// files changed since the base commit. The ids are "<test file>::<full name>".
func jestTests(x sio.IO, s selection) (Outcome, error) {
	args := []string{"--ci", "--json", "--passWithNoTests"}
	if !s.all {
		args = append(args, "--changedSince="+s.base)
	}
	names, ok := askedFor(s.ask, "javascript")
	if !ok || len(s.flags) > 0 && !hasTests(x, s, "javascript") { // the flags are those of another runner
		return Outcome{}, nil
	}
	for _, n := range names { // Jest takes test path patterns: a file or a folder, not a test name
		args = append(args, fileOf(n))
	}
	if !s.proves() { // some flags print beside the answer in JSON, so SE reads the exit alone
		args = slices.DeleteFunc(args, func(a string) bool { return a == "--json" })
		r, err := runJest(x, slices.Concat(args, s.flags)...)
		out := Outcome{Printed: r.Stdout + r.Stderr}
		if err == nil {
			out.Total, out.Tests = 1, []Result{{ID: "jest", Result: map[bool]string{true: "pass", false: "fail"}[r.Exit == 0]}}
		}
		return out, err
	}
	r, err := runJest(x, args...)
	if err != nil {
		return Outcome{}, err
	}
	var rep struct {
		NumTotalTests int
		TestResults   []struct {
			Name, Status, Message string
			AssertionResults      []struct {
				FullName, Title, Status string
				FailureMessages         []string
			}
		}
	}
	if err := json.Unmarshal([]byte(r.Stdout), &rep); err != nil {
		return Outcome{}, fmt.Errorf("jest stopped with exit %d: %s", r.Exit, words.LastLine(r.Stderr))
	}
	out := Outcome{Total: rep.NumTotalTests, skipped: map[string]string{}}
	if s.shows() {
		out.Printed = r.Stderr // what Jest prints for a person
	}
	results := map[string]string{"passed": "pass", "failed": "fail"}
	for _, f := range rep.TestResults {
		name := f.Name
		if p, err := x.Files.Rel(f.Name); err == nil {
			name = p
		}
		named := f.Status != "failed" // or the file failed outside its tests: it does not compile, or an import is missing
		for _, a := range f.AssertionResults {
			named = named || a.Status == "failed"
			res := results[a.Status]
			id := name + "::" + a.FullName
			if res == "" { // pending, skipped, todo
				res, out.skipped[id] = "skip", a.Status+" in its file"
			}
			t := Result{ID: id, Result: res, out: strings.Join(a.FailureMessages, "\n")}
			if a.Title != "" {
				t.Cases = map[string]string{a.Title: res}
			}
			out.Tests = append(out.Tests, t)
		}
		if !named {
			out.Total++
			out.Tests = append(out.Tests, Result{ID: name + "::" + buildName, Result: "fail", out: f.Message})
		}
	}
	return out, unnamed("jest", r.Exit, r.Stderr, out)
}

// ownJest is the jest of the project, as npm installs it.
const ownJest = "node_modules/jest/bin/jest.js"

// runJest runs the jest of the project through node: npm puts it on no PATH, and what it puts there on Windows is a batch
// file, which SE does not run. A project with none, or a machine with no node, takes the jest of the PATH.
func runJest(x sio.IO, args ...string) (sio.Result, error) {
	if _, err := x.Files.Read(ownJest); err == nil {
		if r, err := x.Programs.Run("node", append([]string{ownJest}, args...), ""); !errors.Is(err, sio.ErrNotInstalled) {
			return r, err
		}
	}
	return x.Programs.Run("jest", args, "")
}

// hasTests says whether the tree holds a test of the language that the ask names. A tool that does not run where it
// has no test left nothing out. Go always counts: SE knows no other sign of a Go test than go's list.
func hasTests(x sio.IO, s selection, lang string) bool {
	pattern := map[string]*regexp.Regexp{
		"python":     regexp.MustCompile(`(^|/)(test_[^/]*|[^/]*_test)\.py$`),
		"javascript": regexp.MustCompile(`\.(test|spec)\.[jt]sx?$|(^|/)__tests__/.*\.[jt]sx?$`),
	}[lang]
	if pattern == nil {
		return true
	}
	var ask Ask
	for _, n := range s.ask.Names {
		ask.Names = append(ask.Names, fileOf(n))
	}
	files, err := inTree(x, s.changed)
	return err != nil || slices.ContainsFunc(files, func(p string) bool {
		if !pattern.MatchString(p) || !ask.Wants(p) {
			return false
		}
		_, err := x.Files.Read(p) // a file of HEAD can be gone
		return err == nil
	})
}

// askedFor gives the names of the ask that a runner of the language lang takes (CK3.1 S9: the tool's own selection
// is the touched set; the names narrow it): folders, and files and test ids of that language. An ask for all gives
// none; false when the ask names nothing of the language, so its runner does not run.
func askedFor(a Ask, lang string) ([]string, bool) {
	if len(a.Tests) > 0 { // the names of Go tests
		return nil, false
	}
	if a.All || len(a.Names) == 0 {
		return nil, true
	}
	var out []string
	for _, n := range a.Names {
		if l := Language(fileOf(n)); l == lang || l == "" && path.Ext(fileOf(n)) == "" {
			out = append(out, n)
		}
	}
	return out, len(out) > 0
}

// Starts gives why se test cannot run the tests of the language in the project of x now; nil when it can. It asks the tool.
func Starts(x sio.IO, lang string) error {
	tree, err := worktree.Tree(x.VCS)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(tree, func(p string) bool { return Language(p) == lang && testFile(x, p) }) {
		return errors.New("the project has no " + lang + " test that se test sees")
	}
	switch lang {
	case "go":
		mods, err := goModules(x, tree)
		if err != nil {
			return err
		}
		for _, m := range mods {
			r, err := x.Programs.Run("go", inModule(m, goListArgs()), "")
			if err := ended(r, err, "go list"); err != nil {
				return err
			}
		}
	case "python": // with --version twice pytest reads every option, starts no test and tells its plugins
		return pytestStopped(x.Programs.Run("pytest", []string{"--testmon", "--version", "--version"}, ""))
	case "javascript":
		r, err := runJest(x, "--version")
		return ended(r, err, "jest")
	}
	return nil
}

// ended is nil for a run that ended with 0, else its error or the first line it printed as an error of what.
func ended(r sio.Result, err error, what string) error {
	if err != nil || r.Exit == 0 {
		return err
	}
	line, _, _ := strings.Cut(strings.TrimSpace(r.Stderr), "\n")
	return fmt.Errorf("%s: %s", what, line)
}
