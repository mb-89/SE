// Package goreport reads what `go test -json` says of the tests of a run.
package goreport

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/testsel/words"
)

// Said is what go says of a test, of a case of one or of a package.
type Said struct {
	Result  string            // pass, fail or skip
	Skipped string            // why it skipped itself
	Took    float64           // the seconds of a test
	Over    []string          // the budgets of cost that a test is over
	Cases   map[string]string // the name of each case of a test that ended -> its result
	output  []string          // what it printed, a test with its cases
	running string            // of a test that ran when go stopped its package: how long
	stopped string            // of a package that go stopped at its time limit: the limit
	named   bool              // of a package: a failed test of it is one that the answer names (Named)
}

// Report is what the runs said that it read.
type Report struct {
	Shows   bool            // whether Printed is wanted
	Printed strings.Builder // all that the tests printed, in its order
	by      map[string]*Said
	stderr  string
}

// At gives what go said by the key "<import path>.<Test>", "<import path>.<Test>/<case>" or "<import path>".
func (g *Report) At(key string) *Said {
	if g.by == nil {
		g.by = map[string]*Said{}
	}
	if g.by[key] == nil {
		g.by[key] = &Said{}
	}
	return g.by[key]
}

// Skipped gives the reasons with which the test and its cases skipped themselves, by what stands behind the key of the test: "" or "/<case>".
func (g *Report) Skipped(key string) map[string]string {
	out := map[string]string{}
	for id, s := range g.by {
		if rest, ok := strings.CutPrefix(id, key); ok && s.Skipped != "" && (rest == "" || rest[0] == '/') {
			out[rest] = s.Skipped
		}
	}
	return out
}

// Read adds the answer r of one run, one event a line. A fail stays a fail. A line that is not an event is left out.
func (g *Report) Read(r sio.Result) {
	g.stderr += r.Stderr
	if g.Shows {
		g.Printed.WriteString(r.Stderr)
	}
	builds := map[string][]string{} // what the build of a package printed
	for _, l := range strings.Split(r.Stdout, "\n") {
		var e struct {
			Action, Package, Test, Output, ImportPath, FailedBuild string
			Elapsed                                                float64
		}
		if json.Unmarshal([]byte(l), &e) != nil {
			continue
		}
		if g.Shows {
			g.Printed.WriteString(e.Output)
		}
		top, label, sub := strings.Cut(e.Test, "/")
		s := g.At(strings.TrimSuffix(e.Package+"."+top, "."))
		switch e.Action {
		case "build-output":
			builds[e.ImportPath] = append(builds[e.ImportPath], e.Output)
		case "output":
			s.output = append(s.output, e.Output)
			if m := timeLimit.FindStringSubmatch(e.Output); m != nil {
				g.At(e.Package).stopped = m[1]
			} else if m := runningTest.FindStringSubmatch(e.Output); m != nil && g.At(e.Package).stopped != "" {
				g.At(e.Package + "." + m[1]).running = m[2]
			}
			if _, said, ok := strings.Cut(e.Output, OverBudget); ok {
				s.Over = append(s.Over, strings.TrimPrefix(label+": ", ": ")+strings.TrimSpace(said))
			}
			if sub {
				one := g.At(e.Package + "." + e.Test)
				one.output = append(one.output, e.Output)
			}
		case "pass", "fail", "skip":
			if e.Action == "skip" && e.Test != "" {
				one := g.At(e.Package + "." + e.Test)
				one.Skipped = skipReason(one.output)
			}
			if sub {
				if s.Cases == nil {
					s.Cases = map[string]string{}
				}
				s.Cases[label] = Worse(s.Cases[label], e.Action)
				continue
			}
			s.Took = e.Elapsed
			if s.Result != "fail" {
				s.Result = e.Action
			}
			if e.Action == "fail" && e.Test == "" {
				s.output = append(s.output, builds[e.FailedBuild]...)
			}
		}
	}
}

// Worse gives the result of a case that two runs gave a result: a fail wins, and a skip says nothing beside a pass.
func Worse(a, b string) string {
	for _, r := range []string{"fail", "pass"} {
		if a == r || b == r {
			return r
		}
	}
	return cmp.Or(a, b)
}

// OverBudget begins the line of a test that ran over its budget of cost (cost.Over, which no program can import).
const OverBudget = "cost: over budget: "

// timeLimit is the line of a test binary that reached its time limit, or of go when it had to end the binary.
var timeLimit = regexp.MustCompile(`^(?:panic: test timed out after |\*\*\* Test killed .*: ran too long \()([\d.hms]+)`)

// runningTest is a line under it: a test that ran, with its time. A case has a slash.
var runningTest = regexp.MustCompile(`^\t\t([^\s/]+) \(([\d.hms]+)\)\n?$`)

// Stopped gives the packages that go stopped at their time limit, in order.
func (g *Report) Stopped() []string {
	return slices.DeleteFunc(slices.Sorted(maps.Keys(g.by)), func(key string) bool { return g.by[key].stopped == "" })
}

// OverTime tells that go stopped the package ip, in the folder dir, and which of its tests had not finished.
func (g *Report) OverTime(ip, dir string, tests []string) string {
	var ids, running []string
	for _, name := range tests {
		if res, _ := g.Of(ip, name); res != "stopped" {
			continue
		}
		ids = append(ids, name)
		if d := g.At(ip + "." + name).running; d != "" {
			running = append(running, name+" for "+d)
		}
	}
	s := fmt.Sprintf("the package %s was stopped after %s; ", dir, strings.TrimSuffix(g.At(ip).stopped, "0s"))
	if len(ids) == 0 {
		return s + "each test had finished"
	}
	s += fmt.Sprintf("%d %s had not finished: %s", len(ids), words.Plural(len(ids), "test"), words.Brief(ids))
	if len(running) > 0 {
		s += "; then ran " + words.Brief(running)
	}
	return s
}

// Named notes that the answer names the test of the package ip: only a fail of such a test explains the fail of its package.
func (g *Report) Named(ip, name string) {
	g.At(ip).named = g.At(ip).named || g.At(ip+"."+name).Result == "fail"
}

// Of gives the result of the test of the package ip and, for a fail, what it printed. A failed package fails its test when the test has
// no result (it did not build, or stopped), and when no test of it failed (a TestMain). At the time limit of the package,
// a test with no result is "stopped": it has no fault that anybody knows, and the others keep their result. A test with
// no result in a package that passed did not run: a skip.
func (g *Report) Of(ip, name string) (result, out string) {
	t, p := g.At(ip+"."+name), g.At(ip)
	result, text := t.Result, t.output
	pkg := cmp.Or(p.Result, result, "fail")
	switch {
	case pkg == "fail" && result == "" && p.stopped != "":
		return "stopped", strings.Join(text, "")
	case pkg == "fail" && p.stopped != "":
	case pkg == "fail" && (result == "" || result == "pass" && !p.named):
		result, text = "fail", slices.Concat(text, p.output)
	case result == "":
		result = "skip"
	}
	if result != "fail" {
		return result, ""
	}
	return result, cmp.Or(strings.Join(text, ""), g.stderr)
}

// goPlace is the place that go puts before the text of a test: "real_test.go:14: ".
var goPlace = regexp.MustCompile(`^\S+\.go:\d+: `)

// skipReason gives the text of t.Skip from what the test printed: the last text with a place.
func skipReason(lines []string) string {
	for _, l := range slices.Backward(lines) {
		if l = strings.TrimSpace(l); goPlace.MatchString(l) {
			return goPlace.ReplaceAllString(l, "")
		}
	}
	return "no reason given"
}
