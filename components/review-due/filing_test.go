package reviewdue_test

import (
	"strings"
	"testing"

	reviewdue "se/components/review-due"
)

// A run's state comes from its comments alone: running before a report, in report state until
// every finding has an outcome, then done; an outcome outside the report or two outcomes for one
// finding are refused.
func TestARunsStateIsWhatItsCommentsRecord(t *testing.T) {
	report := reviewdue.StateComment(reviewdue.Report, 2)
	s, err := reviewdue.RunState([]string{"hello"})
	if err != nil || s.Phase != reviewdue.Running || s.Findings != nil {
		t.Fatalf("running: %+v %v", s, err)
	}
	one := reviewdue.OutcomeComment(1, reviewdue.Declined, "no time — later")
	if s, _ := reviewdue.RunState([]string{report, one}); s.Phase != reviewdue.Report || s.Outcomes[1].Value != "no time — later" {
		t.Fatalf("one of two outcomes: %+v", s)
	}
	two := reviewdue.OutcomeComment(2, reviewdue.Merged, "1")
	if s, _ := reviewdue.RunState([]string{report, one, two}); s.Phase != reviewdue.Done {
		t.Fatalf("both outcomes: %+v", s)
	}
	if _, err := reviewdue.RunState([]string{report, reviewdue.OutcomeComment(3, reviewdue.Declined, "x")}); err == nil ||
		!strings.Contains(err.Error(), "outside the report's 1..2 findings") {
		t.Fatalf("an outcome outside: %v", err)
	}
	if _, err := reviewdue.RunState([]string{report, one, reviewdue.OutcomeComment(1, reviewdue.Declined, "y")}); err == nil {
		t.Fatal("two outcomes of one finding pass")
	}
}

// The last outcome closes the run; the filing check lets only the one open run's findings through
// once its report is in, and a blessed run holds nothing.
func TestTheLastOutcomeClosesTheRunAndTheGateHoldsFilingUntilThen(t *testing.T) {
	report := reviewdue.StateComment(reviewdue.Report, 1)
	body := "Takes retro #7 finding 1."
	answer, err := reviewdue.RecordOutcome(reviewdue.OutcomeRequest{Run: 7, Kind: reviewdue.Retro, Open: true,
		Comments: []string{report}, Finding: 1, Outcome: reviewdue.FiledAs, Value: "40",
		Issue: &reviewdue.WorkIssue{State: "open", Labels: []string{"work"}, Body: body}})
	if err != nil || len(answer.Steps) != 3 || !answer.Steps[2].Close || answer.Then != "retro #7 is done and closed" {
		t.Fatalf("the last outcome: %+v %v", answer, err)
	}
	runs := []reviewdue.OpenRun{{Number: 7, Kind: reviewdue.Retro, Comments: []string{report}}}
	if g, _ := reviewdue.Gate(reviewdue.GateRequest{Command: "file", Runs: runs}); !strings.Contains(g.Refusal, "retro #7 is in report state") {
		t.Fatalf("another filing: %+v", g)
	}
	if g, _ := reviewdue.Gate(reviewdue.GateRequest{Command: "file", Runs: runs, Finding: &reviewdue.Finding{
		Run: 7, Finding: 1, Kind: reviewdue.Retro, Comments: []string{report}, Body: &body}}); g.Refusal != "" || g.Kind != reviewdue.Retro {
		t.Fatalf("its finding: %+v", g)
	}
	blessed := []reviewdue.OpenRun{{Number: 7, Kind: reviewdue.Retro, Comments: []string{reviewdue.StateComment(reviewdue.Blessed, 1)}}}
	if g, _ := reviewdue.Gate(reviewdue.GateRequest{Command: "file", Runs: blessed}); g.Refusal != "" {
		t.Fatalf("a blessed run: %+v", g)
	}
	due := map[string]reviewdue.Countdown{reviewdue.Overhaul: {Due: true, Reason: "3 retros closed"}}
	if g, _ := reviewdue.Gate(reviewdue.GateRequest{Command: "file", Due: due}); g.FileFirst != reviewdue.Overhaul ||
		!strings.Contains(g.Refusal, "an overhaul is due (3 retros closed), filed first: "+reviewdue.Filed) {
		t.Fatalf("an overhaul due: %+v", g)
	}
}
