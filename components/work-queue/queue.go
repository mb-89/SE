// se:template se/go-package 1.0.0

// Package workqueue is SE's work-queue component: the one answer to "what is open, and what does
// each role do next" over the work root's repositories (components/README.md "The work queue").
// The queue is a pure function of what was read (Build): GitHub's open issues and pull requests of
// each repository the work root names, the fleet's findings, origin's branches, the review
// trigger's countdowns, the worker capacity and the local tickets and notes of this machine's
// worktrees. It writes nothing, claims nothing and orders with fixed keys, no weights and nothing
// random.
package workqueue

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"se/components/fleet"
	"se/components/snap"
)

// SE's labels, as work_tickets.py names them.
const (
	WorkLabel     = "work"
	ReadyLabel    = "ready"
	InProgress    = "in-progress"
	PersonLabel   = "se-person"
	Escalated     = "escalated"
	Backlogged    = "backlogged"
	PauseLabel    = "pause"
	FieldReport   = "field-report"
	OffTemplate   = "off-template"
	ReviewMarker  = "<!-- se:review -->"
	ReportMarker  = fleet.ReportBegin
	ownerStepName = "owner step"
)

// NotStartable are the labels that keep a ready issue from being started (work_tickets.py
// NOT_STARTABLE_LABELS); WaitingOnPerson those that make it wait on a person.
var (
	NotStartable    = []string{Backlogged, FieldReport, InProgress, OffTemplate}
	WaitingOnPerson = []string{PersonLabel, Escalated}
)

// Item is one entry of the queue: the role it is for, its place, what it is and the one step its
// role takes, with the guidance to read and the templates to fill, and why it stands where it does.
// Next repeats Step for kern's served view (kern's docs/mcp.md "Served outputs").
type Item struct {
	Role      string   `json:"role"`
	Place     string   `json:"place"`
	Kind      string   `json:"kind"`
	Repo      string   `json:"repo"`
	Number    int      `json:"number"`
	Title     string   `json:"title"`
	Link      string   `json:"link"`
	Step      string   `json:"step"`
	Next      string   `json:"next"`
	Guidance  []string `json:"guidance"`
	Templates []string `json:"templates"`
	Why       string   `json:"why"`
	// Worktree is the worktree a local ticket or note lies in, "" for every other item.
	Worktree string `json:"worktree,omitempty"`
}

// Queue is the component's output: every role's items in order, the work root it read, how much
// it read and since when, and each issue's lane on the Timeline.
type Queue struct {
	Since        time.Time         `json:"since"`
	Complete     bool              `json:"complete"`
	Issues       int               `json:"issues"`
	Pulls        int               `json:"pulls"`
	Repositories []string          `json:"repositories"`
	Paused       []int             `json:"paused"`
	Entries      []Item            `json:"entries"`
	Lanes        map[string]string `json:"lanes"`
	// LaneRules are the Timeline's lane rules, which Lanes were placed by.
	LaneRules []LaneRule `json:"lane_rules,omitempty"`
	// Holds are why each open issue is not startable, by its key: the first reason Hold gives.
	Holds map[string]string `json:"holds"`
	Error string            `json:"error,omitempty"`
}

// Ticket is a local ticket of a worktree's .se/work, a held one or one in todo.
type Ticket struct {
	Name    string    `json:"name"`
	Title   string    `json:"title"`
	State   string    `json:"state"` // held or todo
	Created time.Time `json:"created"`
}

// Note is a local note of a worktree's .se/work/notes, resolved or not.
type Note struct {
	Name     string    `json:"name"`
	Title    string    `json:"title"`
	Resolved bool      `json:"resolved"`
	Created  time.Time `json:"created"`
}

// Worktree is one worktree of this machine's checkout and the local work it holds.
type Worktree struct {
	Path    string   `json:"path"`
	Branch  string   `json:"branch"`
	Tickets []Ticket `json:"tickets"`
	Notes   []Note   `json:"notes"`
}

