package trace

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"se/internal/checks/finds"
	"se/internal/items"
)

// graphOf gives the graph of the files.
func graphOf(fs map[string]string) *Graph {
	var ns []Node
	for p, s := range fs {
		ns = append(ns, NodesOf(p, []byte(s), nil)...)
	}
	return NewGraph(ns)
}

// foundBy gives "path:line cause" of each finding.
func foundBy(fs []finds.Finding) string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Path+":"+strconv.Itoa(f.Line)+" "+f.Cause)
	}
	return strings.Join(out, "; ")
}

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
		g := graphOf(map[string]string{"docs/requirements.md": pageOfAll, "docs/design/D1.md": aDes, c.path: c.code,
			"docs/stories.md": "- S1: a driver parks\n", "docs/use-cases.md": "# Use cases\n\n## UC1 Park for a day\n\nThe driver parks for a day and pays at most 15 euros.\n\n## UC2 Lose the ticket\n\nThe driver has no ticket and pays a flat fee.\n", "docs/marks.md": "| ID | Mark |\n|---|---|\n| X1 | one |\n"})
		if got := foundBy(testsWithoutRequirement(g)); got != c.want {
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
		if got := foundBy(Unserved(graphOf(c.fs))); got != c.want {
			t.Errorf("%s\n got  %s\n want %s", c.name, got, c.want)
		}
	}
}

// F31.b: a module is the trace of its tests. So a test with no line warns only outside of one, also beside a test that has one.
// A test that names a requirement whose ID a contract has too is fine.
func TestAModuleIsTheTraceOfItsTests(t *testing.T) {
	fs := map[string]string{"docs/requirements.md": "# Requirements\n\n- R1: a day costs at most 15 euros\n",
		"m/a_test.go": "package m\n\n// serves: R1\nfunc TestA(t *testing.T) {}\n\nfunc TestB(t *testing.T) {}\n"}
	g := graphOf(fs)
	if got := testsWithoutRequirement(g); len(got) != 1 {
		t.Errorf("outside a module: %+v; want TestB", got)
	}
	g.InModule = func(p string) bool { return strings.HasPrefix(p, "m/") }
	if got := testsWithoutRequirement(g); len(got) != 0 {
		t.Errorf("in a module: %+v; want none", got)
	}
	g = NewGraph(append(g.Nodes, Node{ID: "R1", Kind: items.KindDesign, Path: "ch6/contracts.md"}))
	if got := testsWithoutRequirement(g); len(got) != 1 || strings.Contains(got[0].Cause, "TestA") {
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

// F37.d: what is in the list. R4 is gone, and R1 is there.
func TestWhatNothingNeedsAnyMore(t *testing.T) {
	test := func(name, serves string) string {
		return "# serves: " + serves + "\ndef " + name + "():\n    pass\n\n\n"
	}
	for _, c := range []struct {
		name string
		fs   map[string]string
		want string
	}{
		{"down the chain", map[string]string{"d/D4.md": design("D4", "R4"), "fee.py": "# serves: D4\n", "tests/test_f.py": test("test_f", "R4")},
			"D4 (d/D4.md) names R4, which is gone | fee.py names D4, which nothing needs any more | tests/test_f.py names R4, which is gone"},
		{"one live link", map[string]string{"d/D4.md": design("D4", "R4, R1"), "fee.py": "# serves: D4\n"}, ""},
		{"a link to a module or into the backlog", map[string]string{"a.py": "# serves: R4, pump\n", "b.py": "# serves: R4, R8\n"}, ""},
		{"a use of a contract", map[string]string{"a.py": "# serves: R4, C01.u1\n"}, ""},
		{"no link at all", map[string]string{"d/D4.md": "---\nid: D4\nkind: element\n---\n", "fee.py": "x = 1\n"}, ""},
		{"two that name each other", map[string]string{"d/D5.md": design("D5", "D6"), "d/D6.md": design("D6", "D5")}, ""},
		{"a requirement and a use case", map[string]string{"reqs/R9.md": "---\nid: R9\nkind: requirement\nserves: [R4]\n---\n",
			"uc/UC9.md": "---\nid: UC9\nkind: use-case\nserves: [R4]\n---\n"}, ""},
		{"an item of no kind", map[string]string{"m.md": "| ID | Mark | Serves |\n|---|---|---|\n| X1 | one | R4 |\n"}, ""},
		{"a plan", map[string]string{"packages.yaml": "cross_cutting: [R4]\n"}, ""},
		{"one test of a file", map[string]string{"tests/test_f.py": test("test_f", "R1") + test("test_g", "R4")},
			"test_g (tests/test_f.py:6) names R4, which is gone; the file stays"},
		{"every test of a file", map[string]string{"tests/test_f.py": test("test_f", "R4") + test("test_g", "R5")},
			"tests/test_f.py names R4, R5, which are gone"},
		{"a row of a page", map[string]string{"docs/design.md": "# Design\n\nHow it works.\n\n- D7: a pump (serves R4)\n"},
			"D7 (docs/design.md:5) names R4, which is gone; the file stays"},
		{"a part of an item that is gone", map[string]string{"d/D1.md": "---\nid: DEC-1\nkind: element\nserves: [R4]\n---\n\n## DEC-A2 Below\n\nText.\n"},
			"DEC-1 (d/D1.md:7) names R4, which is gone; the file stays"},
	} {
		c.fs["docs/requirements.md"] = "- R1: one\n"
		got := UnneededLines(Leftovers(goneGraph(c.fs, "R4", "R5")))
		if len(got) > 0 {
			got = got[1:]
		}
		if s := strings.ReplaceAll(strings.TrimSpace(strings.Join(got, "|")), "|  ", " | "); s != c.want {
			t.Errorf("%s\n got  %s\n want %s", c.name, s, c.want)
		}
	}
}

// goneGraph gives the graph of the files where the IDs gone are gone.
func goneGraph(fs map[string]string, gone ...string) *Graph {
	var all []Node
	for p, s := range fs {
		ns := NodesOf(p, []byte(s), nil)
		for i := range ns {
			for _, id := range ns[i].Names() {
				if CanGo(ns[i].Kind) && slices.Contains(gone, id) {
					ns[i].Gone = append(ns[i].Gone, id)
				}
			}
		}
		all = append(all, ns...)
	}
	return NewGraph(all)
}

func design(id, serves string) string {
	return "---\nid: " + id + "\nkind: element\nserves: [" + serves + "]\n---\n\nText.\n"
}

const aDes = "---\nid: D1\nkind: element\nserves: [R1, R2]\n---\n\nThe fee is a function of the hours, with a cap.\n"

const pageOfAll = "# Requirements\n\n- R1: a day costs at most 15 euros<br>a. Cap: one<br>b. Day: two\n- R2: the first hour is free\n"
