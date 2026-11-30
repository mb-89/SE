// se:template se/go-package 1.0.0

package workqueue

import (
	"strings"
	"testing"
	"time"

	"se/components/fleet"
	"se/components/snap"
)

var now = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

const homeRepo = "alice/app"

func issue(n int, title, created string, labels ...string) snap.Issue {
	return snap.Issue{Number: n, Repo: homeRepo, Title: title, State: "open", Labels: labels, CreatedAt: created,
		URL: "https://example.com/alice/app/issues/" + title}
}

func state(issues []snap.Issue, pulls []snap.Pull) State {
	return State{Repositories: []string{homeRepo, "alice/lib"}, Issues: issues, Pulls: pulls, Complete: true,
		Since: now.Add(-time.Minute), Home: homeRepo, Base: "main", Branches: map[string]time.Time{}, Capacity: -1,
		Reviewed: map[string]bool{}, Now: now}
}

func of(q Queue, role string) []Item {
	var out []Item
	for _, e := range q.Entries {
		if e.Role == role {
			out = append(out, e)
		}
	}
	return out
}

func places(items []Item) []string {
	out := make([]string, len(items))
	for i, e := range items {
		out[i] = e.Place + " " + e.Title
	}
	return out
}

// One state with a delivered pull request, an escalation, two ready issues of equal age (one
// blocking the other), a blocked issue, a backlogged issue and an unresolved local note: each
// role gets its places in its order, the worker's head is the blocking ready issue, and no agent
// role lists the escalation.
func TestEachRoleGetsItsPlacesInOrder(t *testing.T) {
	day := "2026-11-20T10:00:00Z"
	blocked := issue(3, "blocked", day, WorkLabel, ReadyLabel)
	blocked.Body = "## Blocked by\n\n#2\n"
	held := issue(4, "held", day, WorkLabel, ReadyLabel)
	held.BlockedBy = 1
	s := state([]snap.Issue{
		issue(1, "escalation", day, Escalated),
		issue(2, "blocking", day, WorkLabel, ReadyLabel),
		blocked, held,
		issue(5, "idea", "2026-10-01T00:00:00Z", Backlogged, PersonLabel),
		issue(6, "plain", day, WorkLabel, ReadyLabel),
	}, []snap.Pull{{Number: 7, Repo: homeRepo, Title: "delivered", State: "open", Head: "delivered", Base: "main",
		Body: "Work issue: #9\n" + ReportMarker, CreatedAt: day}})
	s.Worktrees = []Worktree{{Path: "/w/app", Notes: []Note{{Name: "n.md", Title: "a note"}}}}
	q := Build(s)

	want := map[string][]string{
		Worker:     {"Next blocking", "Next plain"},
		Integrator: {"Waiting for the integrator delivered", "Next blocking", "Next plain"},
		Reviewer:   {"Review delivered"},
		SE:         {"Escalations escalation", "Next blocking", "Next plain"},
		Person:     {"Needs you escalation"},
	}
	for role, places_ := range want {
		if got := places(of(q, role)); strings.Join(got, "|") != strings.Join(places_, "|") {
			t.Errorf("%s: %q, want %q", role, got, places_)
		}
	}
	for _, e := range q.Entries {
		if Agent(e.Role) && e.Number == 1 && e.Place != Escalations {
			t.Errorf("an agent role lists the escalation: %+v", e)
		}
		if e.Step == "" || e.Next != e.Step || e.Why == "" || e.Guidance == nil || e.Templates == nil {
			t.Errorf("an item lacks its step, why, guidance or templates: %+v", e)
		}
	}
	if head := of(q, Worker)[0]; head.Number != 2 || !strings.Contains(head.Why, "unblocks 1") {
		t.Errorf("the worker's head is %+v, want #2, which unblocks #3", head)
	}
	if q.Lanes[key(homeRepo, 5)] != "backlog" || q.Lanes[key(homeRepo, 2)] != "next" {
		t.Errorf("lanes: %v", q.Lanes)
	}
}

// Two ready issues with no blockers, created a day apart: the head is the older one, every time.
func TestTheHeadIsTheOldestEveryTime(t *testing.T) {
	s := state([]snap.Issue{
		issue(8, "newer", "2026-11-21T00:00:00Z", WorkLabel, ReadyLabel),
		issue(9, "older", "2026-11-20T00:00:00Z", WorkLabel, ReadyLabel),
	}, nil)
	seen := map[int]bool{}
	for range 100 {
		seen[of(Build(s), Worker)[0].Number] = true
	}
	if len(seen) != 1 || !seen[9] {
		t.Fatalf("heads %v, want only #9", seen)
	}
}

// With nothing open but the backlog, every agent role's head is the oldest backlogged issue, with
// the step "clarify"; the person's is the backlogged issue that needs them.
func TestTheBacklogIsTheHeadWhenNothingElseIsOpen(t *testing.T) {
	q := Build(state([]snap.Issue{
		issue(11, "later", "2026-11-02T00:00:00Z", Backlogged),
		issue(10, "first", "2026-11-01T00:00:00Z", Backlogged),
	}, nil))
	for _, role := range Roles {
		if !Agent(role) {
			continue
		}
		head := of(q, role)[0]
		if head.Number != 10 || head.Step != "clarify" || head.Place != ClarifyBacklog {
			t.Errorf("%s's head is %+v", role, head)
		}
	}
}

