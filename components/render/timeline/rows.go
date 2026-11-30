package timeline

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

// The labels the places come from.
const (
	FieldReport = "field-report"
	Backlogged  = "backlogged"
	InProgress  = "in-progress"
	Ready       = "ready"
	Person      = "se-person"
)

// HiddenReasons are the reasons an issue closes as that hide it.
var HiddenReasons = []string{"not_planned", "duplicate"}

// DefaultIntegrationBranch is the integration branch of a repository whose se.toml names none
// (work model "Integration branch").
const DefaultIntegrationBranch = "main"

// Place is where an entry goes: its key and the name the page shows.
type Place struct{ Key, Name string }

// Places are the places in the table's order: open work first, then the ideas waiting for the
// person, then what is done.
var Places = []Place{{"today", "Today"}, {"waiting", "Waiting for integrator"}, {"needs-you", "Needs you"},
	{"next", "Next"}, {"backlog", "Backlog"}, {"done", "Done"}}

// PlaceName is the name the page shows of the place key.
func PlaceName(key string) string {
	for _, p := range Places {
		if p.Key == key {
			return p.Name
		}
	}
	return ""
}

func placeIndex(name string) int {
	for i, p := range Places {
		if p.Name == name {
			return i
		}
	}
	return len(Places)
}

// Delivered is the status of an issue a pull request delivered.
const Delivered = "delivered, waiting for the integrator"

func has(labels []string, label string) bool {
	for _, l := range labels {
		if l == label {
			return true
		}
	}
	return false
}

// Deliveries are a repository's delivered issues, by number: each open pull request to its
// integration branch that carries a field report, the lowest first, under the issue it names. A
// snapshot without pull requests has none.
func Deliveries(r Repository) map[int]PullRequest {
	branch := r.IntegrationBranch
	if branch == "" {
		branch = DefaultIntegrationBranch
	}
	pulls := append([]PullRequest{}, r.PullRequests...)
	sort.SliceStable(pulls, func(a, b int) bool { return pulls[a].Number < pulls[b].Number })
	found := map[int]PullRequest{}
	for _, p := range pulls {
		if p.Base == branch && p.FieldReport && p.WorkIssue != 0 {
			if _, ok := found[p.WorkIssue]; !ok {
				found[p.WorkIssue] = p
			}
		}
	}
	return found
}

// PlaceOf is where an issue goes: done, backlog, waiting, today, needs-you, next, or "" (hidden).
// delivered is whether an open pull request delivered it.
func PlaceOf(i Issue, delivered bool) string {
	switch {
	case has(i.Labels, FieldReport):
		return ""
	case i.State == "closed":
		if has(HiddenReasons, i.StateReason) {
			return ""
		}
		return "done"
	case has(i.Labels, Backlogged):
		return "backlog"
	case delivered:
		return "waiting"
	case has(i.Labels, InProgress):
		return "today"
	case has(i.Labels, Ready):
		return "next"
	case has(i.Labels, Person):
		return "needs-you"
	}
	return ""
}

// NeedsYou is whether an issue is open, labelled se-person and not backlogged.
func NeedsYou(i Issue) bool {
	return i.State == "open" && has(i.Labels, Person) && !has(i.Labels, Backlogged)
}

// Status is what an entry waits for, from its state, labels and delivery alone, so the live read
// derives it again.
func Status(i Issue, delivered bool) string {
	switch {
	case i.State == "closed":
		return "done"
	case has(i.Labels, Backlogged):
		return "waiting for your input"
	case has(i.Labels, Person):
		return "needs you"
	case delivered:
		return Delivered
	case has(i.Labels, InProgress):
		return "in progress"
	case has(i.Labels, Ready):
		return "ready"
	}
	return "open"
}

// plannedLine is the one line that plans an issue (work model "Issues"): `Planned: yyyy-mm-dd` on
// a line of its own; its digits are re's \d, of any script, which then names no day.
var plannedLine = regexp.MustCompile(`^Planned:[ \t]*(\pN{4}-\pN{2}-\pN{2})[ \t]*$`)

// Planned is the day an issue's body plans it for, from its first `Planned: yyyy-mm-dd` line; ""
// without one, or where that line names no day.
func Planned(body string) string {
	for _, line := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		match := plannedLine.FindStringSubmatch(line)
		if match == nil || !allDigits(match[1]) {
			continue
		}
		day := match[1]
		for _, r := range day {
			if r > 0x7f {
				return ""
			}
		}
		when, err := time.Parse("2006-01-02", day)
		if err != nil || when.Year() < 1 {
			return ""
		}
		return day
	}
	return ""
}

