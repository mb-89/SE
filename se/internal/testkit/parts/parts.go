// Package parts shares out the tests over the machines of .github/workflows/check.yml, balanced by the times of the last run, and says at the
// end whether each planned test has a result. A test that no machine ran is no green test.
package parts

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"se/internal/testkit/real/named"
)

// The kinds of the parts. Plain is every test with no real program, on Linux, without those that Real runs whole. Real is
// each test that asks for the real modules, on Linux. Windows is every test of the packages of Real, since no other job runs there.
const (
	Plain   = "plain"
	Real    = "real"
	Windows = "windows"
)

// Kind is how many machines a kind of parts has, and how many packages one of them runs at once. The tests with real programs share the
// hub, the ports and the temporary folder of a machine, so these run one package after the other.
type Kind struct {
	Name     string
	System   string // as Go names it
	Machines int
	AtOnce   int
}

// kinds gives the kinds of parts of the workflow. GitHub gives this account about 20 machines at a time, for all branches: a part that waits for
// one costs more than it saves. So no kind has more machines than it needs to end with the slowest one, which is Windows.
func kinds() []Kind {
	return []Kind{{Plain, "linux", 2, 4}, {Real, "linux", 5, 1}, {Windows, "windows", 7, 1}}
}

// alsoOnWindows gives the packages that ask for no real module and run on Windows too: their sockets, locks and paths are the system's own.
func alsoOnWindows() []string { return []string{"internal/io/localdoor", "internal/agent/bridgehead"} }

// walks has the walks through the stories. They ask for the real modules only to take a real agent, and the machines of GitHub have
// none: there they would do in Real what they did in Plain.
const walks = "tests/stories"

// forMoney is in the reason of a test that starts a paid agent (real.PaidSkip). No machine of GitHub has one, so nothing is missing there.
const forMoney = "SE_PAID=1"

const (
	unknown  = 1.0 // the seconds of a test that no run has measured
	overhead = 4.0 // the seconds to build and start the tests of a package
)

// Plan is the parts, and the times that they were balanced by.
type Plan struct {
	Parts []Part             `json:"parts"`
	Times map[string]float64 `json:"times"` // by key
}

// Part is what one machine runs.
type Part struct {
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	AtOnce int    `json:"at_once"`
	Units  []Unit `json:"units"`
}

// Unit is one run of go test: some or all tests of a package.
type Unit struct {
	Dir     string   `json:"dir"` // from the folder of go.mod
	Tests   []string `json:"tests"`
	seconds float64
}

// Result is what a test gave, or a case of it (<test>/<case>) that was skipped: pass, fail or skip, its time, and why it was skipped.
type Result struct {
	Kind    string  `json:"kind"`
	Dir     string  `json:"dir"`
	Test    string  `json:"test"`
	Outcome string  `json:"outcome"`
	Seconds float64 `json:"seconds"`
	Why     string  `json:"why,omitempty"`
}

func key(kind, dir, test string) string { return kind + " " + dir + " " + test }

// Key names a test of a kind.
func (r Result) Key() string { return key(r.Kind, r.Dir, r.Test) }

// Make plans the parts of the tests in files, the Go files of the module by their paths. times are the seconds of the last run, by key.
func Make(files map[string][]byte, times map[string]float64, windows bool) (Plan, error) {
	real, err := named.Of(files)
	if err != nil {
		return Plan{}, err
	}
	p := Plan{Times: times}
	for _, k := range kinds() {
		if k.Name == Windows && !windows {
			continue
		}
		all, err := testsOn(files, k.System)
		if err != nil {
			return Plan{}, err
		}
		tests := map[string][]string{}
		if k.Name == Plain {
			tests = all
		}
		for _, r := range real {
			switch k.Name {
			case Plain:
				tests[r.Dir] = slices.DeleteFunc(tests[r.Dir], func(n string) bool { return slices.Contains(r.Faults, n) })
			case Real: // a test in a file of another system is in the code, and not on this machine
				if r.Dir == walks {
					continue
				}
				tests[r.Dir] = slices.DeleteFunc(all[r.Dir], func(n string) bool { return !slices.Contains(r.Tests, n) })
			case Windows:
				tests[r.Dir] = all[r.Dir]
				for _, d := range alsoOnWindows() {
					tests[d] = all[d]
				}
			}
		}
		p.Parts = append(p.Parts, share(k, tests, times)...)
	}
	return p, nil
}

