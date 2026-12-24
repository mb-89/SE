package testsel

import (
	"se/internal/sentinel"
	"slices"
	"strings"
	"testing"

	"se/internal/checks"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/settings"
	"se/internal/testkit/cost"
	"se/internal/testkit/hubkit"
)

// The element tests of CK3.4 (ch7/i2/packages/CK3.4.md, "Tests"). chk-034 failed, chk-003 affected with no pass,
// chk-004 flaky: a note (the change at bless).

// sequence answers each `go test -json` of TestB with the next action of actions, and records each run.
func sequence(runs *[]string, actions ...string) func(args []string, _ string) sio.Result {
	return func(args []string, _ string) sio.Result {
		*runs = append(*runs, strings.Join(args, " "))
		a := actions[min(len(*runs), len(actions))-1]
		return sio.Result{Stdout: `{"Action":"` + a + `","Package":"m/b","Test":"TestB","Elapsed":0.25}` + "\n"}
	}
}

// openOf gives the open findings of the rule, as "<path> <severity>".
func openOf(t *testing.T, x sio.IO, rule string) []string {
	t.Helper()
	fs, err := checks.Open(x)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, f := range fs.Findings {
		if f.Rule == rule {
			out = append(out, f.Path+" "+f.Severity)
		}
	}
	return out
}

// T-1 (the card, F26.c, changed at bless): a deliberately flaky test, fail then pass on unchanged inputs, is the
// finding chk-004 at level info: a note for the repository, not an error.
func TestDeliberatelyFlakyIsNote(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", sequence(&runs, "fail", "pass"))
	_ = tree.Seed("c/c.go", []byte("package c\n\n// C changed.\n"))
	Test(x, nil, nil)
	if got := openOf(t, x, TestRule); !slices.Equal(got, []string{"b/b_test.go error"}) {
		t.Fatalf("after the fail: %q", got)
	}
	Test(x, nil, nil)
	if got := openOf(t, x, FlakyRule); !slices.Equal(got, []string{"b/b_test.go info"}) || len(runs) != 2 {
		t.Fatalf("flaky: %q %q", got, runs)
	}
	if got := openOf(t, x, TestRule); len(got) != 0 {
		t.Fatalf("chk-034 after the pass: %q", got)
	}
}

// F10.a: a test over its budget of cost passes, and gives one note with the count and the budget; no error, so it stops
// no push and no release. A run within the budget closes the note.
func TestOverBudgetIsANote(t *testing.T) {
	if overBudget != cost.Over {
		t.Fatalf("the line of a test over its budget: read as %q, written as %q", overBudget, cost.Over)
	}
	x, tree, p, _ := goWorld(t)
	var runs []string
	run := sequence(&runs, "pass")
	line := `{"Action": "output", "Package": "m/b", "Test": "TestB/read", "Output": "    cost.go:9: ` + cost.Over + `12 instructions, at most 10\\n"}` + "\n"
	p.TeachProgram("go", func(args []string, in string) sio.Result {
		r := run(args, in)
		if strings.Contains(strings.Join(args, " "), "test -json") {
			r.Stdout = line + r.Stdout
		}
		return r
	})
	_ = tree.Seed("c/c.go", []byte("package c\n\n// C changed.\n"))
	if a := Test(x, nil, nil); a.Exit != 0 || !strings.Contains(a.Result, "1 passed") {
		t.Fatalf("over the budget: %+v", a)
	}
	open, err := checks.Open(x)
	if err != nil {
		t.Fatal(err)
	}
	if len(open.Findings) != 1 || open.Findings[0].Rule != BudgetRule || open.Findings[0].Severity != "info" ||
		!strings.Contains(open.Findings[0].Cause, "TestB is over its budget: read: 12 instructions, at most 10") {
		t.Fatalf("the note: %+v", open.Findings)
	}
	line = ""
	_ = tree.Seed("c/c.go", []byte("package c\n\n// C is cheaper.\n"))
	Test(x, nil, nil)
	if got := openOf(t, x, BudgetRule); len(got) != 0 {
		t.Fatalf("within the budget again: %q", got)
	}
}

