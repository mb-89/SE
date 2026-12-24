package checks

import (
	"encoding/json"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"se/internal/checks/itemlist"
	"se/internal/checks/store"
	"se/internal/checks/trace"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/items"
	"se/internal/testkit/golden"
)

// graphOf gives the graph of the files.
func graphOf(fs map[string]string) *trace.Graph {
	var ns []trace.Node
	for p, s := range fs {
		ns = append(ns, trace.NodesOf(p, []byte(s), nil)...)
	}
	return trace.NewGraph(ns)
}

// foundBy gives "path:line cause" of each finding.
func foundBy(fs []store.Finding) string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Path+":"+strconv.Itoa(f.Line)+" "+f.Cause)
	}
	return strings.Join(out, "; ")
}

const pageOfAll = "# Requirements\n\n- R1: a day costs at most 15 euros<br>a. Cap: one<br>b. Day: two\n- R2: the first hour is free\n"

// F31.b, trace.test-not-requirement: what a test names, and whether that is a finding. One finding for a file, at the first
// such test.
func TestATestThatNamesNoRequirementWarns(t *testing.T) {
	test := func(name, serves string) string {
		out := "def " + name + "():\n    pass\n\n\n"
		if serves != "" {
			out = "# serves: " + serves + "\n" + out
		}
		return out
	}
	const one, first = ": 1 test names no requirement: ", "tests/test_a.py:1 tests/test_a.py"
	for _, c := range []struct{ name, path, code, want string }{
		{"a requirement", "tests/test_a.py", test("test_a", "R1"), ""},
		{"a requirement and a design", "tests/test_a.py", test("test_a", "D1, R1"), ""},
		{"a part of a requirement", "tests/test_a.py", test("test_a", "R1.a"), ""},
		{"a design", "tests/test_a.py", test("test_a", "D1"), first + one + "test_a (serves D1)"},
		{"a story and a use case", "tests/test_a.py", test("test_a", "S1, UC1"), first + one + "test_a (serves S1, UC1)"},
		{"nothing, beside one that does", "tests/test_a.py", test("test_a", "R1") + test("test_b", ""), "tests/test_a.py:6 tests/test_a.py" + one + "test_b"},
		{"an ID that nobody has", "tests/test_a.py", test("test_a", "R77"), ""},
		{"an item of no kind", "tests/test_a.py", test("test_a", "X1"), ""},
		{"a use of a contract", "tests/test_a.py", test("test_a", "C01.u1"), ""},
		{"no line in the file", "tests/test_a.py", test("test_a", "") + test("test_b", ""), ""},
		{"a line above all of them", "tests/test_a.py", "# serves: R1\n\nimport fee\n\n\n" + test("test_a", "") + test("test_b", ""), ""},
		{"more than three", "tests/test_a.py", test("test_a", "D1") + test("test_b", "") + test("test_c", "") + test("test_d", "") + test("test_e", "R1"),
			first + ": 4 tests name no requirement: test_a (serves D1), test_b, test_c and 1 more"},
		{"a helper", "tests/helper.py", "# serves: words\ndef make():\n    pass\n", ""},
		{"a language with no single tests", "tests/fee.rs", "// serves: D1\nfn max() {}\n", "tests/fee.rs:0 tests/fee.rs" + one + "fee.rs (serves D1)"},
	} {
		g := graphOf(map[string]string{"docs/requirements.md": pageOfAll, "docs/design/D1.md": chainDes, c.path: c.code,
			"docs/stories.md": "- S1: a driver parks\n", "docs/use-cases.md": useCases, "docs/marks.md": "| ID | Mark |\n|---|---|\n| X1 | one |\n"})
		if got := foundBy(trace.TestsWithoutRequirement(g)); got != c.want {
			t.Errorf("%s\n got  %s\n want %s", c.name, got, c.want)
		}
	}
}

