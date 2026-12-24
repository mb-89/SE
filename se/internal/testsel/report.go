package testsel

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// The bounds of what se test prints of the failed tests; the full output is in the file of keepOutput.
const (
	shownTests = 10
	shownLines = 15
	shownWidth = 300
)

// testLines gives one line per test that ran, "<id>: <result>", and under a failed one the last lines it printed. A
// skipped test is in the line of what did not run, and one that had not finished is in the warning of its package. More than `listed` passed tests are a count only.
func testLines(o Outcome) []string {
	var out []string
	shown, last := 0, ""
	for _, t := range o.Tests {
		if t.Result == "skip" || t.Result == "stopped" || t.Result == "pass" && o.Passed > listed {
			continue
		}
		out = append(out, t.ID+": "+t.Result)
		if t.out == "" || t.out == last || shown == shownTests { // the tests of a package that does not build share a text
			continue
		}
		last = t.out
		shown++
		out = append(out, tail(t.out)...)
	}
	return out
}

// tail gives the lines of a failed test's output that say why: from its panic on, or the last ones.
func tail(text string) []string {
	var ls []string
	from := -1
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimRight(l, " \t\r")
		if l == "" || strings.HasPrefix(l, "=== ") || strings.HasPrefix(strings.TrimSpace(l), "--- PASS: ") {
			continue
		}
		if from < 0 && (strings.HasPrefix(l, "panic: ") || strings.HasPrefix(l, "fatal error: ")) {
			from = len(ls)
		}
		if len(l) > shownWidth {
			l = strings.ToValidUTF8(l[:shownWidth], "") + "..."
		}
		ls = append(ls, "    "+l)
	}
	if from < 0 {
		from = max(len(ls)-shownLines, 0)
	}
	return ls[from:min(from+shownLines, len(ls))]
}

// caseOf gives the id of the test that the id of a case, "<file>_test.go::<Test>/<case>", belongs to. Only a Go test has
// cases: a slash in the name of any other test is part of its name, and the id is that of the test.
func caseOf(id string) (test string, ok bool) {
	file, name, _ := strings.Cut(id, "::")
	if t, _, sub := strings.Cut(name, "/"); sub && strings.HasSuffix(file, "_test.go") {
		return file + "::" + t, true
	}
	return id, false
}

// skipLine names what did not run by its reasons, the most frequent first: "43 tests not run, 5 cases of other tests not
// run: real git: set SE_REAL=1 (45), no claude on PATH (3)"; "" for none. The tests are those that the first line of the
// answer counts, so both give one number. Reasons with the same words before their first colon are one: "todo, such as
// todo: the page (7)".
func skipLine(skipped map[string]string) string {
	if len(skipped) == 0 {
		return ""
	}
	skipped = maps.Clone(skipped)
	maps.DeleteFunc(skipped, func(id, _ string) bool { // a case of a test that is counted itself
		test, sub := caseOf(id)
		return sub && skipped[test] != ""
	})
	kinds := map[string][]string{}
	for _, id := range slices.Sorted(maps.Keys(skipped)) {
		kind, _, _ := strings.Cut(skipped[id], ":")
		kinds[kind] = append(kinds[kind], skipped[id])
	}
	byCount := slices.SortedFunc(maps.Keys(kinds), func(a, b string) int {
		return cmp.Or(len(kinds[b])-len(kinds[a]), strings.Compare(a, b))
	})
	var parts []string
	for _, k := range byCount[:min(len(byCount), 5)] {
		whys := kinds[k]
		if text := whys[0]; len(slices.Compact(slices.Sorted(slices.Values(whys)))) > 1 {
			k += ", such as " + text
		} else {
			k = text
		}
		parts = append(parts, fmt.Sprintf("%s (%d)", k, len(whys)))
	}
	if n := len(byCount) - len(parts); n > 0 {
		parts = append(parts, fmt.Sprintf("%d more reasons", n))
	}
	cases := 0
	for id := range skipped {
		if _, sub := caseOf(id); sub {
			cases++
		}
	}
	var head []string
	if n := len(skipped) - cases; n > 0 {
		head = append(head, fmt.Sprintf("%d %s not run", n, plural(n, "test")))
	}
	if cases > 0 {
		head = append(head, fmt.Sprintf("%d %s of other tests not run", cases, plural(cases, "case")))
	}
	return strings.Join(head, ", ") + ": " + strings.Join(parts, ", ")
}