// T-2 (F3): a flaky test's pass is not kept as a pass, so it runs again; a third pass on the same inputs keeps
// chk-004 open. A change of the test file and a pass close it.
func TestFlakyStaysUntilInputsChange(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", sequence(&runs, "fail", "pass", "pass"))
	_ = tree.Seed("c/c.go", []byte("package c\n\n// C changed.\n"))
	for range 3 {
		Test(x, nil, nil)
	}
	if got := openOf(t, x, FlakyRule); len(got) != 1 || len(runs) != 3 {
		t.Fatalf("third pass: %q %q", got, runs)
	}
	_ = tree.Seed("b/b_test.go", []byte("package b_test\n\nimport \"testing\"\n\n// Fixed.\nfunc TestB(t *testing.T) {}\n"))
	Test(x, nil, nil)
	if got := openOf(t, x, FlakyRule); len(got) != 0 || len(runs) != 4 {
		t.Fatalf("new inputs: %q %q", got, runs)
	}
}

// T-3 (F26.b): change a file; the hook gives chk-003 as an error; run the test to a pass; it closes.
func TestAffectedNoPassThenCloses(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", sequence(&runs, "pass"))
	_ = tree.Seed("c/c.go", []byte("package c\n\n// C changed.\n"))
	found := pending(new(Kept), x, "c/c.go")
	if len(found) != 1 || found[0].Rule != AffectedRule || found[0].Severity != "error" || found[0].Path != "b/b_test.go" {
		t.Fatalf("pending: %+v", found)
	}
	if err := checks.Apply(x, found); err != nil {
		t.Fatal(err)
	}
	if got := openOf(t, x, AffectedRule); len(got) != 1 {
		t.Fatalf("open: %q", got)
	}
	Test(x, nil, nil)
	if got := openOf(t, x, AffectedRule); len(got) != 0 {
		t.Fatalf("after the pass: %q", got)
	}
}

// A test that the work adds has no finding until it ran once: nobody can have run it when it is written. An old test in the same file has
// its finding at once, and so has the new one after a run that gave no pass.
// serves: F26.b
func TestANewTestWaitsForItsFirstRun(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", sequence(&runs, "fail"))
	_ = tree.Seed("b/b_test.go", []byte("package b_test\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) {}\n\nfunc TestBNew(t *testing.T) {}\n"))
	names := func() (out []string) {
		for _, f := range pending(new(Kept), x, "b/b_test.go") {
			name, _, _ := strings.Cut(f.Cause, " ")
			out = append(out, name)
		}
		return out
	}
	if got := names(); !slices.Equal(got, []string{"TestB"}) {
		t.Errorf("before a run: %q; want the old test alone", got)
	}
	Test(x, nil, nil)
	_ = tree.Seed("b/b.go", []byte("package b\n\n// B changed.\n"))
	if got := names(); len(runs) != 1 || !slices.Equal(slices.Sorted(slices.Values(got)), []string{"TestB", "TestBNew"}) {
		t.Errorf("after the run %q: %q; want the old test again, and the new one, which ran and did not pass", runs, got)
	}
}

// T-4 (F5): a skip is no result for flakiness: skip then pass gives no chk-004.
func TestSkipIsNotFlaky(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", sequence(&runs, "skip", "pass"))
	_ = tree.Seed("c/c.go", []byte("package c\n\n// C changed.\n"))
	Test(x, nil, nil)
	Test(x, nil, nil)
	if got := openOf(t, x, FlakyRule); len(got) != 0 || len(runs) != 2 {
		t.Fatalf("%q %q", got, runs)
	}
}

