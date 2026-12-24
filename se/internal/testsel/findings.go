package testsel

import (
	"maps"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/checks"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/sentinel/sentinelname"
	"se/internal/state"
)

// The findings of the tests (CK3.4, F26.b, F26.c).
const (
	// TestRule is the rule of a test that failed (C05, F27).
	TestRule = string(errid.TestFailed)
	// AffectedRule is the rule of a test that a change reached and that has no pass since.
	AffectedRule = string(errid.TestAffected)
	// FlakyRule is the rule of a test that gave a pass and a fail on the same inputs: a note, no error.
	FlakyRule = string(errid.TestFlaky)
	// BudgetRule is the rule of a test that passed over its budget of cost: a note, for the overhaul.
	BudgetRule = string(errid.TestBudget)
)

// The end of the cause of each finding, after the name of the test: idOf takes it off.
const (
	failed     = " failed"
	noPass     = " has no pass since a change it builds from"
	twoResults = " gave a pass and a fail on the same inputs"
	overCost   = " is over its budget: "
)

// notMeasured starts the reason with which a test, or a case of one, skips itself because the machine cannot measure
// (cost.NotMeasured): "not measured: <cause>; remedy: <remedy>".
const notMeasured = "not measured: "

// overBudget begins the line of a test that ran over its budget of cost (cost.Over, which no program can import).
const overBudget = "cost: over budget: "

// unmeasured gives for each test that measured nothing its first reason; skipped holds the reasons of the tests and cases.
func unmeasured(skipped map[string]string) map[string]string {
	out := map[string]string{}
	for _, id := range slices.Sorted(maps.Keys(skipped)) {
		test, _ := caseOf(id)
		if out[test] == "" && strings.HasPrefix(skipped[id], notMeasured) {
			out[test] = skipped[id]
		}
	}
	return out
}

// measuring gives a finding chk-042 for each of the tests that measured nothing, with the reason in skipped (F10.a). It is an
// information: a check that could not run on this machine says nothing against the work.
func measuring(tests []Result, skipped map[string]string) []api.Finding {
	why := unmeasured(skipped)
	var out []api.Finding
	for _, t := range tests {
		if why[t.ID] == "" {
			continue
		}
		file, name, _ := strings.Cut(t.ID, "::")
		cause, remedy, _ := strings.Cut(why[t.ID], "; remedy: ")
		out = append(out, api.Finding{Rule: NotRunRule, Path: file, Line: t.line, Severity: "info", Cause: name + " " + cause,
			Remedy: strings.TrimPrefix(remedy+", then se test "+t.ID, ", then ")})
	}
	return out
}

// measuredBy gives the id of the test that a finding of measuring is about; "" for another finding.
func measuredBy(f api.Finding) string {
	name, _, ok := strings.Cut(f.Cause, " "+notMeasured)
	if f.Rule != NotRunRule || !ok {
		return ""
	}
	return f.Path + "::" + name
}

// Waits says whether a finding of the rule waits for a pass of its test: se test runs the test again, and a pass closes
// the finding.
func Waits(rule string) bool { return rule == TestRule || rule == AffectedRule }

// Judged says whether a run of the tests judges the findings of the rule.
func Judged(rule string) bool { return Waits(rule) || rule == FlakyRule || rule == BudgetRule }

// AllPass closes the findings that wait for a pass, and keeps the pass for the trace: the test command of the project ran on
// the code with the hash code, and the tests passed. When the code is another one now, it keeps nothing and says so.
func AllPass(x sio.IO, code string) (*cli.Note, error) {
	now, err := Code(x)
	if err != nil {
		return nil, err
	}
	if now != code {
		return &cli.Note{Cause: "a file of the code changed while the project's tests ran, so their pass is not kept", Remedy: "run them again"}, nil
	}
	if err := holdAll(x, code); err != nil {
		return nil, err
	}
	open, err := checks.Open(x)
	if err != nil {
		return nil, err
	}
	return nil, checks.Apply(x, closing(open.Findings, Waits))
}

// closing gives what closes those of the findings whose rule is one that is says yes to.
func closing(fs []api.Finding, is func(rule string) bool) (out []api.Finding) {
	for _, f := range fs {
		if is(f.Rule) {
			out = append(out, api.Closed(f.Rule, f.Path))
		}
	}
	return out
}

