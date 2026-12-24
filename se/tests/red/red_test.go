package red

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/msg/wiring"
	"se/tests/contracts"
	"se/tests/runner"
)

// gen plants a generated case: pending when call is "pending", else written with the want exit 0.
func gen(id, call string) runner.Case {
	run, _ := json.Marshal(runner.Run{Call: call})
	return runner.Case{ID: id, Source: "stories/x.md", Run: run, Want: map[string]any{"exit": float64(0)}, Status: "ready"}
}

// ct plants a contract case.
func ct(id, name string, dir wiring.Dir) contracts.Case {
	return contracts.Case{ID: id, Instance: "i", Name: name, Dir: dir, Text: "t"}
}

func claim(ids ...string) contracts.Claims {
	c := contracts.Claims{By: map[string][]string{}, Imports: map[string][]string{}}
	for _, id := range ids {
		c.By[id] = []string{"x_test.go:TestX"}
	}
	return c
}

var notImplemented = runner.Result{Exit: 3, Stderr: "se: not implemented"}

// runWith gives a run function that answers every case with r and counts the runs.
func runWith(r runner.Result, ran *[]string) func(runner.Case) (*runner.State, *runner.State, runner.Result) {
	return func(c runner.Case) (*runner.State, *runner.State, runner.Result) {
		*ran = append(*ran, c.ID)
		return runner.NewState(), runner.NewState(), r
	}
}

func find(items []Item, id string) (Item, bool) {
	for _, it := range items {
		if it.ID == id {
			return it, true
		}
	}
	return Item{}, false
}

// F57.b: a pending generated case that answers "not implemented" is red, with that reason.
func TestPendingCaseIsRed(t *testing.T) {
	var ran []string
	res := Run(Cases{Generated: []runner.Case{gen("S1.u1", "pending")}}, claim(), runWith(notImplemented, &ran))
	it, ok := find(res.Red, "S1.u1")
	if !ok || it.Reason != runner.ReasonNotImplemented || !strings.HasPrefix(it.Cause, "not written: the package that turns S1.u1 green") {
		t.Fatalf("red %+v; want S1.u1 red, not implemented, cause not written", res.Red)
	}
	if len(res.Errors) != 0 || res.Failed() {
		t.Errorf("errors %v; want none", res.Errors)
	}
}

// F57.b: a case that no package turned green and that passes is an error.
func TestEarlyPassIsError(t *testing.T) {
	var ran []string
	res := Run(Cases{Generated: []runner.Case{gen("S1.u1", "pending")}}, claim(), runWith(runner.Result{Exit: 0}, &ran))
	if len(res.Errors) != 1 || !strings.Contains(res.Errors[0].Why, "early pass") || !res.Failed() {
		t.Errorf("errors %+v; want one early pass", res.Errors)
	}
}

// F57.b: a case that fails with no red reason is red for the wrong reason.
func TestWrongRedIsError(t *testing.T) {
	var ran []string
	res := Run(Cases{Generated: []runner.Case{gen("S1.u1", "pending")}}, claim(), runWith(runner.Result{Exit: 1, Stderr: "boom"}, &ran))
	if len(res.Errors) != 1 || !strings.Contains(res.Errors[0].Why, "red for the wrong reason") || !res.Failed() {
		t.Errorf("errors %+v; want one wrong red", res.Errors)
	}
}

// F57.b: a generated case with a written run is green and does not run.
func TestWrittenCaseIsGreen(t *testing.T) {
	var ran []string
	res := Run(Cases{Generated: []runner.Case{gen("S1.u1", "version")}}, claim(), runWith(notImplemented, &ran))
	if res.Green != 1 || len(ran) != 0 || len(res.Red) != 0 {
		t.Errorf("green %d, ran %v, red %v; want green 1, nothing run", res.Green, ran, res.Red)
	}
}

// F57.b: an unclaimed answer case is red "not implemented"; a claimed one is green.
func TestAnswerCase(t *testing.T) {
	cs := Cases{Contract: []contracts.Case{ct("CT.a.x.1", "x", wiring.DirAnswer), ct("CT.a.x.2", "x", wiring.DirAnswer)}}
	res := Run(cs, claim("CT.a.x.2"), nil)
	it, ok := find(res.Red, "CT.a.x.1")
	if !ok || it.Reason != runner.ReasonNotImplemented || !strings.HasPrefix(it.Cause, "not implemented: no Go test claims CT.a.x.1") || res.Green != 1 {
		t.Errorf("red %+v, green %d; want CT.a.x.1 red not implemented, one green", res.Red, res.Green)
	}
}

