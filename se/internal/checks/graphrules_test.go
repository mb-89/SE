package checks

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/items"
	"se/internal/msg"
	"se/internal/testkit/golden"
	wstate "se/internal/work/state"
)

// graphOf gives the graph of the files.
func graphOf(fs map[string]string) *graph {
	var ns []Node
	for p, s := range fs {
		ns = append(ns, nodesOf(p, []byte(s), nil)...)
	}
	return newGraph(ns)
}

// foundBy gives "path:line cause" of each finding.
func foundBy(fs []Finding) string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Path+":"+itoa(f.Line)+" "+f.Cause)
	}
	return strings.Join(out, "; ")
}

const pageOfAll = "# Requirements\n\n- R1: a day costs at most 15 euros<br>a. Cap: one<br>b. Day: two\n- R2: the first hour is free\n"

// F31.b, trace.test-not-requirement: what a test names, and whether that is a finding. One finding for a file, at the first
// such test, with a part for each test.
func TestATestThatNamesNoRequirementWarns(t *testing.T) {
	test := func(name, serves string) string {
		out := "def " + name + "():\n    pass\n\n\n"
		if serves != "" {
			out = "# serves: " + serves + "\n" + out
		}
		return out
	}
	const one, first = " 1 test names no requirement\n", "tests/test_a.py:1"
	var many, parts strings.Builder
	many.WriteString(test("test_first", "R1"))
	parts.WriteString("tests/test_a.py:6 28 tests name no requirement")
	for i := range 28 {
		fmt.Fprintf(&many, "def test_%02d():\n    pass\n\n\n", i)
		if i < 26 {
			fmt.Fprintf(&parts, "\n%c. test_%02d", 'a'+i, i)
		}
	}
	parts.WriteString("\nand 2 more")
	for _, c := range []struct{ name, path, code, want string }{
		{"a requirement", "tests/test_a.py", test("test_a", "R1"), ""},
		{"a requirement and a design", "tests/test_a.py", test("test_a", "D1, R1"), ""},
		{"a part of a requirement", "tests/test_a.py", test("test_a", "R1.a"), ""},
		{"a design", "tests/test_a.py", test("test_a", "D1"), first + one + "a. test_a (serves D1)"},
		{"a story and a use case", "tests/test_a.py", test("test_a", "S1, UC1"), first + one + "a. test_a (serves S1, UC1)"},
		{"nothing, beside one that does", "tests/test_a.py", test("test_a", "R1") + test("test_b", ""), "tests/test_a.py:6" + one + "a. test_b"},
		{"two of them", "tests/test_a.py", test("test_a", "D1") + test("test_b", ""),
			first + " 2 tests name no requirement\na. test_a (serves D1)\nb. test_b"},
		{"an ID that nobody has", "tests/test_a.py", test("test_a", "R77"), ""},
		{"an item of no kind", "tests/test_a.py", test("test_a", "X1"), ""},
		{"a use of a contract", "tests/test_a.py", test("test_a", "C01.u1"), ""},
		{"no line in the file", "tests/test_a.py", test("test_a", "") + test("test_b", ""), ""},
		{"a line above all of them", "tests/test_a.py", "# serves: R1\n\nimport fee\n\n\n" + test("test_a", "") + test("test_b", ""), ""},
		{"more than the letters", "tests/test_a.py", many.String(), parts.String()},
		{"a helper", "tests/helper.py", "# serves: words\ndef make():\n    pass\n", ""},
		{"a language with no single tests", "tests/fee.rs", "// serves: D1\nfn max() {}\n", "tests/fee.rs:0" + one + "a. fee.rs (serves D1)"},
	} {
		g := graphOf(map[string]string{"docs/requirements.md": pageOfAll, "docs/design/D1.md": chainDes, c.path: c.code,
			"docs/stories.md": "- S1: a driver parks\n", "docs/use-cases.md": useCases, "docs/marks.md": "| ID | Mark |\n|---|---|\n| X1 | one |\n"})
		if got := foundBy(testsWithoutRequirement(g)); got != c.want {
			t.Errorf("%s\n got  %q\n want %q", c.name, got, c.want)
		}
	}
}

// F57.a: a requirement that no design, no code and no test serves yet is no finding: a gate asks for what is due.
func TestARequirementAloneIsNoFinding(t *testing.T) {
	w := newOwned(t, map[string]string{"docs/requirements.md": "- R1: one\n- R2: two\n", "a.py": "# serves: R1\n",
		"modules.yaml": "format: modules/1\nmodule: []\n"})
	if got := w.open(); len(got) != 0 {
		t.Errorf("open %v", got)
	}
	if got := w.tree(); len(got) != 0 {
		t.Errorf("a check of the tree gives %v", got)
	}
}