// F57.a, trace.unserved: a design, code or a test serves a requirement, also by a part of it; a requirement and a story do
// not. Nothing is told before the first one is served, and a page has one finding.
func TestARequirementThatNothingServes(t *testing.T) {
	const code = "# serves: R1\ndef fee(h): return 1\n"
	for _, c := range []struct {
		name string
		fs   map[string]string
		want string
	}{
		{"nothing serves any", map[string]string{}, ""},
		{"code serves one", map[string]string{"fee.py": code}, "docs/requirements.md:4 docs/requirements.md: 1 requirement has no design, no code and no test: R2"},
		{"a design serves the other", map[string]string{"fee.py": code, "docs/design/D2.md": "---\nid: D2\nkind: element\nserves: [R2]\n---\n"}, ""},
		{"a test of a part", map[string]string{"tests/test_a.py": "# serves: R1.a\ndef test_a():\n    pass\n", "b.py": "# serves: R2\n"}, ""},
		{"only a requirement names it", map[string]string{"fee.py": code, "reqs/R9.md": "---\nid: R9\nkind: requirement\nserves: [R2]\n---\n", "x.py": "# serves: R9\n"},
			"docs/requirements.md:4 docs/requirements.md: 1 requirement has no design, no code and no test: R2"},
		{"in the backlog", map[string]string{"fee.py": code, "b.py": "# serves: R2\n", "reqs/R8.md": "---\nid: R8\nkind: requirement\nstate: backlogged\n---\n"}, ""},
		{"many on a page", map[string]string{"fee.py": code, "b.py": "# serves: R2\n", "docs/more-requirements.md": "- R3: a\n- R4: b\n- R5: c\n- R6: d\n"},
			"docs/more-requirements.md:1 docs/more-requirements.md: 4 requirements have no design, no code and no test: R3, R4, R5 and 1 more"},
	} {
		c.fs["docs/requirements.md"] = pageOfAll
		if got := foundBy(trace.Unserved(graphOf(c.fs))); got != c.want {
			t.Errorf("%s\n got  %s\n want %s", c.name, got, c.want)
		}
	}
}

// The findings of the graph open and close in the background, with no command, and se check --all gives the same ones. A
// rule that is off keeps none.
func TestTheWarningGoesWithItsCause(t *testing.T) {
	const page = "- R1: one\n- R2: two\n"
	const bare = "# serves: R1\ndef test_a():\n    pass\n\n\ndef test_b():\n    pass\n"
	w := newOwned(t, map[string]string{"docs/requirements.md": page, "docs/end.md": "A.\n", "tests/test_a.py": bare,
		"modules.yaml": "format: modules/1\nmodule: []\n"})
	both := []string{trace.TestRule + " tests/test_a.py", trace.ServedRule + " docs/requirements.md"}
	want := func(when string, want ...string) {
		t.Helper()
		if got := w.open(); !slices.Equal(got, want) {
			t.Errorf("%s: open %v; want %v", when, got, want)
		}
		if got := w.tree(); !slices.Equal(got, want) {
			t.Errorf("%s: a check of the tree gives %v; want %v", when, got, want)
		}
		if a := Check(w.x, []string{"--all"}); strings.Contains(a.Result, trace.TestRule) != slices.Contains(want, both[0]) || strings.Contains(a.Result, trace.ServedRule) != slices.Contains(want, both[1]) {
			t.Errorf("%s: se check --all\n%s\nwant %v", when, a.Result, want)
		}
	}
	want("at the start", both...)
	w.edit("tests/test_a.py", strings.Replace(bare, "def test_b", "# serves: R2\ndef test_b", 1))
	want("the ID is there")
	w.edit("tests/test_a.py", bare)
	want("and goes", both...)
	w.edit("se.yaml", "rule."+trace.TestRule+".level: \"off\"\nrule."+trace.ServedRule+".level: error\n")
	want("one rule off", both[1])
	if o, _ := store.Open(w.x); len(o.Findings) != 1 || o.Findings[0].Severity != "error" {
		t.Errorf("the level of the project: %+v", o.Findings)
	}
	w.edit("se.yaml", "{}\n")
	want("on again", both...)
	w.edit("tests/test_a.py", "")
	want("the file goes") // and no requirement is served any more
}

// An edit that alters no finding of the graph writes the open findings once, for the file itself.
func TestTheGraphWritesOnlyWhatChanged(t *testing.T) {
	w := newOwned(t, map[string]string{"docs/requirements.md": "- R1: one\n- R2: two\n", "a.py": "# serves: R1\nx = 1\n"})
	for _, c := range []struct {
		text   string
		writes int
	}{{"# serves: R1\nx = 2\n", 1}, {"# serves: R2\nx = 2\n", 2}} {
		was := w.reads.updates.Load()
		w.edit("a.py", c.text)
		if n := int(w.reads.updates.Load() - was); n != c.writes {
			t.Errorf("%q: %d writes of the open findings; want %d", c.text, n, c.writes)
		}
	}
}

