package delegation

import (
	"context"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"
)

// pull: a box's poll of the queue, `se queue pull --box <box>` (the work model's "Atomic issues,
// batched boxes"). A box is named by its one branch. Each pull, in steps:
//  1. sweeps the leases whose box ended or whose renewal is past the limit (lease.go);
//  2. where the box holds no lease, takes the part of the oldest ready issue whose native blockers
//     are all closed and whose part no other box holds; a fix only where no other issue qualifies;
//  3. renews the box's leases, then answers every ready issue on its parts whose native blockers are
//     closed or in this same answer, blockers first, an issue an issue outside the answer waits on
//     before the rest, oldest first among equals;
//  4. claims each one for the box: labelled in-progress, its beat set, and a Started comment naming
//     the box's branch.
// An empty answer means the box is done: its leases are released.

// pulled is one issue a pull answers.
type pulled struct {
	item     *Obj
	part     string
	blockers []int // its open native blockers
	outside  bool  // an open issue outside the answer waits on it
	created  time.Time
}

func (p pulled) number() int   { return Int(p.item.Get("number")) }
func (p pulled) title() string { return Str(p.item.Get("title")) }

// implicitPart is the part an issue without a part label stands on alone: `issue-<n>`, so an issue
// filed before parts existed still goes to one box at a time.
func implicitPart(number int) string { return "issue-" + itoa(number) }

// partOfIssue is the issue's part: its part label's name, else its implicit part.
func partOfIssue(item *Obj) string {
	if parts := partsOf(item); len(parts) > 0 {
		return parts[0]
	}
	return implicitPart(Int(item.Get("number")))
}

// takeable is whether a box may take a ready issue at all, as the work queue's Startable reads its
// labels and assignees (queue.go).
func takeable(repo Repo, item *Obj) bool { return startableWhy(repo, item, false) == "" }

func createdAt(item *Obj) time.Time {
	at, _ := time.Parse(time.RFC3339, Str(item.Get("created_at")))
	return at
}

// openBlockers are the open native blockers of issue number.
func openBlockers(g gitHub, number int) ([]int, error) {
	found, err := g.pages("issues/"+itoa(number)+"/dependencies/blocked_by", 100, nil, "", false)
	if err != nil {
		return nil, err
	}
	var open []int
	for _, b := range found {
		if strings.ToLower(Str(b.Get("state"))) != "closed" {
			open = append(open, Int(b.Get("number")))
		}
	}
	return open, nil
}

// waitedOn is whether an open issue outside answer waits on issue number natively.
func waitedOn(g gitHub, number int, answer map[int]bool) (bool, error) {
	found, err := g.pages("issues/"+itoa(number)+"/dependencies/blocking", 100, nil, "", false)
	if err != nil {
		return false, err
	}
	for _, b := range found {
		if strings.ToLower(Str(b.Get("state"))) != "closed" && !answer[Int(b.Get("number"))] {
			return true, nil
		}
	}
	return false, nil
}

// readyIssues are the open work issues labelled ready that a box may take.
func (env Env) readyIssues(ctx context.Context, g gitHub) ([]*Obj, error) {
	listed, err := g.issueList("open", scoped(ctx, env.Root, false, "work", "ready"), 500, "")
	if err != nil {
		return nil, err
	}
	var found []*Obj
	for _, item := range listed {
		if takeable(g.repo, item) {
			found = append(found, item)
		}
	}
	return found, nil
}

// oldestFirst sorts issues by their creation, then their number.
func oldestFirst(items []*Obj) {
	sort.SliceStable(items, func(a, b int) bool {
		ca, cb := createdAt(items[a]), createdAt(items[b])
		if !ca.Equal(cb) {
			return ca.Before(cb)
		}
		return Int(items[a].Get("number")) < Int(items[b].Get("number"))
	})
}

// firstPart takes, for a box that holds no lease, the part of the oldest ready issue whose native
// blockers are closed and whose part no other box holds, a fix only where no other qualifies: the
// part taken, "" where none.
func (env Env) firstPart(ctx context.Context, g gitHub, box string, leases map[string]*lease) (string, error) {
	ready, err := env.readyIssues(ctx, g)
	if err != nil {
		return "", err
	}
	oldestFirst(ready)
	var features, fixes []*Obj
	for _, item := range ready {
		if hasLabel(item, []string{FixLabel}) {
			fixes = append(fixes, item)
		} else {
			features = append(features, item)
		}
	}
	for _, item := range append(features, fixes...) {
		part := partOfIssue(item)
		if l := leases[part]; l != nil && l.box != box {
			continue
		}
		blockers, err := openBlockers(g, Int(item.Get("number")))
		if err != nil {
			return "", err
		}
		if len(blockers) > 0 {
			continue
		}
		took, holder, err := takeLease(ctx, env, g, part, box)
		if err != nil {
			return "", err
		}
		if took {
			leases[part] = &lease{part: part, box: box, renewed: env.Now()}
			return part, nil
		}
		leases[part] = &lease{part: part, box: holder}
	}
	return "", nil
}