// State is what Build reads: everything the queue stands on, already read.
type State struct {
	// Repositories is the work root, each <owner>/<repository>, in its order.
	Repositories []string
	// Issues and Pulls are what was read of them: the open ones, and any closed issue known.
	Issues []snap.Issue
	Pulls  []snap.Pull
	// Complete is whether the open issues and pull requests of every repository were read
	// whole; Since the oldest of those reads.
	Complete bool
	Since    time.Time
	// Home is the repository of this machine's checkout, whose branches Branches are and whose
	// fleet the findings are; Unused the branches that are only an unused claim.
	Home     string
	Branches map[string]time.Time
	Unused   map[string]bool
	Base     string
	Findings []fleet.Finding
	// RetroDue and OverhaulDue are the review trigger's verdicts, with their reasons.
	RetroDue, OverhaulDue       bool
	RetroReason, OverhaulReason string
	// Capacity is how many more workers may start: below 0 no limit.
	Capacity int
	// Reviewed are the pull requests, <owner>/<repo>#<n>, a review comment was read on.
	Reviewed map[string]bool
	// Delivered are the issues, <owner>/<repo>#<n>, a caller read a delivering pull request of,
	// beside those the pulls deliver.
	Delivered map[string]bool
	// Worktrees are this machine's, the checkout's own first.
	Worktrees []Worktree
	Now       time.Time
}

// key is an issue's or pull request's key across the work root: <owner>/<repo>#<n>, lower case.
func key(repo string, n int) string { return strings.ToLower(repo) + "#" + strconv.Itoa(n) }

func has(labels []string, names ...string) bool {
	for _, l := range labels {
		for _, n := range names {
			if strings.EqualFold(l, n) {
				return true
			}
		}
	}
	return false
}

// foreign is a Blocked by line's reference to another repository's issue: owner/repo#n or a link.
var foreign = regexp.MustCompile(`(?:(?:^|[^\w./-])([\w.-]+/[\w.-]+)#(\d+)\b)|(?:/([\w.-]+/[\w.-]+)/(?:issues|pull)/(\d+)\b)`)

// release is the release a line names: v2.3.0 or 2.3.0 (work_tickets.py RELEASE_VERSION).
var release = regexp.MustCompile(`(?:^|[^\w.])v?\d+\.\d+\.\d+\b`)

// Blocker is one issue a Blocked by names, in its repository, and whether its line names the
// release that holds it.
type Blocker struct {
	Repo     string
	Number   int
	Released bool
}

// BlockersOf are the issues an issue's Blocked by names: its own repository's (fleet.Blockers)
// and another repository's, each with whether its line names a release.
func BlockersOf(i snap.Issue) []Blocker {
	var out []Blocker
	for _, n := range fleet.Blockers(i.Body) {
		out = append(out, Blocker{Repo: i.Repo, Number: n})
	}
	text := sectionText(i.Body, "blocked by")
	for _, line := range strings.Split(text, "\n") {
		for _, m := range foreign.FindAllStringSubmatch(line, -1) {
			repo, num := m[1], m[2]
			if repo == "" {
				repo, num = m[3], m[4]
			}
			if strings.EqualFold(repo, i.Repo) {
				continue
			}
			n, _ := strconv.Atoi(num)
			out = append(out, Blocker{Repo: repo, Number: n, Released: release.MatchString(line)})
		}
	}
	return out
}

// sectionText is the text of a body's first level-2 section whose heading starts with name.
func sectionText(body, name string) string {
	var b strings.Builder
	in, fenced := false, false
	for _, line := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(strings.TrimLeft(line, " \t"), "```") {
			fenced = !fenced
		}
		if !fenced && strings.HasPrefix(line, "## ") {
			if in {
				break
			}
			in = strings.HasPrefix(strings.ToLower(strings.TrimSpace(line[3:])), name)
			continue
		}
		if in {
			b.WriteString(line + "\n")
		}
	}
	return strings.TrimSpace(regexp.MustCompile(`(?s)<!--.*?-->`).ReplaceAllString(b.String(), ""))
}

