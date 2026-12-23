package checks

import (
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"
)

// The cases that a project keeps as JSON are tests of what they serve.

const feeCases = `[
 {
  "id": "fee.max",
  "serves": ["R1"],
  "status": "ready"
 },
 {"id": "S1.r1", "serves": ["S1.r1", "R2.a"], "status": "ready"}
]
`

// serves: F31.b
func TestTheTraceReadsCases(t *testing.T) {
	x, write, _ := fees(t, map[string]string{"tests/test_fee.py": "def test_max():\n    pass\n", "tests/cases/fee.json": feeCases},
		map[string]string{"tests/cases/fee.json::fee.max": "pass"})
	want(t, x, "one case passed", "R1 fine, R2 not run")
	a := Check(x, []string{"--trace"}).Result
	if !strings.Contains(a, "R2 not run (docs/requirements.md:4): no result of tests/cases/fee.json::S1.r1 for the files as they are now; remedy: se test --all") {
		t.Error(a)
	}
	if strings.Contains(a, "nothing in the project defines") { // the case S1.r1 defines the row of its story
		t.Error(a)
	}
	if got := Trace(x, []string{"fee.max"}).Result; !strings.HasPrefix(got, "tests/cases/fee.json::fee.max (test)") || !strings.Contains(got, "requirement R1") {
		t.Error(got)
	}
	// the text of a requirement changed after its case was written
	write("docs/requirements.md", strings.Replace(feeReq, "15", "20", 1))
	want(t, x, "a changed text", "R1 suspect, R2 not run")
	write("tests/cases/fee.json", strings.Replace(feeCases, `"serves": ["R1"]`, `"text": "20 euros", "serves": ["R1"]`, 1))
	want(t, x, "the case follows", "R1 fine, R2 not run")
}

// serves: F31.b
func TestOtherJSONIsNoCase(t *testing.T) {
	one := `[{"id": "a", "serves": ["R1"], "status": "ready"`
	for name, c := range map[string]struct {
		p, text string
		n       int
	}{
		"a case":                    {"se/tests/cases/a.json", one + "}]", 1},
		"outside a test folder":     {"src/a.json", one + "}]", 0},
		"planted data":              {"tests/testdata/a.json", one + "}]", 0},
		"an object":                 {"tests/a.json", `{"cases": ` + one + "}]}", 0},
		"another list":              {"tests/a.json", `["serves", 1, null]`, 0},
		"another type of the field": {"tests/a.json", `[{"id": 7, "serves": "R1", "status": "ready"}]`, 0},
		"no id":                     {"tests/a.json", `[{"serves": ["R1"], "status": "ready"}]`, 0},
		"it serves nothing":         {"tests/a.json", `[{"id": "a", "serves": [], "status": "ready"}]`, 0},
		"a judged case":             {"tests/a.json", `[{"id": "a", "serves": ["R1"], "status": "judged"}]`, 0},
		"not written yet":           {"tests/a.json", one + `, "run": {"call": "pending"}}]`, 0},
		"still to do":               {"tests/a.json", one + `, "todo": "later"}]`, 0},
		"no JSON":                   {"tests/a.json", one, 0},
	} {
		if got := nodesOf(c.p, []byte(c.text), nil); len(got) != c.n {
			t.Errorf("%s: %+v", name, got)
		}
	}
	ns := nodesOf("tests/a.json", []byte(feeCases), nil)
	if len(ns) != 2 || ns[0].Line != 2 || ns[1].Line != 7 {
		t.Errorf("the lines: %+v", ns)
	}
	if other := nodesOf("tests/a.json", []byte(strings.ReplaceAll(feeCases, "\n  ", "\n      ")), nil); len(other) != 2 || other[0].Hash != ns[0].Hash {
		t.Error("another indent is no change of a case")
	}
}

