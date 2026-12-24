package contract_test

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/msg/openpoint"
)

// The open points (PS2.12): the shape, its table, and what the contract and Faults say of the same point.

func good() msg.OpenPoint {
	return msg.OpenPoint{ID: "OP1", Point: "Who pays the licence?", Problem: "No budget names it.", Needs: "decision", WhyNot: "the person pays, or the customer does",
		Proposal: "the customer pays", Criticality: "high"}
}

// T1 (F44.d): a wrong need, an unknown field and a missing field are each refused, by the contract and by Faults alike.
func TestAnOpenPointHasOneShape(t *testing.T) {
	c := checker(t)
	step := func(p string) string {
		return `{"type":"step","v":1,"id":"gate-6","kind":"gate","state":"open","guidance":[],"tools":[],"parameters":{},"templates":{},"open_points":[` + p + `]}`
	}
	for what, c2 := range map[string]struct {
		change func(*msg.OpenPoint)
		says   string // "" for a right point
	}{
		"right":            {func(*msg.OpenPoint) {}, ""},
		"an issue":         {func(p *msg.OpenPoint) { p.Disposition = "mb-89/SE#12" }, ""},
		"a chapter":        {func(p *msg.OpenPoint) { p.Disposition = "chapter 7" }, ""},
		"the person":       {func(p *msg.OpenPoint) { p.Disposition = "person" }, ""},
		"a wrong need":     {func(p *msg.OpenPoint) { p.Needs = "help" }, `needs "help"`},
		"no proposal":      {func(p *msg.OpenPoint) { p.Proposal = "" }, "has no proposal"},
		"no level":         {func(p *msg.OpenPoint) { p.Criticality = "" }, "how much it matters"},
		"a wrong level":    {func(p *msg.OpenPoint) { p.Criticality = "huge" }, `criticality "huge"`},
		"a wrong ID":       {func(p *msg.OpenPoint) { p.ID = "P1" }, `the ID "P1"`},
		"to nowhere named": {func(p *msg.OpenPoint) { p.Disposition = "later" }, `goes to "later"`},
	} {
		p := good()
		c2.change(&p)
		b, err := msg.Encode(&msg.Step{ID: "gate-6", Kind: "gate", State: "open", Guidance: []string{}, Tools: []string{}, Parameters: map[string]any{},
			Templates: map[string]string{}, OpenPoints: []msg.OpenPoint{p}})
		if err != nil {
			t.Fatal(err)
		}
		fs := openpoint.Faults(p)
		if err := c.Check(b); (err != nil) != (c2.says != "") || (len(fs) == 0) != (c2.says == "") || !strings.Contains(strings.Join(fs, "; "), c2.says) {
			t.Errorf("%s: the contract says %v and Faults %q; want %q of both", what, err, fs, c2.says)
		}
	}
	for what, p := range map[string]string{
		"an unknown field": `{"id":"OP1","point":"p","problem":"q","needs":"access","why_not":"w","proposal":"r","criticality":"low","owner":"me"}`,
		"a missing field":  `{"id":"OP1","point":"p","problem":"q","needs":"access","why_not":"w","criticality":"low"}`,
	} {
		if err := c.Check([]byte(step(p))); err == nil {
			t.Errorf("%s passes", what)
		}
	}
}

// F61.g: a gate that passed holds only points with a place to go.
func TestAPassedGateHasSettledPoints(t *testing.T) {
	c := checker(t)
	for goes, ok := range map[string]bool{"": false, "person": false, "#12": true, "chapter 7": true, "backlog": true} {
		p := good()
		p.Disposition = goes
		if openpoint.Settled(p) != ok {
			t.Errorf("%q: settled %v", goes, openpoint.Settled(p))
		}
		for state, want := range map[string]bool{"passed": ok, "open": true} {
			b, _ := msg.Encode(&msg.Step{ID: "gate-6", Kind: "gate", State: state, Guidance: []string{}, Tools: []string{}, Parameters: map[string]any{},
				Templates: map[string]string{}, OpenPoints: []msg.OpenPoint{p}})
			if err := c.Check(b); (err == nil) != want {
				t.Errorf("a gate that is %s with a point that goes to %q: %v; want it right: %v", state, goes, err, want)
			}
		}
	}
}

// T2 (F44.d): the table that SE writes reads back the same, also with a | in a cell and a text over two lines.
func TestThePointTableReadsBack(t *testing.T) {
	a, b := good(), good()
	b.ID, b.Point, b.Criticality, b.Disposition = "OP2", `a | b \ c`, "low", "chapter 7"
	want := []msg.OpenPoint{a, b}
	got, faults := openpoint.Points("Text before.\n\n" + openpoint.PointTable(want) + "\nText after.\n")
	if len(faults) > 0 || !reflect.DeepEqual(got, want) {
		t.Errorf("%+v %q; want %+v", got, faults, want)
	}
	a.Problem = "No budget\nnames it."
	if got, _ := openpoint.Points(openpoint.PointTable([]msg.OpenPoint{a})); len(got) != 1 || got[0].Problem != "No budget names it." {
		t.Errorf("a text over two lines: %+v", got)
	}
	for text, says := range map[string]string{
		openpoint.PointTable(nil): "", "**None.**": "", "": "does not say none", "All is well.": "does not say none",
		"| ID | Point |\n|---|---|\n| OP1 | x |":                                               "another header",
		openpoint.PointTable(want) + "| OP3 | x |\n":                                           "row of OP3",
		openpoint.PointTable(want) + strings.Split(openpoint.PointTable(want), "\n")[2] + "\n": "two rows OP1",
	} {
		if _, faults := openpoint.Points(text); says == "" && len(faults) > 0 || !strings.Contains(strings.Join(faults, "; "), says) {
			t.Errorf("%q: %q; want %q", text, faults, says)
		}
	}
}

// T6 (F44.d): the table has the columns of the table of the flow tool, so that a point can be copied into an issue.
func TestThePointTableIsTheOneOfTheIssues(t *testing.T) {
	b, err := os.ReadFile("../../../../.flow/flow.html")
	if err != nil {
		t.Skip("this copy has no flow tool")
	}
	head, _, _ := strings.Cut(openpoint.PointTable([]msg.OpenPoint{good()}), "\n")
	if !strings.Contains(string(b), head) {
		t.Errorf("the flow tool has no table with the header %s", head)
	}
}
