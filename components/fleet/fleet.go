// Package fleet is SE's fleet component: the fleet check's rules as a
// derivation over kern's GitHub snapshot names and origin's branches, so the
// greeting and the integrator read what is stuck or stray live. It is SE's,
// not kern's: the rules are SE's work model. Where no core carries it,
// work_tickets.py fleet-check reads GitHub and asks the same rules through
// `se fleet check` (cli.go); no Python count stands beside it.
package fleet

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"kern/v4/components/github"
	"kern/v4/index"
	"se/components/snap"
)

// Name is the component's name, which the wiring's instances name.
const Name = "fleet"

// The kinds, in the order the findings are listed: work_tickets.py FLEET_KINDS.
var Kinds = []string{"no branch", "quiet branch", "failed check", "conflict", "stray branch",
	"impossible block", "block cycle", "waiting on the person"}

// SE's marks, as work_tickets.py names them.
const (
	InProgress  = "in-progress"
	Person      = "se-person"
	CheckName   = "check"
	ReportBegin = "<!-- se:field-report -->"
	routing     = "Routing"
)

var failed = map[string]bool{"failure": true, "timed_out": true, "cancelled": true,
	"startup_failure": true, "action_required": true}

var workIssue = regexp.MustCompile(`(?i)\bWork issue:\*{0,2}\s*#(\d+)\b`)

// Finding is one stuck or stray piece of work, with its remedy: the shape of
// fleet-check --json's findings.
type Finding struct {
	Kind   string  `json:"kind"`
	Issue  int     `json:"issue"`
	Pull   *int    `json:"pull"`
	Branch *string `json:"branch"`
	What   string  `json:"what"`
	Remedy string  `json:"remedy"`
	Holds  []int   `json:"holds"`
	// Role is the role whose step the remedy is (Remedier), "" for none: the work queue's place
	// Stuck lists it for that role.
	Role string `json:"role"`
}

// Remedier is which role takes the remedy of a finding of each kind: the integrator what is wrong
// with a delivery or a branch it removes, SE what a worker or a decision must restart or untangle.
// A kind it does not name is no agent's: the person's finding is the person's own place in the
// work queue, and starting work is neither stuck nor stray.
var Remedier = map[string]string{
	"failed check":     "integrator",
	"conflict":         "integrator",
	"stray branch":     "integrator",
	"no branch":        "se",
	"quiet branch":     "se",
	"impossible block": "se",
	"block cycle":      "se",
	LimitKind:          "se",
}

// Findings is the component's output: the findings, when they were
// computed and how much of the fleet the names held, so a reader can tell a
// core that has read nothing yet, or only part of the fleet, from a healthy
// fleet. Complete is whether the repository's open issues and its open pull
// requests were each read as a whole list (github/issue-lists and
// github/pull-lists); Since is the oldest read of what the check stands on.
// Only a complete read is healthy: a partial view is no verdict.
type Findings struct {
	At       time.Time `json:"at"`
	Issues   int       `json:"issues"`
	Pulls    int       `json:"pulls"`
	Branches int       `json:"branches"`
	Complete bool      `json:"complete"`
	Since    time.Time `json:"since"`
	Healthy  bool      `json:"healthy"`
	Findings []Finding `json:"findings"`
	// Unread is the blockers a Blocked by names that neither the names nor
	// what was read beside them hold: a caller reads them and asks again.
	Unread []int `json:"unread"`
}

// In is what the derivation reads: the GitHub families whole (the open
// lists among them, whose presence makes a read complete), origin's branches
// and the config.
type In struct {
	Issues     map[string]github.Snapshot `index:"issues"`
	Pulls      map[string]github.Snapshot `index:"pulls"`
	Checks     map[string]github.Snapshot `index:"checks"`
	IssueLists map[string]github.List     `index:"issue-lists"`
	PullLists  map[string]github.List     `index:"pull-lists"`
	// Open are the whole open lists the GitHub component's open-list read (the work queue asks
	// them): each counts as the repository's open issues and its open pull requests read whole.
	Open       map[string]github.Open `index:"open-lists"`
	Branches   map[string]time.Time   `index:"branches"`
	LeaseHours float64                `index:"config/lease-hours"`
	Repository string                 `index:"config/repository"`
	Base       string                 `index:"config/base"`
	Ages       bool                   `index:"config/ages"`
}