// T-5 (F4): a second run on the same tree keeps the first run's results of the tests it did not run, so a fail
// then a pass on one tree is seen.
func TestRewriteKeepsEarlierResult(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		runs = append(runs, strings.Join(args, " "))
		if slices.Contains(args, "m/b") {
			return sio.Result{Stdout: `{"Action":"fail","Package":"m/b","Test":"TestB"}` + "\n"}
		}
		return goPasses(&[]string{}, nil)(args, "")
	})
	_ = tree.Seed("c/c.go", []byte("package c\n\n// C changed.\n"))
	_ = tree.Seed("a/a.go", []byte("package a\n\n// A changed.\n"))
	if _, err := SelectAsk(x, Ask{Names: []string{"b"}}, "HEAD", []string{"a/a.go", "c/c.go"}, "t1"); err != nil {
		t.Fatal(err)
	}
	if _, err := SelectAsk(x, Ask{Names: []string{"a"}}, "HEAD", []string{"a/a.go", "c/c.go"}, "t1"); err != nil {
		t.Fatal(err)
	}
	r, err := ResultsFor(x.Files, "t1")
	if err != nil || !slices.ContainsFunc(r.Tests, func(t Result) bool {
		return t.ID == "b/b_test.go::TestB" && t.Result == "fail"
	}) || !slices.ContainsFunc(r.Tests, func(t Result) bool { return t.ID == "a/a_test.go::TestA" }) {
		t.Fatalf("%+v %v %q", r, err, runs)
	}
}

// "Without change" counts every file that a test can read: a test that failed on a data file outside its package, and
// passes once that file is repaired, is no flaky test.
func TestARepairedDataFileIsNoFlakyTest(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", sequence(&runs, "fail", "pass"))
	_ = tree.Seed("c/c.go", []byte("package c\n\n// C changed.\n"))
	_ = tree.Seed("data.csv", []byte("wrong\n"))
	Test(x, nil, nil)
	_ = tree.Seed("data.csv", []byte("right\n"))
	Test(x, nil, nil)
	if got := openOf(t, x, FlakyRule); len(got) != 0 || len(runs) != 2 {
		t.Fatalf("%q %q", got, runs)
	}
}

// A run that says nothing of a flaky test keeps its note, also after the commit; it asks for no run of its own.
func TestANoteOfAFlakyTestStays(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", sequence(&runs, "fail", "pass"))
	_ = tree.Seed("c/c.go", []byte("package c\n\n// C changed.\n"))
	Test(x, nil, nil)
	Test(x, nil, nil)
	commitAll(t, x, "all")
	if a := Test(x, nil, nil); a.Kind != cli.Done || len(runs) != 2 {
		t.Fatalf("%+v, %d runs", a, len(runs))
	}
	if got := openOf(t, x, FlakyRule); len(got) != 1 {
		t.Fatalf("after the commit: %q", got)
	}
}

// The levels that a person sets for the two rules (rule.chk-003.level, rule.chk-004.level) hold: off keeps none.
func TestLevelsOfTheTestFindings(t *testing.T) {
	for _, c := range []struct {
		pending, flaky string
		want           [2][]string
	}{
		{"error", "info", [2][]string{{"b/b_test.go error"}, {"b/b_test.go info"}}},
		{"warning", "error", [2][]string{{"b/b_test.go warning"}, {"b/b_test.go error"}}},
		{"off", "off", [2][]string{nil, nil}},
	} {
		x, tree, p, _ := goWorld(t)
		port, err := x.Hub.Port(settings.ModuleName)
		if err != nil {
			t.Fatal(err)
		}
		of := func(rule, level string) msg.Message {
			return &msg.Settings{Type: "settings", V: msg.Version("settings"), Key: "rule." + rule + ".level", Value: level, Source: "project", By: "person", Why: "x"}
		}
		if err := port.Write(SettingsName, of(AffectedRule, c.pending), of(FlakyRule, c.flaky)); err != nil {
			t.Fatal(err)
		}
		var runs []string
		p.TeachProgram("go", sequence(&runs, "fail", "pass"))
		_ = tree.Seed("c/c.go", []byte("package c\n\n// C changed.\n"))
		if err := checks.Apply(x, pending(new(Kept), x, "c/c.go")); err != nil {
			t.Fatal(err)
		}
		if got := openOf(t, x, AffectedRule); !slices.Equal(got, c.want[0]) {
			t.Errorf("chk-003 at %s: %q; want %q", c.pending, got, c.want[0])
		}
		Test(x, nil, nil)
		Test(x, nil, nil)
		if got := openOf(t, x, FlakyRule); !slices.Equal(got, c.want[1]) {
			t.Errorf("chk-004 at %s: %q; want %q", c.flaky, got, c.want[1])
		}
	}
}

