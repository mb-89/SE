package delegation

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"se/components/fleet"
)

// ready: the startable work issues and the claimed ones, as work_tickets.py `ready_and_claimed`
// read them, and each claim judged live or stale by its beat line.

func init() { startHandlers["ready"] = runReady }

// FleetLabel marks a field report's issue, which no worker starts.
const FleetLabel = "field-report"

// notStartable are the labels that keep a work issue from starting, whatever its others say.
var notStartable = []string{BacklogLabel, FleetLabel, InProgressLabel, OffTemplateLabel}

// waitingOnPerson are the labels of an issue that waits on a person.
var waitingOnPerson = []string{PersonLabel, "escalated"}

// candidate is a ready work issue as ready_and_claimed reads it.
type candidate struct {
	item *Obj
}

func (c candidate) number() int   { return Int(c.item.Get("number")) }
func (c candidate) title() string { return Str(c.item.Get("title")) }

// repositoryLabel is the label that scopes the checkout's tracker issues, `repo:<name>`.
func repositoryLabel(ctx context.Context, root string) string {
	return "repo:" + RepositoryName(ctx, root)
}

// scoped are the labels of a listing: wanted, with the repository's unless allRepos.
func scoped(ctx context.Context, root string, allRepos bool, wanted ...string) []string {
	if allRepos {
		return wanted
	}
	return append(wanted, repositoryLabel(ctx, root))
}