// batchOf are the ready issues on parts whose native blockers are closed or in the batch itself,
// blockers first, an issue waited on outside the batch before the rest, oldest first among equals.
func batchOf(g gitHub, ready []*Obj, parts []string) ([]pulled, error) {
	on := map[string]bool{}
	for _, p := range parts {
		on[p] = true
	}
	candidates := map[int]*pulled{}
	for _, item := range ready {
		part := partOfIssue(item)
		if !on[part] {
			continue
		}
		blockers, err := openBlockers(g, Int(item.Get("number")))
		if err != nil {
			return nil, err
		}
		candidates[Int(item.Get("number"))] = &pulled{item: item, part: part, blockers: blockers, created: createdAt(item)}
	}
	for changed := true; changed; {
		changed = false
		for n, c := range candidates {
			for _, b := range c.blockers {
				if candidates[b] == nil {
					delete(candidates, n)
					changed = true
					break
				}
			}
		}
	}
	answer := map[int]bool{}
	for n := range candidates {
		answer[n] = true
	}
	for n, c := range candidates {
		outside, err := waitedOn(g, n, answer)
		if err != nil {
			return nil, err
		}
		c.outside = outside
	}
	before := func(a, b *pulled) bool {
		if a.outside != b.outside {
			return a.outside
		}
		if !a.created.Equal(b.created) {
			return a.created.Before(b.created)
		}
		return a.number() < b.number()
	}
	var ordered []pulled
	done := map[int]bool{}
	for len(ordered) < len(candidates) {
		var next *pulled
		for _, c := range candidates {
			if done[c.number()] {
				continue
			}
			free := true
			for _, b := range c.blockers {
				free = free && done[b]
			}
			if free && (next == nil || before(c, next)) {
				next = c
			}
		}
		if next == nil {
			return nil, refuse("the ready issues on parts %s block each other in a circle; unlink one", strings.Join(parts, ", "))
		}
		done[next.number()] = true
		ordered = append(ordered, *next)
	}
	return ordered, nil
}

// boxTip is the tip of the box's branch on the issues' repository, the branch created there at the
// integration branch's newest commit where it is missing: the branch is the box's claim, pushed
// through the git door under a lease that holds only while it does not exist, as a claim is.
func (env Env) boxTip(ctx context.Context, g gitHub, box string) (string, error) {
	ref, err := g.obj("git/ref/heads/" + url.PathEscape(box))
	if err == nil {
		if object, _ := ref.Get("object").(*Obj); object != nil {
			return Str(object.Get("sha")), nil
		}
	}
	if httpStatus(err) != 404 && err != nil {
		return "", err
	}
	tip, err := env.newestIntegrationCommit(ctx)
	if err != nil {
		return "", err
	}
	branchRef := "refs/heads/" + box
	if pushed := env.git(ctx, env.Root, "push", "--porcelain", "--force-with-lease="+branchRef+":", env.issueRemote(ctx, g.repo), tip+":"+branchRef); pushed.code != 0 {
		made, err := g.obj("git/ref/heads/" + url.PathEscape(box))
		if err != nil {
			return "", refuse("the branch %s of the box could not be created: %s", box, pushed.detail())
		}
		object, _ := made.Get("object").(*Obj)
		if object == nil {
			return "", refuse("the branch %s of the box could not be created: %s", box, pushed.detail())
		}
		return Str(object.Get("sha")), nil
	}
	return tip, nil
}

// claimForBox claims a pulled issue for box: in-progress, its beat, and its Started comment naming
// the box's branch at commit.
func (env Env) claimForBox(ctx context.Context, g gitHub, number int, box, commit string) error {
	body, err := env.startedComment(box, commit)
	if err != nil {
		return err
	}
	if err := g.comment(number, body); err != nil {
		return err
	}
	if err := env.markInProgress(g, number, ""); err != nil {
		return err
	}
	return env.setBeat(g, number)
}