// F57.b: a call case whose responder has an unclaimed case is red "no responder: <name>".
func TestCallWithoutResponder(t *testing.T) {
	cs := Cases{Contract: []contracts.Case{ct("CT.a.x.1", "x", wiring.DirAnswer), ct("CT.b.x.1", "x", wiring.DirCall)}}
	res := Run(cs, claim(), nil)
	it, ok := find(res.Red, "CT.b.x.1")
	if !ok || it.Reason != runner.ReasonNoResponder || it.Cause != "no responder: x" {
		t.Errorf("red %+v; want CT.b.x.1 red, no responder: x", res.Red)
	}
}

// F57.b: a reader whose writer has an unclaimed case is red "not implemented: the writer of <name>".
func TestReadWithoutWriter(t *testing.T) {
	cs := Cases{Contract: []contracts.Case{ct("CT.a.v.1", "v", wiring.DirOut), ct("CT.b.v.1", "v", wiring.DirIn)}}
	res := Run(cs, claim(), nil)
	it, ok := find(res.Red, "CT.b.v.1")
	if !ok || it.Reason != runner.ReasonNotImplemented || it.Cause != "not implemented: the writer of v" {
		t.Errorf("red %+v; want CT.b.v.1 red, the writer of v", res.Red)
	}
}

// F57.b, new 6.5 sentence: a call case whose responder has every case claimed shows as pending, and does not
// fail the run.
func TestCallWithResponderIsPending(t *testing.T) {
	cs := Cases{Contract: []contracts.Case{ct("CT.a.x.1", "x", wiring.DirAnswer), ct("CT.a.x.2", "x", wiring.DirAnswer),
		ct("CT.b.x.1", "x", wiring.DirCall), ct("CT.c.v.1", "v", wiring.DirOut), ct("CT.d.v.1", "v", wiring.DirIn)}}
	res := Run(cs, claim("CT.a.x.1", "CT.a.x.2", "CT.c.v.1"), nil)
	if it, ok := find(res.Pending, "CT.b.x.1"); !ok || it.Name != "x" {
		t.Errorf("pending %+v; want CT.b.x.1 waiting for the caller of x", res.Pending)
	}
	if _, ok := find(res.Pending, "CT.d.v.1"); !ok {
		t.Errorf("pending %+v; want CT.d.v.1", res.Pending)
	}
	if len(res.Red) != 0 || res.Failed() {
		t.Errorf("red %v, failed %v; pending cases are no red and never fail the run", res.Red, res.Failed())
	}
}

// F57.b: a contract case in error is counted under the contract check and is no error of the red run.
func TestContractErrorIsReportedOnce(t *testing.T) {
	bad := ct("CT.relies.i.p.f", "v", wiring.DirIn)
	bad.Unmet = "unmet: x"
	twice := ct("CT.a.y.1", "y", wiring.DirAnswer)
	cl := claim("CT.a.y.1")
	cl.By["CT.a.y.1"] = append(cl.By["CT.a.y.1"], "y_test.go:TestY")
	res := Run(Cases{Contract: []contracts.Case{bad, twice}}, cl, nil)
	if res.Reported != 2 || len(res.Errors) != 0 || len(res.Red) != 0 || len(res.Pending) != 0 || res.Failed() {
		t.Errorf("%+v; want 2 reported by the contract check, no error", res)
	}
}

// F57.b: a case with no class is an error.
func TestNoClassIsError(t *testing.T) {
	res := Run(Cases{Contract: []contracts.Case{ct("CT.a.x.1", "x", "sideways")}}, claim(), nil)
	if len(res.Errors) != 1 || !strings.Contains(res.Errors[0].Why, "no class") {
		t.Errorf("errors %+v; want one no class", res.Errors)
	}
}

// F57.b: the report starts with the verdict and the counts, and two runs give the same report.
func TestReport(t *testing.T) {
	build := func() string {
		var ran []string
		cs := Cases{Generated: []runner.Case{gen("S2.u1", "pending"), gen("S1.u1", "pending"), gen("S3.u1", "version")},
			Contract: []contracts.Case{ct("CT.a.x.1", "x", wiring.DirAnswer), ct("CT.b.x.1", "x", wiring.DirCall), ct("CT.c.z.1", "z", wiring.DirOut), ct("CT.d.z.1", "z", wiring.DirIn)}}
		return Report(Run(cs, claim("CT.c.z.1"), runWith(notImplemented, &ran)))
	}
	a := build()
	if first, _, _ := strings.Cut(a, "\n"); first != "Red run: right. Green 2, red 4, pending 1, errors 0." {
		t.Errorf("first line %q", first)
	}
	if strings.Index(a, "S1.u1") > strings.Index(a, "S2.u1") {
		t.Errorf("not in order of id:\n%s", a)
	}
	for _, want := range []string{"## Red", "## Pending", "no responder: x", "CT.d.z.1"} {
		if !strings.Contains(a, want) {
			t.Errorf("report lacks %q:\n%s", want, a)
		}
	}
	if b := build(); a != b {
		t.Errorf("two runs differ:\n%s\n---\n%s", a, b)
	}
}