// share gives the parts of a kind: the longest unit goes first, each to the machine with the least to do.
func share(k Kind, tests map[string][]string, times map[string]float64) []Part {
	seconds := func(dir, test string) float64 {
		if s, ok := times[key(k.Name, dir, test)]; ok {
			return s
		}
		return unknown
	}
	sum := 0.0
	for dir, names := range tests {
		for _, n := range names {
			sum += seconds(dir, n)
		}
	}
	most := sum / float64(k.Machines) / float64(max(k.AtOnce, 2)) // a longer package is split: alone it would set the end
	var units []Unit
	for _, dir := range slices.Sorted(maps.Keys(tests)) {
		if len(tests[dir]) == 0 {
			continue
		}
		all := Unit{Dir: dir}
		for _, n := range tests[dir] {
			all.seconds += seconds(dir, n)
		}
		n := min(int(all.seconds/max(most, 1))+1, len(tests[dir]))
		units = append(units, spread(n, longestFirst(tests[dir], func(t string) float64 { return seconds(dir, t) }), func(t string) float64 { return seconds(dir, t) },
			func(u *Unit, t string) { u.Dir = dir; u.Tests = append(u.Tests, t); u.seconds += seconds(dir, t) })...)
	}
	cost := func(u Unit) float64 { return u.seconds + overhead }
	parts := spread(k.Machines, longestFirst(units, cost), cost, func(p *Part, u Unit) {
		slices.Sort(u.Tests)
		p.Units = append(p.Units, u)
	})
	for i := range parts {
		parts[i].Name, parts[i].Kind, parts[i].AtOnce = fmt.Sprintf("%s %d of %d", k.Name, i+1, k.Machines), k.Name, k.AtOnce
	}
	return parts
}

func longestFirst[T any](of []T, seconds func(T) float64) []T {
	return slices.SortedStableFunc(slices.Values(of), func(a, b T) int { return cmp.Compare(seconds(b), seconds(a)) })
}

// spread puts each thing into the one of n places that has the least so far.
func spread[P, T any](n int, things []T, seconds func(T) float64, put func(*P, T)) []P {
	out, load := make([]P, n), make([]float64, n)
	for _, x := range things {
		least := slices.Index(load, slices.Min(load))
		put(&out[least], x)
		load[least] += seconds(x)
	}
	return out
}

// testsOn gives the tests that go builds on the system, by folder.
func testsOn(files map[string][]byte, system string) (map[string][]string, error) {
	on := build.Default
	on.GOOS, on.GOARCH, on.CgoEnabled = system, "amd64", false
	on.JoinPath = path.Join
	on.OpenFile = func(p string) (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(files[p])), nil }
	out := map[string][]string{}
	for _, p := range slices.Sorted(maps.Keys(files)) {
		if !strings.HasSuffix(p, "_test.go") {
			continue
		}
		dir := path.Dir(p)
		if ok, err := on.MatchFile(dir, path.Base(p)); err != nil {
			return nil, err
		} else if !ok {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, files[p], parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		for _, d := range f.Decls {
			if d, ok := d.(*ast.FuncDecl); ok && d.Recv == nil && named.Runs(d) {
				out[dir] = append(out[dir], d.Name.Name)
			}
		}
	}
	return out, nil
}

// Args are the arguments of go for the unit.
func (u Unit) Args(limit string) []string {
	return []string{"test", "-json", "-count=1", "-timeout=" + limit, "-run", named.Pattern(u.Tests), "./" + u.Dir}
}

// said is a line that a test logged, with its place in the code.
var said = regexp.MustCompile(`^\s+\S+\.go:\d+: (.*)`)

// Read reads what go test -json said of the unit: the result of each test, and the text that tells why, for the tests that failed or did not
// end and for a package that did not build.
func (u Unit) Read(kind, out string) (results []Result, why string) {
	texts, began := map[string]*strings.Builder{}, []string(nil)
	ended, reason, tests := map[string]bool{}, map[string]string{}, 0
	for line := range strings.Lines(out) {
		var e struct {
			Action, Test, Output string
			Elapsed              float64
		}
		if json.Unmarshal([]byte(line), &e) != nil {
			e.Output = line
		}
		test, _, below := strings.Cut(e.Test, "/")
		if texts[test] == nil {
			texts[test] = &strings.Builder{}
			began = append(began, test)
		}
		texts[test].WriteString(e.Output)
		if m := said.FindStringSubmatch(strings.TrimRight(e.Output, "\r\n")); m != nil {
			reason[e.Test] = m[1]
		}
		if below && e.Action == "skip" {
			results = append(results, Result{Kind: kind, Dir: u.Dir, Test: e.Test, Outcome: e.Action, Seconds: e.Elapsed, Why: reason[e.Test]})
		}
		if below || test == "" || !slices.Contains([]string{"pass", "fail", "skip"}, e.Action) {
			continue
		}
		ended[test] = e.Action != "fail"
		r := Result{Kind: kind, Dir: u.Dir, Test: test, Outcome: e.Action, Seconds: e.Elapsed}
		if e.Action == "skip" {
			r.Why = reason[test]
		}
		tests++
		results = append(results, r)
	}
	if tests < len(u.Tests) || slices.ContainsFunc(results, func(r Result) bool { return r.Outcome == "fail" }) {
		for _, t := range began {
			if !ended[t] {
				why += texts[t].String()
			}
		}
	}
	return results, why
}

// Verdict is the end of the check. Red holds the reasons why the check is red. Beside holds those of Windows: they hold up no merge (flow.yaml).
type Verdict struct {
	Red, Beside []string
	Skipped     []string // each test that did not run where it should, with its reason
	Twice       []string // each test of Plain and of Real that passed in both, and took time: one of the two may be for nothing
	Ran         int
	Times       map[string]float64 // of this run, and of the last one for a kind that did not run now
}