// LaneRule is one row of the Timeline's lane rules: an issue whose Field equals Equals (a label it
// carries, its state or state reason), or that has the field at all where Exists, goes to Lane;
// the first rule that matches wins, and a rule with no field matches every issue. Lane "" hides it.
type LaneRule struct {
	Field  string `json:"field,omitempty"`
	Equals string `json:"equals,omitempty"`
	Exists bool   `json:"exists,omitempty"`
	Lane   string `json:"lane"`
}

// LaneRules are the Timeline's one rule of lanes, in order: Lane reads them, and the Timeline's
// page writes them into its live read's derive (scripts/timeline.py), so the page and a build
// place every issue alike. delivery is whether a pull request carries the issue's field report.
var LaneRules = []LaneRule{
	{Field: "labels", Equals: FieldReport, Lane: ""},
	{Field: "state_reason", Equals: "not_planned", Lane: ""},
	{Field: "state_reason", Equals: "duplicate", Lane: ""},
	{Field: "state", Equals: "closed", Lane: "done"},
	{Field: "labels", Equals: Backlogged, Lane: "backlog"},
	{Field: "delivery", Exists: true, Lane: "waiting"},
	{Field: "labels", Equals: InProgress, Lane: "today"},
	{Field: "labels", Equals: ReadyLabel, Lane: "next"},
	{Field: "labels", Equals: PersonLabel, Lane: "needs-you"},
	{Lane: ""},
}

// Lane is where the Timeline shows an issue, by LaneRules: done, backlog, waiting, today,
// needs-you, next, or "" (hidden); delivered is whether a pull request carries its field report.
func Lane(i snap.Issue, delivered bool) string {
	for _, r := range LaneRules {
		match := false
		switch r.Field {
		case "":
			match = true
		case "labels":
			match = has(i.Labels, r.Equals)
		case "state":
			match = i.State == r.Equals
		case "state_reason":
			match = i.Reason == r.Equals
		case "delivery":
			match = delivered
		}
		if match {
			return r.Lane
		}
	}
	return ""
}

// Hold is why an issue is not startable, "" where it is: closed, held by a blocker (Blocked), not
// labelled work and ready, labelled as not startable or waiting on the person, assigned, or
// claimed by its branch on origin.
func Hold(i snap.Issue, s *State, open map[string]snap.Issue, known map[string]snap.Issue) string {
	if i.State != "open" {
		return "closed"
	}
	if why := Blocked(i, open, known); why != "" {
		return why
	}
	if why := Startable(i); why != "" {
		return why
	}
	if strings.EqualFold(i.Repo, s.Home) {
		if _, ok := s.Branches[i.Title]; ok && !s.Unused[i.Title] {
			return "origin has its branch " + i.Title + ": claimed"
		}
	}
	return ""
}

// Startable is why an open issue's own labels and assignees keep it from starting, "" where they do
// not: not labelled work and ready, labelled as not startable or waiting on the person, or
// assigned. Hold asks it after Blocked; a start on its own claim asks it of the issue as claimed.
func Startable(i snap.Issue) string {
	switch {
	case !has(i.Labels, WorkLabel) || !has(i.Labels, ReadyLabel):
		return "not labelled work and ready"
	case has(i.Labels, NotStartable...):
		return "labelled " + strings.Join(matching(i.Labels, NotStartable), ", ")
	case has(i.Labels, WaitingOnPerson...):
		return "waits on the person (" + strings.Join(matching(i.Labels, WaitingOnPerson), ", ") + ")"
	case len(i.Assignees) > 0:
		return "assigned to " + strings.Join(i.Assignees, ", ")
	}
	return ""
}

// Key is how Blocked's open and known issues are keyed: `<owner>/<repo>#<n>`, lower case.
func Key(repo string, n int) string { return key(repo, n) }

