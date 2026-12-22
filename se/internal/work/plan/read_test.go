package plan

import (
	"fmt"
	"os"
	"testing"
	"time"

	"se/internal/io/forge"
	"se/internal/issues"
)

const repo = "acme/app"

// host gives a fake forge with the issues: each a title, a state, a reason, labels and assignees.
func host(t *testing.T, is ...issues.Issue) *issues.Fake {
	t.Helper()
	h := issues.NewFake(func() time.Time { return time.Date(2026, 12, 17, 20, 0, 0, 0, time.UTC) })
	for _, i := range is {
		i.Repo = repo
		if i.State == "" {
			i.State = "open"
		}
		i.Labels = append([]string{"se:package", "se:iter-2"}, i.Labels...)
		h.Add(i)
	}
	return h
}

// link makes issue n blocked by issue b, by b's host ID, as a blocked-by link names it.
func link(h *issues.Fake, n, b int) { h.SetLink(repo, n, h.Now(repo, b).ID) }

// pkg gives an issue of a package as IS1.1 writes it: the title is "<ID> <title>".
func pkg(id string, labels ...string) issues.Issue {
	return issues.Issue{Title: id + " Package " + id, Labels: labels}
}

// byID gives the read packages by ID.
func byID(t *testing.T, p Plan) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, k := range p.Packages {
		out[k.ID] = k.State
	}
	return out
}

// WQ2.1 T1 (card): a plan of ten packages in a chain reads back with the same ten IDs; only the first is ready.
func TestPlanOfTenRoundTrips(t *testing.T) {
	var is []issues.Issue
	for k := 1; k <= 10; k++ {
		is = append(is, pkg(fmt.Sprintf("Z%d", k)))
	}
	h := host(t, is...)
	for k := 2; k <= 10; k++ { // Zk is blocked by Z(k-1), as the cut's `in`
		link(h, k, k-1)
	}
	p, err := ReadAll(h, repo)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, k := range p.Packages {
		ids = append(ids, k.ID)
	}
	if len(ids) != 10 || ids[0] != "Z1" || ids[9] != "Z10" {
		t.Fatalf("packages %v; want Z1 to Z10", ids)
	}
	for k, w := range p.Packages {
		if want := map[bool]string{true: "ready", false: "planned"}[k == 0]; w.State != want {
			t.Errorf("%s: state %q; want %q", w.ID, w.State, want)
		}
	}
	if p.Packages[0].Issue != repo+"#1" {
		t.Errorf("Z1: issue %q; want %s#1", p.Packages[0].Issue, repo)
	}
}

// states are the rows of the state table: labels, issue state and reason, and the package state (empty: left out).
func states() []struct {
	labels        []string
	state, reason string
	want          string
} {
	return []struct {
		labels        []string
		state, reason string
		want          string
	}{
		{nil, "open", "", "ready"},
		{[]string{"se:design"}, "open", "", "taken"},
		{[]string{"se:wait-input"}, "open", "", "input waiting"},
		{[]string{"se:input-blessed"}, "open", "", "input blessed"},
		{[]string{"se:build"}, "open", "", "taken"},
		{[]string{"se:wait-output"}, "open", "", "output waiting"},
		{[]string{"se:sent-back"}, "open", "", "sent back"},
		{[]string{"se:output-blessed"}, "open", "", "taken"},
		{[]string{"se:accepted"}, "open", "", "taken"},
		{[]string{"se:output-blessed"}, "closed", "completed", "merged"},
		{[]string{"se:accepted"}, "closed", "completed", "merged"},
		{[]string{"se:build"}, "closed", "not_planned", ""},
	}
}

// WQ2.1 T2: each row of the state table.
func TestStatesFromLabels(t *testing.T) {
	var is []issues.Issue
	for k, c := range states() {
		i := pkg(fmt.Sprintf("S%d", k), c.labels...)
		i.State, i.StateReason = c.state, c.reason
		is = append(is, i)
	}
	p, err := ReadAll(host(t, is...), repo)
	if err != nil {
		t.Fatal(err)
	}
	got := byID(t, p)
	for k, c := range states() {
		if id := fmt.Sprintf("S%d", k); got[id] != c.want {
			t.Errorf("%v, %s %s: state %q; want %q", c.labels, c.state, c.reason, got[id], c.want)
		}
	}
}

// WQ2.1 T3: a package with a closed blocker is ready, one with an open blocker planned.
func TestReadyNeedsNoOpenBlocker(t *testing.T) {
	done := pkg("A", "se:output-blessed")
	done.State, done.StateReason = "closed", "completed"
	h := host(t, done, pkg("B"), pkg("C", "se:build"), pkg("D"))
	link(h, 2, 1) // B after the done A
	link(h, 4, 3) // D after the open C
	p, err := ReadAll(h, repo)
	if err != nil {
		t.Fatal(err)
	}
	if got := byID(t, p); got["B"] != "ready" || got["D"] != "planned" {
		t.Errorf("B %q, D %q; want ready and planned", got["B"], got["D"])
	}
}

// WQ2.1 T4: the assignee is the taker.
func TestTakerFromAssignee(t *testing.T) {
	i := pkg("A", "se:build")
	i.Assignees = []string{"worker-1"}
	p, err := ReadAll(host(t, i), repo)
	if err != nil || len(p.Packages) != 1 || p.Packages[0].Taker != "worker-1" {
		t.Errorf("packages %+v, %v; want A taken by worker-1", p.Packages, err)
	}
}

// WQ2.1 T6: a read asks for the list only, and never once per issue: a hub reads the plan at each start, and a
// question per blocked issue used up GitHub's hourly quota.
func TestReadAsksForTheListOnly(t *testing.T) {
	h := host(t, pkg("A"), pkg("B"), pkg("C"))
	link(h, 3, 2)
	before := h.Reads
	if _, err := ReadAll(h, repo); err != nil {
		t.Fatal(err)
	}
	if got := h.Reads - before; got != 1 {
		t.Errorf("a read made %d reads; want 1: the list", got)
	}
}

// WQ2.1 live (SE_REAL=1, a GitHub token): the plan of this repository reads through the real forge
// door; every package has a state of #Package.
func TestRealPlanOfThisRepository(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real forge: SE_REAL=1")
	}
	h, err := forge.NewFrom(map[string]string{forge.TokenEnv: os.Getenv(forge.TokenEnv)}, nil, time.Now)
	if err != nil {
		t.Skip("no GitHub token: " + err.Error())
	}
	p, err := ReadAll(h, "mb-89/SE")
	if err != nil {
		t.Fatal(err)
	}
	count := map[string]int{}
	for _, k := range p.Packages {
		count[k.State]++
		if packageStates()[k.State] == false {
			t.Errorf("%s: state %q is no #Package state", k.ID, k.State)
		}
	}
	t.Logf("%d packages: %v", len(p.Packages), count)
	if len(p.Packages) == 0 {
		t.Error("no package read")
	}
}

// packageStates are the states of #Package (contracts.cue).
func packageStates() map[string]bool {
	out := map[string]bool{}
	for _, s := range []string{"planned", "ready", "input waiting", "input blessed", "taken", "output waiting",
		"sent back", "merged", "backlogged"} {
		out[s] = true
	}
	return out
}
