package issues_test

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/issues"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/fakehub"
)

func publishAsk(args map[string]any) *msg.Request {
	return &msg.Request{Kind: "plan/publish", Args: args, Actor: "agent", Session: "s-41"}
}

// P1 (MSG1.6 D7): example "a dry run": an agent asks plan/publish through the hub; the Work queue's binding
// answers with the counts and writes nothing.
//
// Contract: CT.work.plan/publish.1 CT.work.plan/publish.2
func TestPublishBoundOnTheHub(t *testing.T) {
	w := newWorld(t)
	w.run(true)
	n := w.writes()
	h := fakehub.New(t, "work")
	p := &issues.Publisher{Deps: w.deps()}
	stop, err := p.Serve(h.Port())
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	got, err := h.AskAs("agent", "plan/publish", publishAsk(map[string]any{}))
	if err != nil || len(got) != 1 {
		t.Fatalf("got %v, %v", got, err)
	}
	a, ok := got[0].(*msg.Answer)
	if !ok || kit.Check(t, a) != nil || a.NeedsPerson || !strings.HasPrefix(a.Text, "Dry run, nothing written") ||
		!strings.Contains(a.Text, "in step with the plan") {
		t.Fatalf("got %#v", got[0])
	}
	if w.writes() != n {
		t.Fatalf("a dry run wrote %d", w.writes()-n)
	}
	b, _ := json.Marshal(publishAsk(map[string]any{}))
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	m["type"], m["v"] = "request", float64(msg.Version("request")+1)
	newer, _ := json.Marshal(m)
	_, err = p.Raw(newer)
	kit.Refused(t, err)
}

// P2 (MSG1.6 D1): an ask outside assume is refused, and nothing is written.
func TestPublishOutsideAssume(t *testing.T) {
	w := newWorld(t)
	p := &issues.Publisher{Deps: w.deps()}
	for _, args := range []map[string]any{
		{"write": "yes"},
		{"cut": ""},
		{"iter": 9},
		{"repos": []any{"acme/box"}},
	} {
		_, err := p.Ask(publishAsk(args))
		if r := kit.Refused(t, err); r == nil {
			t.Errorf("%v passed", args)
		}
	}
	if w.writes() != 0 {
		t.Fatalf("wrote %d", w.writes())
	}
}