// Blocked is why a blocker holds an issue, "" where none does: GitHub's issue dependencies, an
// issue its Blocked by names that is open, not read or closed as not planned, or another
// repository's issue whose line names no release that holds it.
func Blocked(i snap.Issue, open map[string]snap.Issue, known map[string]snap.Issue) string {
	if i.BlockedBy > 0 {
		return fmt.Sprintf("blocked by %d open issue(s) (GitHub's dependencies)", i.BlockedBy)
	}
	for _, b := range BlockersOf(i) {
		k := key(b.Repo, b.Number)
		name := fmt.Sprintf("#%d", b.Number)
		if !strings.EqualFold(b.Repo, i.Repo) {
			name = b.Repo + name
		}
		if _, ok := open[k]; ok {
			return "blocked by " + name + ", open"
		}
		blocker, read := known[k]
		switch {
		case read && blocker.State != "closed":
			return "blocked by " + name + ", which could not be read"
		case blocker.Reason == "not_planned":
			return "blocked by " + name + ", closed as not planned"
		case !strings.EqualFold(b.Repo, i.Repo) && !b.Released:
			return "blocked by " + name + " until a release holds it: its Blocked by line names none"
		}
	}
	return ""
}

func matching(labels, names []string) []string {
	var out []string
	for _, n := range names {
		if has(labels, n) {
			out = append(out, n)
		}
	}
	return out
}

// candidate is one item before it is placed, with its ordering keys.
type candidate struct {
	Item
	unblocks int
	created  time.Time
}