// holdAll keeps for the files as they are now, whose code has the hash code, that each test which serves a requirement passed
// and did not run here: SE sees no single test of the command. Where se test saw a test on the same code, its result counts: a
// test that failed stays failed, and one that was skipped or stopped is no pass.
func holdAll(x sio.IO, code string) error {
	if state.Mode(x) != "SE" {
		return nil
	}
	s, err := sees(x, code)
	if err != nil || len(s.tests) == 0 {
		return err
	}
	changed, err := x.VCS.Changed("HEAD")
	if err != nil {
		return err
	}
	tree, err := treeOf(x, changed)
	if err != nil {
		return err
	}
	r, err := ResultsFor(x.Files, tree)
	if err != nil {
		r = Results{Tree: tree}
	}
	known := map[string]string{} // the result of each test on this code: the newest counts
	for _, k := range runs(x.Files) {
		if k.Code != code {
			continue
		}
		for _, t := range k.Tests {
			if known[t.ID] != "" {
				continue
			}
			known[t.ID] = t.Result
			if t.Result == "fail" && s.tests[t.ID] != "" && !slices.ContainsFunc(r.Tests, func(o Result) bool { return o.ID == t.ID }) {
				r.Tests = append(r.Tests, t)
			}
		}
	}
	for id := range s.tests {
		if (known[id] == "" || known[id] == "pass") && !slices.Contains(r.Held, id) {
			r.Held = append(r.Held, id)
		}
	}
	slices.Sort(r.Held)
	return keepResults(x, r, &s)
}

// findings gives the findings of the tests that ran: their rules closed on each test file, then the findings of each
// test.
func findings(tests []Result) []api.Finding {
	var out []api.Finding
	for _, t := range tests {
		if file := fileOf(t.ID); !slices.ContainsFunc(out, func(f api.Finding) bool { return f.Path == file }) {
			out = append(out, api.Closed(TestRule, file), api.Closed(AffectedRule, file), api.Closed(FlakyRule, file), api.Closed(BudgetRule, file))
		}
	}
	for _, t := range tests {
		file, name, _ := strings.Cut(t.ID, "::")
		add := func(rule, severity, cause, remedy string) {
			out = append(out, api.Finding{Rule: rule, Path: file, Line: t.line, Severity: severity, Cause: name + cause, Remedy: remedy})
		}
		switch t.Result {
		case "fail":
			add(TestRule, "error", failed, "fix it, then se test")
		case "pending":
			add(AffectedRule, "error", noPass, "se test")
		}
		if t.Flaky {
			add(FlakyRule, "info", twoResults, "find why, and make the test give one result for its inputs; then se test")
		}
		if t.over != "" {
			add(BudgetRule, "info", overCost+t.over, "make it cheaper, or change its budget and say why; it stops no push and no release")
		}
	}
	return out
}

// leveled gives fs with the rules of the tests, but a failed test, at the levels that the project sets (rule.<id>.level); one that is off is
// left out.
func leveled(x sio.IO, fs []api.Finding) []api.Finding {
	if len(fs) == 0 {
		return nil
	}
	var out []api.Finding
	level := checks.LevelsOf(x)
	for _, f := range fs {
		if on := true; f.Severity != "" && f.Rule != TestRule {
			if f.Severity, on = level(f.Rule, f.Severity); !on {
				continue
			}
		}
		out = append(out, f)
	}
	return out
}

// markFlaky marks each result of tests that a kept run contradicts: the test gave a pass and a fail, and nothing that it
// can read changed between them. A mark holds until the inputs of the test change. No test runs twice for it.
func markFlaky(kept []Results, tests []Result) {
	type inputs struct{ id, inputs, rest string }
	gave, flaky := map[inputs]map[string]bool{}, map[inputs]bool{}
	for _, r := range kept {
		for _, t := range r.Tests {
			k := inputs{t.ID, t.Inputs, t.Rest}
			if gave[k] == nil {
				gave[k] = map[string]bool{}
			}
			gave[k][t.Result] = true
			flaky[inputs{id: t.ID, inputs: t.Inputs}] = flaky[inputs{id: t.ID, inputs: t.Inputs}] || t.Flaky
		}
	}
	other := map[string]string{"pass": "fail", "fail": "pass"} // a skip is no result
	for i, t := range tests {
		if t.Inputs == "" || other[t.Result] == "" {
			continue
		}
		tests[i].Flaky = flaky[inputs{id: t.ID, inputs: t.Inputs}] || t.Rest != "" && gave[inputs{t.ID, t.Inputs, t.Rest}][other[t.Result]]
	}
}

// ResultsName is the value on the hub with the results of the last run (contracts.cue).
const ResultsName = "results/tests"

// PublishResults writes the tests of a run that passed or failed as results/tests. A result there is one for its inputs,
// so a test with no hash of them, such as one of pytest, is left out.
func PublishResults(port sio.HubPort, tests []Result) error {
	var ms []msg.Message
	for _, t := range tests {
		if t.Inputs != "" && (t.Result == "pass" || t.Result == "fail") {
			ms = append(ms, &msg.Result{Type: "result", V: msg.Version("result"), Test: t.ID, Inputs: t.Inputs, Pass: t.Result == "pass", Duration: t.took})
		}
	}
	return port.Write(ResultsName, ms...)
}

// publish is PublishResults on the hub of x, in an SE project.
func publish(x sio.IO, tests []Result) error {
	if x.Hub == nil || state.Mode(x) != "SE" {
		return nil
	}
	port, err := x.Hub.Port(sentinelname.ModuleName)
	if err != nil {
		return err
	}
	return PublishResults(port, tests)
}