// The findings of the graph open and close in the background, with no command, and se check --all gives the same ones. A
// rule that is off keeps none.
func TestTheWarningGoesWithItsCause(t *testing.T) {
	const page = "- R1: one\n- R2: two\n"
	const bare = "# serves: R1\ndef test_a():\n    pass\n\n\ndef test_b():\n    pass\n"
	w := newOwned(t, map[string]string{"docs/requirements.md": page, "docs/end.md": "A.\n", "tests/test_a.py": bare,
		"modules.yaml": "format: modules/1\nmodule: []\n"})
	both := testRule + " tests/test_a.py"
	want := func(when string, want ...string) {
		t.Helper()
		if got := w.open(); !slices.Equal(got, want) {
			t.Errorf("%s: open %v; want %v", when, got, want)
		}
		if got := w.tree(); !slices.Equal(got, want) {
			t.Errorf("%s: a check of the tree gives %v; want %v", when, got, want)
		}
		if a := Check(w.x, []string{"--all"}); strings.Contains(a.Result, testRule) != slices.Contains(want, both) {
			t.Errorf("%s: se check --all\n%s\nwant %v", when, a.Result, want)
		}
	}
	want("at the start", both)
	w.edit("tests/test_a.py", strings.Replace(bare, "def test_b", "# serves: R2\ndef test_b", 1))
	want("the ID is there")
	w.edit("tests/test_a.py", bare)
	want("and goes", both)
	w.edit("se.yaml", "rule."+testRule+".level: error\n")
	want("the level of the project", both)
	if o, _ := Open(w.x); len(o.Findings) != 1 || o.Findings[0].Severity != "error" {
		t.Errorf("the level of the project: %+v", o.Findings)
	}
	w.edit("se.yaml", "rule."+testRule+".on: false\n")
	want("the rule off")
	w.edit("se.yaml", "{}\n")
	want("on again", both)
	w.edit("tests/test_a.py", "")
	want("the file goes")
}

// An edit that alters no finding of the graph writes the open findings once, for the file itself.
func TestTheGraphWritesOnlyWhatChanged(t *testing.T) {
	w := newOwned(t, map[string]string{"docs/requirements.md": "- R1: one\n- R2: two\n", "a.py": "# serves: R1\nx = 1\n"})
	for _, c := range []struct {
		text   string
		writes int
	}{{"# serves: R1\nx = 2\n", 1}, {"# serves: R2\nx = 2\n", 1}} {
		was := w.reads.updates.Load()
		w.put("a.py", c.text)
		w.waits(true)
		if n := int(w.reads.updates.Load() - was); n != c.writes {
			t.Errorf("%q: %d writes of the open findings; want %d", c.text, n, c.writes)
		}
	}
}

// The start wakes the owner twice, and on a slow machine its second look can still run when an edit comes. The edit writes the open
// findings once all the same.
func TestAnEditDuringALookWritesOnce(t *testing.T) {
	w := newOwned(t, map[string]string{"docs/requirements.md": "- R1: one\n- R2: two\n", "a.py": "# serves: R1\nx = 1\n"})
	began, once := make(chan struct{}), sync.Once{}
	hold := func() {
		once.Do(func() {
			close(began)
			for from := w.x.Clock.Now(); w.x.Clock.Now().Sub(from) < allWait && w.stood.Load() < 10; {
				time.Sleep(time.Millisecond)
			}
		})
	}
	w.git.read.Store(&hold)
	w.o.nudge()
	<-began
	was := w.reads.updates.Load()
	w.put("a.py", "# serves: R1\nx = 2\n")
	w.waits(true)
	if n := w.reads.updates.Load() - was; n != 1 {
		t.Errorf("%d writes of the open findings; want 1", n)
	}
}

