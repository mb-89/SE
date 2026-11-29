// Package reviewdue is SE's one review trigger: when a review of SE's own
// work falls due; filing.go is the review's filing stage. A review has two kinds, the retro and the overhaul; they
// share this trigger and its inhibitor, and a kind adds only what it counts
// and its share of the time (docs/fleet.md "Retro due").
//
// Every caller asks it: the retro-due component for the greeting, and SE's
// Python (`retro.py due`, `retro.py collect`, the filing check) through
// scripts/review_door.py and the verb `se review-due`
// (components/cmd/review-due), so no other place computes when a review is
// due. It needs nothing but the standard library and ghread, itself the
// standard library's alone, so its command builds in a moment.
//
// The trigger: what a kind counts since the newest run of that kind started
// (its creation), weighted into a count; due at `due_after`, or `days` days
// after that start with anything counted. The inhibitor: no run of a kind is
// due before `min_gap` since that kind's newest run started. `min_gap` starts
// at StartGap and is derived from the recorded runs, never stored: after each
// closed run, its share of the time is its blocking time
// (filed to closed) over its window (the previous run's start to its start),
// and `min_gap` grows by the share's error against the kind's budget,
// proportionally (gap × share ÷ budget), never under MinGap. The budgets
// together hold at most Total of the time (Check).
package reviewdue

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"regexp"
	"se/components/ghread"
	"sort"
	"strconv"
	"strings"
	"time"
)

// The kinds, as their runs' issues name them.
const (
	Retro    = "retro"
	Overhaul = "overhaul"
)

// SE's marks, as retro.py names them.
const (
	RetroLabel = "retro"
	RetroStem  = "docs/retro-"
	Work       = "work"
	Escalated  = "escalated"
	// RedMain marks a work issue whose landing's post-merge check on the integration branch
	// failed; LimitStop one whose worker stopped on a usage limit before delivering (SE#1747).
	// Each is a failure, counted beside the issue's landing.
	RedMain   = "red-main"
	LimitStop = "limit-stop"
)

// FailureMarks are the labels that each count as one failure of a work issue, whether it landed
// or not: work_tickets.py mark writes them.
var FailureMarks = []string{RedMain, LimitStop}

// The control loop's constants: where min_gap starts, its floor, and the share all kinds' budgets
// may take together, in percent.
const (
	StartGap = 48 * time.Hour
	MinGap   = 24 * time.Hour
	Total    = 10
)

// overhaulName is overhaul.py OVERHAUL_NAME: `overhaul-<yyyymmdd>`, or, filed before the name
// rule, `docs/overhaul-<yyyymmdd>`.
var overhaulName = regexp.MustCompile(`^(?:docs/)?overhaul-\d{8}$`)

var reference = regexp.MustCompile(`(?i)\b(?:fixes|refs|closes)\s+(?:#(\d+)|https://[^/\s]+/([^/\s]+/[^/\s]+)/issues/(\d+))\b`)

// Issue is an issue as the trigger reads it.
type Issue struct {
	Number    int      `json:"number"`
	Title     string   `json:"title"`
	State     string   `json:"state"`        // open or closed
	Reason    string   `json:"state_reason"` // lower case
	Labels    []string `json:"labels"`
	ClosedAt  string   `json:"closed_at"`
	CreatedAt string   `json:"created_at"`
	UpdatedAt string   `json:"updated_at"`
}

// Has says whether the issue carries the label, as written.
func (i Issue) Has(label string) bool { return ghread.HasLabel(i.Labels, label) }

// Pull is a pull request as the trigger reads it.
type Pull struct {
	Number   int    `json:"number"`
	Base     string `json:"base"`
	Body     string `json:"body"`
	MergedAt string `json:"merged_at"`
}

// Settings is one kind's se.toml table ([retro], [overhaul]), each built in (Defaults): how much
// makes a run due (0: that rule off, a retro's at least 1), what a failure weighs (a retro's),
// after how many days one with anything counted is due (0: off) and its budget in percent of the
// time (0: the inhibitor off).
type Settings struct {
	DueAfter      int `json:"due_after"`
	FailureWeight int `json:"failure_weight"`
	Days          int `json:"days"`
	Budget        int `json:"budget"`
}