// Now is the clock the lease is counted on; a test replaces it.
var Now = time.Now

// Component is the component a binary carries.
var Component = index.Declare(Name, "What is stuck or stray in the fleet, with its remedy, from the GitHub names.",
	index.Config("lease-hours", 3.0, "How long in-progress work may go without a push to its branch: se.toml [fleet] lease_hours."),
	index.Config("repository", "", "The checkout's repository name: an issue labelled repo:<other> keeps its branch elsewhere."),
	index.Config("base", "main", "The integration branch: the pull requests to it are the delivered work."),
	index.Config("ages", false, "Whether a person ask says how long it has been open: se.toml [fleet] ages."),
	index.Derived("findings", Findings{Findings: []Finding{}}, "Each stuck or stray piece of work, with its remedy, as fleet-check --json lists it.",
		func(in In) (Findings, error) { return Check(WithOpen(in), Now().UTC()), nil }),
)

func init() { index.Register(Component) }

type issue = snap.Issue

// OpenFor is how long an issue created at created has been open at now, in
// whole UTC calendar days, as the person finding says it with the setting
// ages on: ", open N days", ", open 1 day" or ", opened today"; "" where the
// creation time cannot be read. work_tickets.py open_for, rule for rule.
func OpenFor(created string, now time.Time) string {
	t, ok := snap.When(created)
	if !ok {
		return ""
	}
	day := func(t time.Time) time.Time {
		u := t.UTC()
		return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
	}
	days := int(day(now).Sub(day(t)).Hours() / 24)
	switch {
	case days <= 0:
		return ", opened today"
	case days == 1:
		return ", open 1 day"
	}
	return fmt.Sprintf(", open %d days", days)
}

// WithOpen is in with each whole open list of the repository added as what it holds: its issues
// and pull requests as snapshots where the families hold no newer read, and the lists as an
// unlabelled open issue list and pull list, so a read of them is complete.
func WithOpen(in In) In {
	if len(in.Open) == 0 {
		return in
	}
	copyOf := func(m map[string]github.Snapshot) map[string]github.Snapshot {
		out := map[string]github.Snapshot{}
		for k, v := range m {
			out[k] = v
		}
		return out
	}
	issues, pulls := copyOf(in.Issues), copyOf(in.Pulls)
	issueLists, pullLists := map[string]github.List{}, map[string]github.List{}
	for k, v := range in.IssueLists {
		issueLists[k] = v
	}
	for k, v := range in.PullLists {
		pullLists[k] = v
	}
	for key, o := range in.Open {
		if !ours(o.Repo, in.Repository) {
			continue
		}
		add := func(family map[string]github.Snapshot, items []any, issuesList bool) {
			for _, d := range items {
				m, ok := d.(map[string]any)
				if !ok {
					continue
				}
				if _, pull := m["pull_request"]; pull && issuesList {
					continue
				}
				n, _ := m["number"].(float64)
				k := "open." + key + "." + strconv.Itoa(int(n))
				family[k] = github.Snapshot{Repo: o.Repo, Number: int(n), Read: o.Checked, Via: o.Via, Data: m}
			}
		}
		add(issues, o.Issues, true)
		add(pulls, o.Pulls, false)
		issueLists["open."+key] = github.List{Repo: o.Repo, State: "open", Read: o.Checked, Via: o.Via, Data: o.Issues}
		pullLists["open."+key] = github.List{Repo: o.Repo, State: "open", Read: o.Checked, Via: o.Via, Data: o.Pulls}
	}
	in.Issues, in.Pulls, in.IssueLists, in.PullLists = dedupe(issues), dedupe(pulls), issueLists, pullLists
	return in
}