// A partial read says how much it read and since when, never that nothing is to do; a complete
// one with nothing open says so with since.
func TestAnEmptyQueueSaysWhy(t *testing.T) {
	s := state(nil, nil)
	if head := of(Build(s), Worker)[0]; head.Place != Nothing || !strings.HasPrefix(head.Title, "nothing to do, since 2026-11-29T11:59:00Z") {
		t.Errorf("complete: %+v", head)
	}
	s.Complete = false
	s.Issues = []snap.Issue{issue(12, "plain", "", "work")}
	head := of(Build(s), Worker)[0]
	if head.Place != Partial || head.Title != "partial: 1 issues read, since 2026-11-29T11:59:00Z" {
		t.Errorf("partial: %+v", head)
	}
}

// While the fleet is paused, every agent role's head is the one item Paused, naming the issue;
// the person's queue goes on.
func TestPausedIsEveryAgentRolesOneItem(t *testing.T) {
	q := Build(state([]snap.Issue{
		issue(13, "stop", "", PauseLabel),
		issue(14, "plain", "", WorkLabel, ReadyLabel),
		issue(15, "ask", "", PersonLabel),
	}, nil))
	for _, role := range Roles {
		items := of(q, role)
		if Agent(role) && (len(items) != 1 || items[0].Place != Paused || !strings.Contains(items[0].Title, "#13")) {
			t.Errorf("%s: %+v", role, items)
		}
	}
	if got := places(of(q, Person)); len(got) != 1 || got[0] != "Needs you ask" {
		t.Errorf("person: %q", got)
	}
}

// An item is offered only when it is open, unclaimed and none of its blockers is open; another
// repository's closed blocker holds until its line names the release that holds it.
func TestEligibility(t *testing.T) {
	assigned := issue(20, "assigned", "", WorkLabel, ReadyLabel)
	assigned.Assignees = []string{"alice"}
	foreignOpen := issue(21, "foreign-open", "", WorkLabel, ReadyLabel)
	foreignOpen.Body = "## Blocked by\n\nalice/lib#3\n"
	foreignClosed := issue(22, "foreign-closed", "", WorkLabel, ReadyLabel)
	foreignClosed.Body = "## Blocked by\n\nalice/lib#4\n"
	foreignReleased := issue(23, "foreign-released", "", WorkLabel, ReadyLabel)
	foreignReleased.Body = "## Blocked by\n\nalice/lib#4, released in v1.2.0\n"
	branched := issue(24, "branched", "", WorkLabel, ReadyLabel)
	lib := []snap.Issue{{Number: 3, Repo: "alice/lib", State: "open"}, {Number: 4, Repo: "alice/lib", State: "closed"}}
	s := state(append([]snap.Issue{assigned, foreignOpen, foreignClosed, foreignReleased, branched,
		issue(25, "claimed", "", WorkLabel, ReadyLabel, InProgress)}, lib...), nil)
	s.Branches["branched"] = now
	got := places(of(Build(s), Worker))
	if strings.Join(got, "|") != "Next foreign-released" {
		t.Fatalf("startable: %q", got)
	}
}

// The fleet's findings stand in Stuck for the role whose remedy they are.
func TestFindingsAreStuckForTheirRole(t *testing.T) {
	pull := 30
	s := state([]snap.Issue{issue(31, "w", "", WorkLabel)}, []snap.Pull{{Number: 30, Repo: homeRepo, State: "open", Base: "dev"}})
	s.Findings = []fleet.Finding{{Kind: "conflict", Issue: 31, Pull: &pull, Remedy: "sync it", Role: fleet.Remedier["conflict"]},
		{Kind: "block cycle", Issue: 31, Remedy: "SE decides", Role: fleet.Remedier["block cycle"]}, {Kind: "waiting on the person", Issue: 31}}
	q := Build(s)
	if got := of(q, Integrator)[0]; got.Place != Stuck || got.Step != "sync it" || got.Number != 30 {
		t.Errorf("integrator: %+v", got)
	}
	if got := of(q, SE)[0]; got.Place != Stuck || got.Step != "SE decides" {
		t.Errorf("se: %+v", got)
	}
}

// A worker's Open notes are only its own worktree's; Not delivered names what no open issue does.
func TestIdlePlaces(t *testing.T) {
	s := state(nil, []snap.Pull{{Number: 40, Repo: homeRepo, State: "closed", Body: ReportMarker +
		"\n## Not delivered\n\n- the second half\n- tracked in #41\n"}})
	s.Issues = []snap.Issue{issue(41, "tracked", "", "work")}
	s.Worktrees = []Worktree{{Path: "/w/own", Notes: []Note{{Name: "a.md", Title: "mine"}}},
		{Path: "/w/other", Notes: []Note{{Name: "b.md", Title: "theirs"}, {Name: "c.md", Title: "done", Resolved: true}},
			Tickets: []Ticket{{Name: "t.md", Title: "parked", State: "held"}}}}
	q := Build(s)
	if got := strings.Join(places(of(q, Worker)), "|"); got != "Open notes mine|Not delivered the second half" {
		t.Errorf("worker: %s", got)
	}
	if got := strings.Join(places(of(q, SE)), "|"); got != "Open notes mine|Open notes theirs|Open notes parked|Not delivered the second half" {
		t.Errorf("se: %s", got)
	}
}
