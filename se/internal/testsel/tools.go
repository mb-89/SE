package testsel

import (
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"

	sio "se/internal/io"
)

// pyTests is the Python adapter (C19 standard: pytest-testmon 2.x). testmon keeps its own selection key: it runs the
// tests whose code changed since its last run. Every test runs with plain pytest. The ids are pytest's node ids.
func pyTests(x sio.IO, s selection) (ran, error) {
	args := []string{"-q", "-rA"}
	if !s.all {
		args = append([]string{"--testmon"}, args...)
	}
	names, ok := askedFor(s.ask, "python")
	if !ok {
		return ran{}, nil
	}
	r, err := x.Programs.Run("pytest", append(args, names...), "")
	if err != nil {
		return ran{}, err
	}
	if r.Exit != 0 && r.Exit != 1 && r.Exit != 5 { // 1: tests failed, 5: no test
		return ran{}, fmt.Errorf("pytest stopped with exit %d: %s", r.Exit, lastLine(r.Stdout+"\n"+r.Stderr))
	}
	return pytestRan(r.Stdout), nil
}

// pytestRan reads the short test summary of `pytest -rA`: one line per test ("PASSED tests/test_y.py::test_f",
// "FAILED ... - why"), and the deselected and skipped counts of its last line.
func pytestRan(stdout string) ran {
	var out ran
	results := map[string]string{"PASSED": "pass", "XFAIL": "pass", "XPASS": "pass", "FAILED": "fail", "ERROR": "fail"}
	for _, l := range strings.Split(stdout, "\n") {
		word, id, ok := strings.Cut(strings.TrimSpace(l), " ")
		if res := results[word]; ok && res != "" && strings.Contains(id, "::") {
			id, _, _ = strings.Cut(id, " - ")
			out.tests = append(out.tests, Result{ID: id, Result: res})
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

// jestTests is the JavaScript adapter (C19 standard: Jest `--changedSince`): Jest finds the tests related to the
// files changed since the base commit. The ids are "<test file>::<full name>".
func jestTests(x sio.IO, s selection) (ran, error) {
	args := []string{"--ci", "--json", "--passWithNoTests"}
	if !s.all {
		args = append(args, "--changedSince="+s.base)
	}
	names, ok := askedFor(s.ask, "javascript")
	if !ok {
		return ran{}, nil
	}
	for _, n := range names { // Jest takes test path patterns: a file or a folder, not a test name
		n, _, _ = strings.Cut(n, "::")
		args = append(args, n)
	}
	r, err := x.Programs.Run("jest", args, "")
	if err != nil {
		return ran{}, err
	}
	var rep struct {
		NumTotalTests int
		TestResults   []struct {
			Name             string
			AssertionResults []struct{ FullName, Status string }
		}
	}
	if err := json.Unmarshal([]byte(r.Stdout), &rep); err != nil {
		return ran{}, fmt.Errorf("jest stopped with exit %d: %s", r.Exit, lastLine(r.Stderr))
	}
	out := ran{total: rep.NumTotalTests}
	results := map[string]string{"passed": "pass", "failed": "fail"}
	for _, f := range rep.TestResults {
		name := f.Name
		if p, err := x.Files.Rel(f.Name); err == nil {
			name = p
		}
		for _, a := range f.AssertionResults {
			res := results[a.Status]
			if res == "" {
				res = "skip" // pending, skipped, todo
			}
			out.tests = append(out.tests, Result{ID: name + "::" + a.FullName, Result: res})
		}
	}
	return out, nil
}

// lastLine is the last line of s that is not blank.
func lastLine(s string) string {
	ls := strings.Split(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(ls[len(ls)-1])
}

// askedFor gives the names of the ask that a runner of the language lang takes (CK3.1 S9: the tool's own selection
// is the touched set; the names narrow it): folders, and files and test ids of that language. An ask for all gives
// none; false when the ask names nothing of the language, so its runner does not run.
func askedFor(a Ask, lang string) ([]string, bool) {
	if a.All || len(a.Names) == 0 {
		return nil, true
	}
	var out []string
	for _, n := range a.Names {
		file, _, _ := strings.Cut(n, "::")
		if l := language(file); l == lang || l == "" && path.Ext(file) == "" {
			out = append(out, n)
		}
	}
	return out, len(out) > 0
}