// dedupe keeps one snapshot of each number of a repository: the newest read.
func dedupe(family map[string]github.Snapshot) map[string]github.Snapshot {
	newest := map[string]string{}
	for k, s := range family {
		id := strings.ToLower(s.Repo) + "#" + strconv.Itoa(s.Number)
		if s.Number == 0 {
			id = k
		}
		if old, ok := newest[id]; !ok || family[old].Read.Before(s.Read) {
			newest[id] = k
		}
	}
	out := map[string]github.Snapshot{}
	for _, k := range newest {
		out[k] = family[k]
	}
	return out
}

// Check is the fleet check over in at now, on what the names hold. The names
// carry no comments, so the lease of in-progress work without a branch is
// never counted from a Started comment: CheckWith with nothing beside.
func Check(in In, now time.Time) Findings { return CheckWith(in, now, Beside{}) }

// Started is when an in-progress issue's newest Started comment was written
// (At, RFC 3339), or why that cannot be told (Why).
type Started struct {
	At  string `json:"at"`
	Why string `json:"why"`
}

// Beside is what a caller read beside the names, which the core does not
// hold: each in-progress issue's Started comment, the issues a Blocked by
// names outside the lists (read one by one), and the findings of the session
// tools' answers (scripts/limit_restart.py): the worker sessions stopped on a
// usage limit and the SE sessions waiting for input, listed in their place.
type Beside struct {
	Started  map[int]Started
	Blockers map[string]github.Snapshot
	Limits   []Finding
}

// The kinds listed after Kinds: the sessions stopped on a limit, the SE
// sessions waiting for input, and the in-progress work within its lease,
// which is listed but neither stuck nor stray (work_tickets.py LIMIT_KIND,
// WAITING_KIND, STARTING).
const (
	LimitKind   = "stopped on a limit"
	WaitingKind = "waiting for input"
	Starting    = "starting"
)

