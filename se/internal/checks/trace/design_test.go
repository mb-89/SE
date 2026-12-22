package trace

import (
	"slices"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/msg/kit"
)

// T-1, the card's test: the same marks as the script tools/trace.py gave on this repository's data (D7); testdata holds its output.
func TestSameMarksAsTracePy(t *testing.T) {
	want := pyMarks(t, "testdata/trace-py.txt")
	diff(t, marks(Derive(pyNodes(t, "testdata/py"))), want)
}

// T-1: the same marks on a seeded copy of the data with a gap of every kind the script reports.
func TestSameMarksAsTracePySeeded(t *testing.T) {
	want := pyMarks(t, "testdata/trace-py-seeded.txt")
	if len(want) < 10 {
		t.Fatalf("the seeded output has %d marks; want a gap of every kind", len(want))
	}
	diff(t, marks(Derive(pyNodes(t, "testdata/py-seeded"))), want)
}

func item(path string, fields map[string]any, body string) *msg.Item {
	return &msg.Item{Type: "item", V: 1, Path: path, Template: "x/1", Hash: "h", Fields: fields, Body: body}
}

// T-2: an id written inline as a wiki link in the body is a link.
func TestInlineIdFound(t *testing.T) {
	ns := FromItems([]*msg.Item{
		item("r/F12.md", map[string]any{"id": "F12", "kind": "requirement"}, "Cold start."),
		item("d/D4.md", map[string]any{"id": "D4", "kind": "element"}, "The heater serves [[F12]] at start."),
	})
	r := Derive(ns)
	if got := r.Trace.Links["F12"]; !slices.Equal(got, []string{"D4"}) {
		t.Errorf("links of F12: %q; want [D4]", got)
	}
	if slices.ContainsFunc(r.Marks, func(m Mark) bool { return m.Rule == "unserved" || m.Rule == "orphan" }) {
		t.Errorf("marks: %+v; want no gap", r.Marks)
	}
}

func suspectsOf(t *testing.T, state string) map[string][]string {
	t.Helper()
	var items []*msg.Item
	for _, m := range kit.Load(t, "item/f12-with-two-suspects.yaml") {
		it := m.(*msg.Item)
		if it.Fields["id"] == "CR-2" {
			it.Fields["state"] = state
		}
		items = append(items, it)
	}
	return Derive(FromItems(items)).Trace.Suspects
}

// T-3: an open change request makes each item below what it touches a suspect.
func TestOpenRequestMakesDownstreamSuspect(t *testing.T) {
	if got := suspectsOf(t, "open"); !slices.Equal(got["F12"], []string{"D4", "T7"}) || len(got) != 1 {
		t.Errorf("suspects: %v; want F12: [D4 T7]", got)
	}
}

// T-3: a closed request leaves no suspect.
func TestClosedRequestClearsSuspects(t *testing.T) {
	if got := suspectsOf(t, "closed"); got == nil || len(got) != 0 {
		t.Errorf("suspects: %v; want none (and not nil)", got)
	}
}

// The branch of T-4: F12 is backlogged; D4 serves it and C1 traces to D4. F12 traces up to S0 (a link out).
func clipNodes() []Node {
	return []Node{
		{ID: "S0", Kind: "source"},
		{ID: "F12", Kind: "requirement", Need: true, State: "backlogged", Traces: []string{"S0"}},
		{ID: "F13", Kind: "requirement", Need: true},
		{ID: "D4", Kind: "element", Traces: []string{"F12"}, Up: true},
		{ID: "C1", Kind: "code", Path: "src/c1.go", Traces: []string{"D4"}, Up: true},
	}
}

// T-4: a backlogged item clips itself and its branch; no gap is reported for them; a link out is ignored.
func TestBackloggedClipsBranch(t *testing.T) {
	r := Derive(clipNodes())
	if got := r.Trace.Clipped; !slices.Equal(got, []string{"C1", "D4", "F12"}) {
		t.Errorf("clipped: %q; want [C1 D4 F12]", got)
	}
	if len(r.Marks) != 1 || r.Marks[0] != (Mark{"unserved", "F13", ""}) {
		t.Errorf("marks: %+v; want only F13 unserved", r.Marks)
	}
	if len(r.Findings) != 0 {
		t.Errorf("findings: %+v; want none", r.Findings)
	}
}

