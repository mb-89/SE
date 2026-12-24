// Package events reads what `go test -json` prints: one event a line.
package events

import (
	"cmp"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
)

// Report is what `go test -json` says of the tests, by the key of each. The key of a package is its import path, that of a test
// "<import path>.<Test>". Skipped has the cases too, "<import path>.<Test>/<case>".
type Report struct {
	Result  map[string]string            // pass, fail or skip
	Skipped map[string]string            // the reason of each skipped test and case
	Stopped map[string]string            // each package that go stopped at its time limit -> the limit
	Cases   map[string]map[string]string // of a test: the name of each case of it that ended -> its result
	Over    map[string][]string          // the budgets of cost that a test is over
	Took    map[string]float64           // the seconds of a test
	Failed  map[string]bool              // the packages with a failed test that the answer names
	Printed strings.Builder              // all that the tests printed, in its order, when Shows wants it
	Shows   bool
	budget  string              // what begins the line of a test that ran over its budget of cost
	output  map[string][]string // what a test printed with its cases
	running map[string]string   // each test that ran when go stopped its package -> how long
	stderr  string
}

// New gives a report of no run.
func New(shows bool, budget string) *Report {
	return &Report{Result: map[string]string{}, Skipped: map[string]string{}, Stopped: map[string]string{}, Cases: map[string]map[string]string{},
		Over: map[string][]string{}, Took: map[string]float64{}, Failed: map[string]bool{}, Shows: shows, budget: budget, output: map[string][]string{}, running: map[string]string{}}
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
		top, _, _ := strings.Cut(e.Test, "/")
		id, key := e.Package+"."+e.Test, strings.TrimSuffix(e.Package+"."+top, ".")
		switch e.Action {
		case "build-output":
			builds[e.ImportPath] = append(builds[e.ImportPath], e.Output)
		case "output":
			g.output[key] = append(g.output[key], e.Output)
			if m := timeLimit.FindStringSubmatch(e.Output); m != nil {
				g.Stopped[e.Package] = m[1]
			} else if m := runningTest.FindStringSubmatch(e.Output); m != nil && g.Stopped[e.Package] != "" {
				g.running[e.Package+"."+m[1]] = m[2]
			}
			if _, said, ok := strings.Cut(e.Output, g.budget); ok {
				_, label, _ := strings.Cut(e.Test, "/")
				g.Over[key] = append(g.Over[key], strings.TrimPrefix(label+": ", ": ")+strings.TrimSpace(said))
			}
			if top != e.Test {
				g.output[id] = append(g.output[id], e.Output)
			}
		case "pass", "fail", "skip":
			if e.Action == "skip" && e.Test != "" {
				g.Skipped[id] = skipReason(g.output[id])
			}
			if top != e.Test {
				if g.Cases[key] == nil {
					g.Cases[key] = map[string]string{}
				}
				name := e.Test[len(top)+1:]
				g.Cases[key][name] = Worse(g.Cases[key][name], e.Action)
				continue
			}
			g.Took[key] = e.Elapsed
			if g.Result[key] != "fail" {
				g.Result[key] = e.Action
			}
			if e.Action == "fail" && e.Test == "" {
				g.output[key] = append(g.output[key], builds[e.FailedBuild]...)
			}
		}
	}
}

// timeLimit is the line of a test binary that reached its time limit, or of go when it had to end the binary.
var timeLimit = regexp.MustCompile(`^(?:panic: test timed out after |\*\*\* Test killed .*: ran too long \()([\d.hms]+)`)

// runningTest is a line under it: a test that ran, with its time. A case has a slash.
var runningTest = regexp.MustCompile(`^\t\t([^\s/]+) \(([\d.hms]+)\)\n?$`)

// OverTime tells that go stopped the package ip, in the folder dir, and which of its tests, given by their names, had not finished.
func (g *Report) OverTime(ip, dir string, tests []string) string {
	var ids, running []string
	for _, name := range tests {
		if res, _ := g.Of(ip, name); res != "stopped" {
			continue
		}
		ids = append(ids, name)
		if d := g.running[ip+"."+name]; d != "" {
			running = append(running, name+" for "+d)
		}
	}
	s := fmt.Sprintf("the package %s was stopped after %s; ", dir, strings.TrimSuffix(g.Stopped[ip], "0s"))
	if len(ids) == 0 {
		return s + "each test had finished"
	}
	tell := "tests"
	if len(ids) == 1 {
		tell = "test"
	}
	s += fmt.Sprintf("%d %s had not finished: %s", len(ids), tell, cli.Brief(ids))
	if len(running) > 0 {
		s += "; then ran " + cli.Brief(running)
	}
	return s
}

// Of gives the result of the test name of the package pkg and, for a fail, what it printed. A failed package fails its test when the test has
// no result (it did not build, or stopped), and when no test of it failed (a TestMain). At the time limit of the package,
// a test with no result is "stopped": it has no fault that anybody knows, and the others keep their result. A test with
// no result in a package that passed did not run: a skip.
func (g *Report) Of(ip, name string) (result, out string) {
	key := ip + "." + name
	result, text := g.Result[key], g.output[key]
	pkg := cmp.Or(g.Result[ip], result, "fail")
	switch {
	case pkg == "fail" && result == "" && g.Stopped[ip] != "":
		return "stopped", strings.Join(text, "")
	case pkg == "fail" && g.Stopped[ip] != "":
	case pkg == "fail" && (result == "" || result == "pass" && !g.Failed[ip]):
		result, text = "fail", slices.Concat(text, g.output[ip])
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

// Worse gives the result of a case that two runs gave a result: a fail wins, and a skip says nothing beside a pass.
func Worse(a, b string) string {
	for _, r := range []string{"fail", "pass"} {
		if a == r || b == r {
			return r
		}
	}
	return cmp.Or(a, b)
}