// F31.e, chk-028: beside an ID that is known, each unknown one is named, once for the file. An item in the backlog is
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
		p := "design/D" + strconv.Itoa(i+1) + ".md"
		seed[p] = "---\nid: D" + strconv.Itoa(i+1) + "\nkind: element\nserves: [" + c.serves + "]\n---\n"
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
		a := itemlist.Trace(x, []string{id})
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

// F31.a, F31.c: se check --trace names each design item with the requirements it serves, and once each file and test that
// serves nothing.
// serves: F31.a, F31.c
func TestTraceListsWhatEachPartServes(t *testing.T) {
	x, write := sampleProject(t)
	write("docs/design/D2.md", "---\nid: D2\nkind: element\nserves: [D1]\n---\n\nThe table of the fees.\n")
	write("docs/design/D3.md", "---\nid: D3\nkind: element\nserves: [UC2]\n---\n\nThe desk.\n")
	write("sunday.py", "def sunday(): return 0\n")
	write("tests/test_fee.py", chainTst+"\n\ndef test_sunday():\n    assert sunday() == 0\n")
	if a := Check(x, []string{"--all"}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	a := Check(x, []string{"--trace"}).Result
	want := `what each design item serves:
  D1 (docs/design/D1.md): R1, R2
  D2 (docs/design/D2.md): R1, R2
design items that reach no requirement: D3
what serves only one requirement:
  R1: test_max
  R2: test_free
  R3: TestLostTicket, test_lost
serves nothing:
  sunday.py has no serves line
  tests/test_fee.py: 1 test names no requirement: test_sunday`
	if !strings.HasSuffix(a, want) {
		t.Errorf("got\n%s\nwant at its end\n%s", a, want)
	}
	if a := Check(x, []string{"--trace", "R1"}).Result; strings.Contains(a, "what each design item") {
		t.Errorf("one named requirement: %s", a)
	}
	x.Files.(*files.Fake).Delete("sunday.py")
	Check(x, []string{"--all"})
	if a := Check(x, []string{"--trace"}).Result; strings.Contains(a, "sunday.py") {
		t.Errorf("the file is gone: %s", a)
	}
}

// F31.d: what serves only one requirement is what nothing needs once that requirement goes. A design item that serves two is
// not in the list, also when it names one of them twice.
func TestSoleUse(t *testing.T) {
	x, write := sampleProject(t)
	write("docs/design/D2.md", "---\nid: D2\nkind: element\nserves: [R3, R3]\n---\n\nThe desk.\n")
	write("desk.py", "# serves: D2\n")
	if a := Check(x, []string{"--trace"}).Result; !strings.Contains(a, "\nwhat serves only one requirement:\n  R1: test_max\n  R2: test_free\n  R3: D2, desk.py, TestLostTicket, test_lost") {
		t.Errorf("got\n%s", a)
	}
	write("docs/requirements.md", "# Requirements\n\n- R1: a day costs at most 15 euros\n- R2: the first hour is free\n")
	a := Check(x, []string{"--trace"}).Result
	if strings.Contains(a, "  R3: ") {
		t.Errorf("R3 is gone: %s", a)
	}
	for _, name := range []string{"D2", "desk.py", "TestLostTicket", "test_lost"} {
		if _, free, _ := strings.Cut(a, "no requirement needs any more:"); !strings.Contains(free, name) {
			t.Errorf("%s served only R3, which is gone: %s", name, a)
		}
	}
}

// F57.a: what only looks like a requirement is none. A decision whose title speaks of requirements names no list of them; the
// page of a decision matrix restates what its options are judged by; and a row that begins with "Backlogged:" is out of the
// work, as an item with state: backlogged, but its ID is known.
func TestWhatIsNoRequirementForTheGraph(t *testing.T) {
	fs := map[string]string{
		"docs/requirements.md": "| ID | Requirement |\n|---|---|\n| F1 | It pumps. |\n| F2 | Backlogged: not defined yet. It shines. |\n| F3 | A backlogged: word inside. |\n",
		"docs/records.md":      "# Records\n\n### DEC-U38 Time in the requirements\n\n- **Change:** none.\n",
		"docs/pugh.md":         "# Matrix\n\n```pugh\noptions: []\n```\n\n## Requirements\n\n| # | Requirement |\n|---|---|\n| R1 | Hot swap |\n",
		"pump.py":              "# serves: F1\n",
	}
	if got := foundBy(trace.Unserved(graphOf(fs))); got != "docs/requirements.md:5 docs/requirements.md: 1 requirement has no design, no code and no test: F3" {
		t.Error(got)
	}
	fs["light.py"] = "# serves: F1, F2\n"
	if got := rulesOf(t, ruleWorld(t, fs), "light.py"); got != "" {
		t.Errorf("a link into the backlog: %s", got)
	}
}

// F57.a: a requirement that every package meets stands in the list cross_cutting of the plan, a packages.yaml in any folder.
// The background follows the list, and se trace says where it stands.
func TestWhatEveryPackageMeets(t *testing.T) {
	const plan = "groups: {}\ncross_cutting: [C5, C12]\n"
	w := newOwned(t, map[string]string{"docs/requirements.md": "- R1: one\n- C5: two\n- C12: three\n", "a.py": "# serves: R1\n", "plan/packages.yaml": plan,
		"modules.yaml": "format: modules/1\nmodule: []\n"})
	for _, c := range []struct{ text, want string }{{"", ""}, {"cross_cutting: [C5]\n", trace.ServedRule + " docs/requirements.md"},
		{"cross_cutting: [\n", trace.ServedRule + " docs/requirements.md"}, {plan, ""}} {
		if c.text != "" {
			w.edit("plan/packages.yaml", c.text)
		}
		if got := strings.Join(w.open(), ", "); got != c.want {
			t.Errorf("%q: open %q; want %q", c.text, got, c.want)
		}
		if got := strings.Join(w.tree(), ", "); got != c.want {
			t.Errorf("%q: a check of the tree gives %q; want %q", c.text, got, c.want)
		}
	}
	if a := itemlist.Trace(w.x, []string{"C12"}).Result; !strings.Contains(a, "plan        plan/packages.yaml: serves C12") {
		t.Errorf("se trace C12:\n%s", a)
	}
}

// F31.b: a module is the trace of its tests. So a test with no line warns only outside of one, also beside a test that has one.
// A test that names a requirement whose ID a contract has too is fine.
func TestAModuleIsTheTraceOfItsTests(t *testing.T) {
	fs := map[string]string{"docs/requirements.md": "# Requirements\n\n- R1: a day costs at most 15 euros\n",
		"m/a_test.go": "package m\n\n// serves: R1\nfunc TestA(t *testing.T) {}\n\nfunc TestB(t *testing.T) {}\n"}
	g := graphOf(fs)
	if got := trace.TestsWithoutRequirement(g); len(got) != 1 {
		t.Errorf("outside a module: %+v; want TestB", got)
	}
	g.InModule = func(p string) bool { return strings.HasPrefix(p, "m/") }
	if got := trace.TestsWithoutRequirement(g); len(got) != 0 {
		t.Errorf("in a module: %+v; want none", got)
	}
	g = trace.NewGraph(append(g.Nodes, trace.Node{ID: "R1", Kind: items.KindDesign, Path: "ch6/contracts.md"}))
	if got := trace.TestsWithoutRequirement(g); len(got) != 1 || strings.Contains(got[0].Cause, "TestA") {
		t.Errorf("an ID of two items: %+v; want TestB alone", got)
	}
}

// F31.a: an ID that a note names too is the item with a file of its own, whatever the paths are.
func TestTheItemWithItsOwnFileWins(t *testing.T) {
	g := graphOf(map[string]string{"a/design/note.md": "---\nid: N1\n---\n\n## Requirements\n\n- C10: JSON only where a protocol requires it\n",
		"requirements/C10.md": "---\nid: C10\ntemplate: requirement\nkind: constraint\ntitle: One data language\n---\n"})
	if i, _, ok := g.Find("C10"); !ok || g.Nodes[i].Path != "requirements/C10.md" {
		t.Errorf("C10 is at %+v", g.Nodes)
	}
}