// F31.e, trc-001: beside an ID that is known, each unknown one is named, once for the file. An item in the backlog is
// known, and so is a part of an item without parts. An ID of a kind that the project does not hold is silent.
func TestEachUnknownIDIsNamed(t *testing.T) {
	seed := map[string]string{
		"reqs/R1.md": "---\nid: R1\nkind: requirement\n---\n\nIt pumps.\n",
		"reqs/R2.md": "---\nid: R2\nkind: requirement\nstate: backlogged\n---\n",
		"reqs/R3.md": "---\nid: R3\nkind: requirement\n---\n\nIt does:<br>a. Pump: it pumps.<br>b. Stop: it stops.\n",
	}
	for i, c := range []struct{ serves, want string }{
		{"R1", ""},
		{"R1, R12", "traces to R12, and no item has the ID R12"},
		{"R12, R1, R13, R12", "traces to R12, R13, and no item has the IDs R12, R13"},
		{"R1, R2", ""},
		{"R1, R1.a", ""},
		{"R1, R3.b", ""},
		{"R1, R3.f", "traces to R3.f, and no item has the ID R3.f"},
		{"R1, DEC-U81", ""},
		{"R1, C01.u7", ""},
		{"R1, the pump", ""},
	} {
		p := "design/D" + itoa(i+1) + ".md"
		seed[p] = "---\nid: D" + itoa(i+1) + "\nkind: element\nserves: [" + c.serves + "]\n---\n"
		x := ruleWorld(t, seed)
		want := c.want
		if want != "" {
			want = "chk-028:" + p + ": " + want
		}
		if got := rulesOf(t, x, p); got != want {
			t.Errorf("%s\n got  %s\n want %s", c.serves, got, want)
		}
	}
	seed["pump.py"] = "# serves: R1, R12\n"
	if got := rulesOf(t, ruleWorld(t, seed), "pump.py"); got != "chk-028:pump.py: serves R12, and no item has the ID R12" {
		t.Errorf("code: %s", got)
	}
}

// F31.e: the finding of an unknown ID goes when an item takes the ID, and it comes with the first item of its kind.
func TestAnUnknownIDFollowsTheItems(t *testing.T) {
	w := newOwned(t, map[string]string{"docs/end.md": "A.\n", "docs/a.md": "---\nid: S1\nkind: story\n---\n", "a.py": "# serves: S1, F12\n"})
	for _, c := range []struct {
		when, path, text string
		open             bool
	}{
		{"no item of the kind", "docs/end.md", "B.\n", false},
		{"the first one", "docs/end.md", "---\nid: F1\nkind: story\n---\n", true},
		{"the one it names", "docs/f.md", "---\nid: F12\nkind: story\n---\n", false},
		{"which goes", "docs/f.md", "", true},
		{"and the kind goes", "docs/end.md", "B.\n", false},
	} {
		w.edit(c.path, c.text)
		if got := slices.Contains(w.open(), "chk-028 a.py"); got != c.open {
			t.Errorf("%s: %v", c.when, w.open())
		}
	}
}

// sampleProject is the parking fee project (chain) with a test in Go: a person can read it whole.
func sampleProject(t *testing.T) (x sio.IO, write func(p, text string)) {
	x, write, commit := chain(t)
	x.Calls["E7.holds"] = func(sio.IO, json.RawMessage) (any, error) { return map[string]string{}, nil }
	write("exit/exit_test.go", "package exit\n\n// serves: R3\nfunc TestLostTicket(t *testing.T) { lost(t) }\n")
	commit("the exit")
	return x, write
}

// F31.b, "Inspection of a traced sample project": se trace of each requirement shows the design branch and the test branch.
// A person inspects the file testdata/trace-of-the-sample.txt.
func TestASampleProjectShowsBothBranches(t *testing.T) {
	x, _ := sampleProject(t)
	var got strings.Builder
	for _, id := range []string{"R1", "R2", "R3"} {
		a := Trace(x, []string{id})
		if a.Kind != cli.Done {
			t.Fatalf("%s: %+v", id, a)
		}
		got.WriteString("$ se trace " + id + "\n" + a.Result + "\n\n")
	}
	sameAsFile(t, "testdata/trace-of-the-sample.txt", got.String())
}

