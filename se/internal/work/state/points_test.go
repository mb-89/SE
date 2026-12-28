package state

import (
	"slices"
	"strings"
	"testing"

	"se/internal/io/files"
	"se/internal/msg"
)

const tableHead = "| ID | Point | Impact | Difficulty | Fix | Where |\n|---|---|---|---|---|---|\n"

// serves: F61.g, F61.d
// A blocking point (impact H, or M with difficulty H) is a listed fix, and each other finding is carried, with where. The end of a gate
// names what lacks. A report of before has no such headings, and nothing in the state of a passed gate asks for them.
func TestWhatAReportLeaves(t *testing.T) {
	const in = "ch6/gate/"
	holds := []msg.Hold{{In: in, Verdict: true}}
	row := func(impact, difficulty, where string) string {
		return tableHead + "| OP2 | who pays | " + impact + " | " + difficulty + " | they pay | " + where + " |\n"
	}
	for what, c := range map[string]struct{ fixes, points, says string }{
		"nothing":              {"none", "none\n", ""},
		"an issue":             {"none", row("M", "L", "#12"), ""},
		"a later chapter":      {"none", row("L", "H", "chapter 7"), ""},
		"another place":        {"none", row("low", "High", "the next release"), ""},
		"nowhere":              {"none", row("M", "L", ""), "OP2 of ch6/gate/ has no where"},
		"no rating":            {"none", row("", "x", "#12"), "OP2 of ch6/gate/ has no impact: write H, M or L; OP2 of ch6/gate/ has no difficulty"},
		"high":                 {"none", row("H", "L", "#12"), "OP2 of ch6/gate/ is blocking, and a blocking point is a listed fix"},
		"middle, and hard":     {"none", row("M", "H", "#12"), "OP2 of ch6/gate/ is blocking"},
		"two rows of one name": {"none", row("L", "L", "#12") + "| OP2 | more | L | L | wait | backlog |\n", "has two rows OP2"},
		"neither of the two":   {"none", "All is well.\n", "does not say none"},
		"a fix":                {"- Fix: name the unit of F1", "none\n", ""},
		"a fix in other words": {"Name the unit of F1.", "none\n", `"Listed fixes" of ch6/gate/ has no line "Fix: ..." and does not say none`},
	} {
		f := files.NewFake(files.Rules{})
		_ = f.Seed(in+"r.md", []byte("# Review\n\n## Listed fixes\n\n"+c.fixes+"\n\n## Open points\n\n"+c.points))
		got, err := ReportFaults(holds, f)
		all := strings.Join(got, "; ")
		if err != nil || c.says == "" && all != "" || !strings.Contains(all, c.says) {
			t.Errorf("%s: %q %v; want %q", what, all, err, c.says)
		}
	}
	f := files.NewFake(files.Rules{})
	_ = f.Seed(in+"r.md", []byte("The review.\n"))
	if got, err := ReportFaults(holds, f); err != nil || len(got) != 2 || !strings.Contains(got[0], `no heading "Listed fixes"`) || !strings.Contains(got[1], `no heading "Open points"`) {
		t.Errorf("the end of a gate with no such section: %q %v", got, err)
	}
	if got, err := Missing(holds, f); err != nil || len(got) != 0 {
		t.Errorf("a report of before is not green any more: %q %v", got, err)
	}
	_ = f.Seed(in+"a.md", []byte("One.\n\n## Listed fixes\n\nnone\n\n## Open points\n\nnone\n"))
	_ = f.Seed(in+"r.md", []byte("Another.\n\n## Listed fixes\n\nnone\n\n## Open points\n\nnone\n"))
	if got, _ := ReportFaults(holds, f); !strings.Contains(strings.Join(got, "; "), `ch6/gate/ has 2 headings "Open points"`) {
		t.Errorf("two tables, and SE would read the first: %q", got)
	}
	asks := AsksEach(holds[0])
	for _, w := range []string{`a heading "Listed fixes"`, `a heading "Open points"`, "impact H, or M with difficulty H", `"The gate fails: ..."`} {
		if !slices.ContainsFunc(asks, func(a string) bool { return strings.Contains(a, w) }) {
			t.Errorf("SE does not ask for %q: %q", w, asks)
		}
	}
}

// serves: F61.d
// The report says what is to be repaired and why the gate fails; the yes of the person says "passed", or with listed fixes "passed, once the
// listed fixes are made".
func TestWhatAReportSays(t *testing.T) {
	v := SaidIn("In short: it counts photos.\n\nThe gate fails: no step serves the goal\n\n## Rate every finding\n\nFix: only an example\n\n## Listed fixes\n\n- Fix: name the unit of F1\n- **Fix:** end ch1/a.md\n")
	if v.Short != "it counts photos." || !slices.Equal(v.Fixes, []string{"name the unit of F1", "end ch1/a.md"}) || !slices.Equal(v.Fails, []string{"no step serves the goal"}) || v.Word() != WithFixes {
		t.Errorf("%+v %s", v, v.Word())
	}
	if v = SaidIn("## Listed fixes\n\nnone\n"); len(v.Fixes)+len(v.Fails) != 0 || v.Word() != Passed {
		t.Errorf("%+v %s", v, v.Word())
	}
}

// The table of an older report counts too: its points stay where they went.
func TestTheTableOfAnOlderReport(t *testing.T) {
	ps, faults := Points("## Open points\n\n" + msg.PointTable([]msg.OpenPoint{{ID: "OP1", Point: "who pays", Problem: "no budget", Needs: "decision", WhyNot: "we or they", Proposal: "they pay",
		Criticality: "medium", Disposition: "chapter 7"}}))
	if len(faults) > 0 || len(ps) != 1 || ps[0].Chapter() != "7" || ps[0].Fix != "they pay" {
		t.Errorf("%+v %q", ps, faults)
	}
}