// CheckWith is the fleet check over in and what was read beside it, at now
// (the fleet check's rules, docs/fleet.md "Fleet check"). Unread is the
// blockers it needed and found neither in the names nor beside them.
func CheckWith(in In, now time.Time, beside Beside) Findings {
	lease := time.Duration(in.LeaseHours * float64(time.Hour))
	leaseText := strconv.FormatFloat(in.LeaseHours, 'g', 6, 64)
	open, closed := map[int]issue{}, map[int]issue{}
	all := snap.Issues(in.Issues)
	for _, i := range all {
		switch i.State {
		case "open":
			open[i.Number] = i
		case "closed":
			closed[i.Number] = i
		}
	}
	checks := map[int]github.Snapshot{}
	for _, s := range in.Checks {
		checks[s.Number] = s
	}
	var pulls []snap.Pull
	for _, p := range snap.Pulls(in.Pulls) {
		if p.State == "open" && p.Base == in.Base {
			pulls = append(pulls, p)
		}
	}
	var found []Finding
	add := func(f Finding) {
		if f.Holds == nil {
			f.Holds = []int{}
		}
		f.Role = Remedier[f.Kind]
		found = append(found, f)
	}
	here := func(i issue) bool {
		var repos []string
		for _, l := range i.Labels {
			if strings.HasPrefix(strings.ToLower(l), "repo:") {
				repos = append(repos, strings.ToLower(l))
			}
		}
		if len(repos) == 0 {
			return true
		}
		for _, r := range repos {
			if r == "repo:"+strings.ToLower(in.Repository) {
				return true
			}
		}
		return false
	}

	for _, n := range sortedKeys(open) {
		i := open[n]
		if !i.Has(InProgress) || !here(i) {
			continue
		}
		branch := i.Title
		pushed, ok := in.Branches[branch]
		if !ok {
			since := "and the lease cannot be counted: its comments were not read"
			if st, read := beside.Started[n]; read {
				since = "and the lease cannot be counted: " + st.Why
				if at, ok := snap.When(st.At); ok {
					if now.Sub(at) <= lease {
						minutes := int(math.Max(0, math.Floor(now.Sub(at).Minutes())))
						add(Finding{Kind: Starting, Issue: n, Branch: &branch,
							What:   fmt.Sprintf("started %d minutes ago, within the lease of %s hours; origin has no branch %s yet", minutes, leaseText, branch),
							Remedy: "none: its worker pushes the branch; listed again as no branch once the lease has passed"})
						continue
					}
					since = fmt.Sprintf("%d hours after its Started comment", int(math.Floor(now.Sub(at).Hours())))
				}
			}
			add(Finding{Kind: "no branch", Issue: n, Branch: &branch,
				What:   fmt.Sprintf("in progress, but origin has no branch %s, %s", branch, since),
				Remedy: fmt.Sprintf("start a worker on #%d (work_tickets.py start), or take in-progress off and label it ready", n)})
		} else if now.Sub(pushed) > lease {
			hours := int(math.Floor(now.Sub(pushed).Hours()))
			add(Finding{Kind: "quiet branch", Issue: n, Branch: &branch,
				What:   fmt.Sprintf("no push to %s for %d hours, over the lease of %s", branch, hours, leaseText),
				Remedy: fmt.Sprintf("read its worker's session; where it stopped, start a worker again on %s, which syncs and delivers what it has", branch)})
		}
	}
	for _, p := range pulls {
		if !strings.Contains(p.Body, ReportBegin) {
			continue
		}
		number := 0
		if m := workIssue.FindStringSubmatch(p.Body); m != nil {
			number, _ = strconv.Atoi(m[1])
		} else {
			for _, n := range sortedKeys(open) {
				if open[n].Title == p.Head {
					number = n
					break
				}
			}
		}
		pull, head := p.Number, p.Head
		check := ""
		if s, ok := checks[p.Number]; ok {
			check = snap.Conclusion(s, CheckName)
		}
		if failed[check] {
			add(Finding{Kind: "failed check", Issue: number, Pull: &pull, Branch: &head,
				What:   fmt.Sprintf("%s concluded %s on %s", CheckName, check, head),
				Remedy: fmt.Sprintf("a worker on %s syncs, makes %s pass and delivers again", head, CheckName)})
		}
		if p.Mergeable == "dirty" || p.Mergeable == "conflicting" {
			add(Finding{Kind: "conflict", Issue: number, Pull: &pull, Branch: &head,
				What:   fmt.Sprintf("%s conflicts with the integration branch", head),
				Remedy: fmt.Sprintf("a worker on %s runs work_tickets.py sync (merge origin/main, never rebase), resolves and delivers again", head)})
		}
	}

	inUse := map[string]bool{}
	for _, i := range open {
		inUse[i.Title] = true
	}
	for _, p := range pulls {
		inUse[p.Head] = true
	}
	for _, n := range sortedKeys(closed) {
		i := closed[n]
		branch := i.Title
		if _, ok := in.Branches[branch]; ok && !inUse[branch] && here(i) {
			add(Finding{Kind: "stray branch", Issue: n, Branch: &branch,
				What:   fmt.Sprintf("#%d is closed, but origin still has %s", n, branch),
				Remedy: fmt.Sprintf("the branch-cleanup workflow's sweep deletes %s where nothing on it can be lost; a branch it keeps waits for the person, and a project without the workflow copies it (se_workflows.py write .github/workflows/branch-cleanup.yml), never a raw delete", branch)})
		}
	}

	blocked := map[int][]int{}
	for n, i := range open {
		blocked[n] = Blockers(i.Body)
	}
	read := map[int]issue{}
	for _, i := range snap.Issues(beside.Blockers) {
		read[i.Number] = i
	}
	unread := map[int]bool{}
	for _, n := range sortedKeys(blocked) {
		for _, b := range blocked[n] {
			if _, ok := open[b]; ok {
				continue
			}
			i, ok := closed[b]
			if !ok {
				i, ok = read[b]
			}
			if !ok {
				unread[b] = true
			}
			if ok && i.Reason == "not_planned" {
				add(Finding{Kind: "impossible block", Issue: n,
					What:   fmt.Sprintf("blocked by #%d, closed as not planned", b),
					Remedy: fmt.Sprintf("take #%d out of #%d's Blocked by and its dependency, or close #%d too", b, n, n)})
			}
		}
	}
	cycles := map[int]bool{}
	for _, start := range sortedKeys(blocked) {
		path, seen := []int{start}, map[int]bool{start: true}
		for len(path) > 0 {
			var following []int
			for _, b := range blocked[path[len(path)-1]] {
				if _, ok := blocked[b]; ok {
					following = append(following, b)
				}
			}
			if contains(following, start) {
				if !cycles[start] {
					for _, n := range path {
						cycles[n] = true
					}
					loop := make([]string, 0, len(path)+1)
					for _, n := range append(append([]int{}, path...), start) {
						loop = append(loop, fmt.Sprintf("#%d", n))
					}
					add(Finding{Kind: "block cycle", Issue: start,
						What:   "blocked by itself: " + strings.Join(loop, " -> "),
						Remedy: "SE decides which of them does not block the other and takes that block out"})
				}
				break
			}
			step, ok := 0, false
			for _, b := range following {
				if !seen[b] {
					step, ok = b, true
					break
				}
			}
			if !ok {
				break
			}
			path = append(path, step)
			seen[step] = true
		}
	}

	for _, n := range sortedKeys(open) {
		if !open[n].Has(Person) {
			continue
		}
		holds, queue := map[int]bool{}, []int{n}
		for len(queue) > 0 {
			current := queue[len(queue)-1]
			queue = queue[:len(queue)-1]
			for waiting, blockers := range blocked {
				if contains(blockers, current) && !holds[waiting] && waiting != n {
					holds[waiting] = true
					queue = append(queue, waiting)
				}
			}
		}
		held := sortedKeys(holds)
		what := fmt.Sprintf("waits for the person (%s)", Person)
		if in.Ages {
			what += OpenFor(open[n].CreatedAt, now)
		}
		if len(held) > 0 {
			names := make([]string, len(held))
			for i, h := range held {
				names[i] = fmt.Sprintf("#%d", h)
			}
			what += ", holding up " + strings.Join(names, ", ")
		}
		add(Finding{Kind: "waiting on the person", Issue: n, What: what,
			Remedy: "SE presents it to the person with the decision skill", Holds: held})
	}

	for _, f := range beside.Limits {
		add(f)
	}
	rank := map[string]int{}
	for i, k := range append(append([]string{}, Kinds...), LimitKind, WaitingKind, Starting) {
		rank[k] = i
	}
	sort.SliceStable(found, func(a, b int) bool {
		if rank[found[a].Kind] != rank[found[b].Kind] {
			return rank[found[a].Kind] < rank[found[b].Kind]
		}
		return found[a].Issue < found[b].Issue
	})
	if found == nil {
		found = []Finding{}
	}
	complete, since := readOf(in)
	stuck := 0
	for _, f := range found {
		if f.Kind != Starting {
			stuck++
		}
	}
	return Findings{At: now, Issues: len(all), Pulls: len(in.Pulls), Branches: len(in.Branches),
		Complete: complete, Since: since, Healthy: complete && stuck == 0, Findings: found,
		Unread: sortedKeys(unread)}
}