// Judge compares the results of all machines with the plan. passed are the parts that ended with success: one can be red for more than its
// tests, such as a test that wrote into the checkout.
func (p Plan) Judge(results []Result, passed []string) Verdict {
	v := Verdict{Times: maps.Clone(p.Times)}
	if v.Times == nil {
		v.Times = map[string]float64{}
	}
	got := map[string]Result{}
	for _, r := range results {
		if before, twice := got[r.Key()]; !twice || before.Outcome != "fail" {
			got[r.Key()] = r
		}
	}
	planned := map[string]bool{}
	for _, part := range p.Parts {
		bad := func(s string) {
			if part.Kind == Windows {
				v.Beside = append(v.Beside, part.Name+": "+s)
			} else {
				v.Red = append(v.Red, part.Name+": "+s)
			}
		}
		if part.Kind != Windows && !slices.Contains(passed, part.Name) {
			bad("did not end with success; its job says why")
		}
		none := 0
		for _, u := range part.Units {
			for _, t := range u.Tests {
				k := key(part.Kind, u.Dir, t)
				planned[k] = true
				r, ok := got[k]
				switch {
				case !ok:
					if none++; none <= 5 {
						bad(u.Dir + " " + t + " has no result")
					}
					continue
				case r.Outcome == "fail":
					bad(u.Dir + " " + t + " failed")
				case r.Outcome == "skip" && part.Kind != Plain && strings.Contains(r.Why, "SE_REAL=1") && !strings.Contains(r.Why, forMoney):
					bad(u.Dir + " " + t + " ran without the real modules: " + r.Why)
				case r.Outcome == "skip" && part.Kind != Plain:
					v.Skipped = append(v.Skipped, k+": "+r.Why)
				}
				if w := got[key(Plain, u.Dir, t)]; part.Kind == Real && w.Outcome == "pass" && r.Outcome == "pass" && w.Seconds >= 1 {
					v.Twice = append(v.Twice, fmt.Sprintf("%s %s: %.0f s and %.0f s", u.Dir, t, w.Seconds, r.Seconds))
				}
				v.Ran++
				v.Times[k] = r.Seconds
			}
		}
		if none > 5 {
			bad(fmt.Sprintf("%d tests in all have no result", none))
		}
	}
	for _, k := range slices.Sorted(maps.Keys(got)) {
		r := got[k]
		test, _, below := strings.Cut(r.Test, "/")
		if r.Outcome != "skip" || !planned[key(r.Kind, r.Dir, test)] {
			continue
		}
		switch asks := strings.Contains(r.Why, "SE_REAL=1") && !strings.Contains(r.Why, forMoney); {
		case r.Kind == Plain && asks && !planned[key(Real, r.Dir, test)]:
			v.Red = append(v.Red, k+" asks for the real modules, and no part gives them: "+r.Why)
		case r.Kind == Real && below && asks:
			v.Red = append(v.Red, k+" ran without the real modules: "+r.Why)
		case r.Kind == Windows && below && asks:
			v.Beside = append(v.Beside, k+" ran without the real modules: "+r.Why)
		case r.Kind != Plain && below:
			v.Skipped = append(v.Skipped, k+": "+r.Why)
		}
	}
	for _, k := range []string{Plain, Real} { // a plan with nothing in it is no green one
		if !slices.ContainsFunc(p.Parts, func(x Part) bool { return x.Kind == k && len(x.Units) > 0 }) {
			v.Red = append(v.Red, "the plan has no test of the kind "+k)
		}
	}
	return v
}

// most is how long a full battery may take (Q11). With the machines of kinds it takes about nine minutes.
const most = 15 * time.Minute

// Job is a job of a run, as GitHub gives it. Ended is zero while it runs.
type Job struct {
	Name    string    `json:"name"`
	Asked   time.Time `json:"created_at"`
	Started time.Time `json:"started_at"`
	Ended   time.Time `json:"completed_at"`
}

// Slow says that the jobs together took longer than a battery may, and which one ended last; "" when they did not. The time that this one
// waited for a machine is no time of the battery.
func Slow(jobs []Job) string {
	jobs = slices.DeleteFunc(slices.Clone(jobs), func(j Job) bool { return j.Ended.IsZero() })
	if len(jobs) == 0 {
		return ""
	}
	first := slices.MinFunc(jobs, func(a, b Job) int { return a.Asked.Compare(b.Asked) })
	last := slices.MaxFunc(jobs, func(a, b Job) int { return a.Ended.Compare(b.Ended) })
	took := last.Ended.Sub(first.Asked) - last.Started.Sub(last.Asked)
	if took <= most {
		return ""
	}
	return fmt.Sprintf("the battery took %.0f minutes, and %.0f is the most; %s ended last, after %.0f minutes of work",
		took.Minutes(), most.Minutes(), last.Name, last.Ended.Sub(last.Started).Minutes())
}