// Build answers the queue over s: each role's places in its order, the idle places where its
// actionable ones are empty, and one item where nothing is open (requirements in
// components/README.md "The work queue").
func Build(s State) Queue {
	q := Queue{Since: s.Since, Complete: s.Complete, Repositories: append([]string{}, s.Repositories...),
		Paused: []int{}, Entries: []Item{}, Lanes: map[string]string{}, Holds: map[string]string{}, LaneRules: LaneRules}
	order := map[string]int{}
	for i, r := range s.Repositories {
		order[strings.ToLower(r)] = i
	}
	inRoot := func(repo string) bool { _, ok := order[strings.ToLower(repo)]; return ok }

	open, known := map[string]snap.Issue{}, map[string]snap.Issue{}
	var issues []snap.Issue
	for _, i := range s.Issues {
		if !inRoot(i.Repo) {
			continue
		}
		k := key(i.Repo, i.Number)
		known[k] = i
		if i.State == "open" {
			open[k] = i
			issues = append(issues, i)
			q.Issues++
		}
	}
	var pulls []snap.Pull
	for _, p := range s.Pulls {
		if inRoot(p.Repo) && p.State == "open" {
			pulls = append(pulls, p)
			q.Pulls++
		}
	}

	// unblocks: how many open issues name it in their Blocked by, or GitHub's count where higher.
	unblocks := map[string]int{}
	for _, i := range issues {
		for _, b := range BlockersOf(i) {
			unblocks[key(b.Repo, b.Number)]++
		}
	}
	for _, i := range issues {
		if k := key(i.Repo, i.Number); i.Blocking > unblocks[k] {
			unblocks[k] = i.Blocking
		}
	}

	delivered := map[string]bool{}
	for k := range s.Delivered {
		delivered[strings.ToLower(k)] = true
	}
	var deliveries []snap.Pull
	for _, p := range pulls {
		if (s.Base == "" || p.Base == s.Base) && strings.Contains(p.Body, ReportMarker) {
			deliveries = append(deliveries, p)
			if n := workIssueOf(p, issues); n > 0 {
				delivered[key(p.Repo, n)] = true
			}
		}
	}
	for _, i := range s.Issues {
		if inRoot(i.Repo) {
			if lane := Lane(i, delivered[key(i.Repo, i.Number)]); lane != "" {
				q.Lanes[key(i.Repo, i.Number)] = lane
			}
		}
	}

	var pauses []snap.Issue
	for _, i := range issues {
		if has(i.Labels, PauseLabel) {
			pauses = append(pauses, i)
			q.Paused = append(q.Paused, i.Number)
		}
	}

	byRole := map[string]map[string][]candidate{}
	add := func(role, place string, c candidate) {
		p := Places[place]
		c.Role, c.Place = role, place
		if c.Step == "" {
			c.Step = p.Step
		}
		c.Next = c.Step
		if c.Guidance == nil {
			c.Guidance = append([]string{}, p.Guidance...)
		}
		if c.Templates == nil {
			c.Templates = append([]string{}, p.Templates...)
		}
		if byRole[role] == nil {
			byRole[role] = map[string][]candidate{}
		}
		byRole[role][place] = append(byRole[role][place], c)
	}
	issueItem := func(i snap.Issue, why string) candidate {
		created, _ := snap.When(i.CreatedAt)
		return candidate{Item: Item{Kind: "issue", Repo: i.Repo, Number: i.Number, Title: i.Title,
			Link: i.URL, Why: why}, unblocks: unblocks[key(i.Repo, i.Number)], created: created}
	}
	pullItem := func(p snap.Pull, why string) candidate {
		created, _ := snap.When(p.CreatedAt)
		return candidate{Item: Item{Kind: "pull", Repo: p.Repo, Number: p.Number, Title: p.Title,
			Link: p.URL, Why: why}, created: created}
	}

	// Next: the startable work issues, for the worker, the integrator and, where capacity
	// allows, SE to dispatch.
	running := 0
	for _, i := range issues {
		if has(i.Labels, InProgress) {
			running++
		}
	}
	for _, i := range issues {
		if why := Hold(i, &s, open, known); why != "" {
			q.Holds[key(i.Repo, i.Number)] = why
			continue
		}
		why := "open, work and ready, unclaimed, and no blocker open"
		add(Worker, Next, issueItem(i, why))
		add(Integrator, Next, issueItem(i, why))
		if s.Capacity != 0 {
			c := issueItem(i, why+"; capacity allows another worker")
			c.Step = "dispatch a worker on it: work_tickets.py start --issue " + strconv.Itoa(i.Number)
			c.Templates = []string{"delivery-notice"}
			add(SE, Next, c)
		}
	}

	// The delivered pull requests: the integrator lands them, the reviewer reviews those not reviewed.
	for _, p := range deliveries {
		add(Integrator, Waiting, pullItem(p, "open to "+p.Base+" with a field report"))
		if !s.Reviewed[key(p.Repo, p.Number)] {
			add(Reviewer, Review, pullItem(p, "delivered, and no review comment read on it"))
		}
	}

	// The fleet's findings, each for the role its kind names.
	for _, f := range s.Findings {
		role := f.Role
		if !Agent(role) {
			continue
		}
		c := candidate{Item: Item{Kind: "finding", Repo: s.Home, Number: f.Issue, Title: f.Kind + ": " + f.What,
			Step: f.Remedy, Why: "the fleet check found " + f.Kind}}
		if i, ok := open[key(s.Home, f.Issue)]; ok {
			c.Link, c.created, c.unblocks = i.URL, created(i), unblocks[key(i.Repo, i.Number)]
		}
		if f.Pull != nil {
			c.Number, c.Kind = *f.Pull, "pull"
			for _, p := range pulls {
				if p.Number == *f.Pull && strings.EqualFold(p.Repo, s.Home) {
					c.Link = p.URL
				}
			}
		}
		add(role, Stuck, c)
	}

	// SE: the escalations and the reviews due; the person: what needs them and the owner steps.
	for _, i := range issues {
		switch {
		case has(i.Labels, Escalated):
			add(SE, Escalations, issueItem(i, "open and labelled "+Escalated))
			add(Person, NeedsYou, issueItem(i, "an escalation SE presents to you"))
		case has(i.Labels, PersonLabel) && !has(i.Labels, Backlogged):
			add(Person, NeedsYou, issueItem(i, "open and labelled "+PersonLabel))
		}
		if step := ownerStep(i.Body); step != "" {
			c := issueItem(i, "its Owner step names a step only you take")
			c.Step = step
			add(Person, OwnerSteps, c)
		}
	}
	if s.RetroDue {
		add(SE, Due, candidate{Item: Item{Kind: "retro", Title: "a retro is due", Why: s.RetroReason,
			Step: "start a retro agent in its own session (retro.py)", Templates: []string{"retro"}}})
	}
	if s.OverhaulDue {
		add(SE, Due, candidate{Item: Item{Kind: "overhaul", Title: "an overhaul is due", Why: s.OverhaulReason,
			Step: "start an overhaul agent in its own session (overhaul.py)", Templates: []string{"overhaul"}}})
	}

	// The local work: the worker's own held tickets, and every worktree's open notes.
	var notes []candidate
	for wi, w := range s.Worktrees {
		for _, t := range w.Tickets {
			if t.State != "held" {
				continue
			}
			c := candidate{Item: Item{Kind: "ticket", Title: t.Title, Link: t.Name, Worktree: w.Path,
				Why: "a held local ticket of " + w.Path}, created: t.Created}
			if wi == 0 {
				add(Worker, Held, c)
			}
			notes = append(notes, c)
		}
		for _, n := range w.Notes {
			if !n.Resolved {
				notes = append(notes, candidate{Item: Item{Kind: "note", Title: n.Title, Link: n.Name, Worktree: w.Path,
					Why: "an unresolved local note of " + w.Path}, created: n.Created})
			}
		}
	}

	// The idle places: the backlog to clarify, the open notes and what no open issue names.
	var backlog, leftover []candidate
	for _, i := range issues {
		if has(i.Labels, Backlogged) {
			backlog = append(backlog, issueItem(i, "backlogged: nothing else is open for this role"))
		}
	}
	for _, p := range s.Pulls {
		if !inRoot(p.Repo) || !strings.Contains(p.Body, ReportMarker) {
			continue
		}
		for _, item := range NotDeliveredOf(p.Body) {
			if !named(item, p, issues) {
				c := pullItem(p, "its field report's Not delivered names it, and no open issue does")
				c.Kind, c.Title = "leftover", item
				leftover = append(leftover, c)
			}
		}
	}

	for _, role := range Roles {
		var items []Item
		if Agent(role) && len(pauses) > 0 {
			i := pauses[0]
			items = []Item{place(role, Paused, candidate{Item: Item{Kind: "issue", Repo: i.Repo, Number: i.Number,
				Title: "Paused by #" + strconv.Itoa(i.Number) + " " + i.Title, Link: i.URL,
				Why: "an open issue labelled " + PauseLabel + " pauses every agent role"}})}
		} else {
			for _, name := range Actionable[role] {
				items = append(items, sorted(role, name, byRole[role][name], order)...)
			}
			if Agent(role) && len(items) == 0 {
				items = append(items, sorted(role, ClarifyBacklog, backlog, order)...)
				var own []candidate
				for _, n := range notes {
					if role != Worker || (len(s.Worktrees) > 0 && n.Worktree == s.Worktrees[0].Path && n.Kind == "note") {
						own = append(own, n)
					}
				}
				items = append(items, sorted(role, OpenNotes, own, order)...)
				items = append(items, sorted(role, NotDelivered, leftover, order)...)
			}
		}
		if len(items) == 0 {
			items = []Item{empty(role, s)}
		}
		q.Entries = append(q.Entries, items...)
	}
	return q
}