// pullAnswer is what one pull did: the parts the box holds, the leases the sweep freed, the issues
// it claimed, in order, and whether the box is done.
type pullAnswer struct {
	box    string
	parts  []string
	freed  []string
	lost   []string
	issues []pulled
	done   bool
}

// pull is one poll of the queue by box, as the steps at the top of this file say.
func (env Env) pull(ctx context.Context, repo Repo, box string) (pullAnswer, error) {
	answer := pullAnswer{box: box}
	if _, err := checkedName("queue pull", box); err != nil {
		return answer, refuse("queue pull --box names the box by its one branch, a name: %s", strings.TrimPrefix(err.Error(), "queue pull: "))
	}
	if err := env.Door.Usable(); err != nil {
		return answer, err
	}
	g := gitHub{env.Door, repo, ctx}
	paused, err := pauseIssues(g)
	if err != nil {
		return answer, err
	}
	if err := refuseWhilePaused("queue pull", paused); err != nil {
		return answer, err
	}
	leases, err := allLeases(g)
	if err != nil {
		return answer, err
	}
	limit, err := claimTimeout(env.Root)
	if err != nil {
		return answer, err
	}
	if answer.freed, err = env.sweep(ctx, g, leases, limit); err != nil {
		return answer, err
	}
	parts := boxParts(leases, box)
	if len(parts) == 0 {
		part, err := env.firstPart(ctx, g, box, leases)
		if err != nil {
			return answer, err
		}
		if part != "" {
			parts = []string{part}
		}
	} else {
		var kept []string
		for _, part := range parts {
			if err := renewLease(ctx, env, g, part, box); err != nil {
				if _, refused := err.(*Refusal); !refused {
					return answer, err
				}
				answer.lost = append(answer.lost, part)
				continue
			}
			kept = append(kept, part)
		}
		parts = kept
	}
	answer.parts = parts
	if len(parts) > 0 {
		ready, err := env.readyIssues(ctx, g)
		if err != nil {
			return answer, err
		}
		if answer.issues, err = batchOf(g, ready, parts); err != nil {
			return answer, err
		}
	}
	if len(answer.issues) == 0 {
		for _, part := range parts {
			if err := env.releaseLease(ctx, g, part, box); err != nil {
				return answer, err
			}
		}
		answer.done = true
		return answer, nil
	}
	tip, err := env.boxTip(ctx, g, box)
	if err != nil {
		return answer, err
	}
	for _, p := range answer.issues {
		if err := env.claimForBox(ctx, g, p.number(), box, tip); err != nil {
			return answer, err
		}
	}
	return answer, nil
}

// text is the pull's answer as the box reads it.
func (a pullAnswer) text() string {
	var lines []string
	for _, f := range a.freed {
		lines = append(lines, "Freed the lease of part "+f)
	}
	for _, part := range a.lost {
		lines = append(lines, "Lost the lease of part "+part+": another box holds it, or the sweep freed it; its claims stand and this box takes no further work on it")
	}
	if a.done {
		held := "none"
		if len(a.parts) > 0 {
			held = strings.Join(a.parts, ", ")
		}
		lines = append(lines, fmt.Sprintf("Box %s is done: no ready work on its parts (%s); its leases are released, so end the session (work model, \"Atomic issues, batched boxes\")", a.box, held))
		return strings.Join(lines, "\n") + "\n"
	}
	lines = append(lines, fmt.Sprintf("Box %s holds the parts %s and claimed, in this order:", a.box, strings.Join(a.parts, ", ")))
	for _, p := range a.issues {
		kind := ""
		if hasLabel(p.item, []string{FixLabel}) {
			kind = ", a fix"
		}
		lines = append(lines, fmt.Sprintf("#%d %s (part %s%s) %s", p.number(), p.title(), p.part, kind, webURL(p.item)))
	}
	lines = append(lines, "Work each on the box's branch "+a.box+", delivering it before the next, then pull again")
	return strings.Join(lines, "\n") + "\n"
}

// json is the pull's answer for a program.
func (a pullAnswer) json() string {
	issues := []any{}
	for _, p := range a.issues {
		issues = append(issues, O("number", p.number(), "title", p.title(), "part", p.part, "fix", hasLabel(p.item, []string{FixLabel}), "url", webURL(p.item)))
	}
	return Dumps(O("box", a.box, "parts", toAnyList(a.parts), "freed", toAnyList(a.freed), "lost", toAnyList(a.lost), "issues", issues, "done", a.done), false)
}