// Defaults is each kind's built-in settings: retro 7% and overhaul 3%, together Total.
var Defaults = map[string]Settings{
	Retro:    {DueAfter: 20, FailureWeight: 5, Days: 7, Budget: 7},
	Overhaul: {DueAfter: 3, Days: 30, Budget: 3},
}

// Request is what a caller asks: the issues and pull requests it read, the tracker its pull
// requests name issues of, the integration branch, the moment, each kind's se.toml table as the
// project wrote it (Given; a key it leaves out takes its built-in, a key the trigger does not read
// is left alone), and, for a run's collect, the run (Run) whose window it reads: then the moment
// is that run's start and only the runs started before it count.
type Request struct {
	Now      time.Time                 `json:"now"`
	Tracker  string                    `json:"tracker"`
	Base     string                    `json:"base"`
	Settings map[string]Settings       `json:"-"`
	Given    map[string]map[string]any `json:"settings"`
	Issues   []Issue                   `json:"issues"`
	Pulls    []Pull                    `json:"pulls"`
	Run      int                       `json:"run,omitempty"`
}

// Share is one closed run's point of the control loop: its share of the time and the min_gap it
// leaves, in days.
type Share struct {
	Run     int     `json:"run"`
	Share   float64 `json:"share"`
	GapDays float64 `json:"gap_days"`
}

// Countdown is one kind's answer: what it counted since the newest run of the kind started (Since,
// from run SinceRun; "" and 0: the whole history), weighted into Count, the days since that start,
// whether that makes a run due (Due, why in Reason) or the inhibitor holds it (Held, why in
// HeldReason), the min_gap in days and the loop's points, and the kind's open runs.
type Countdown struct {
	Kind        string   `json:"kind"`
	Since       string   `json:"since"`
	SinceRun    int      `json:"since_run"`
	Landed      int      `json:"landed"`
	Failed      int      `json:"failed"`
	Count       int      `json:"count"`
	Settings    Settings `json:"settings"`
	ElapsedDays int      `json:"elapsed_days"`
	Due         bool     `json:"due"`
	Reason      string   `json:"reason"`
	Held        bool     `json:"held"`
	HeldReason  string   `json:"held_reason"`
	MinGapDays  float64  `json:"min_gap_days"`
	Shares      []Share  `json:"shares"`
	Open        []int    `json:"open"`
	Counted     []int    `json:"counted"`
}

// Answer is both kinds' countdowns and the labels the retro counts as failures (FailureMarks),
// which work_tickets.py mark writes.
type Answer struct {
	Retro        Countdown `json:"retro"`
	Overhaul     Countdown `json:"overhaul"`
	FailureMarks []string  `json:"failure_marks"`
}

// IsRetro is retro.py is_retro.
func IsRetro(i Issue) bool { return strings.HasPrefix(i.Title, RetroStem) || i.Has(RetroLabel) }

// IsOverhaul is overhaul.py is_overhaul.
func IsOverhaul(i Issue) bool { return overhaulName.MatchString(strings.TrimSpace(i.Title)) }

// of is the test of a kind's runs.
func of(kind string) func(Issue) bool {
	if kind == Overhaul {
		return IsOverhaul
	}
	return IsRetro
}

func isDuplicate(i Issue) bool { return i.Reason == "duplicate" || i.Has("duplicate") }

// counted is a run that counts: not closed as a duplicate or not planned.
func countedRun(i Issue) bool { return !isDuplicate(i) && i.Reason != "not_planned" }

// When reads a time as GitHub writes it; ok is false for none.
func When(s string) (time.Time, bool) { return ghread.When(s) }

// start is when a run started: its creation, else its close, with the moment as given.
func start(i Issue) (time.Time, string, bool) {
	if t, ok := When(i.CreatedAt); ok {
		return t, i.CreatedAt, true
	}
	t, ok := When(i.ClosedAt)
	return t, i.ClosedAt, ok
}

// run is one counted run of a kind with its start.
type run struct {
	issue Issue
	start time.Time
	at    string
}