// Blockers are the issues of the same repository a body's Blocked by names:
// work_tickets.py blockers_of, its own "## Blocked by" and the routed one.
func Blockers(body string) []int {
	sections := markdownSections(body, 2)
	text := section(sections, "blocked by")
	routed := section(markdownSections(section(sections, strings.ToLower(routing)), 3), "blocked by")
	if routed != "" {
		if text != "" {
			text += "\n\n" + routed
		} else {
			text = routed
		}
	}
	set := map[int]bool{}
	r := []rune(text)
	for i := 0; i < len(r); i++ {
		if r[i] != '#' || (i > 0 && (word(r[i-1]) || strings.ContainsRune("/.-", r[i-1]))) {
			continue
		}
		j := i + 1
		for j < len(r) && r[j] >= '0' && r[j] <= '9' {
			j++
		}
		if j == i+1 || (j < len(r) && word(r[j])) {
			continue
		}
		n, _ := strconv.Atoi(string(r[i+1 : j]))
		set[n] = true
	}
	return sortedKeys(set)
}

func word(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

var comment = regexp.MustCompile(`(?s)<!--.*?-->`)

type sections struct {
	order []string
	text  map[string][]string
}

// markdownSections is work_tickets.py markdown_sections: the sections at one
// heading level, outside fences, heading (case-folded) to text.
func markdownSections(body string, level int) sections {
	heading := regexp.MustCompile(`^` + strings.Repeat("#", level) + `\s+(.+?)\s*$`)
	s := sections{text: map[string][]string{}}
	current := ""
	in, fenced := false, false
	for _, line := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(strings.TrimLeft(line, " \t"), "```") {
			fenced = !fenced
		}
		var m []string
		if !fenced {
			m = heading.FindStringSubmatch(line)
		}
		if m != nil {
			current, in = strings.ToLower(strings.TrimSpace(m[1])), true
			if _, ok := s.text[current]; !ok {
				s.order = append(s.order, current)
				s.text[current] = []string{}
			}
		} else if in {
			s.text[current] = append(s.text[current], line)
		}
	}
	return s
}

