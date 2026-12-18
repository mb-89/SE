package work

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"se/internal/issues"
	"se/internal/testkit/fakehub"
	"se/internal/work/state"
)

const queueRepo = "acme/app"

// forgeWith gives a fake forge with the package issues: title ID, labels, body.
func forgeWith(is ...issues.Issue) *issues.Fake {
	h := issues.NewFake(func() time.Time { return time.Date(2026, 12, 17, 21, 0, 0, 0, time.UTC) })
	for _, i := range is {
		i.Repo, i.State = queueRepo, "open"
		i.Labels = append([]string{"se:package", "se:iter-2"}, i.Labels...)
		h.Add(i)
	}
	return h
}

// item gives a package issue; withEstimate gives its body the front matter estimate_min.
func item(id string, withEstimate bool, labels ...string) issues.Issue {
	body := "# " + id + "\n"
	if withEstimate {
		body = "---\nid: " + id + "\nestimate_min: 30\n---\n" + body
	}
	return issues.Issue{Title: id + " Item " + id, Body: body, Labels: labels}
}

// q refreshes the queue on a fake hub of the instance work and gives Q and the problems.
func q(t *testing.T, h issues.Host) (any, map[string][]string) {
	t.Helper()
	hub := fakehub.New(t, "work")
	problems, err := Refresh(h, queueRepo, hub.Port())
	if err != nil {
		t.Fatal(err)
	}
	n, err := state.Queue(hub.Read("work/packages"))
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string][]string{}
	for _, l := range problems {
		byID[l.ID] = l.Problems
	}
	return n, byID
}

// WQ5.1 T1 (card): of two waiting items, the one without estimate_min is not counted, and its problem is named.
func TestFailingCheckNotListed(t *testing.T) {
	n, problems := q(t, forgeWith(item("A", true, "se:wait-input"), item("B", false, "se:wait-output")))
	if n != 1 {
		t.Errorf("Q %v; want 1", n)
	}
	if p := problems["B"]; len(p) != 1 || p[0] != "has no estimate_min in its front matter" {
		t.Errorf("problems %v; want B: has no estimate_min in its front matter", problems)
	}
}

// WQ5.1 T3: a parked waiting item still counts.
func TestParkedCounts(t *testing.T) {
	if n, _ := q(t, forgeWith(item("A", true, "se:wait-input", "se:parked"))); n != 1 {
		t.Errorf("Q %v; want 1", n)
	}
}

// WQ5.1 T5: a second refresh of an unchanged plan makes the same reads: one list, no more.
func TestQuietRefreshReadsTheSame(t *testing.T) {
	h := forgeWith(item("A", true, "se:wait-input"))
	hub := fakehub.New(t, "work")
	if _, err := Refresh(h, queueRepo, hub.Port()); err != nil {
		t.Fatal(err)
	}
	before := h.Reads
	if _, err := Refresh(h, queueRepo, hub.Port()); err != nil {
		t.Fatal(err)
	}
	if got := h.Reads - before; got != 1 {
		t.Errorf("a refresh made %d reads; want 1 (the forge door answers it with 304)", got)
	}
}

// WQ5.1 T2: on one set of issues, Q equals the cockpit's "Waiting for you": open items in a waiting state that the
// cockpit's own item checks find no problem in. Skipped where node is missing.
func TestQueueMatchesTheCockpit(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node: the cockpit's code is not run")
	}
	cockpit, _ := filepath.Abs("../../../tools/cockpit/cockpit.html")
	if _, err := os.Stat(cockpit); err != nil {
		t.Skip("no cockpit.html in this checkout")
	}
	is := []issues.Issue{item("A", true, "se:wait-input"), item("B", false, "se:wait-output"),
		item("C", true, "se:wait-input", "se:wait-output"), item("D", true, "se:build"), item("E", true, "se:wait-output", "se:parked"),
		item("F", false, "se:output-blessed")}
	var ghs []map[string]any
	for _, i := range is {
		var ls []map[string]string
		for _, l := range i.Labels {
			ls = append(ls, map[string]string{"name": l})
		}
		ghs = append(ghs, map[string]any{"labels": ls, "state": "open", "body": i.Body})
	}
	in, _ := json.Marshal(ghs)
	script := `const fs=require('fs');const vm=require('vm');
const html=fs.readFileSync(process.argv[1],'utf8');const m=/<script id="item-checks">([\s\S]*?)<\/script>/.exec(html);
const ctx=vm.createContext({});vm.runInContext(m[1]+'\n;this.SEChecks=SEChecks;',ctx);const C=ctx.SEChecks;
const is=JSON.parse(fs.readFileSync(0,'utf8'));
const n=is.filter(i=>{const s=C.states(C.labelNames(i));return s.length===1&&(s[0]==='se:wait-input'||s[0]==='se:wait-output')&&C.problems(i,null).length===0}).length;
process.stdout.write(String(n));`
	c := exec.Command(node, "-e", script, cockpit)
	c.Stdin = strings.NewReader(string(in))
	out, err := c.Output()
	if err != nil {
		t.Fatalf("node: %v", err)
	}
	n, _ := q(t, forgeWith(is...))
	if got := strings.TrimSpace(string(out)); got != toText(n) {
		t.Errorf("Q %v; the cockpit's Waiting for you %s", n, got)
	}
}

func toText(v any) string { b, _ := json.Marshal(v); return string(b) }