// runs is the counted runs of a kind, oldest start first.
func runs(all []Issue, kind string) []run {
	var out []run
	for _, i := range all {
		if t, at, ok := start(i); of(kind)(i) && countedRun(i) && ok {
			out = append(out, run{i, t, at})
		}
	}
	// Oldest first; of runs started together, the lowest number counts as the newest.
	sort.SliceStable(out, func(a, b int) bool {
		if out[a].start.Equal(out[b].start) {
			return out[a].issue.Number > out[b].issue.Number
		}
		return out[a].start.Before(out[b].start)
	})
	return out
}

// Check refuses settings out of range, naming the key and the built-in: whole numbers, 0 for off,
// a retro's due_after at least 1, and the budgets together at most Total.
func Check(settings map[string]Settings) error {
	sum := 0
	for _, kind := range []string{Retro, Overhaul} {
		s := settings[kind]
		d := Defaults[kind]
		for _, field := range []struct {
			key        string
			value, def int
		}{{"due_after", s.DueAfter, d.DueAfter}, {"failure_weight", s.FailureWeight, d.FailureWeight},
			{"days", s.Days, d.Days}, {"budget", s.Budget, d.Budget}} {
			least := 0
			if kind == Retro && field.key == "due_after" {
				least = 1
			}
			if field.value < least {
				return fmt.Errorf("%s.%s is %d; it must be a whole number of at least %d (the built-in is %d)", kind, field.key, field.value, least, field.def)
			}
		}
		sum += s.Budget
	}
	if sum > Total {
		return fmt.Errorf("retro.budget and overhaul.budget take %d%% together; reviews may take at most %d%% of the time", sum, Total)
	}
	return nil
}

// Gap is a kind's min_gap and the loop's points, derived from its counted runs (oldest first):
// each closed run with a run before it moves the gap by its share against the
// budget; a budget of 0 is no inhibitor.
func gap(rs []run, budget int) (time.Duration, []Share) {
	if budget <= 0 {
		return 0, []Share{}
	}
	g := StartGap
	shares := []Share{}
	for n := 1; n < len(rs); n++ {
		r := rs[n]
		closed, ok := When(r.issue.ClosedAt)
		window := r.start.Sub(rs[n-1].start)
		if r.issue.State != "closed" || !ok || window <= 0 {
			continue
		}
		share := closed.Sub(r.start).Hours() / window.Hours()
		g = time.Duration(float64(g) * share * 100 / float64(budget))
		if g < MinGap {
			g = MinGap
		}
		shares = append(shares, Share{Run: r.issue.Number, Share: round(share), GapDays: round(g.Hours() / 24)})
	}
	return g, shares
}

func round(v float64) float64 { return math.Round(v*10000) / 10000 }

// reason is why a countdown is due, or "" where it is not.
func reason(kind string, count int, what string, dueAfter, days, elapsed int) string {
	if dueAfter > 0 && count >= dueAfter {
		return fmt.Sprintf("%d %s since the last %s (due at %d)", count, what, kind, dueAfter)
	}
	if days > 0 && count > 0 && elapsed >= days {
		return fmt.Sprintf("%d days since the last %s with %d %s (due after %d days)", elapsed, kind, count, what, days)
	}
	return ""
}

// given reads a kind's table as the project wrote it over its built-ins: each key the trigger
// reads a whole number, refused otherwise.
func given(kind string, table map[string]any) (Settings, error) {
	s := Defaults[kind]
	for key, field := range map[string]*int{"due_after": &s.DueAfter, "failure_weight": &s.FailureWeight,
		"days": &s.Days, "budget": &s.Budget} {
		value, ok := table[key]
		if !ok || (kind == Overhaul && key == "failure_weight") {
			continue
		}
		number, whole := value.(float64)
		if !whole || number != math.Trunc(number) {
			return s, fmt.Errorf("%s.%s is %v; it must be a whole number", kind, key, value)
		}
		*field = int(number)
	}
	return s, nil
}