// F31.c: an ID that nothing defines is one line with its count, whatever number of tests names it.
// serves: F31.c
func TestUnknownIDsAreOneLine(t *testing.T) {
	x, _, _ := fees(t, map[string]string{"tests/cases/fee.json": `[
 {"id": "a", "serves": ["R1", "R9.v"], "status": "ready"},
 {"id": "b", "serves": ["R9.v"], "status": "ready"},
 {"id": "c", "serves": ["R2", "R8", "C19.u5"], "status": "ready"}
]`}, passes())
	var got []string
	for _, l := range strings.Split(Check(x, []string{"--trace"}).Result, "\n") {
		if strings.Contains(l, "nothing in the project defines") {
			got = append(got, l)
		}
	}
	if want := []string{"1 test names R8, which nothing in the project defines: tests/cases/fee.json::c",
		"2 tests name R9.v, which nothing in the project defines: tests/cases/fee.json::a, tests/cases/fee.json::b"}; !slices.Equal(got, want) {
		t.Errorf("got\n%s", strings.Join(got, "\n"))
	}
}

// The owner of the findings follows a file of cases as it follows code.
// serves: F31.b
func TestOwnerFollowsCases(t *testing.T) {
	w := newOwned(t, map[string]string{"docs/requirements.md": feeReq, "tests/cases/fee.json": feeCases})
	if got := Trace(w.x, []string{"R1"}).Result; !strings.Contains(got, "fee.max") {
		t.Fatal(got)
	}
	w.edit("tests/cases/fee.json", strings.Replace(feeCases, `["R1"]`, `["R2"]`, 1))
	if got := Trace(w.x, []string{"R1"}).Result; strings.Contains(got, "fee.max") {
		t.Error(got)
	}
}

// What only looks like a requirement is none: a decision whose title speaks of requirements, a row of the page of a decision
// matrix, and a row in the backlog.
// serves: F31.b
func TestWhatIsNoRequirement(t *testing.T) {
	var all []Node
	for p, s := range map[string]string{
		"docs/requirements.md": "| ID | Requirement |\n|---|---|\n| F1 | It pumps. |\n| F2 | Backlogged: not defined yet. |\n| F3 | A backlogged: word inside. |\n",
		"docs/records.md":      "# Records\n\n### DEC-U38 Time in the requirements\n\n- **Change:** none.\n",
		"docs/pugh.md":         "# Matrix\n\n```pugh\noptions: []\n```\n\n## Requirements\n\n| # | Requirement |\n|---|---|\n| R1 | Hot swap |\n",
	} {
		all = append(all, nodesOf(p, []byte(s), nil)...)
	}
	vs, _ := verdicts(newGraph(all), nil)
	var got []string
	for _, v := range vs {
		got = append(got, v.Req.ID)
	}
	if strings.Join(got, " ") != "F1 F3" {
		t.Error(got)
	}
}

// ownTrace is the trace of SE itself, read from its files.
func ownTrace(t *testing.T) *graph {
	t.Helper()
	top := os.DirFS("../../..")
	var all []Node
	err := fs.WalkDir(top, ".", func(p string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.IsDir() && p != "." && (strings.HasPrefix(d.Name(), ".") || slices.Contains([]string{"node_modules", "vendor"}, d.Name())):
			return fs.SkipDir
		case d.IsDir() || !hasNodes(p):
			return nil
		}
		b, err := fs.ReadFile(top, p)
		all = append(all, nodesOf(p, b, nil)...)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return newGraph(all)
}

// The trace of SE itself: each requirement with cases names one of them, and each other one a test that exists. Those of
// noTestYet are the gaps that are left, each with its reason.
// serves: F31.b, C12
func TestTheTraceOfSE(t *testing.T) {
	vs, _ := verdicts(ownTrace(t), nil)
	for id, test := range map[string]string{"F10": "se/tests/cases/RF.json::F10.v", "Q5": "se/tests/cases/RQ.json::Q5.v", "F1": "se/tests/cases/S1.json::S1.r1"} {
		i := slices.IndexFunc(vs, func(v ReqVerdict) bool { return v.Req.ID == id })
		if i < 0 || !slices.ContainsFunc(vs[i].Tests, func(s string) bool { return strings.HasPrefix(s, "se/tests/cases/") }) {
			t.Errorf("%s names no case, as %s", id, test)
		}
	}
	for _, v := range vs {
		if v.State == StateNoTest {
			t.Errorf("%s has no test", v.Req.ID)
		}
	}
}