// sameAsFile compares got with the file; se test --update writes it.
func sameAsFile(t *testing.T, p, got string) {
	t.Helper()
	if golden.Renew() {
		if err := os.WriteFile(p, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.ReplaceAll(string(b), "\r\n", "\n"); got != want {
		t.Errorf("got\n%s\nwant\n%s\nremedy: %s", got, want, golden.Remedy(t))
	}
}

// F31.a: se check --trace names each design item with the requirements it serves, and no list of what serves nothing.
func TestTraceListsWhatEachDesignItemServes(t *testing.T) {
	x, write := sampleProject(t)
	write("docs/design/D2.md", "---\nid: D2\nkind: element\nserves: [D1]\n---\n\nThe table of the fees.\n")
	write("docs/design/D3.md", "---\nid: D3\nkind: element\nserves: [UC2]\n---\n\nThe desk.\n")
	if a := Check(x, []string{"--all"}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	a := Check(x, []string{"--trace"}).Result
	want := `what each design item serves:
  D1 (docs/design/D1.md): R1, R2
  D2 (docs/design/D2.md): R1, R2
  D3 (docs/design/D3.md): no requirement`
	if !strings.HasSuffix(a, want) {
		t.Errorf("got\n%s\nwant at its end\n%s", a, want)
	}
	if a := Check(x, []string{"--trace", "R1"}).Result; strings.Contains(a, "what each design item") {
		t.Errorf("one named requirement: %s", a)
	}
	write("sunday.py", "def sunday(): return 0\n")
	Check(x, []string{"--all"})
	if a := Check(x, []string{"--trace"}).Result; !strings.HasSuffix(a, "1 link is missing upwards: se status S lists them") {
		t.Errorf("the last line:\n%s", a)
	}
}

// F31.c: an untraced file and an untraced test stand under S once each, and the count of S is the number of things listed.
func TestStatusListsTheSpecificationIssues(t *testing.T) {
	w := newOwned(t, map[string]string{"docs/requirements.md": "- R1: one\n", "docs/design/D1.md": "---\nid: D1\nkind: element\nserves: [R1]\n---\n",
		"tools/clean.py": "def clean():\n    pass\n", "tests/test_a.py": "# serves: D1\ndef test_lost():\n    pass\n\n\ndef test_free():\n    pass\n",
		"a.py": "# serves: R1\n", "modules.yaml": "format: modules/1\nmodule: []\n"})
	want := func(when string, orphans ...string) {
		t.Helper()
		v, err := w.x.Hub.Port("work")
		if err != nil {
			t.Fatal(err)
		}
		tr, err := v.Read(TraceName)
		if err != nil || len(tr.Messages) != 1 {
			t.Fatalf("%s: %v %+v", when, err, tr)
		}
		got := slices.Clone(tr.Messages[0].(*msg.Trace).Orphans)
		slices.Sort(got)
		if !slices.Equal(got, orphans) {
			t.Errorf("%s: orphans %v; want %v", when, got, orphans)
		}
		n := 0
		o, _ := Open(w.x)
		for _, f := range o.Findings {
			if f.Rule == testRule {
				n += strings.Count(f.Cause, "\n")
			} else {
				n++
			}
		}
		if counts, _ := wstate.Counts(tr); counts["S"] != n {
			t.Errorf("%s: S is %v; %d things are listed", when, counts["S"], n)
		}
	}
	want("at the start", "tests/test_a.py::test_free", "tests/test_a.py::test_lost", "tools/clean.py")
	w.edit("tools/clean.py", "# serves: R1\ndef clean():\n    pass\n")
	want("the file names its requirement", "tests/test_a.py::test_free", "tests/test_a.py::test_lost")
	w.edit("tools/other.py", "x = 1\n")
	want("a file with no node", "tests/test_a.py::test_free", "tests/test_a.py::test_lost", "tools/other.py")
	w.edit("se.yaml", "rule."+testRule+".on: false\n")
	want("the rule off", "tools/other.py")
}

// F57.a: what only looks like a requirement is none. A decision whose title speaks of requirements names no list of them; the
// page of a decision matrix restates what its options are judged by; and a row that begins with "Backlogged:" is out of the
// work, as an item with state: backlogged, but its ID is known.
func TestWhatIsNoRequirement(t *testing.T) {
	fs := map[string]string{
		"docs/requirements.md": "| ID | Requirement |\n|---|---|\n| F1 | It pumps. |\n| F2 | Backlogged: not defined yet. It shines. |\n| F3 | A backlogged: word inside. |\n",
		"docs/records.md":      "# Records\n\n### DEC-U38 Time in the requirements\n\n- **Change:** none.\n",
		"docs/pugh.md":         "# Matrix\n\n```pugh\noptions: []\n```\n\n## Requirements\n\n| # | Requirement |\n|---|---|\n| R1 | Hot swap |\n",
		"pump.py":              "# serves: F1\n",
	}
	var ids []string
	for _, n := range graphOf(fs).nodes {
		if n.Kind == items.KindRequirement {
			ids = append(ids, n.ID)
		}
	}
	if got := strings.Join(ids, " "); got != "F1 F3" {
		t.Errorf("the requirements: %s", got)
	}
	fs["light.py"] = "# serves: F1, F2\n"
	if got := rulesOf(t, ruleWorld(t, fs), "light.py"); got != "" {
		t.Errorf("a link into the backlog: %s", got)
	}
}

// A requirement that every package meets stands in the list cross_cutting of the plan, a packages.yaml in any folder, and
// se trace says where it stands.
func TestWhatEveryPackageMeets(t *testing.T) {
	const plan = "groups: {}\ncross_cutting: [C5, C12]\n"
	w := newOwned(t, map[string]string{"docs/requirements.md": "- R1: one\n- C5: two\n- C12: three\n", "a.py": "# serves: R1\n", "plan/packages.yaml": plan,
		"modules.yaml": "format: modules/1\nmodule: []\n"})
	if a := Trace(w.x, []string{"C12"}).Result; !strings.Contains(a, "plan        plan/packages.yaml: serves C12") {
		t.Errorf("se trace C12:\n%s", a)
	}
}
