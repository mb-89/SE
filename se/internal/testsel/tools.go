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

	sio "se/internal/io"
)

// named gives the adapter of a tool that finds the touched tests itself, for an ask with names: the tool's own selection
// narrows the folders, and the files and test ids run, changed or not (Ask).
func named(tool adapter) adapter {
	return func(x sio.IO, s selection) (ran, error) {
		files, folders := filesOf(x, s.ask)
		if !s.all || len(folders) == 0 {
			return tool(x, s)
		}
		s.all, s.ask = false, Ask{Names: folders}
		out, err := tool(x, s)
		if len(files) == 0 {
			return out, err
		}
		s.all, s.ask = true, Ask{Names: files}
		more, no := tool(x, s) // the files run also when the tool cannot select in the folders
		err = errors.Join(err, no)
		out.tests = slices.DeleteFunc(out.tests, func(t Result) bool { return more.has(t.ID) })
		more.total = max(more.total, out.total) // both can know the same tests
		out.total = 0
		out.add(more)
		return out, err
	}
}

// filesOf gives the names of the ask that are files of the project or tests in one, and the others, which are folders.
func filesOf(x sio.IO, a Ask) (files, folders []string) {
	for _, n := range a.Names {
		file, _, _ := strings.Cut(n, "::")
		if _, err := x.Files.Read(file); err == nil {
			files = append(files, n)
		} else {
			folders = append(folders, n)
		}
	}
	return files, folders
}

// foldersOnly says whether the ask names folders and no file.
func foldersOnly(x sio.IO, a Ask) bool {
	files, folders := filesOf(x, a)
	return len(files) == 0 && len(folders) > 0
}

// hasNamed says whether the name stands for a test file of a tool that names only the tests that it ran.
func hasNamed(x sio.IO, name string, changed []string) bool {
	return slices.ContainsFunc([]string{"python", "javascript"}, func(l string) bool {
		return foldersOnly(x, Ask{Names: []string{name}}) && hasTests(x, selection{ask: Ask{Names: []string{name}}, changed: changed}, l)
	})
}

// pyTests is the Python adapter (C19 standard: pytest-testmon 2.x). testmon keeps its own selection key: it runs the
// tests whose code changed since its last run. Every test runs with plain pytest. The ids are pytest's node ids.
func pyTests(x sio.IO, s selection) (ran, error) {
	args := []string{"-q", "-rA"}
	if !s.all {
		args = append([]string{"--testmon"}, args...)
	}
	if _, err := x.Files.List(sio.ScriptsDir); err == nil { // a one-off script can have the name of a test
		args = append(args, "--ignore="+sio.ScriptsDir)
	}
	names, ok := askedFor(x, s.ask, "python")
	if !ok {
		return ran{}, nil
	}
	r, err := x.Programs.Run("pytest", append(args, names...), "")
	if err := pytestStopped(r, err); err != nil {
		return ran{}, err
	}
	out := pytestRan(r.Stdout)
	return out, unnamed("pytest", r.Exit, r.Stdout+"\n"+r.Stderr, out)
}

