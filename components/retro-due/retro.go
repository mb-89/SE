// Package retrodue is SE's retro-due component: SE's one review trigger
// (components/review-due) over kern's GitHub snapshot names, so the greeting
// reads whether a retro or an overhaul is due live, counted by the same
// function `retro.py due`, collect and the filing check ask. It is SE's, not
// kern's: the windows and what counts are SE's work model.
package retrodue

import (
	"time"

	"kern/components/github"
	"kern/index"
	reviewdue "se/components/review-due"
	"se/components/snap"
)

// Name is the component's name, which the wiring's instances name.
const Name = "retro-due"

// Now is the clock the day rules count on; a test replaces it.
var Now = time.Now

// Due is the component's output: SE's one review trigger (components/review-due) over the names,
// in the greeting's shape. The retro's countdown: what came back since the newest retro started,
// weighted into Count (a landing 1, a partial one among them, an escalated work issue without a
// landing FailureWeight), whether that makes a retro due or its min gap holds it and why, and the
// retros still open; the overhaul's: the retros closed since the newest overhaul started, the
// same; and how much the names held.
type Due struct {
	Landed         int     `json:"landed"`
	Failed         int     `json:"failed"`
	Count          int     `json:"count"`
	DueAfter       int     `json:"due_after"`
	FailureWeight  int     `json:"failure_weight"`
	Days           int     `json:"days"`
	Due            bool    `json:"due"`
	Reason         string  `json:"reason"`
	Held           string  `json:"held"`
	MinGapDays     float64 `json:"min_gap_days"`
	Open           []int   `json:"open"`
	Since          string  `json:"since"`
	Retro          int     `json:"retro"`
	Retros         int     `json:"retros"`
	OverhaulAfter  int     `json:"overhaul_after"`
	OverhaulDays   int     `json:"overhaul_days"`
	OverhaulDue    bool    `json:"overhaul_due"`
	OverhaulReason string  `json:"overhaul_reason"`
	OverhaulHeld   string  `json:"overhaul_held"`
	OverhaulGap    float64 `json:"overhaul_min_gap_days"`
	OverhaulOpen   []int   `json:"overhaul_open"`
	OverhaulSince  string  `json:"overhaul_since"`
	Overhaul       int     `json:"overhaul"`
	Error          string  `json:"error,omitempty"`
	Issues         int     `json:"issues"`
	Pulls          int     `json:"pulls"`
}

// In is what the derivation reads.
type In struct {
	Issues          map[string]github.Snapshot `index:"issues"`
	Pulls           map[string]github.Snapshot `index:"pulls"`
	DueAfter        int                        `index:"config/due-after"`
	FailureWeight   int                        `index:"config/failure-weight"`
	Days            int                        `index:"config/days"`
	Budget          int                        `index:"config/budget"`
	GapFrom         int                        `index:"config/gap-from"`
	OverhaulAfter   int                        `index:"config/overhaul-after"`
	OverhaulDays    int                        `index:"config/overhaul-days"`
	OverhaulBudget  int                        `index:"config/overhaul-budget"`
	OverhaulGapFrom int                        `index:"config/overhaul-gap-from"`
	Tracker         string                     `index:"tracker"`
	Base            string                     `index:"config/base"`
}

var retro, overhaul = reviewdue.Defaults[reviewdue.Retro], reviewdue.Defaults[reviewdue.Overhaul]

