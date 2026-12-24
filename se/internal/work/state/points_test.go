package state

import (
	"strings"
	"testing"

	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/msg"
)

// T4 and T5 of PS2.12 (F61.g, F57.e): a review that lets the chapter pass has no open point without a place to go. The message
// names the point. A review that fails the chapter is checked for the shape alone. A review of before has no such section,
// and nothing in the state of a passed gate asks for it.
func TestAPassingReviewSettlesItsPoints(t *testing.T) {
	const in = "ch6/gate/"
	holds := []msg.Hold{{In: in, Verdict: true}}
	point := func(goes string) string {
		return msg.PointTable([]msg.OpenPoint{{ID: "OP2", Point: "who pays", Problem: "no budget", Needs: "decision", WhyNot: "we or they", Proposal: "they",
			Criticality: "high", Disposition: goes}})
	}
	for what, c := range map[string]struct{ points, verdict, says string }{
		"nowhere":            {point(""), "passed", "OP2 of ch6/gate/ has no place to go: name an issue, a later chapter or backlog"},
		"nowhere, fixes":     {point(""), "passed with fixes", "OP2 of ch6/gate/ has no place to go"},
		"the person":         {point("person"), "passed", "ask the person, and write what they say"},
		"an issue":           {point("#12"), "passed", ""},
		"a later chapter":    {point("chapter 7"), "passed", ""},
		"nowhere, failed":    {point(""), "failed", ""},
		"no level, failed":   {strings.Replace(point(""), "Criticality: high. ", "", 1), "failed", "OP2 of ch6/gate/ does not say how much it matters"},
		"a wrong place":      {point("later"), "passed", `goes to "later"`},
		"none":               {"none\n", "passed", ""},
		"neither of the two": {"All is well.\n", "passed", "does not say none"},
	} {
		f := fakefiles.NewFake(filerules.Rules{})
		_ = f.Seed(in+"r.md", []byte("# Review\n\n## Open points\n\n"+c.points+"\n## Verdict\n\nVerdict: "+c.verdict+", by the reviewer\nFix: one\n"))
		got, err := PointFaults(holds, f)
		all := strings.Join(got, "; ")
		if err != nil || c.says == "" && all != "" || !strings.Contains(all, c.says) {
			t.Errorf("%s: %q %v; want %q", what, all, err, c.says)
		}
	}
	f := fakefiles.NewFake(filerules.Rules{})
	_ = f.Seed(in+"r.md", []byte("The review.\n\nVerdict: passed, by the reviewer\n"))
	if got, err := PointFaults(holds, f); err != nil || len(got) != 1 || !strings.Contains(got[0], `no heading "Open points"`) {
		t.Errorf("the end of a gate with no section: %q %v", got, err)
	}
	if got, err := Missing(holds, f); err != nil || len(got) != 0 {
		t.Errorf("a review of before is not green any more: %q %v", got, err)
	}
	if got := Asks(holds[0]); !strings.Contains(got, `a heading "Open points"`) || !strings.Contains(got, "Why not you") {
		t.Errorf("SE does not ask for the table: %q", got)
	}
}