// pytestStopped gives why pytest ran no test: err, a missing plugin, or a stop of its own; nil for a run.
func pytestStopped(r sio.Result, err error) error {
	switch {
	case err != nil:
		return err
	case r.Exit == 4 && strings.Contains(r.Stderr, "unrecognized arguments: --testmon"):
		return fmt.Errorf("pytest-testmon %w; remedy: pip install pytest-testmon; or se test <file> runs the tests of a file without it", sio.ErrNotInstalled)
	case r.Exit != 0 && r.Exit != 1 && r.Exit != 5: // 1: tests failed, 5: no test
		said := lastLine(r.Stdout + "\n" + r.Stderr)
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
func pytestRan(stdout string) ran {
	out := ran{skipped: map[string]string{}}
	results := map[string]string{"PASSED": "pass", "XFAIL": "pass", "XPASS": "pass", "FAILED": "fail", "ERROR": "fail"}
	for _, l := range strings.Split(stdout, "\n") {
		word, id, ok := strings.Cut(strings.TrimSpace(l), " ")
		if res := results[word]; ok && res != "" && strings.Contains(id, "::") {
			id, why, _ := strings.Cut(id, " - ")
			if res != "fail" {
				why = ""
			}
			out.tests = append(out.tests, Result{ID: id, Result: res, out: why})
		} else if word == "SKIPPED" {
			place, why, _ := strings.Cut(id, ": ")
			_, place, _ = strings.Cut(place, "] ") // "[1] tests/test_s.py:3"
			out.skipped[place] = why
		}
	}
	out.total = len(out.tests)
	summary := regexp.MustCompile(`(\d+) (deselected|skipped)`) // "1 failed, 2 passed, 3 deselected in 0.03s"
	for _, m := range summary.FindAllStringSubmatch(lastLine(stdout), -1) {
		n, _ := strconv.Atoi(m[1])
		out.total += n
	}
	return out
}

// unnamed is the error of a tool that says by its exit code that a test failed, and names none that SE can read.
func unnamed(tool string, exit int, printed string, out ran) error {
	if exit == 1 && !slices.ContainsFunc(out.tests, func(t Result) bool { return t.Result == "fail" }) {
		return fmt.Errorf("%s says that it failed (exit 1) and names no failed test: %s", tool, lastLine(printed))
	}
	return nil
}

// jestTests is the JavaScript adapter (C19 standard: Jest `--changedSince`): Jest finds the tests related to the
// files changed since the base commit. The ids are "<test file>::<full name>".
func jestTests(x sio.IO, s selection) (ran, error) {
	args := []string{"--ci", "--json", "--passWithNoTests"}
	names, ok := askedFor(x, s.ask, "javascript")
	if !ok {
		return ran{}, nil
	}
	switch {
	case s.all:
	case len(names) == 0:
		args = append(args, "--changedSince="+s.base)
	default: // Jest leaves out --changedSince when it gets a path too: it lists the files first, and SE takes those of the names
		r, err := runJest(x, "--ci", "--listTests", "--passWithNoTests", "--changedSince="+s.base)
		if err != nil {
			return ran{}, err
		}
		if r.Exit != 0 {
			return ran{}, fmt.Errorf("jest stopped with exit %d: %s", r.Exit, lastLine(r.Stderr))
		}
		ask := Ask{Names: names}
		names = nil
		for _, f := range strings.Split(r.Stdout, "\n") {
			if p, err := x.Files.Rel(strings.TrimSpace(f)); language(p) != "" && err == nil && ask.Wants(p) {
				names = append(names, p)
			}
		}
		if len(names) == 0 {
			return ran{}, nil
		}
	}
	for _, n := range names { // Jest takes test path patterns: a file or a folder, not a test name
		n, _, _ = strings.Cut(n, "::")
		args = append(args, n)
	}
	r, err := runJest(x, args...)
	if err != nil {
		return ran{}, err
	}
	var rep struct {
		NumTotalTests int
		TestResults   []struct {
			Name, Status, Message string
			AssertionResults      []struct {
				FullName, Status string
				FailureMessages  []string
			}
		}
	}
	if err := json.Unmarshal([]byte(r.Stdout), &rep); err != nil {
		return ran{}, fmt.Errorf("jest stopped with exit %d: %s", r.Exit, lastLine(r.Stderr))
	}
	out := ran{total: rep.NumTotalTests, skipped: map[string]string{}}
	results := map[string]string{"passed": "pass", "failed": "fail"}
	for _, f := range rep.TestResults {
		name := f.Name
		if p, err := x.Files.Rel(f.Name); err == nil {
			name = p
		}
		if oneOff(name) { // Jest ran a one-off script: it is no test of the project
			out.total -= len(f.AssertionResults)
			if f.Status == "failed" {
				r.Exit = 0
			}
			continue
		}
		named := f.Status != "failed" // or the file failed outside its tests: it does not compile, or an import is missing
		for _, a := range f.AssertionResults {
			named = named || a.Status == "failed"
			res := results[a.Status]
			id := name + "::" + a.FullName
			if res == "" { // pending, skipped, todo
				res, out.skipped[id] = "skip", a.Status+" in its file"
			}
			out.tests = append(out.tests, Result{ID: id, Result: res, out: strings.Join(a.FailureMessages, "\n")})
		}
		if !named {
			out.total++
			out.tests = append(out.tests, Result{ID: name + "::" + buildName, Result: "fail", out: f.Message})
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
		n, _, _ = strings.Cut(n, "::")
		ask.Names = append(ask.Names, n)
	}
	committed, err := x.VCS.Files("HEAD")
	return err != nil || slices.ContainsFunc(slices.Concat(committed, s.changed), func(p string) bool {
		if !pattern.MatchString(p) || !ask.Wants(p) {
			return false
		}
		_, err := x.Files.Read(p) // a file of HEAD can be gone
		return err == nil
	})
}

// lastLine is the last line of s that is not blank.
func lastLine(s string) string {
	ls := strings.Split(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(ls[len(ls)-1])
}

// isFolder says whether the name is one of a folder: the top one, one that is there, or a name with no suffix.
func isFolder(x sio.IO, n string) bool {
	if n = path.Clean(n); n == "." || path.Ext(n) == "" {
		return true
	}
	if _, err := x.Files.Read(n); err == nil {
		return false
	}
	in, err := x.Files.List(n)
	return err == nil && len(in) > 0
}

// askedFor gives the names of the ask that a runner of the language lang takes (CK3.1 S9: the tool's own selection
// is the touched set; the names narrow it): folders, and files and test ids of that language. An ask for all gives
// none; false when the ask names nothing of the language, so its runner does not run.
func askedFor(x sio.IO, a Ask, lang string) ([]string, bool) {
	if a.All || len(a.Names) == 0 {
		return nil, true
	}
	var out []string
	for _, n := range a.Names {
		file, _, _ := strings.Cut(n, "::")
		if l := language(file); l == lang || l == "" && isFolder(x, file) {
			out = append(out, n)
		}
	}
	return out, len(out) > 0
}