// concurrently runs calls at the same time and answers the first error, in their order.
func concurrently(calls ...func() error) error {
	errs := make([]error, len(calls))
	var wg sync.WaitGroup
	for i, call := range calls {
		wg.Add(1)
		go func(i int, call func() error) {
			defer wg.Done()
			errs[i] = call()
		}(i, call)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// blockerState is an issue's state and state reason in lower case, as fleet_issue reads them.
type blockerState struct{ state, reason string }

func stateOf(item *Obj) blockerState {
	reason := Str(firstOf(item, "state_reason", "stateReason"))
	return blockerState{strings.ToLower(Str(item.Get("state"))), strings.ToLower(reason)}
}

// held is one blocker that still holds an issue, and why.
type held struct {
	number int
	why    string
}

// holdingBlockers are the blockers the body's Blocked by names that still hold it: open, closed as
// not planned, or not read where states has none (work_tickets.py holding_blockers).
func holdingBlockers(body string, states map[int]*blockerState) []held {
	var found []held
	for _, n := range fleet.Blockers(body) {
		s, ok := states[n]
		switch {
		case !ok || s == nil:
			found = append(found, held{n, "not read"})
		case s.state != "closed":
			found = append(found, held{n, "open"})
		case s.reason == "not_planned":
			found = append(found, held{n, "closed as not planned"})
		}
	}
	return found
}

// heldBy names the blockers that hold an issue: `#4 (open), #9 (not read)`.
func heldBy(found []held) string {
	parts := make([]string, len(found))
	for i, h := range found {
		parts[i] = fmt.Sprintf("#%d (%s)", h.number, h.why)
	}
	return strings.Join(parts, ", ")
}

func hasLabel(item *Obj, names []string) bool {
	for _, have := range labelNames(item) {
		for _, name := range names {
			if have == name {
				return true
			}
		}
	}
	return false
}

func assigned(item *Obj) bool {
	list, _ := item.Get("assignees").([]any)
	return len(list) > 0
}

// readyAndClaimed are the startable work issues: open, work and ready, not held, not waiting on a
// person, unblocked, with no branch yet (or only an unused claim of it), and unless allowHeld on no
// part a box leases; and the claimed ones, the open issues labelled in-progress.
func (env Env) readyAndClaimed(ctx context.Context, repo Repo, allRepos, allowExisting, allowHeld bool) ([]candidate, []*Obj, error) {
	g := gitHub{env.Door, repo, ctx}
	var listed, active []*Obj
	err := concurrently(func() (err error) {
		listed, err = g.issueList("open", scoped(ctx, env.Root, allRepos, "work", "ready"), 200, "")
		return
	}, func() (err error) {
		active, err = g.issueList("open", scoped(ctx, env.Root, allRepos, InProgressLabel), 200, "")
		return
	})
	if err != nil {
		return nil, nil, err
	}
	var leases map[string]*lease
	for _, item := range listed {
		if len(partsOf(item)) > 0 && !allowHeld && leases == nil {
			var err error
			if leases, err = allLeases(g); err != nil {
				return nil, nil, err
			}
		}
	}
	var startable []candidate
	for _, item := range listed {
		if hasLabel(item, notStartable) || hasLabel(item, waitingOnPerson) || assigned(item) {
			continue
		}
		if parts := partsOf(item); len(parts) > 0 && leases[parts[0]] != nil {
			continue // its part's box takes it at its next pull
		}
		startable = append(startable, candidate{item})
	}
	states := map[int]*blockerState{}
	for _, item := range append(append([]*Obj{}, listed...), active...) {
		states[Int(item.Get("number"))] = &blockerState{"open", ""}
	}
	named := map[int]bool{}
	for _, c := range startable {
		for _, n := range fleet.Blockers(Str(c.item.Get("body"))) {
			if _, ok := states[n]; !ok {
				named[n] = true
			}
		}
	}
	verdicts := make([]bool, len(startable))
	var calls []func() error
	for i, c := range startable {
		calls = append(calls, func() (err error) {
			verdicts[i], err = env.startableNow(ctx, g, repo, c, allowExisting)
			return
		})
	}
	read := map[int]*blockerState{}
	var mu sync.Mutex
	for n := range named {
		calls = append(calls, func() error {
			item, err := g.obj("issues/" + itoa(n))
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				s := stateOf(item)
				read[n] = &s
			} else {
				read[n] = nil // not read: it holds its candidates (rule gen-003)
			}
			return nil
		})
	}
	if err := concurrently(calls...); err != nil {
		return nil, nil, err
	}
	for n, s := range read {
		states[n] = s
	}
	var found []candidate
	for i, c := range startable {
		holding := holdingBlockers(Str(c.item.Get("body")), states)
		for _, h := range holding {
			if h.why == "not read" {
				fmt.Fprintf(env.Stderr, "ready: #%d is held: its blocker #%d could not be read\n", c.number(), h.number)
			}
		}
		if verdicts[i] && len(holding) == 0 {
			found = append(found, c)
		}
	}
	return found, active, nil
}

// startableNow is whether a candidate has no native blocker and no branch yet, or only an unused
// claim of it on the issue's remote (allowExisting: any branch).
func (env Env) startableNow(ctx context.Context, g gitHub, repo Repo, c candidate, allowExisting bool) (bool, error) {
	detail, err := g.obj("issues/" + itoa(c.number()))
	if err != nil {
		return false, err
	}
	if summary, ok := detail.Get("issue_dependencies_summary").(*Obj); ok && Int(summary.Get("blocked_by")) != 0 {
		return false, nil
	}
	if allowExisting {
		return true, nil
	}
	branch := c.title()
	exists, err := env.branchExists(ctx, branch, repo)
	if err != nil {
		return false, err
	}
	return !exists || (!env.localBranch(ctx, branch) && env.unusedClaim(ctx, repo, branch) != ""), nil
}

// claim is a claimed issue as ready reads it: live while its beat is younger than the claim
// timeout, stale where it is older or there is none; its beat's age where it has one.
type claim struct {
	number int
	title  string
	live   bool
	age    time.Duration
	beat   bool
}

func claimOf(item *Obj, now time.Time, timeout time.Duration) claim {
	c := claim{number: Int(item.Get("number")), title: Str(item.Get("title"))}
	if at, ok := beatOf(Str(item.Get("body"))); ok {
		c.beat, c.age = true, now.Sub(at)
		if c.age < 0 {
			c.age = 0
		}
		c.live = c.age < timeout
	}
	return c
}

// hoursText is a duration as `<h> h <mm> min`, to the minute.
func hoursText(d time.Duration) string {
	minutes := int(d / time.Minute)
	return fmt.Sprintf("%d h %02d min", minutes/60, minutes%60)
}

func claimLine(c claim, timeout time.Duration) string {
	if c.live && c.beat {
		return fmt.Sprintf("claimed #%d %s: live, beat %s ago", c.number, c.title, hoursText(c.age))
	}
	beat := "no beat"
	if c.beat {
		beat = "beat " + hoursText(c.age) + " ago"
	}
	return fmt.Sprintf("claimed #%d %s: stale, %s, past the %s claim timeout", c.number, c.title, beat, hoursText(timeout))
}

func staleClaimsLine(claims []claim) string {
	var stale []string
	for _, c := range claims {
		if !c.live {
			stale = append(stale, "#"+itoa(c.number))
		}
	}
	if len(stale) == 0 {
		return ""
	}
	return "Stale claims for the person: " + strings.Join(stale, ", ") + ". Nothing frees a claim on its own: releasing one (deleting its branch, taking off in-progress and the beat line) is the person's step, which SE prepares (work model, Issues)"
}

// claimLines are the claims of the issues in progress, lowest first, and the stale ones' line.
func claimLines(items []*Obj, now time.Time, timeout time.Duration) []string {
	claims := make([]claim, len(items))
	for i, item := range items {
		claims[i] = claimOf(item, now, timeout)
	}
	sort.SliceStable(claims, func(a, b int) bool { return claims[a].number < claims[b].number })
	var lines []string
	for _, c := range claims {
		lines = append(lines, claimLine(c, timeout))
	}
	if stale := staleClaimsLine(claims); stale != "" {
		lines = append(lines, stale)
	}
	return lines
}

// toolItems are the items of a GitHub tool's list answer: the list, or its key's list.
func toolItems(data any, key string) []*Obj {
	if o, ok := data.(*Obj); ok {
		data = o.Get(key)
	}
	list, _ := data.([]any)
	var items []*Obj
	for _, v := range list {
		if o, ok := v.(*Obj); ok {
			items = append(items, o)
		}
	}
	return items
}

func runReady(ctx context.Context, env Env, a Args) (int, error) {
	var claimed []*Obj
	if a.Given("claimed") {
		data, err := jsonAnswer(a.Str("claimed"), "claimed issues")
		if err != nil {
			return 0, err
		}
		for _, item := range toolItems(data, "issues") {
			state := "open"
			if truthy(item.Get("state")) {
				state = strings.ToLower(Str(item.Get("state")))
			}
			if hasLabel(item, []string{InProgressLabel}) && state == "open" {
				claimed = append(claimed, item)
			}
		}
	} else {
		repo, err := ResolveRepo(ctx, env.Root, a.Str("repo"))
		if err != nil {
			return 0, err
		}
		startable, active, err := env.readyAndClaimed(ctx, repo, a.On("all-repos"), false, false)
		if err != nil {
			return 0, err
		}
		if a.On("json") { // for a Python caller, work_tickets.py's queue and a landing's next start
			listed := []any{}
			for _, c := range startable {
				listed = append(listed, O("number", c.number(), "title", c.title()))
			}
			fmt.Fprintln(env.Stdout, Dumps(O("startable", listed), false))
			return 0, nil
		}
		for _, c := range startable {
			fmt.Fprintf(env.Stdout, "#%d %s\n", c.number(), c.title())
		}
		claimed = active
	}
	timeout, err := claimTimeout(env.Root)
	if err != nil {
		return 0, err
	}
	for _, line := range claimLines(claimed, env.Now().UTC(), timeout) {
		fmt.Fprintln(env.Stdout, line)
	}
	return 0, nil
}
