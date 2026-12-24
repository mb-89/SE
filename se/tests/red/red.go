// Package red is the red run (AT1.3): it sorts every test case into green, red or pending, runs the red generated
// cases in red mode, and reports each case with its reason. A case is green when a package has turned it green: a
// generated case whose run is written, or a contract case that a Go test claims. A case whose caller does not
// exist yet, while the part it needs is built, is pending and never fails the run (the finding 5 of WQ1.2).
//
// The worlds that run a case live in the test files of package tests, which no package can import: Run takes the
// run as a function. TestRedRun (se/tests/red_test.go) is the wiring.
package red

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"se/internal/msg/wiring"
	"se/tests/contracts"
	"se/tests/runner"
)

// Cases are the cases the red run sorts: the generated tables of cases/i2 (AT1.2) and the contract cases (AT1.4).
type Cases struct {
	Generated []runner.Case
	Contract  []contracts.Case
}

// Item is one case in the report.
type Item struct {
	ID, Source string
	Cause      string // why the case is red: "not written: ...", "not implemented: ...", "no responder: <name>"
	Reason     string // the red reason of the run (runner.ReasonNotImplemented, runner.ReasonNoResponder)
	Name       string // pending: the name whose caller is missing
}

// Fault is an error of the red run, with its case.
type Fault struct {
	ID, Source, Why string
}

// Result is the red run's verdict on every case.
type Result struct {
	Green    int // cases a package turned green; the normal suite runs them
	Reported int // contract cases in error: the finding of the contract check (AT1.4), not repeated here
	Red      []Item
	Pending  []Item
	Errors   []Fault
}

// Failed says whether the run is wrong: it holds an error. Pending cases never fail it.
func (r Result) Failed() bool { return len(r.Errors) > 0 }

// RunFunc runs one case in a world and gives the states before and after and the answer.
type RunFunc func(runner.Case) (before, after *runner.State, r runner.Result)

// Run sorts the cases. A generated case with a written run is green; one still on the call "pending" runs red,
// and runner.Judge in red mode decides: right red, early pass or wrong red. A contract case has no run of its own:
// its verdict comes from the claims, by the rules of its direction (the Design of AT1.3).
func Run(cs Cases, claims contracts.Claims, run RunFunc) Result {
	var res Result
	for _, c := range cs.Generated {
		var r runner.Run
		if err := json.Unmarshal(c.Run, &r); err != nil {
			res.Errors = append(res.Errors, Fault{c.ID, c.Source, "no class: its run does not read: " + err.Error()})
			continue
		}
		if r.Call != "pending" {
			res.Green++
			continue
		}
		before, after, ans := run(c)
		v := runner.Judge(runner.Mode{Red: true}, c, before, after, ans)
		switch v.Outcome {
		case runner.RightRed:
			res.Red = append(res.Red, Item{ID: c.ID, Source: c.Source, Reason: v.Reason,
				Cause: fmt.Sprintf("not written: the package that turns %s green writes its run", c.ID)})
		case runner.EarlyPass:
			res.Errors = append(res.Errors, Fault{c.ID, c.Source, "early pass: no package turned the case green, and it passes"})
		default:
			res.Errors = append(res.Errors, Fault{c.ID, c.Source, "red for the wrong reason: " + strings.Join(v.Fails, "; ")})
		}
	}
	state := map[string]contracts.State{}
	for _, s := range contracts.Status(cs.Contract, claims) {
		state[s.ID] = s.State
	}
	for _, c := range cs.Contract {
		st, ok := state[c.ID]
		if !ok {
			continue // an always-on check is no case
		}
		switch st {
		case contracts.Pass:
			res.Green++
			continue
		case contracts.Error:
			res.Reported++
			continue
		}
		src := contracts.ContractsSource
		switch c.Dir {
		case wiring.DirAnswer, wiring.DirOut:
			res.Red = append(res.Red, Item{ID: c.ID, Source: src, Reason: runner.ReasonNotImplemented,
				Cause: "not implemented: no Go test claims " + c.ID})
		case wiring.DirCall, wiring.DirIn:
			other := wiring.DirAnswer
			if c.Dir == wiring.DirIn {
				other = wiring.DirOut
			}
			switch {
			case sideGreen(cs.Contract, state, c.Name, other):
				res.Pending = append(res.Pending, Item{ID: c.ID, Source: src, Name: c.Name})
			case c.Dir == wiring.DirCall:
				res.Red = append(res.Red, Item{ID: c.ID, Source: src, Reason: runner.ReasonNoResponder, Cause: "no responder: " + c.Name})
			default:
				res.Red = append(res.Red, Item{ID: c.ID, Source: src, Reason: runner.ReasonNotImplemented,
					Cause: "not implemented: the writer of " + c.Name})
			}
		default:
			res.Errors = append(res.Errors, Fault{c.ID, src, fmt.Sprintf("no class: direction %q", c.Dir)})
		}
	}
	slices.SortFunc(res.Red, func(a, b Item) int { return strings.Compare(a.ID, b.ID) })
	slices.SortFunc(res.Pending, func(a, b Item) int { return strings.Compare(a.ID, b.ID) })
	slices.SortFunc(res.Errors, func(a, b Fault) int { return strings.Compare(a.ID, b.ID) })
	return res
}

// sideGreen says whether the other side of a name is built: it has cases, and every one of them is green.
func sideGreen(cs []contracts.Case, state map[string]contracts.State, name string, dir wiring.Dir) bool {
	n := 0
	for _, c := range cs {
		if c.Name != name || c.Dir != dir {
			continue
		}
		if st, ok := state[c.ID]; ok {
			if st != contracts.Pass {
				return false
			}
			n++
		}
	}
	return n > 0
}

// Report gives the Markdown of the run, bottom line first: the verdict and the counts, the errors, the red
// cases grouped by cause, and the pending cases. Everything is in order of id, so two runs on one tree agree.
func Report(r Result) string {
	var b strings.Builder
	verdict := "right"
	if r.Failed() {
		verdict = "wrong"
	}
	fmt.Fprintf(&b, "Red run: %s. Green %d, red %d, pending %d, errors %d.\n", verdict, r.Green, len(r.Red), len(r.Pending), len(r.Errors))
	if r.Reported > 0 {
		fmt.Fprintf(&b, "\n%d contract cases are in error: the contract check reports them.\n", r.Reported)
	}
	if len(r.Errors) > 0 {
		b.WriteString("\n## Errors\n\n")
		for _, e := range r.Errors {
			fmt.Fprintf(&b, "- `%s` (%s): %s\n", e.ID, e.Source, e.Why)
		}
	}
	if len(r.Red) > 0 {
		b.WriteString("\n## Red\n")
		for _, g := range []string{"not written", "not implemented", "no responder"} {
			var in []Item
			for _, it := range r.Red {
				if strings.HasPrefix(it.Cause, g+":") {
					in = append(in, it)
				}
			}
			if len(in) == 0 {
				continue
			}
			fmt.Fprintf(&b, "\n### %s (%d)\n\n", g, len(in))
			for _, it := range in {
				fmt.Fprintf(&b, "- `%s` (%s): %s; red reason: %s\n", it.ID, it.Source, it.Cause, it.Reason)
			}
		}
	}
	if len(r.Pending) > 0 {
		b.WriteString("\n## Pending\n\nThe part each case needs is built; only its own caller is missing.\n\n")
		for _, it := range r.Pending {
			fmt.Fprintf(&b, "- `%s` (%s): the caller of %s\n", it.ID, it.Source, it.Name)
		}
	}
	return b.String()
}
