package plan

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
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

// WQ2.1 T1 (card): a plan of ten packages with links reads back with the same ten IDs and blocker links.
func TestPlanOfTenRoundTrips(t *testing.T) {
	var is []issues.Issue
	for k := 1; k <= 10; k++ {
		is = append(is, pkg(fmt.Sprintf("Z%d", k)))
	}
	h := host(t, is...)
	for k := 2; k <= 10; k++ { // Zk is blocked by Z(k-1), as the cut's `in`
		link(h, k, k-1)
	}
	p, err := Read(h, repo, 2)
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
	for k := 2; k <= 10; k++ {
		if b := p.Blockers[fmt.Sprintf("Z%d", k)]; !slices.Equal(b, []string{fmt.Sprintf("Z%d", k-1)}) {
			t.Errorf("blockers of Z%d: %v; want [Z%d]", k, b, k-1)
		}
	}
	if len(p.Blockers["Z1"]) != 0 || p.Packages[0].Issue != repo+"#1" {
		t.Errorf("Z1: blockers %v, issue %q; want none and %s#1", p.Blockers["Z1"], p.Packages[0].Issue, repo)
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
		{[]string{"se:output-blessed"}, "open", "", "output waiting"},
		{[]string{"se:accepted"}, "open", "", "output waiting"},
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
	p, err := Read(host(t, is...), repo, 2)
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
	p, err := Read(h, repo, 2)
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
	p, err := Read(host(t, i), repo, 2)
	if err != nil || len(p.Packages) != 1 || p.Packages[0].Taker != "worker-1" {
		t.Errorf("packages %+v, %v; want A taken by worker-1", p.Packages, err)
	}
}

// WQ2.1 T5: the cockpit's item-checks code and the reader give the same state label for each issue. Skipped where
// node is missing.
func TestSameStatesAsTheCockpit(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node: the cockpit's code is not run")
	}
	var ghs []map[string]any
	for _, c := range states() {
		var ls []map[string]string
		for _, l := range c.labels {
			ls = append(ls, map[string]string{"name": l})
		}
		ghs = append(ghs, map[string]any{"labels": ls, "state": c.state})
	}
	in, _ := json.Marshal(ghs)
	script := `const fs=require('fs');const vm=require('vm');
const html=fs.readFileSync(process.argv[1],'utf8');const m=/<script id="item-checks">([\s\S]*?)<\/script>/.exec(html);
const ctx=vm.createContext({});vm.runInContext(m[1]+'\n;this.SEChecks=SEChecks;',ctx);const C=ctx.SEChecks;
const is=JSON.parse(fs.readFileSync(0,'utf8'));process.stdout.write(JSON.stringify(is.map(i=>C.states(C.labelNames(i))[0]||'')));`
	cockpit, err := filepath.Abs("../../../../tools/cockpit/cockpit.html")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(cockpit); err != nil {
		t.Skip("no cockpit.html in this checkout")
	}
	c := exec.Command(node, "-e", script, cockpit)
	c.Stdin = strings.NewReader(string(in))
	out, err := c.Output()
	if err != nil {
		t.Fatalf("node: %v", err)
	}
	var theirs []string
	if err := json.Unmarshal(out, &theirs); err != nil {
		t.Fatal(err)
	}
	for k, c := range states() {
		if mine := StateLabel(c.labels); mine != theirs[k] {
			t.Errorf("%v: the reader's state label %q, the cockpit's %q", c.labels, mine, theirs[k])
		}
	}
}

// WQ2.1 T6: a read lists the issues once and asks for blockers only where an issue has some.
func TestReadAsksBlockersOnlyWhereThereAreSome(t *testing.T) {
	h := host(t, pkg("A"), pkg("B"), pkg("C"))
	link(h, 3, 2)
	before := h.Reads
	if _, err := Read(h, repo, 2); err != nil {
		t.Fatal(err)
	}
	if got := h.Reads - before; got != 2 {
		t.Errorf("a read made %d reads; want 2: the list and the blockers of C", got)
	}
}

// WQ2.1 live (SE_REAL=1, a GitHub token): the plan of this repository's iteration 2 reads through the real forge
// door; every package has a state of #Package.
func TestRealPlanOfThisRepository(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real forge: SE_REAL=1")
	}
	h, err := forge.New(map[string]string{forge.TokenEnv: os.Getenv(forge.TokenEnv)}, time.Now)
	if err != nil {
		t.Skip("no GitHub token: " + err.Error())
	}
	p, err := Read(h, "mb-89/SE", 2)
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
	t.Logf("%d packages: %v; %d with blockers", len(p.Packages), count, len(p.Blockers))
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
