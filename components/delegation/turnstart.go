package delegation

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	workqueue "se/components/work-queue"
)

// turn-start: what SE reads at each turn's start, in one call: the pause state, the escalations,
// the delivered pull requests, the capacity, the startable and the claimed work, the outside issues
// and the fleet's findings, read at once while the checkout syncs; a part whose read fails names its
// cause, never taken for empty (rule gen-003). And the queue's GitHub reads as a plan for the
// session's tools, where gh is not usable (`queue-plan`), which work_tickets.py's queue prints too.
// Its last lines are the head of SE's work queue over what it read (nextLines).

func init() {
	startHandlers["turn-start"] = runTurnStart
	startHandlers["queue-plan"] = runQueuePlan
}

// queuePlan is the queue's GitHub reads as a plan for the session's tools: the pause search first,
// then the escalations, the delivered pull requests and the startable work issues, each with what
// keeps an item; the workers running where [workers] cloud limits the cloud; last the claims, which
// `ready --claimed` judges live or stale.
func (env Env) queuePlan(ctx context.Context, repo Repo, allRepos bool) (Plan, error) {
	limit, limited, err := workerLimit(env.Root, true)
	if err != nil {
		return Plan{}, err
	}
	labels := []any{}
	if !allRepos {
		labels = append(labels, repositoryLabel(ctx, env.Root))
	}
	listed := func(names ...any) []any { return append(append([]any{}, names...), labels...) }
	delivered, err := env.deliveredStep(ctx, repo)
	if err != nil {
		return Plan{}, err
	}
	steps := []Step{
		pauseStep(repo),
		{Tool: "list_issues", Arguments: with(ownerRepo(repo), "state", "OPEN", "labels", listed("escalated"), "perPage", 100),
			Note: "each issue listed is an escalation"},
		delivered,
		{Tool: "list_issues", Arguments: with(ownerRepo(repo), "state", "OPEN", "labels", listed("work", "ready"), "perPage", 100),
			Note: "startable: none of the labels " + notStartableLabels() + ", no assignee, no open blocker (its native links, or a routed issue's Blocked by), no branch yet (or only an unused claim: a branch behind main with no commit of its own) and no part a box leases (`se box sweep` lists them)"},
	}
	if limited {
		steps = append(steps, env.runningStep(ctx, repo))
	}
	steps = append(steps, Step{Tool: "list_issues", Arguments: with(ownerRepo(repo), "state", "OPEN", "labels", listed("work", InProgressLabel), "perPage", 100),
		Note: "save the answer to a file and run work_tickets.py ready --claimed <file>: it names each claim live or stale by its beat, and the stale ones for the person"})
	then := "Capacity: unlimited (cloud)"
	if limited {
		then = fmt.Sprintf("Capacity: %d workers at once (cloud, [workers] in se.toml) less the workers running that the running read lists; start no more", limit)
	}
	return Plan{Title: "queue of " + string(repo), Steps: steps, Then: then}, nil
}

func runQueuePlan(ctx context.Context, env Env, a Args) (int, error) {
	repo, err := ResolveRepo(ctx, env.Root, a.Str("repo"))
	if err != nil {
		return 0, err
	}
	plan, err := env.queuePlan(ctx, repo, a.On("all-repos"))
	if err != nil {
		return 0, err
	}
	fmt.Fprintln(env.Stdout, plan.Text())
	return 0, nil
}

// turnParts are the turn start's reads, each its answer or the error its read gave.
type turnParts struct {
	paused                        []*Obj
	escalations, delivered        []*Obj
	startable                     []candidate
	claimed                       []*Obj
	slots                         int
	limited                       bool
	outside                       []outsideIssue
	watched                       bool
	fleet                         *Obj
	pausedErr, syncErr, escErr    error
	deliveredErr, workErr, capErr error
	outsideErr, fleetErr          error
}