// Due answers the request: each kind's countdown, by Settings where the caller gives them, else
// by Given over the built-ins.
func Due(req Request) (Answer, error) {
	settings := map[string]Settings{}
	for kind := range Defaults {
		s, ok := req.Settings[kind]
		if !ok {
			var err error
			if s, err = given(kind, req.Given[kind]); err != nil {
				return Answer{}, err
			}
		}
		settings[kind] = s
	}
	if err := Check(settings); err != nil {
		return Answer{}, err
	}
	now, all := req.Now, req.Issues
	if req.Run != 0 {
		var target *Issue
		for n := range all {
			if all[n].Number == req.Run {
				target = &all[n]
			}
		}
		if target == nil {
			return Answer{}, fmt.Errorf("run #%d is not among the issues read", req.Run)
		}
		t, _, ok := start(*target)
		if !ok {
			return Answer{}, fmt.Errorf("run #%d names no start", req.Run)
		}
		now = t
		var before []Issue
		for _, i := range all {
			if s, _, ok := start(i); i.Number != req.Run && (!(IsRetro(i) || IsOverhaul(i)) || ok && s.Before(t)) {
				before = append(before, i)
			}
		}
		all = before
	}
	retro := retroCount(all, req.Pulls, req.Tracker, req.Base, settings[Retro], now)
	overhaul := overhaulCount(all, settings[Overhaul], now)
	return Answer{Retro: retro, Overhaul: overhaul, FailureMarks: FailureMarks}, nil
}

// newest is where a kind's countdown starts: its newest counted run's start, if any.
func newest(rs []run) (run, bool) {
	if len(rs) == 0 {
		return run{}, false
	}
	return rs[len(rs)-1], true
}

// countdown fills what every kind shares: the start, the days, the reason, the inhibitor and the
// open runs.
func countdown(kind string, all []Issue, s Settings, count int, what string, moments []time.Time, now time.Time) Countdown {
	rs := runs(all, kind)
	c := Countdown{Kind: kind, Count: count, Settings: s, Open: []int{}}
	last, has := newest(rs)
	begin := last.start
	if has {
		c.Since, c.SinceRun = last.at, last.issue.Number
	}
	for _, m := range moments {
		if !has || m.Before(begin) {
			begin, has = m, true
		}
	}
	if has {
		c.ElapsedDays = int(math.Floor(now.Sub(begin).Hours() / 24))
	}
	c.Reason = reason(kind, count, what, s.DueAfter, s.Days, c.ElapsedDays)
	g, shares := gap(rs, s.Budget)
	c.MinGapDays, c.Shares = round(g.Hours()/24), shares
	if c.Reason != "" && c.SinceRun != 0 && now.Sub(last.start) < g {
		c.Held = true
		c.HeldReason = fmt.Sprintf("%.1f days since %s #%d started, under its min gap of %.1f days",
			now.Sub(last.start).Hours()/24, kind, c.SinceRun, g.Hours()/24)
	}
	c.Due = c.Reason != "" && !c.Held
	for _, i := range all {
		if i.State == "open" && of(kind)(i) {
			c.Open = append(c.Open, i.Number)
		}
	}
	sort.Ints(c.Open)
	return c
}