// section is the text of the first section whose heading starts with name.
func section(s sections, name string) string {
	for _, h := range s.order {
		if strings.HasPrefix(h, name) {
			return strings.TrimSpace(comment.ReplaceAllString(strings.Join(s.text[h], "\n"), ""))
		}
	}
	return ""
}

func contains(list []int, n int) bool {
	for _, x := range list {
		if x == n {
			return true
		}
	}
	return false
}

func sortedKeys[V any](m map[int]V) []int {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	return keys
}

// readOf is whether in holds a complete read of the repository's open issues
// and open pull requests, a whole list of each (any labels a list asked
// narrow it, so only an unlabelled list counts), and the oldest read time of
// what the check stands on: those lists where complete, else every snapshot.
func readOf(in In) (bool, time.Time) {
	var since time.Time
	older := func(t time.Time) {
		if !t.IsZero() && (since.IsZero() || t.Before(since)) {
			since = t
		}
	}
	whole := func(lists map[string]github.List) (time.Time, bool) {
		var newest time.Time
		for _, l := range lists {
			if strings.ToLower(l.State) == "open" && len(l.Labels) == 0 && ours(l.Repo, in.Repository) &&
				l.Read.After(newest) {
				newest = l.Read
			}
		}
		return newest, !newest.IsZero()
	}
	issues, haveIssues := whole(in.IssueLists)
	pulls, havePulls := whole(in.PullLists)
	if haveIssues && havePulls {
		older(issues)
		older(pulls)
		return true, since
	}
	for _, family := range []map[string]github.Snapshot{in.Issues, in.Pulls} {
		for _, s := range family {
			older(s.Read)
		}
	}
	return false, since
}

// ours is whether repo, <owner>/<name>, is the checkout's repository by its
// name; with no name configured, any repository is.
func ours(repo, name string) bool {
	if name == "" {
		return true
	}
	_, short, _ := strings.Cut(repo, "/")
	return strings.EqualFold(short, name)
}