func (env Env) turnStartParts(ctx context.Context, repo Repo, allRepos bool) turnParts {
	var p turnParts
	g := gitHub{env.Door, repo, ctx}
	var wg sync.WaitGroup
	run := func(read func()) {
		wg.Add(1)
		go func() { defer wg.Done(); read() }()
	}
	run(func() { p.paused, p.pausedErr = pauseIssues(g) })
	run(func() { p.syncErr = env.sync(ctx, env.Root) })
	run(func() {
		p.escalations, p.escErr = g.issueList("open", scoped(ctx, env.Root, allRepos, "escalated"), 200, "")
	})
	run(func() { p.delivered, p.deliveredErr = env.deliveredPullRequests(ctx, repo) })
	run(func() { p.startable, p.claimed, p.workErr = env.readyAndClaimed(ctx, repo, allRepos, false, false) })
	run(func() { p.slots, p.limited, p.capErr = env.capacity(ctx, repo, allRepos, nil) })
	run(func() {
		table, err := SeTable(env.Root, "outside")
		if err != nil {
			p.watched, p.outsideErr = true, err
			return
		}
		if len(table) > 0 {
			p.watched = true
			p.outside, p.outsideErr = intakeOutside(ctx, env)
		}
	})
	run(func() {
		p.fleet, p.fleetErr = env.gate().Ask(ctx, "fleet", O("worktree", env.Root, "repo", string(repo)))
	})
	wg.Wait()
	return p
}

func errText(err error) string { return strings.TrimSpace(err.Error()) }

// turnStartLines are the turn start's report: one heading line per part with its count or answer,
// each item indented below it, in the order SE acts on them (guidance/se/01-tools.md "Turn-start check").
func (env Env) turnStartLines(p turnParts, repo Repo, claims func([]*Obj) []string) []string {
	var lines []string
	section := func(title string, err error, items []string) {
		if err != nil {
			lines = append(lines, title+": not read: "+errText(err))
			return
		}
		count := "none"
		if len(items) > 0 {
			count = itoa(len(items))
		}
		lines = append(lines, title+": "+count)
		for _, item := range items {
			lines = append(lines, "  "+item)
		}
	}
	switch {
	case p.pausedErr != nil:
		lines = append(lines, "Paused: not read: "+errText(p.pausedErr))
	case len(p.paused) > 0:
		lines = append(lines, "Paused: yes, by "+pauseNames(p.paused)+": nothing starts, lands or is routed until the owner closes it")
	default:
		lines = append(lines, fmt.Sprintf("Paused: no (no open issue labelled %s in %s)", PauseLabel, repo))
	}
	if p.syncErr != nil {
		lines = append(lines, "Sync: not done: "+errText(p.syncErr))
	}
	var escalated []string
	for _, item := range p.escalations {
		escalated = append(escalated, fmt.Sprintf("escalated #%d %s %s", Int(item.Get("number")), Str(item.Get("title")), webURL(item)))
	}
	section("Escalations", p.escErr, escalated)
	var delivered []string
	for _, pull := range p.delivered {
		delivered = append(delivered, fmt.Sprintf("delivered PR #%d %s %s", Int(pull.Get("number")), Str(pull.Get("title")), Str(pull.Get("url"))))
	}
	section("Delivered pull requests", p.deliveredErr, delivered)
	if p.capErr != nil {
		lines = append(lines, "Capacity: not read: "+errText(p.capErr))
	} else {
		lines = append(lines, capacityLine(p.slots, p.limited))
	}
	var ready []string
	for _, c := range p.startable {
		ready = append(ready, fmt.Sprintf("ready #%d %s", c.number(), c.title()))
	}
	section("Startable work", p.workErr, ready)
	var claimed []string
	if p.workErr == nil {
		claimed = claims(p.claimed)
	}
	section("Claimed work", p.workErr, claimed)
	if !p.watched {
		lines = append(lines, "Outside issues: none watched (no [outside] in se.toml)")
	} else {
		var outside []string
		for _, issue := range p.outside {
			line := fmt.Sprintf("%s#%d %s %s", issue.repo, issue.number, issue.title, issue.url)
			if issue.association != nil {
				line += fmt.Sprintf(" (author association: %s, hidden parts: %d)", *issue.association, issue.hidden)
			}
			outside = append(outside, line)
		}
		section("Outside issues", p.outsideErr, outside)
	}
	if p.fleetErr != nil {
		lines = append(lines, "Fleet: not read: "+errText(p.fleetErr))
	} else {
		stuck := Int(p.fleet.Get("stuck"))
		if stuck > 0 {
			lines = append(lines, fmt.Sprintf("Fleet: %d stuck or stray", stuck))
		} else {
			lines = append(lines, "Fleet: healthy")
		}
		report, _ := p.fleet.Get("lines").([]any)
		for _, line := range report {
			lines = append(lines, "  "+Str(line))
		}
	}
	return append(lines, nextLines(p, repo, env.Now().UTC())...)
}

