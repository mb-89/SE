package testsel

import (
	"cmp"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
	"time"

	"se/internal/checks"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
)

// This file is what se test tells about its cost: which tests a call would run, before it runs, and the slow ones after it.

// preview is `se test --dry-run`: the tests that the same call without it would run, and it runs none. It knows the Go tests
// alone; the other languages tell their selection only when they run.
func preview(x sio.IO, ask Ask, changed []string) cli.Answer {
	s := selection{ask: ask, all: ask.Every || len(ask.Names) > 0, base: "HEAD", changed: changed, work: true, dry: true}
	if s.fresh = len(ask.Names) == 0; s.fresh {
		s.passed = passed(x.Files)
	}
	if !s.all {
		var err error
		if s.walk, err = walked(x, "HEAD", changed); err != nil {
			return cli.Fail(errid.TestselFailed, "cannot select the tests ("+err.Error()+")", "se test")
		}
	}
	r, err := goTests(x, s)
	if err != nil {
		return cli.Fail(errid.TestselFailed, "cannot select the tests ("+err.Error()+")", "se test")
	}
	ids := make([]string, len(r.tests))
	for i, t := range r.tests {
		ids[i] = t.ID
	}
	if ask.All { // a test with an open finding runs too, changed or not
		open, err := checks.Open(x)
		if err != nil {
			return cli.Fail(errid.TestselFailed, "cannot read the open findings, whose tests run too ("+err.Error()+")", "se test --dry-run again")
		}
		for _, id := range openIDs(open.Findings) {
			if file, _, _ := strings.Cut(id, "::"); language(file) == "go" && !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
	}
	slices.Sort(ids)
	lines := []string{fmt.Sprintf("%d Go %s would run, and none ran", len(ids), plural(len(ids), "test"))}
	if len(ids) <= listed {
		return cli.Result(strings.Join(append(lines, ids...), "\n"))
	}
	count := map[string]int{}
	for _, id := range ids {
		file, _, _ := strings.Cut(id, "::")
		count[path.Dir(file)]++
	}
	folders := slices.SortedFunc(maps.Keys(count), func(a, b string) int { return cmp.Or(count[b]-count[a], strings.Compare(a, b)) })
	for i, f := range folders {
		if i == shownFolders {
			lines = append(lines, fmt.Sprintf("  and %d more folders", len(folders)-i))
			break
		}
		lines = append(lines, fmt.Sprintf("  %4d  %s", count[f], f))
	}
	return cli.Result(strings.Join(lines, "\n"))
}

const (
	shownFolders = 15
	// longRun is the time from which a run names its slow tests, and slowTest the seconds of one that it names.
	longRun  = 10 * time.Second
	slowTest = 1.0
)

// slowLine names the three slowest tests of a long run, with their seconds; none when no test took slowTest.
func slowLine(o Outcome) []string {
	if o.Took < longRun {
		return nil
	}
	ts := slices.DeleteFunc(slices.Clone(o.Tests), func(t Result) bool { return t.took < slowTest })
	slices.SortStableFunc(ts, func(a, b Result) int { return cmp.Compare(b.took, a.took) })
	var out []string
	for _, t := range ts[:min(len(ts), 3)] {
		out = append(out, fmt.Sprintf("%s %.0f s", t.ID, t.took))
	}
	if len(out) == 0 {
		return nil
	}
	return []string{"the slowest: " + strings.Join(out, ", ")}
}
