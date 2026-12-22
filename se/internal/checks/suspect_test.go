package checks

import (
	"encoding/json"
	"maps"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
)

const (
	feeReq  = "# Requirements\n\n- R1: a day costs at most 15 euros\n- R2: the first hour is free\n"
	feeTest = "# serves: R1\ndef test_max():\n    assert fee(24) == 15\n\n\n# serves: R2\ndef test_free():\n    assert fee(1) == 0\n"
)

// fees is a small project with two requirements and a test for each, committed; results are what se test keeps.
func fees(t *testing.T, more map[string]string, results map[string]string) (sio.IO, func(p, text string), func()) {
	t.Helper()
	fs := map[string]string{"docs/requirements.md": feeReq, "tests/test_fee.py": feeTest, "fee.py": "def fee(h): return 15\n"}
	maps.Copy(fs, more)
	x := ruleWorld(t, fs)
	x.Calls["E7.holds"] = func(sio.IO, json.RawMessage) (any, error) { return results, nil }
	x.Calls["E7.seen"] = func(sio.IO, json.RawMessage) (any, error) { return []Seen(nil), nil }
	tree := x.Files.(*files.Fake)
	write := func(p, text string) {
		t.Helper()
		if err := tree.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	commit := func() {
		t.Helper()
		if _, err := x.VCS.Commit("work", nil, []string{"."}); err != nil {
			t.Fatal(err)
		}
	}
	return x, write, commit
}

func passes() map[string]string {
	return map[string]string{"tests/test_fee.py::test_max": "pass", "tests/test_fee.py::test_free": "pass"}
}

// states gives "R1 fine, R2 suspect" of the project now.
func states(t *testing.T, x sio.IO) string {
	t.Helper()
	vs, _, err := Requirements(x)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, v := range vs {
		out = append(out, v.Req.ID+" "+v.State)
	}
	return strings.Join(out, ", ")
}

func want(t *testing.T, x sio.IO, what, want string) {
	t.Helper()
	if got := states(t, x); got != want {
		t.Errorf("%s: %s; want %s", what, got, want)
	}
}

// The case of the experiment: the person changes the text of a requirement and nothing else. The test passes with the
// old value. The requirement is suspect, also after the change is committed, until its test changes.
func TestChangedTextIsSuspect(t *testing.T) {
	x, write, commit := fees(t, nil, passes())
	want(t, x, "at the start", "R1 fine, R2 fine")
	write("docs/requirements.md", strings.Replace(feeReq, "15", "20", 1))
	want(t, x, "after the change", "R1 suspect, R2 fine")
	commit()
	write("notes.md", "x\n")
	commit()
	want(t, x, "after commits", "R1 suspect, R2 fine")
	write("tests/test_fee.py", strings.Replace(feeTest, "fee(1) == 0", "fee(1) == 0.0", 1))
	want(t, x, "another test of the file changed", "R1 suspect, R2 fine")
	write("tests/test_fee.py", strings.Replace(feeTest, "== 15", "== 20", 1))
	want(t, x, "its test changed", "R1 fine, R2 fine")
	commit()
	want(t, x, "its test committed", "R1 fine, R2 fine")
}

// A new wrap of the line, a move in the page and a move to another page are no change of the text; a text that is back
// at what the test was written for is fine.
func TestMovedTextIsNoChange(t *testing.T) {
	x, write, commit := fees(t, nil, passes())
	write("docs/requirements.md", "# Requirements\n\nThe fees.\n\n- R2: the first\n  hour is free\n- **R1**: a day costs at most 15 euros\n")
	want(t, x, "wrapped and moved", "R2 fine, R1 fine")
	commit()
	write("docs/requirements.md", "# Requirements\n\n| ID | Text | Status |\n|---|---|---|\n| R2 | the first hour is free | done |\n")
	write("docs/more/requirements.md", "- R1: a day costs at most 15 euros\n")
	commit()
	want(t, x, "a table, and another page", "R1 fine, R2 fine")
	write("docs/more/requirements.md", "- R1: a day costs at most 20 euros\n")
	commit()
	want(t, x, "changed on the other page", "R1 suspect, R2 fine")
	write("docs/more/requirements.md", "- R1: a day costs at most 15 euros\n")
	commit()
	want(t, x, "back at the old text", "R1 fine, R2 fine")
}

// A renamed test file keeps the age of its tests.
func TestMovedTestKeepsItsAge(t *testing.T) {
	x, write, commit := fees(t, nil, map[string]string{"t/test_f.py::test_max": "pass", "t/test_f.py::test_free": "pass"})
	write("docs/requirements.md", strings.Replace(feeReq, "15", "20", 1))
	commit()
	write("t/test_f.py", feeTest)
	if err := x.Files.Remove("tests/test_fee.py", ""); err != nil {
		t.Fatal(err)
	}
	commit()
	want(t, x, "after the move", "R1 suspect, R2 fine")
}

// Nothing is committed between the test and the change of the text: the kept runs of se test tell the order.
func TestSuspectWithNoCommitBetween(t *testing.T) {
	x, write, commit := fees(t, nil, passes())
	write("tests/test_fee.py", feeTest+"\n\n# serves: R3\ndef test_lost():\n    assert fee_lost() == 30\n")
	tests := map[string]string{}
	for _, s := range testsIn("tests/test_fee.py", []byte(feeTest+"\n\n# serves: R3\ndef test_lost():\n    assert fee_lost() == 30\n")) {
		tests[s.ID] = s.Hash
	}
	x.Calls["E7.seen"] = func(sio.IO, json.RawMessage) (any, error) {
		return []Seen{{Texts: map[string]string{"R3": "a lost ticket costs 40 euros"}, Tests: tests},
			{Texts: map[string]string{"R3": "a lost ticket costs 30 euros"}, Tests: tests}}, nil
	}
	x.Calls["E7.holds"] = func(sio.IO, json.RawMessage) (any, error) {
		m := passes()
		m["tests/test_fee.py::test_lost"] = "pass"
		return m, nil
	}
	write("docs/requirements.md", feeReq+"- R3: a lost ticket costs 40 euros\n")
	want(t, x, "the kept runs", "R1 fine, R2 fine, R3 suspect")
	commit()
	want(t, x, "both committed at once", "R1 fine, R2 fine, R3 suspect")
	if a := Check(x, []string{"--trace", "--confirm", "R3", "--why", "the test reads the value"}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	want(t, x, "confirmed", "R1 fine, R2 fine, R3 fine")
}

// The other states: no test, a failed test, a test with no result for the files as they are. A test for a facet serves
// the requirement.
func TestOtherStates(t *testing.T) {
	x, write, _ := fees(t, nil, map[string]string{"tests/test_fee.py::test_max": "fail", "tests/test_fee.py::test_cases[a]": "pass",
		"tests/test_fee.py::test_cases[b]": "pass"})
	write("docs/requirements.md", feeReq+"- R3: no test at all\n- R4: cases\n")
	write("tests/test_fee.py", feeTest+"\n\ndef test_cases(c):\n    # serves: R4.a\n    pass\n")
	want(t, x, "states", "R1 test failed, R2 not run, R3 no test, R4 fine")
	a := Check(x, []string{"--trace"})
	head, _, _ := strings.Cut(a.Result, "\n")
	if head != "NOT fine: 3 of 4 requirements (1 test failed, 1 not run, 1 no test)" {
		t.Error(head)
	}
	for _, line := range []string{
		"R1 test failed (docs/requirements.md:3): tests/test_fee.py::test_max failed; remedy: fix the code, or the test, then se test",
		"R2 not run (docs/requirements.md:4): no result of tests/test_fee.py::test_free for the files as they are now; remedy: se test tests/test_fee.py",
		"R3 no test (docs/requirements.md:5): no test names it; remedy: add a test with the comment line serves: R3",
		"R4 fine: tests/test_fee.py::test_cases",
	} {
		if !strings.Contains(a.Result, line) {
			t.Errorf("no line %q in\n%s", line, a.Result)
		}
	}
}

// What the person sees for a suspect: the text the test was written for, the text now, and the two ways out. The open
// finding trc-002 stays until the requirement is fine.
func TestSuspectAnswer(t *testing.T) {
	x, write, commit := fees(t, nil, passes())
	write("docs/requirements.md", strings.Replace(feeReq, "15", "20", 1))
	commit()
	a := Check(x, []string{"--trace", "R1"})
	want := `NOT fine: 1 of 1 requirement (1 suspect)
R1 suspect (docs/requirements.md:3): its text changed after tests/test_fee.py::test_max last changed
  the test was written for: a day costs at most 15 euros
  the text now:             a day costs at most 20 euros
  remedy: change the test and the code to the text now, then se test; a test that fits as it is: se check --trace --confirm R1 --why "<reason>"`
	if a.Kind != cli.Done || a.Result != want {
		t.Errorf("got\n%s\nwant\n%s", a.Result, want)
	}
	res, err := Whole(x, "", []string{"docs/requirements.md"}) // the check of one page reads that page only
	if err != nil {
		t.Fatal(err)
	}
	var rules []string
	for _, f := range res.Found {
		rules = append(rules, f.Rule+" "+f.Severity)
	}
	if strings.Join(rules, ",") != "trc-002 error" {
		t.Errorf("the check of the page finds %v; want trc-002 error", rules)
	}
	if a := Check(x, []string{"--trace", "R7"}); a.Kind != cli.Refusal {
		t.Errorf("an unknown requirement: %+v", a)
	}
}

// The person confirms that the test fits the new text: the reason and the text go into a commit, so every machine knows
// it. A later change of the text is suspect again. Only a suspect can be confirmed, and only with a reason.
func TestConfirm(t *testing.T) {
	x, write, commit := fees(t, nil, passes())
	if a := Check(x, []string{"--trace", "--confirm", "R1", "--why", "x"}); a.Kind != cli.Refusal {
		t.Errorf("a fine requirement: %+v", a)
	}
	write("docs/requirements.md", strings.Replace(feeReq, "a day costs", "one day costs", 1))
	if a := Check(x, []string{"--trace", "--confirm", "R1"}); a.Kind != cli.Refusal || !strings.Contains(a.Note.Remedy, "--why") {
		t.Errorf("no reason: %+v", a)
	}
	a := Check(x, []string{"--trace", "--confirm", "R1", "--why", "only the wording"})
	if a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	want(t, x, "confirmed", "R1 fine, R2 fine")
	log, _ := x.VCS.Log("HEAD")
	if !strings.Contains(log[0].Message, "only the wording") || !strings.HasPrefix(log[0].Trailers.Get(ConfirmTrailer), "R1 ") {
		t.Errorf("the commit: %+v", log[0])
	}
	commit()
	want(t, x, "the text committed after it", "R1 fine, R2 fine")
	if a := Check(x, []string{"--trace"}); !strings.Contains(a.Result, "R1 fine: tests/test_fee.py::test_max (confirmed: only the wording)") {
		t.Error(a.Result)
	}
	write("docs/requirements.md", strings.Replace(feeReq, "15", "20", 1))
	want(t, x, "changed again", "R1 suspect, R2 fine")
}

// A project with no requirement, and one whose tests name none: the check says so, and no finding comes.
func TestNothingToTrace(t *testing.T) {
	x := ruleWorld(t, map[string]string{"README.md": "# Tool\n\n- A1: a mark\n"})
	x.Calls["E7.holds"] = func(sio.IO, json.RawMessage) (any, error) { t.Error("asked for results"); return nil, nil }
	if a := Check(x, []string{"--trace"}); !strings.HasPrefix(a.Result, "no requirement found: ") {
		t.Error(a.Result)
	}
	if ls, _, _ := AfterTests(x); len(ls) != 0 {
		t.Errorf("se test tells %v", ls)
	}
	x = ruleWorld(t, map[string]string{"requirements.md": "- A1: a mark\n", "a_test.go": "package a\n"})
	want := "requirements: no test names one of the 1; a test names what it checks in a comment line serves: <id>"
	if ls, fs, _ := AfterTests(x); len(fs) != 0 || len(ls) != 1 || ls[0] != want {
		t.Errorf("se test tells %v, %v; want %s", ls, fs, want)
	}
}

// A foreign project keeps no results: the check says how it gets them, and tells a suspect from Git alone.
func TestForeignProject(t *testing.T) {
	x, write, commit := fees(t, nil, nil)
	if err := x.Files.Remove("se.yaml", "settings"); err != nil {
		t.Fatal(err)
	}
	commit()
	write("docs/requirements.md", strings.Replace(feeReq, "15", "20", 1))
	want(t, x, "from Git", "R1 suspect, R2 not run")
	if a := Check(x, []string{"--trace"}); !strings.Contains(a.Result, "this is no SE project. A file se.yaml") {
		t.Error(a.Result)
	}
}

// Both words count for both rules, and every message says serves.
func TestOneWordForTheComment(t *testing.T) {
	x := ruleWorld(t, map[string]string{
		"docs/requirements.md": "- R1: text\n", "a/a.go": "// serves: R1\npackage a\n", "a/b.go": "package a\n",
		"contracts.json": `{"contracts": {"C01": {"users": ["E2"], "uses": ["a", "b"]}}}`,
		"s/s_test.go":    "package s\n\n// traces: C01.u1, R1\n",
	})
	if got := rulesOf(t, x, "a/a.go"); got != "" {
		t.Error(got)
	}
	if got := rulesOf(t, x, "contracts.json"); got != "tst-002:C01.u2 has no test" {
		t.Error(got)
	}
	res, err := Paths(x, "", []string{"a/b.go", "contracts.json"})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range res.Found {
		if !strings.Contains(f.Remedy, "serves: ") || strings.Contains(f.Cause+f.Remedy, "traces") {
			t.Errorf("%s: %s; %s", f.Rule, f.Cause, f.Remedy)
		}
	}
}

// se check --trace follows the switch tests.exit: off gives 0, on gives 1 while a requirement is not fine.
func TestTraceExitCode(t *testing.T) {
	x, write, _ := fees(t, nil, passes())
	code := func() int {
		var o, e strings.Builder
		return Check(x, []string{"--trace"}).Write("check", &o, &e)
	}
	write("docs/requirements.md", strings.Replace(feeReq, "15", "20", 1))
	if got := code(); got != 0 {
		t.Errorf("off: exit %d", got)
	}
	write("se.yaml", "components: {se: {config: {checks: {tests.exit: \"on\"}}}}\n")
	if got := code(); got != 1 {
		t.Errorf("on, a suspect: exit %d", got)
	}
	write("docs/requirements.md", feeReq)
	if got := code(); got != 0 {
		t.Errorf("on, fine: exit %d", got)
	}
}