func created(i snap.Issue) time.Time { t, _ := snap.When(i.CreatedAt); return t }

// empty is the one item of a role with nothing open: nothing to do, or, from an incomplete read,
// how much was read and since when, never an empty queue.
func empty(role string, s State) Item {
	since := s.Since.UTC().Format(time.RFC3339)
	if !s.Complete {
		read := 0
		for _, i := range s.Issues {
			if i.State == "open" {
				read++
			}
		}
		return place(role, Partial, candidate{Item: Item{Kind: "partial",
			Title: fmt.Sprintf("partial: %d issues read, since %s", read, since),
			Why:   "the open issues and pull requests of the work root were not all read whole"}})
	}
	return place(role, Nothing, candidate{Item: Item{Kind: "nothing", Title: "nothing to do, since " + since,
		Why: "every place of the role is empty on a complete read"}})
}

func place(role, name string, c candidate) Item {
	p := Places[name]
	c.Role, c.Place = role, name
	if c.Step == "" {
		c.Step = p.Step
	}
	c.Next = c.Step
	if c.Guidance == nil {
		c.Guidance = append([]string{}, p.Guidance...)
	}
	if c.Templates == nil {
		c.Templates = append([]string{}, p.Templates...)
	}
	return c.Item
}

// sorted is a place's items in the queue's fixed order: most open items unblocked first, then the
// oldest, then the repository's position in the work root, then the lowest number; each item's why
// names the keys that placed it.
func sorted(role, name string, cs []candidate, order map[string]int) []Item {
	cs = append([]candidate{}, cs...)
	sort.SliceStable(cs, func(a, b int) bool {
		x, y := cs[a], cs[b]
		switch {
		case x.unblocks != y.unblocks:
			return x.unblocks > y.unblocks
		case !x.created.Equal(y.created):
			return x.created.Before(y.created)
		case order[strings.ToLower(x.Repo)] != order[strings.ToLower(y.Repo)]:
			return order[strings.ToLower(x.Repo)] < order[strings.ToLower(y.Repo)]
		case x.Number != y.Number:
			return x.Number < y.Number
		}
		return x.Link < y.Link
	})
	out := make([]Item, len(cs))
	for i, c := range cs {
		keys := fmt.Sprintf("%s for %s; %s; unblocks %d", name, role, c.Why, c.unblocks)
		if !c.created.IsZero() {
			keys += ", created " + c.created.UTC().Format(time.RFC3339)
		}
		if c.Repo != "" {
			keys += fmt.Sprintf(", %s at %d in the work root", c.Repo, order[strings.ToLower(c.Repo)]+1)
		}
		c.Why = keys
		out[i] = place(role, name, c)
	}
	return out
}

