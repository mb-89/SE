package testsel

import (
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
// skipped test is in the line of what did not run. More than `listed` passed tests are a count only.
func testLines(o Outcome) []string {
	var out []string
	shown, last := 0, ""
	for _, t := range o.Tests {
		if t.Result == "skip" || t.Result == "pass" && o.Passed > listed {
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
		if l == "" || strings.HasPrefix(l, "=== ") {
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

// skipLine names the tests and cases that skipped themselves, by their reasons, the most frequent first: "43 tests
// not run: real git: set SE_REAL=1 (40), no claude on PATH (3)"; "" for none.
func skipLine(skipped map[string]string) string {
	if len(skipped) == 0 {
		return ""
	}
	count := map[string]int{}
	for _, why := range skipped {
		count[why]++
	}
	whys := slices.SortedFunc(maps.Keys(count), func(a, b string) int {
		if count[a] != count[b] {
			return count[b] - count[a]
		}
		return strings.Compare(a, b)
	})
	var parts []string
	for _, w := range whys[:min(len(whys), 3)] {
		parts = append(parts, fmt.Sprintf("%s (%d)", w, count[w]))
	}
	if n := len(whys) - len(parts); n > 0 {
		parts = append(parts, fmt.Sprintf("%d more reasons", n))
	}
	return fmt.Sprintf("%d %s not run: %s", len(skipped), plural(len(skipped), "test"), strings.Join(parts, ", "))
}