// T-4: a link into a clipped branch from a node that also links elsewhere is an error.
func TestLinkIntoClippedBranchIsError(t *testing.T) {
	ns := append(clipNodes(), Node{ID: "T9", Kind: "test", Path: "t/t9.md", Traces: []string{"D4", "F13"}, Up: true})
	r := Derive(ns)
	f := findingOf(r, "trace.clipped")
	if f == nil || f.Severity != "error" || f.Path != "t/t9.md" || !strings.Contains(f.Cause, "D4") {
		t.Fatalf("findings: %+v; want an error trace.clipped on t/t9.md naming D4", r.Findings)
	}
	if err := kit.Check(t, f); err != nil {
		t.Errorf("the finding is not in the one shape: %v", err)
	}
}

func findingOf(r Result, rule string) *msg.Finding {
	for i := range r.Findings {
		if r.Findings[i].Rule == rule {
			return &r.Findings[i]
		}
	}
	return nil
}

// T-5: a code file with no traces line is an orphan, with a warning.
func TestCodeWithoutMarkIsOrphan(t *testing.T) {
	ns := FromFile("src/pump.go", []byte("package src\n\nfunc Run() {}\n"))
	if len(ns) != 1 || ns[0].ID != "src/pump.go" || !ns[0].Up {
		t.Fatalf("nodes: %+v; want one code node that must trace up", ns)
	}
	r := Derive(ns)
	if !slices.Equal(r.Trace.Orphans, []string{"src/pump.go"}) {
		t.Errorf("orphans: %q; want [src/pump.go]", r.Trace.Orphans)
	}
	if f := findingOf(r, "trace.orphan"); f == nil || f.Severity != "warning" || f.Path != "src/pump.go" {
		t.Errorf("findings: %+v; want a warning trace.orphan on src/pump.go", r.Findings)
	}
}

// T-5: a traces line that names an id no item has is an error; a known id links the file.
func TestMarkNamingUnknownIdIsError(t *testing.T) {
	ns := append(FromFile("src/pump.go", []byte("// traces: CK2.1, CK9.9\npackage src\n")),
		Node{ID: "CK2.1", Kind: "element", Up: false})
	r := Derive(ns)
	if got := r.Trace.Links["CK2.1"]; !slices.Equal(got, []string{"src/pump.go"}) {
		t.Errorf("links of CK2.1: %q; want [src/pump.go]", got)
	}
	f := findingOf(r, "trace.unknown")
	if f == nil || f.Severity != "error" || f.Path != "src/pump.go" || !strings.Contains(f.Cause, "CK9.9") {
		t.Errorf("findings: %+v; want an error trace.unknown on src/pump.go naming CK9.9", r.Findings)
	}
	if len(r.Trace.Orphans) != 0 {
		t.Errorf("orphans: %q; want none", r.Trace.Orphans)
	}
}

// T-5: a test's doc comment line "Serves:" links the test; a test without it is an orphan.
func TestTestCommentLinks(t *testing.T) {
	src := "package src\n\n// TestCold starts cold.\n// Serves: F12, Q5.b\nfunc TestCold(t *testing.T) {}\n\n" +
		"func TestHot(t *testing.T) {}\n"
	ns := FromFile("src/pump_test.go", []byte(src))
	if len(ns) != 2 || ns[0].ID != "src/pump_test.go#TestCold" || !slices.Equal(ns[0].Traces, []string{"F12", "Q5.b"}) ||
		ns[0].Kind != "test" {
		t.Fatalf("nodes: %+v; want TestCold tracing to F12 and Q5.b, then TestHot", ns)
	}
	r := Derive(append(ns, Node{ID: "F12", Kind: "requirement", Need: true}, Node{ID: "Q5.b", Kind: "requirement"}))
	if !slices.Equal(r.Trace.Links["F12"], []string{"src/pump_test.go#TestCold"}) {
		t.Errorf("links of F12: %q", r.Trace.Links["F12"])
	}
	if !slices.Equal(r.Trace.Orphans, []string{"src/pump_test.go#TestHot"}) {
		t.Errorf("orphans: %q; want [src/pump_test.go#TestHot]", r.Trace.Orphans)
	}
}