// workIssueOf is the work issue a delivered pull request names (its Work issue line), else the
// open issue its branch is named like.
func workIssueOf(p snap.Pull, issues []snap.Issue) int {
	if m := regexp.MustCompile(`(?i)\bWork issue:\*{0,2}\s*#(\d+)\b`).FindStringSubmatch(p.Body); m != nil {
		n, _ := strconv.Atoi(m[1])
		return n
	}
	for _, i := range issues {
		if strings.EqualFold(i.Repo, p.Repo) && i.Title == p.Head {
			return i.Number
		}
	}
	return 0
}

// ownerStep is the first line of an issue's Owner step section, "" where it has none or None.
func ownerStep(body string) string {
	for _, line := range strings.Split(sectionText(body, ownerStepName), "\n") {
		line = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(line), "-*0123456789. "))
		if line != "" && !strings.EqualFold(strings.TrimRight(line, "."), "none") {
			return line
		}
	}
	return ""
}

// NotDeliveredOf are the top-level bullets of a field report's Not delivered, each its text; none
// where it says None.
func NotDeliveredOf(body string) []string {
	var out []string
	for _, line := range strings.Split(sectionText(body, "not delivered"), "\n") {
		if !strings.HasPrefix(line, "- ") && !strings.HasPrefix(line, "* ") {
			continue
		}
		text := strings.TrimSpace(line[2:])
		if text != "" && !strings.EqualFold(strings.TrimRight(text, "."), "none") {
			out = append(out, text)
		}
	}
	return out
}

var ref = regexp.MustCompile(`#(\d+)\b`)

// named is whether an open issue names a Not delivered item: the item names an open issue of the
// pull request's repository, or an open issue names the pull request.
func named(item string, p snap.Pull, issues []snap.Issue) bool {
	pr := regexp.MustCompile(`(?:^|[^\w/])#` + strconv.Itoa(p.Number) + `\b`)
	for _, m := range ref.FindAllStringSubmatch(item, -1) {
		n, _ := strconv.Atoi(m[1])
		for _, i := range issues {
			if i.Number == n && strings.EqualFold(i.Repo, p.Repo) {
				return true
			}
		}
	}
	for _, i := range issues {
		if strings.EqualFold(i.Repo, p.Repo) && pr.MatchString(i.Body) {
			return true
		}
	}
	return false
}
