package state

import (
	"strings"
	"testing"

	"se/internal/io/files"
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
			Criticality: "medium", Disposition: goes}})
	}
	high := strings.Replace(point("#12"), "medium", "high", 1)
	for what, c := range map[string]struct{ points, verdict, says string }{
		"nowhere":              {point(""), "passed", "OP2 of ch6/gate/ has no place to go: name an issue, a later chapter or backlog"},
		"nowhere, fixes":       {point(""), "passed with fixes", "OP2 of ch6/gate/ has no place to go"},
		"the person":           {point("person"), "passed", "write a place of your own choice as its Disposition"},
		"to be repaired now":   {point("now"), "passed", "after the repair take the row out"},
		"now, in a failed one": {point("now"), "failed", ""},
		"an issue":             {point("#12"), "passed", ""},
		"a later chapter":      {point("chapter 7"), "passed", ""},
		"nowhere, failed":      {point(""), "failed", ""},
		"no level, failed":     {strings.Replace(point(""), "Criticality: medium. ", "", 1), "failed", "OP2 of ch6/gate/ does not say how much it matters"},
		"a wrong place":        {point("later"), "passed", `goes to "later"`},
		"high":                 {high, "passed", "OP2 of ch6/gate/ is high: repair the chapter first"},
		"high, fixes":          {high, "passed with fixes", "OP2 of ch6/gate/ is high"},
		"high, failed":         {high, "failed", ""},
		"none":                 {"none\n", "passed", ""},
		"neither of the two":   {"All is well.\n", "passed", "does not say none"},
	} {
		f := files.NewFake(files.Rules{})
		_ = f.Seed(in+"r.md", []byte("# Review\n\n## Open points\n\n"+c.points+"\n## Verdict\n\nVerdict: "+c.verdict+", by the reviewer\nFix: one\n"))
		got, err := PointFaults(holds, f)
		all := strings.Join(got, "; ")
		if err != nil || c.says == "" && all != "" || !strings.Contains(all, c.says) {
			t.Errorf("%s: %q %v; want %q", what, all, err, c.says)
		}
	}
	f := files.NewFake(files.Rules{})
	_ = f.Seed(in+"r.md", []byte("The review.\n\nVerdict: passed, by the reviewer\n"))
	if got, err := PointFaults(holds, f); err != nil || len(got) != 1 || !strings.Contains(got[0], `no heading "Open points"`) {
		t.Errorf("the end of a gate with no section: %q %v", got, err)
	}
	// One report has one verdict and one table: SE would read the first of two, and nobody would see the other.
	_ = f.Seed(in+"a.md", []byte("An older review.\n\n## Open points\n\nnone\n\nVerdict: failed, by the reviewer\n"))
	_ = f.Seed(in+"r.md", []byte("The review.\n\n## Open points\n\n"+point("person")+"\nVerdict: passed, by the reviewer\n"))
	if got, err := Missing(holds, f); err != nil || len(got) != 1 || !strings.Contains(got[0], "ch6/gate/ has 2 lines with a verdict (failed, passed)") {
		t.Errorf("two verdicts: %q %v", got, err)
	}
	if got, err := PointFaults(holds, f); err != nil || !strings.Contains(strings.Join(got, "; "), `ch6/gate/ has 2 headings "Open points"`) {
		t.Errorf("two tables: %q %v", got, err)
	}
	_ = f.Seed(in+"a.md", []byte("Notes of the reviewer.\n"))
	_ = f.Seed(in+"r.md", []byte("The review.\n\nVerdict: passed, by the reviewer\n"))
	if got, err := Missing(holds, f); err != nil || len(got) != 0 {
		t.Errorf("a review of before is not green any more: %q %v", got, err)
	}
	if got := Asks(holds[0]); !strings.Contains(got, `a heading "Open points"`) || !strings.Contains(got, "Why not you") {
		t.Errorf("SE does not ask for the table: %q", got)
	}
}