// Component is the component a binary carries.
var Component = index.Declare(Name, "Whether a retro or an overhaul is due or open, by SE's one review trigger (components/review-due) over the GitHub names.",
	index.Config("due-after", retro.DueAfter, "How much that came back makes a retro due, a landing 1 and a failure failure-weight: se.toml [retro] due_after."),
	index.Config("failure-weight", retro.FailureWeight, "What an escalated work issue adds: se.toml [retro] failure_weight."),
	index.Config("days", retro.Days, "After how many days since the newest retro started, with anything come back, a retro is due; 0 is off: se.toml [retro] days."),
	index.Config("budget", retro.Budget, "The retro's share of the time in percent, which its min gap holds; 0 is off: se.toml [retro] budget."),
	index.Config("gap-from", retro.GapFrom, "The retro from which retros feed the min gap's control loop; 0 is every one: se.toml [retro] gap_from."),
	index.Config("overhaul-after", overhaul.DueAfter, "How many closed retros make an overhaul due; 0 is off: se.toml [overhaul] due_after."),
	index.Config("overhaul-days", overhaul.Days, "After how many days since the newest overhaul started, with a retro closed, an overhaul is due; 0 is off: se.toml [overhaul] days."),
	index.Config("overhaul-budget", overhaul.Budget, "The overhaul's share of the time in percent, which its min gap holds; 0 is off: se.toml [overhaul] budget."),
	index.Config("overhaul-gap-from", overhaul.GapFrom, "The run from which overhauls feed the min gap's control loop; 0 is every one: se.toml [overhaul] gap_from."),
	index.Config("base", "main", "The integration branch: a work issue landed where a pull request naming it merged into it."),
	index.Derived("due", Due{DueAfter: retro.DueAfter, FailureWeight: retro.FailureWeight, Days: retro.Days, OverhaulAfter: overhaul.DueAfter, OverhaulDays: overhaul.Days}, "What came back since the newest retro started and whether a retro is due or open; the retros closed since the newest overhaul started and whether an overhaul is due or open.",
		func(in In) (Due, error) { return Count(in, Now().UTC()), nil }),
)

func init() { index.Register(Component) }

// Request is the review trigger's request over what the names hold, at now.
func Request(in In, now time.Time) reviewdue.Request {
	req := reviewdue.Request{Now: now, Tracker: in.Tracker, Base: in.Base, Settings: map[string]reviewdue.Settings{
		reviewdue.Retro:    {DueAfter: in.DueAfter, FailureWeight: in.FailureWeight, Days: in.Days, Budget: in.Budget, GapFrom: in.GapFrom},
		reviewdue.Overhaul: {DueAfter: in.OverhaulAfter, Days: in.OverhaulDays, Budget: in.OverhaulBudget, GapFrom: in.OverhaulGapFrom},
	}}
	for _, i := range snap.Issues(in.Issues) {
		req.Issues = append(req.Issues, reviewdue.Issue{Number: i.Number, Title: i.Title, State: i.State, Reason: i.Reason,
			Labels: i.Labels, ClosedAt: i.ClosedAt, CreatedAt: i.CreatedAt, UpdatedAt: i.UpdatedAt})
	}
	for _, p := range snap.Pulls(in.Pulls) {
		req.Pulls = append(req.Pulls, reviewdue.Pull{Number: p.Number, Base: p.Base, Body: p.Body, MergedAt: p.MergedAt})
	}
	return req
}

// Count is the review trigger over what the names hold, at now.
func Count(in In, now time.Time) Due {
	req := Request(in, now)
	d := Due{DueAfter: in.DueAfter, FailureWeight: in.FailureWeight, Days: in.Days, OverhaulAfter: in.OverhaulAfter,
		OverhaulDays: in.OverhaulDays, Issues: len(req.Issues), Pulls: len(req.Pulls), Open: []int{}, OverhaulOpen: []int{}}
	answer, err := reviewdue.Due(req)
	if err != nil {
		d.Error = err.Error()
		return d
	}
	r, o := answer.Retro, answer.Overhaul
	d.Landed, d.Failed, d.Count, d.Due, d.Reason, d.Held, d.MinGapDays, d.Open = r.Landed, r.Failed, r.Count, r.Due, r.Reason, r.HeldReason, r.MinGapDays, r.Open
	d.Since, d.Retro = r.Since, r.SinceRun
	d.Retros, d.OverhaulDue, d.OverhaulReason, d.OverhaulHeld, d.OverhaulGap, d.OverhaulOpen = o.Count, o.Due, o.Reason, o.HeldReason, o.MinGapDays, o.Open
	d.OverhaulSince, d.Overhaul = o.Since, o.SinceRun
	return d
}