// A test with no hash of its inputs, such as one of pytest, has no place in results/tests: a result there is one for its
// inputs. The others are written all the same.
func TestResultsWithNoInputsAreLeftOut(t *testing.T) {
	h := hubkit.New(t, "sentinel")
	in := []Result{{ID: "test_a.py::test_a", Result: "pass"}, {ID: "a/a_test.go::TestA", Result: "pass", Inputs: "1f"}}
	if err := PublishResults(h.Port(), in); err != nil {
		t.Fatal(err)
	}
	if v := h.Read(ResultsName); len(v.Messages) != 1 {
		t.Fatalf("%+v", v)
	}
}

// The contract tests of results/tests for its writer, the instance checks (verification.md, CK3.4: results/tests 3).

// Writes example "row 4 of story 3 passes": the value holds a message that meets then and the invariant.
func TestContractResultsWritesExample(t *testing.T) {
	h := hubkit.New(t, "sentinel")
	if err := PublishResults(h.Port(), []Result{{ID: "tests/story03/row4", Result: "pass", Inputs: "9c1e07",
		took: 0.42}}); err != nil {
		t.Fatal(err)
	}
	v := h.Read(ResultsName)
	if !v.Provided || len(v.Messages) != 1 {
		t.Fatalf("%+v", v)
	}
	got, ok := v.Messages[0].(*msg.Result)
	if !ok || got.Test != "tests/story03/row4" || !got.Pass || got.Inputs != "9c1e07" || got.Duration != 0.42 {
		t.Fatalf("then: %+v", v.Messages[0])
	}
	kit.Sends(t, got, "result/row-4-of-story-3-passes.yaml")
}

// Writes the default: with only the inputs of the default (no result), the value equals the default, empty.
func TestContractResultsWritesTheDefault(t *testing.T) {
	h := hubkit.New(t, "sentinel")
	def := h.Read(ResultsName)
	if err := PublishResults(h.Port(), nil); err != nil {
		t.Fatal(err)
	}
	if v := h.Read(ResultsName); len(v.Messages) != len(def.Messages) || len(def.Messages) != 0 {
		t.Fatalf("wrote %+v, the default is %+v", v, def)
	}
}

// Writes within the invariant: a run's results (pass, fail; skip and pending are left out) are each a #Result, one
// per test, and the kit checks each.
func TestContractResultsWritesWithinTheInvariant(t *testing.T) {
	h := hubkit.New(t, "sentinel")
	in := []Result{{ID: "a/a_test.go::TestA", Result: "pass", Inputs: "1f"}, {ID: "a/a_test.go::TestA2", Result: "fail",
		Inputs: "1f", took: 1.5}, {ID: "b/b_test.go::TestB", Result: "skip", Inputs: "2e"},
		{ID: "b/b_test.go::TestC", Result: "pending", Inputs: "2e"}}
	if err := PublishResults(h.Port(), in); err != nil {
		t.Fatal(err)
	}
	v := h.Read(ResultsName)
	if len(v.Messages) != 2 {
		t.Fatalf("%d results written, want 2: %+v", len(v.Messages), v)
	}
	for _, m := range v.Messages {
		kit.Sends(t, m, "result/row-4-of-story-3-passes.yaml")
	}
}

// T-6 (F6): `se test` writes each result of its run to results/tests on the hub.
func TestTestWritesResultsToTheHub(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	var runs []string
	p.TeachProgram("go", sequence(&runs, "pass"))
	_ = tree.Seed("c/c.go", []byte("package c\n\n// C changed.\n"))
	Test(x, nil, nil)
	port, err := x.Hub.Port(sentinel.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	v, err := port.Read(ResultsName)
	if err != nil || len(v.Messages) != 1 {
		t.Fatalf("%+v %v", v, err)
	}
	if r, ok := v.Messages[0].(*msg.Result); !ok || r.Test != "b/b_test.go::TestB" || !r.Pass || r.Duration != 0.25 {
		t.Fatalf("%+v", v.Messages[0])
	}
}