// allDigits is whether every character of a yyyy-mm-dd match but its dashes is re's \d.
func allDigits(day string) bool {
	for _, r := range day {
		if r != '-' && !isDigit(r) {
			return false
		}
	}
	return true
}

// isoTime is the times Python's datetime.fromisoformat reads here: a day, or a day and a time to
// the minute or finer, with an offset or none.
var isoTime = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})(?:[T ](\d{2}):(\d{2})(?::(\d{2})(?:[.,](\d{1,9}))?)?(Z|[+-]\d{2}:?\d{2}(?::?\d{2})?)?)?$`)

// parseTime reads an ISO time as Python's datetime.fromisoformat reads it ("Z" as UTC); one without
// an offset is read as UTC.
func parseTime(stamp string) (time.Time, bool) {
	m := isoTime.FindStringSubmatch(stamp)
	if m == nil {
		return time.Time{}, false
	}
	layout, value := "2006-01-02", m[1]
	if m[2] != "" {
		layout += "T15:04"
		value += "T" + m[2] + ":" + m[3]
		if m[4] != "" {
			layout += ":05"
			value += ":" + m[4]
			if m[5] != "" {
				layout += "." + strings.Repeat("0", len(m[5]))
				value += "." + m[5]
			}
		}
		if offset := m[6]; offset != "" && offset != "Z" {
			digits := strings.ReplaceAll(offset[1:], ":", "")
			layout += "-070000"
			value += offset[:1] + digits + strings.Repeat("0", 6-len(digits))
		}
	}
	when, err := time.Parse(layout, value)
	if err != nil || when.Year() < 1 {
		return time.Time{}, false
	}
	return when, true
}

// Day is the UTC day of a timestamp, yyyy-mm-dd; "" for a time Python would not read.
func Day(stamp string) string {
	when, ok := parseTime(stamp)
	if !ok {
		return ""
	}
	return when.UTC().Format("2006-01-02")
}

// WaitingDays are the whole UTC calendar days from since to readAt, never below 0; ok is false
// without since.
func WaitingDays(since, readAt string) (days int, ok bool) {
	if since == "" {
		return 0, false
	}
	from, err1 := time.Parse("2006-01-02", Day(since))
	to, err2 := time.Parse("2006-01-02", Day(readAt))
	if err1 != nil || err2 != nil {
		return 0, false
	}
	days = int(to.Sub(from).Hours() / 24)
	if days < 0 {
		days = 0
	}
	return days, true
}

// NeedsYouMark is the "needs you" mark's text: bare without an age (aged false), else how long it
// has waited.
func NeedsYouMark(days int, aged bool) string {
	switch {
	case !aged:
		return "needs you"
	case days == 0:
		return "needs you, today"
	case days == 1:
		return "needs you, 1 day"
	}
	return fmt.Sprintf("needs you, %d days", days)
}

// Mark is what the build alone knows of an open entry at place: the pull request that delivered it
// (number, 0 for none), its planned day ("planned", or "late" once passed) and, with ages, how long
// it has needed you. Never read live, so it never moves a row.
func Mark(i Issue, place string, delivery int, today string, ages bool, readAt string) string {
	var parts []string
	if place == "waiting" {
		parts = append(parts, fmt.Sprintf("pull request #%d", delivery))
	}
	if place == "today" || place == "next" || place == "needs-you" {
		if plan := Planned(i.Body); plan != "" {
			if plan < today {
				parts = append(parts, "late, planned "+plan)
			} else {
				parts = append(parts, "planned "+plan)
			}
		}
	}
	if ages && NeedsYou(i) {
		if days, ok := WaitingDays(i.PersonSince, readAt); ok {
			parts = append(parts, NeedsYouMark(days, true))
		}
	}
	return strings.Join(parts, "; ")
}

// LaneName is the repository a row names: <repo> of <owner>/<repo>.
func LaneName(name string) string {
	_, repo, found := strings.Cut(name, "/")
	if !found {
		return name
	}
	return repo
}

// Item is what a row numbers: an issue's number or a release's tag.
type Item struct {
	Number int
	Tag    string // "" for an issue
}

func (i Item) String() string {
	if i.Tag != "" {
		return i.Tag
	}
	return fmt.Sprint(i.Number)
}

// Row is one row of the table: its columns (repository, place, date, number, subject, status,
// mark), what the live read compares (state, state reason, labels, and delivery: the link of the
// pull request that delivered it, or ""), its note's path, its link and its goal.
type Row struct {
	Repository  string
	Number      Item
	Place       string
	Date        string
	Subject     string
	Status      string
	Mark        string
	State       string
	StateReason string
	Labels      []string
	Delivery    string
	Path        string
	URL         string
	Goal        string
}

// sortKey is how rows sort within a date: an issue (kind 0) by its number, a release (kind 1) by
// the numbers of its tag, compared as Python compares tuples of integers.
type sortKey struct {
	kind    int
	number  int      // an issue's
	numbers []string // a release's, decimal digits without leading zeros
}

func compareNumbers(a, b string) int {
	if len(a) != len(b) {
		if len(a) < len(b) {
			return -1
		}
		return 1
	}
	return strings.Compare(a, b)
}

func (k sortKey) compare(o sortKey) int {
	switch {
	case k.kind != o.kind:
		return k.kind - o.kind
	case k.kind == 0 && k.number < o.number:
		return -1
	case k.kind == 0 && k.number > o.number:
		return 1
	}
	for i := 0; i < len(k.numbers) && i < len(o.numbers); i++ {
		if c := compareNumbers(k.numbers[i], o.numbers[i]); c != 0 {
			return c
		}
	}
	return len(k.numbers) - len(o.numbers)
}

func normalNumber(digits string) string {
	trimmed := strings.TrimLeft(digits, "0")
	if trimmed == "" {
		return "0"
	}
	return trimmed
}

// version is the numbers of a tag, each run of digits in it.
func version(tag string) []string {
	var numbers []string
	var run []rune
	for _, r := range tag + " " {
		if isDigit(r) {
			run = append(run, r)
			continue
		}
		if len(run) > 0 {
			numbers = append(numbers, normalNumber(asciiDigits(run)))
			run = nil
		}
	}
	return numbers
}

// Rows are the table's rows from the snapshot alone, in its order: by place (Places), newest first
// in each, the newest by its date (the day an issue closed or was opened, a release was tagged),
// then the higher number or version. A hidden issue has no row.
func Rows(s *Snapshot, ages bool) []Row {
	today := Day(s.ReadAt)
	type keyed struct {
		row Row
		key sortKey
	}
	var found []keyed
	for _, r := range s.Repositories {
		lane := LaneName(r.Name)
		delivered := Deliveries(r)
		for _, i := range r.Issues {
			var pull PullRequest
			if i.State == "open" {
				pull = delivered[i.Number]
			}
			where := PlaceOf(i, pull.URL != "")
			if where == "" {
				continue
			}
			stamp := i.CreatedAt
			if where == "done" {
				stamp = i.ClosedAt
			}
			date := ""
			if stamp != "" {
				date = Day(stamp)
			}
			labels := append([]string{}, i.Labels...)
			sort.Strings(labels)
			found = append(found, keyed{Row{
				Repository: lane, Number: Item{Number: i.Number}, Place: PlaceName(where), Date: date,
				Subject: QuotedLinks(i.Title, nil), Status: Status(i, pull.URL != ""),
				Mark: Mark(i, where, pull.Number, today, ages, s.ReadAt), State: i.State,
				StateReason: i.StateReason, Labels: labels, Delivery: pull.URL,
				Path: fmt.Sprintf("entries/%s-%d.md", lane, i.Number), URL: i.URL, Goal: Goal(i.Body),
			}, sortKey{kind: 0, number: i.Number}})
		}
		for _, rel := range r.Releases {
			if rel.PublishedAt == "" {
				continue
			}
			found = append(found, keyed{Row{
				Repository: lane, Number: Item{Tag: rel.Tag}, Place: PlaceName("done"), Date: Day(rel.PublishedAt),
				Subject: "Release " + rel.Tag, Status: "done", State: "closed", Labels: []string{},
				Path: fmt.Sprintf("entries/%s-%s.md", lane, rel.Tag), URL: rel.URL,
			}, sortKey{kind: 1, numbers: version(rel.Tag)}})
		}
	}
	// Python sorts newest first, keeping the order of equal entries, then by place.
	sort.SliceStable(found, func(a, b int) bool {
		if found[a].row.Date != found[b].row.Date {
			return found[a].row.Date > found[b].row.Date
		}
		return found[a].key.compare(found[b].key) > 0
	})
	sort.SliceStable(found, func(a, b int) bool {
		return placeIndex(found[a].row.Place) < placeIndex(found[b].row.Place)
	})
	rows := make([]Row, len(found))
	for i, k := range found {
		rows[i] = k.row
	}
	return rows
}