// retroCount is the retro's trigger: what came back since the newest retro started. A work issue
// that landed adds 1, a partial landing among them (one labelled Escalated whose pull request
// merged into the base); any other work issue labelled Escalated updated since then adds
// failure_weight, and each of its FailureMarks adds failure_weight more, landed or not. Opening an
// issue counts nothing; nothing after now counts.
func retroCount(all []Issue, pulls []Pull, tracker, base string, s Settings, now time.Time) Countdown {
	last, has := newest(runs(all, Retro))
	after := func(value string) (time.Time, bool) {
		t, ok := When(value)
		return t, ok && (!has || t.After(last.start)) && !t.After(now)
	}
	naming := map[int][]Pull{}
	for _, p := range pulls {
		if n, ok := Reference(p.Body, tracker); ok {
			naming[n] = append(naming[n], p)
		}
	}
	landing := func(i Issue) (Pull, bool) {
		candidates := append([]Pull(nil), naming[i.Number]...)
		sort.Slice(candidates, func(a, b int) bool { return candidates[a].Number > candidates[b].Number })
		for _, p := range candidates {
			if p.MergedAt != "" && p.Base == base {
				return p, true
			}
		}
		return Pull{}, false
	}
	var moments []time.Time
	landed, failed := 0, 0
	counted := map[int]bool{}
	var numbers []int
	for _, i := range all {
		closedAt, ok := after(i.ClosedAt)
		if i.State != "closed" || !i.Has(Work) || IsRetro(i) || !ok {
			continue
		}
		if _, l := landing(i); l && !isDuplicate(i) && i.Reason != "not_planned" {
			landed++
			counted[i.Number] = true
			numbers = append(numbers, i.Number)
			moments = append(moments, closedAt)
		}
	}
	for _, i := range all {
		if !i.Has(Work) || IsRetro(i) {
			continue
		}
		marks := 0
		for _, mark := range FailureMarks {
			if i.Has(mark) {
				marks++
			}
		}
		if updated, ok := after(i.UpdatedAt); ok && marks > 0 {
			failed += marks
			numbers = append(numbers, i.Number)
			moments = append(moments, updated)
		}
		if !i.Has(Escalated) {
			continue
		}
		// A partial landing is a landing, never a failure.
		if p, l := landing(i); l {
			if merged, ok := after(p.MergedAt); ok && !counted[i.Number] {
				landed++
				counted[i.Number] = true
				numbers = append(numbers, i.Number)
				moments = append(moments, merged)
			}
			continue
		}
		if updated, ok := after(i.UpdatedAt); ok {
			failed++
			numbers = append(numbers, i.Number)
			moments = append(moments, updated)
		}
	}
	c := countdown(Retro, all, s, landed+failed*s.FailureWeight, "came back", moments, now)
	c.Landed, c.Failed = landed, failed
	sort.Ints(numbers)
	c.Counted = []int{}
	for k, n := range numbers {
		if k == 0 || numbers[k-1] != n {
			c.Counted = append(c.Counted, n)
		}
	}
	return c
}

// overhaulCount is the overhaul's trigger: the retros closed since the newest overhaul started; a
// retro closed as a duplicate or not planned does not count.
func overhaulCount(all []Issue, s Settings, now time.Time) Countdown {
	last, has := newest(runs(all, Overhaul))
	var moments []time.Time
	numbers := []int{}
	for _, i := range all {
		closedAt, ok := When(i.ClosedAt)
		if i.State == "closed" && IsRetro(i) && ok && (!has || closedAt.After(last.start)) && !closedAt.After(now) && countedRun(i) {
			moments = append(moments, closedAt)
			numbers = append(numbers, i.Number)
		}
	}
	c := countdown(Overhaul, all, s, len(moments), "retros closed", moments, now)
	sort.Ints(numbers)
	c.Counted = numbers
	return c
}

// Reference is the issue of tracker a pull request's body first names with Fixes, Refs or Closes:
// retro.py reference.
func Reference(body, tracker string) (int, bool) {
	m := reference.FindStringSubmatch(body)
	if m == nil {
		return 0, false
	}
	if m[1] != "" {
		n, _ := strconv.Atoi(m[1])
		return n, true
	}
	parts := strings.Split(tracker, "/")
	if len(parts) > 2 {
		parts = parts[len(parts)-2:]
	}
	if !strings.EqualFold(m[2], strings.Join(parts, "/")) {
		return 0, false
	}
	n, _ := strconv.Atoi(m[3])
	return n, true
}

// Serve answers one request read as JSON from in with its answer's JSON on out: the verb `se
// review-due` and its stand-alone command.
func Serve(in io.Reader, out io.Writer) error {
	var req Request
	if err := json.NewDecoder(in).Decode(&req); err != nil {
		return fmt.Errorf("the request is no review-due request: %v", err)
	}
	answer, err := Due(req)
	return writeAnswer(out, answer, err)
}

// writeAnswer writes a verb's answer as one line of JSON, or answers its error.
func writeAnswer(out io.Writer, answer any, err error) error {
	if err != nil {
		return err
	}
	data, err := json.Marshal(answer)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "%s\n", data)
	return err
}
