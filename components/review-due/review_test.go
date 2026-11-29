package reviewdue_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	reviewdue "se/components/review-due"
)

func at(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func day(d int) time.Time { return time.Date(2026, 11, d, 0, 0, 0, 0, time.UTC) }

// work is a work issue: open, or closed at closed.
func work(n int, closed, updated string, labels ...string) reviewdue.Issue {
	if len(labels) == 0 {
		labels = []string{"work"}
	}
	i := reviewdue.Issue{Number: n, Title: fmt.Sprintf("feat/n%d", n), State: "open", Labels: labels, UpdatedAt: updated}
	if closed != "" {
		i.State, i.ClosedAt, i.Reason = "closed", closed, "completed"
		if updated == "" {
			i.UpdatedAt = closed
		}
	}
	return i
}

func landing(n int, merged string) reviewdue.Pull {
	return reviewdue.Pull{Number: 100 + n, Base: "main", Body: fmt.Sprintf("Fixes #%d", n), MergedAt: merged}
}

func retroRun(n int, created, closed string) reviewdue.Issue {
	i := reviewdue.Issue{Number: n, Title: fmt.Sprintf("retro-due-%d", n), State: "open", Labels: []string{"retro"}, CreatedAt: created}
	if closed != "" {
		i.State, i.ClosedAt, i.Reason = "closed", closed, "completed"
	}
	return i
}

func overhaulRun(n int, created, closed string) reviewdue.Issue {
	i := reviewdue.Issue{Number: n, Title: "overhaul-20261103", State: "open", Labels: []string{"discovery"}, CreatedAt: created}
	if closed != "" {
		i.State, i.ClosedAt, i.Reason = "closed", closed, "completed"
	}
	return i
}

var last = retroRun(1, "2026-11-01T00:00:00Z", "2026-11-01T12:00:00Z")

func due(t *testing.T, req reviewdue.Request) reviewdue.Answer {
	t.Helper()
	if req.Base == "" {
		req.Base = "main"
	}
	answer, err := reviewdue.Due(req)
	if err != nil {
		t.Fatal(err)
	}
	return answer
}

// Opening issues counts nothing: a session that files 20 makes no retro due; 20 that come back
// (landed) make one due, 19 do not.
func TestTwentyOpenedMakeNoRetroDueAndTwentyComeBackDo(t *testing.T) {
	issues := []reviewdue.Issue{last}
	for n := 10; n < 30; n++ {
		issues = append(issues, work(n, "", "2026-11-11T10:00:00Z"))
	}
	if r := due(t, reviewdue.Request{Now: day(30), Issues: issues}).Retro; r.Count != 0 || r.Due || r.Reason != "" {
		t.Fatalf("opened: %+v", r)
	}
	issues, pulls := []reviewdue.Issue{last}, []reviewdue.Pull{}
	for n := 10; n < 30; n++ {
		issues = append(issues, work(n, "2026-11-04T00:00:00Z", ""))
		pulls = append(pulls, landing(n, "2026-11-04T00:00:00Z"))
	}
	r := due(t, reviewdue.Request{Now: day(5), Issues: issues, Pulls: pulls}).Retro
	if r.Landed != 20 || r.Count != 20 || !r.Due || r.Reason != "20 came back since the last retro (due at 20)" {
		t.Fatalf("20 landed: %+v", r)
	}
	if r := due(t, reviewdue.Request{Now: day(5), Issues: issues[:20], Pulls: pulls}).Retro; r.Count != 19 || r.Due {
		t.Fatalf("19 landed: %+v", r)
	}
}

// An escalated work issue adds failure_weight, open or closed; one closed without a landing adds
// nothing.
func TestAFailureWeighsItsFailureWeightAndAnUnlandedCloseNothing(t *testing.T) {
	issues := []reviewdue.Issue{last, work(20, "2026-11-03T00:00:00Z", "")}
	for n := 10; n < 14; n++ {
		issues = append(issues, work(n, "", "2026-11-03T00:00:00Z", "work", "escalated"))
	}
	if r := due(t, reviewdue.Request{Now: day(4), Issues: issues}).Retro; r.Landed != 0 || r.Failed != 4 || r.Count != 20 || !r.Due {
		t.Fatalf("four failures: %+v", r)
	}
	given := map[string]map[string]any{"retro": {"failure_weight": float64(6)}}
	if r := due(t, reviewdue.Request{Now: day(4), Issues: issues[:5], Given: given}).Retro; r.Count != 18 || r.Due {
		t.Fatalf("three failures at 6: %+v", r)
	}
}

// SE#1747: a red post-merge check (red-main) and a worker's usage-limit stop (limit-stop) each
// raise the count by failure_weight: a red main beside its landing's 1, a limit stop on work that
// never landed; both reset when the next retro starts.
func TestARedMainAndALimitStopEachWeighTheFailureWeight(t *testing.T) {
	red := work(10, "2026-11-03T00:00:00Z", "", "work", reviewdue.RedMain)
	stopped := work(11, "", "2026-11-03T00:00:00Z", "work", reviewdue.LimitStop)
	pulls := []reviewdue.Pull{landing(10, "2026-11-02T00:00:00Z")}
	r := due(t, reviewdue.Request{Now: day(4), Issues: []reviewdue.Issue{last, red}, Pulls: pulls}).Retro
	if r.Landed != 1 || r.Failed != 1 || r.Count != 1+5 {
		t.Fatalf("a red main: %+v, and wants its landing 1 and a failure 5", r)
	}
	r = due(t, reviewdue.Request{Now: day(4), Issues: []reviewdue.Issue{last, stopped}}).Retro
	if r.Landed != 0 || r.Failed != 1 || r.Count != 5 {
		t.Fatalf("a limit stop: %+v, and wants a failure 5", r)
	}
	given := map[string]map[string]any{"retro": {"failure_weight": float64(3)}}
	r = due(t, reviewdue.Request{Now: day(4), Issues: []reviewdue.Issue{last, red, stopped}, Pulls: pulls, Given: given}).Retro
	if r.Failed != 2 || r.Count != 1+2*3 || len(r.Counted) != 2 {
		t.Fatalf("both at failure_weight 3: %+v", r)
	}
	next := retroRun(2, "2026-11-05T00:00:00Z", "")
	r = due(t, reviewdue.Request{Now: day(6), Issues: []reviewdue.Issue{last, next, red, stopped}, Pulls: pulls}).Retro
	if r.Count != 0 || r.Failed != 0 {
		t.Fatalf("after the next retro started: %+v, and wants the marks reset", r)
	}
}

// SE#2006: a partial landing (escalated, its pull request merged) is a landing, 1, open or closed;
// an escalation with no landing stays a failure. An overhaul's start no longer resets the retro's
// count: each kind counts from its own newest run, so the next retro's window is the one the
// countdown counted, and the min gap keeps the runs apart.
func TestAPartialLandingIsALandingAndOnlyARetroResetsTheRetroCount(t *testing.T) {
	issues := []reviewdue.Issue{last, work(11, "2026-11-03T00:00:00Z", "", "work", "escalated"),
		work(10, "", "2026-11-03T00:00:00Z", "work", "escalated"), work(12, "", "2026-11-03T00:00:00Z", "work", "escalated")}
	pulls := []reviewdue.Pull{landing(10, "2026-11-02T00:00:00Z"), landing(11, "2026-11-02T00:00:00Z")}
	if r := due(t, reviewdue.Request{Now: day(4), Issues: issues, Pulls: pulls}).Retro; r.Landed != 2 || r.Failed != 1 || r.Count != 7 {
		t.Fatalf("partial landings: %+v", r)
	}
	with := append(issues, overhaulRun(3, "2026-11-03T12:00:00Z", ""))
	if r := due(t, reviewdue.Request{Now: day(4), Issues: with, Pulls: pulls}).Retro; r.SinceRun != 1 || r.Count != 7 {
		t.Fatalf("after an overhaul started: %+v, and wants the retro's count since retro #1", r)
	}
}

// A retro is due days days after the newest started where anything came back; days 0 is off.
func TestARetroIsDueSevenDaysAfterTheLastStartedWhereAnythingCameBack(t *testing.T) {
	issues := []reviewdue.Issue{last, work(10, "2026-11-02T00:00:00Z", "")}
	pulls := []reviewdue.Pull{landing(10, "2026-11-02T00:00:00Z")}
	if r := due(t, reviewdue.Request{Now: day(7), Issues: issues, Pulls: pulls}).Retro; r.Due {
		t.Fatalf("six days: %+v", r)
	}
	if r := due(t, reviewdue.Request{Now: day(8), Issues: issues, Pulls: pulls}).Retro; r.ElapsedDays != 7 || !r.Due {
		t.Fatalf("seven days: %+v", r)
	}
	if r := due(t, reviewdue.Request{Now: day(30), Issues: []reviewdue.Issue{last}}).Retro; r.Due {
		t.Fatalf("nothing came back: %+v", r)
	}
	off := map[string]map[string]any{"retro": {"days": float64(0)}}
	if r := due(t, reviewdue.Request{Now: day(30), Issues: issues, Pulls: pulls, Given: off}).Retro; r.Due {
		t.Fatalf("days off: %+v", r)
	}
}

// A retro counts from the newest retro's start, open or closed: a retro filed late leaves the next
// countdown at zero, and what comes back while it is open counts towards the next.
func TestTheCountersResetWhenARetroStarts(t *testing.T) {
	var closed []reviewdue.Issue
	var pulls []reviewdue.Pull
	for n := 10; n < 40; n++ {
		closed = append(closed, work(n, "2026-11-10T00:00:00Z", ""))
		pulls = append(pulls, landing(n, "2026-11-10T00:00:00Z"))
	}
	now := day(26)
	if r := due(t, reviewdue.Request{Now: now, Issues: append([]reviewdue.Issue{last}, closed...), Pulls: pulls}).Retro; !r.Due {
		t.Fatalf("30 landed: %+v", r)
	}
	late := retroRun(2, "2026-11-20T00:00:00Z", "")
	issues := append([]reviewdue.Issue{last, late}, closed...)
	r := due(t, reviewdue.Request{Now: now, Issues: issues, Pulls: pulls}).Retro
	if r.SinceRun != 2 || r.Count != 0 || r.Due || fmt.Sprint(r.Open) != "[2]" {
		t.Fatalf("a late retro: %+v", r)
	}
	issues = append(issues, work(50, "2026-11-21T00:00:00Z", ""))
	if r := due(t, reviewdue.Request{Now: now, Issues: issues, Pulls: append(pulls, landing(50, "2026-11-21T00:00:00Z"))}).Retro; r.Count != 1 || fmt.Sprint(r.Open) != "[2]" {
		t.Fatalf("while it is open: %+v", r)
	}
}

// The inhibitor: a retro the count makes due is held while its min gap since the newest retro's
// start has not passed; min_gap starts at 2 days.
func TestARunIsNotDueWithinItsMinGap(t *testing.T) {
	issues := []reviewdue.Issue{retroRun(1, "2026-11-01T00:00:00Z", "2026-11-01T02:00:00Z")}
	var pulls []reviewdue.Pull
	for n := 10; n < 30; n++ {
		issues = append(issues, work(n, "2026-11-01T12:00:00Z", ""))
		pulls = append(pulls, landing(n, "2026-11-01T12:00:00Z"))
	}
	r := due(t, reviewdue.Request{Now: at("2026-11-02T23:00:00Z"), Issues: issues, Pulls: pulls}).Retro
	if r.Due || !r.Held || r.Count != 20 || r.MinGapDays != 2 || !strings.Contains(r.HeldReason, "under its min gap of 2.0 days") {
		t.Fatalf("within the min gap: %+v", r)
	}
	if r := due(t, reviewdue.Request{Now: at("2026-11-03T00:00:00Z"), Issues: issues, Pulls: pulls}).Retro; !r.Due || r.Held {
		t.Fatalf("at the min gap: %+v", r)
	}
	off := map[string]map[string]any{"retro": {"budget": float64(0)}}
	if r := due(t, reviewdue.Request{Now: at("2026-11-02T00:00:00Z"), Issues: issues, Pulls: pulls, Given: off}).Retro; !r.Due || r.MinGapDays != 0 {
		t.Fatalf("budget 0, no inhibitor: %+v", r)
	}
}

// The control loop: after each closed run, share = blocking time (filed to closed) over its window
// (the previous start to its start), and min_gap moves proportionally to the error against the
// budget (gap × share ÷ budget), never under 1 day.
func TestTheMinGapFollowsTheShareOfTheTime(t *testing.T) {
	// #2: 14 h of a 10-day window, 5.83%, under the retro's 7%: the gap shrinks from 2 days.
	// #3: 24 h of a 2-day window, 50%: it grows sevenfold and more.
	runs := []reviewdue.Issue{
		retroRun(1, "2026-10-01T00:00:00Z", "2026-10-01T02:00:00Z"),
		retroRun(2, "2026-10-11T00:00:00Z", "2026-10-11T14:00:00Z"),
		retroRun(3, "2026-10-13T00:00:00Z", "2026-10-14T00:00:00Z"),
	}
	r := due(t, reviewdue.Request{Now: day(1), Issues: runs}).Retro
	want := []reviewdue.Share{{Run: 2, Share: 0.0583, GapDays: 1.6667}, {Run: 3, Share: 0.5, GapDays: 11.9048}}
	if fmt.Sprint(r.Shares) != fmt.Sprint(want) || r.MinGapDays != 11.9048 {
		t.Fatalf("the loop: %+v, and wants %+v", r.Shares, want)
	}
	// A run that blocks almost nothing takes the gap to its floor, 1 day.
	quick := []reviewdue.Issue{runs[0], retroRun(2, "2026-10-11T00:00:00Z", "2026-10-11T00:10:00Z")}
	if r := due(t, reviewdue.Request{Now: day(1), Issues: quick}).Retro; r.MinGapDays != 1 {
		t.Fatalf("the floor: %+v", r)
	}
	// Once a run takes the gap to its floor, the runs before it leave no trace: after the costly
	// #3, a quick #4 gives the gap a history without #2 and #3 would (SE's retro #2067 so drops
	// the costly runs before it, the first data point the work issue names).
	quick4 := retroRun(4, "2026-10-20T00:00:00Z", "2026-10-20T00:10:00Z")
	long := due(t, reviewdue.Request{Now: day(1), Issues: append(append([]reviewdue.Issue{}, runs...), quick4)}).Retro
	short := due(t, reviewdue.Request{Now: day(1), Issues: []reviewdue.Issue{runs[0], quick4}}).Retro
	if long.MinGapDays != 1 || short.MinGapDays != long.MinGapDays {
		t.Fatalf("after the floor: %+v, and wants %+v", long, short)
	}
	// An open run, and one closed as not planned, feed nothing.
	open := append([]reviewdue.Issue{}, runs[:2]...)
	open = append(open, retroRun(3, "2026-10-13T00:00:00Z", ""))
	if r := due(t, reviewdue.Request{Now: day(1), Issues: open}).Retro; len(r.Shares) != 1 {
		t.Fatalf("an open run: %+v", r)
	}
}

// The overhaul: the retros closed since the newest overhaul started, due at 3, held by its own
// min gap against its 3% budget.
func TestAnOverhaulCountsTheRetrosAndKeepsItsOwnGap(t *testing.T) {
	issues := []reviewdue.Issue{
		overhaulRun(40, "2026-10-01T00:00:00Z", "2026-10-01T06:00:00Z"),
		retroRun(42, "2026-10-05T00:00:00Z", "2026-10-05T01:00:00Z"),
		retroRun(43, "2026-10-08T00:00:00Z", "2026-10-08T01:00:00Z"),
		retroRun(46, "2026-10-12T00:00:00Z", "2026-10-12T01:00:00Z"),
	}
	o := due(t, reviewdue.Request{Now: at("2026-10-25T00:00:00Z"), Issues: issues}).Overhaul
	if o.SinceRun != 40 || o.Count != 3 || !o.Due || fmt.Sprint(o.Counted) != "[42 43 46]" {
		t.Fatalf("three retros: %+v", o)
	}
	dup := issues[3]
	dup.Reason = "duplicate"
	if o := due(t, reviewdue.Request{Now: at("2026-10-25T00:00:00Z"), Issues: []reviewdue.Issue{issues[0], issues[1], issues[2], dup}}).Overhaul; o.Count != 2 || o.Due {
		t.Fatalf("a duplicate retro: %+v", o)
	}
	next := append(issues, overhaulRun(49, "2026-10-20T00:00:00Z", "2026-10-21T00:00:00Z"))
	o = due(t, reviewdue.Request{Now: at("2026-10-25T00:00:00Z"), Issues: next}).Overhaul
	if o.SinceRun != 49 || o.Count != 0 || o.Due || len(o.Shares) != 1 {
		t.Fatalf("the next overhaul: %+v", o)
	}
	// 24 h of a 19-day window, 5.3% against 3%: the gap grows from 2 days to 3.5.
	if o.MinGapDays != 3.5088 {
		t.Fatalf("the overhaul's gap: %+v", o)
	}
}

// Collect counts at its run's start: Run sets the moment to that start, drops the runs started
// at or after it, and gives the count and the start `due` gave at that moment.
func TestARunsWindowIsTheCountdownAtItsStart(t *testing.T) {
	issues := []reviewdue.Issue{last, work(10, "2026-11-03T00:00:00Z", ""), work(11, "2026-11-06T00:00:00Z", "")}
	pulls := []reviewdue.Pull{landing(10, "2026-11-03T00:00:00Z"), landing(11, "2026-11-06T00:00:00Z")}
	before := due(t, reviewdue.Request{Now: at("2026-11-05T00:00:00Z"), Issues: issues, Pulls: pulls}).Retro
	run := retroRun(2, "2026-11-05T00:00:00Z", "")
	collected := due(t, reviewdue.Request{Now: day(20), Issues: append(issues, run), Pulls: pulls, Run: 2}).Retro
	if collected.SinceRun != 1 || collected.Count != 1 || collected.Count != before.Count || collected.Since != before.Since {
		t.Fatalf("collect at #2's start: %+v, and wants due's at that moment: %+v", collected, before)
	}
	if _, err := reviewdue.Due(reviewdue.Request{Now: day(20), Issues: issues, Run: 9}); err == nil || !strings.Contains(err.Error(), "run #9 is not among") {
		t.Fatalf("a run not read: %v", err)
	}
}

// The settings: each key a whole number, a retro's due_after at least 1, and the budgets together
// at most 10% of the time.
func TestTheSettingsRefuseABadOneAndBudgetsOverTenPercent(t *testing.T) {
	r := due(t, reviewdue.Request{Now: day(1)})
	if r.Retro.Settings != reviewdue.Defaults["retro"] || r.Overhaul.Settings != reviewdue.Defaults["overhaul"] {
		t.Fatalf("built-ins: %+v %+v", r.Retro.Settings, r.Overhaul.Settings)
	}
	if r.Retro.Settings.Budget+r.Overhaul.Settings.Budget != reviewdue.Total {
		t.Fatalf("retro 7%% and overhaul 3%%: %+v %+v", r.Retro.Settings, r.Overhaul.Settings)
	}
	given := map[string]map[string]any{"retro": {"due_after": float64(4), "days": float64(0)}, "overhaul": {"subset_tests": "warn"}}
	if s := due(t, reviewdue.Request{Now: day(1), Given: given}).Retro.Settings; s.DueAfter != 4 || s.Days != 0 || s.FailureWeight != 5 {
		t.Fatalf("given: %+v", s)
	}
	for table, want := range map[string]string{
		`{"retro": {"due_after": 0}}`:                         "retro.due_after is 0; it must be a whole number of at least 1",
		`{"retro": {"failure_weight": -1}}`:                   "retro.failure_weight is -1",
		`{"retro": {"budget": 7.5}}`:                          "retro.budget is 7.5; it must be a whole number",
		`{"retro": {"budget": 8}}`:                            "take 11% together; reviews may take at most 10% of the time",
		`{"retro": {"budget": 5}, "overhaul": {"budget": 6}}`: "take 11% together",
	} {
		var out strings.Builder
		err := reviewdue.Serve(strings.NewReader(`{"now": "2026-11-01T00:00:00Z", "settings": `+table+`}`), &out)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%s: %v, and wants %q", table, err, want)
		}
	}
}