// nextLines are the turn start's last lines: the head of SE's work queue (components/work-queue)
// over what the turn start read, with its step; a part not read leaves the queue partial, never
// read as empty.
func nextLines(p turnParts, repo Repo, now time.Time) []string {
	slug := repo.Slug()
	issue := func(item *Obj, labels ...string) map[string]any {
		m := objMap(item)
		names := setOf(append(labelNames(item), labels...))
		list := []any{}
		for _, name := range sortedKeys(names) {
			list = append(list, map[string]any{"name": name})
		}
		m["repo"], m["state"], m["labels"] = slug, "open", list
		return m
	}
	issues, pulls, findings := []any{}, []any{}, []any{}
	for _, item := range p.escalations {
		issues = append(issues, issue(item, "escalated"))
	}
	for _, c := range p.startable {
		issues = append(issues, issue(c.item, "work", "ready"))
	}
	for _, item := range p.claimed {
		issues = append(issues, issue(item, InProgressLabel))
	}
	for _, pull := range p.delivered {
		m := objMap(pull)
		m["repo"], m["state"], m["base"] = slug, "open", map[string]any{"ref": ""}
		pulls = append(pulls, m)
	}
	if p.fleet != nil {
		if listed, ok := objMap(p.fleet)["findings"].([]any); ok {
			findings = listed
		}
	}
	read := []error{p.escErr, p.deliveredErr, p.workErr, p.capErr, p.fleetErr}
	complete := true
	for _, err := range read {
		complete = complete && err == nil
	}
	request := map[string]any{"repositories": []string{slug}, "home": slug, "base": "", "complete": complete,
		"now": now.Format(time.RFC3339), "since": now.Format(time.RFC3339),
		"issues": issues, "pulls": pulls, "findings": findings}
	if p.capErr == nil && p.limited {
		request["capacity"] = p.slots
	}
	data, _ := json.Marshal(request)
	q, err := workqueue.Answer(bytes.NewReader(data))
	if err != nil {
		return []string{"Next: not read: " + errText(err)}
	}
	head := workqueue.Of(q, workqueue.SE)
	if len(head) == 0 {
		return []string{"Next: not read: the work queue named nothing for SE"}
	}
	where := ""
	if head[0].Number != 0 {
		where = " #" + itoa(head[0].Number)
	}
	return []string{"Next: " + head[0].Place + ":" + where + " " + head[0].Title, "  step: " + head[0].Step}
}

// objMap is o as plain JSON values, as the work queue reads a request.
func objMap(o *Obj) map[string]any {
	m := map[string]any{}
	_ = json.Unmarshal([]byte(Dumps(o, false)), &m)
	return m
}

func runTurnStart(ctx context.Context, env Env, a Args) (int, error) {
	repo, err := ResolveRepo(ctx, env.Root, a.Str("repo"))
	if err != nil {
		return 0, err
	}
	if handOff(env.Door) {
		if err := env.sync(ctx, env.Root); err != nil {
			return 0, err
		}
		plan, err := env.queuePlan(ctx, repo, a.On("all-repos"))
		if err != nil {
			return 0, err
		}
		fmt.Fprintln(env.Stdout, plan.Text())
		base, err := integrationBranch(env.Root)
		if err != nil {
			return 0, err
		}
		fleet, err := env.gate().Ask(ctx, "fleet-plan", O("worktree", env.Root, "repo", string(repo), "base", base))
		if err != nil {
			return 0, err
		}
		fmt.Fprintln(env.Stdout, Str(fleet.Get("plan")))
		fmt.Fprintf(env.Stdout, "Outside issues: read by hand, as the se checkout's %s says\n", WithoutGh)
		return 2, nil
	}
	parts := env.turnStartParts(ctx, repo, a.On("all-repos"))
	timeout, err := claimTimeout(env.Root)
	if err != nil {
		return 0, err
	}
	now := env.Now().UTC()
	for _, line := range env.turnStartLines(parts, repo, func(items []*Obj) []string { return claimLines(items, now, timeout) }) {
		fmt.Fprintln(env.Stdout, line)
	}
	if parts.pausedErr == nil && len(parts.paused) > 0 {
		return 1, nil
	}
	return 0, nil
}
