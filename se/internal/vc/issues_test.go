package vc

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"se/internal/issues"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/fakehub"
)

const host = "acme/app"

// forge is the outside of the example (`outside: forge: issue: 12`): issues 1 to 12, the odd ones and 12 packages.
func forge() *issues.Fake {
	f := issues.NewFake(func() time.Time { return time.Unix(1_700_000_000, 0) })
	for n := 1; n <= 12; n++ {
		ls := []string{"bug"}
		if n%2 == 1 || n == 12 {
			ls = []string{"se:package"}
		}
		f.Add(issues.Issue{Repo: host, Title: fmt.Sprintf("WP-%d", n), Body: fmt.Sprintf("plan of WP-%d", n), Labels: ls})
	}
	return f
}

func issueAsk(t *testing.T, args map[string]any) []byte {
	return ask(t, "host/issues", args, "worker", "w-12")
}

// V7: example "the field report on the package issue".
func TestIssuesFieldReport(t *testing.T) {
	f := forge()
	got, err := ServeIssues(&issues.Once{Host: f}, host, issueAsk(t, map[string]any{"op": "write", "number": 12, "body": "field report of WP-12"}))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("want one item, got %d", len(got))
	}
	item, ok := got[0].(*msg.Item)
	if !ok {
		t.Fatalf("host/issues answers an item (guarantee #Item), got %T", got[0])
	}
	if err := kit.Check(t, item); err != nil {
		t.Fatal(err)
	}
	if item.Path != "issues/12" || item.Template != "issue" || item.Body != "field report of WP-12" ||
		item.Hash != issues.Hash("field report of WP-12") {
		t.Fatalf("got %+v", item)
	}
	b, _ := json.Marshal(item.Fields)
	if string(b) != `{"blocked_by":0,"labels":["se:package"],"number":12,"state":"open","title":"WP-12"}` {
		t.Fatalf("fields %s", b)
	}
	if f.Now(host, 12).Body != "field report of WP-12" {
		t.Fatal("not written")
	}
	kit.Sends(t, item, "item/the-field-report-on-the-package-issue.yaml")
}

// V8: a newer major version is refused, and nothing is written.
func TestIssuesNewerIsRefused(t *testing.T) {
	f := forge()
	var m map[string]any
	_ = json.Unmarshal(issueAsk(t, map[string]any{"op": "write", "number": 12, "body": "x"}), &m)
	m["v"] = float64(msg.Version("request") + 1)
	newer, _ := json.Marshal(m)
	_, err := ServeIssues(&issues.Once{Host: f}, host, newer)
	kit.Refused(t, err)
	if len(f.Writes()) != 0 {
		t.Fatalf("wrote %v", f.Writes())
	}
}

// V9: asks outside assume are refused, and a changed issue gives the refusal of D6.
func TestIssuesOutsideAssume(t *testing.T) {
	f := forge()
	for _, args := range []map[string]any{
		{"op": "close", "number": 12},
		{"op": "read", "number": 0},
		{"op": "read", "number": 1.5},
		{"op": "read", "number": "12"},
		{"op": "write", "number": 12},
		{"op": "write", "body": "x"},
		{"op": "read", "number": 12, "body": "x"},
		{"op": "read", "label": "bug"},
	} {
		_, err := ServeIssues(&issues.Once{Host: f}, host, issueAsk(t, args))
		if r := kit.Refused(t, err); r == nil {
			t.Errorf("%v passed", args)
		}
	}
	if len(f.Writes()) != 0 {
		t.Fatalf("wrote %v", f.Writes())
	}
	o := &issues.Once{Host: f}
	if _, err := ServeIssues(o, host, issueAsk(t, map[string]any{"op": "read", "number": 12})); err != nil {
		t.Fatal(err)
	}
	f.Edit(host, 12, func(i *issues.Issue) { i.Body = "the person's edit" })
	_, err := ServeIssues(o, host, issueAsk(t, map[string]any{"op": "write", "number": 12, "body": "x"}))
	if r := kit.Refused(t, err); r == nil || !strings.Contains(r.Cause, "changed since it was read") {
		t.Fatalf("want the refusal of a changed issue, got %v", err)
	}
	if f.Now(host, 12).Body != "the person's edit" {
		t.Fatal("a refused write wrote")
	}
}

// V10: read with no number gives one item per package issue.
func TestIssuesReadAll(t *testing.T) {
	got, err := ServeIssues(&issues.Once{Host: forge()}, host, issueAsk(t, map[string]any{"op": "read"}))
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, m := range got {
		paths = append(paths, m.(*msg.Item).Path)
	}
	if strings.Join(paths, ",") != "issues/1,issues/3,issues/5,issues/7,issues/9,issues/11,issues/12" {
		t.Fatalf("got %v", paths)
	}
}

// V11: a new port between two asks gives the same answers (DEC-U46 restart test).
func TestIssuesRestartBetweenAsks(t *testing.T) {
	run := func(restart bool) string {
		f := forge()
		o := &issues.Once{Host: f}
		var out []string
		for _, a := range []map[string]any{{"op": "read", "number": 12}, {"op": "write", "number": 12, "body": "report"}} {
			if restart {
				o = &issues.Once{Host: f}
			}
			got, err := ServeIssues(o, host, issueAsk(t, a))
			if err != nil {
				t.Fatal(err)
			}
			b, _ := json.Marshal(got)
			out = append(out, string(b))
		}
		return strings.Join(out, "\n")
	}
	if a, b := run(false), run(true); a != b {
		t.Fatalf("answers differ after a restart:\n%s\n%s", a, b)
	}
}

// V12 (MSG1.6): example "the worker sets its state label": one ask removes a label and adds one; the item has the
// new labels and the body is unchanged.
//
// Contract: CT.vc.host/issues.2
func TestIssuesSetLabel(t *testing.T) {
	f := forge()
	f.Edit(host, 12, func(i *issues.Issue) { i.Labels = []string{"se:package", "se:building"} })
	got, err := ServeIssues(&issues.Once{Host: f}, host, issueAsk(t, map[string]any{"op": "label", "number": 12,
		"add": []any{"se:wait-output"}, "remove": []any{"se:building"}}))
	if err != nil {
		t.Fatal(err)
	}
	item := got[0].(*msg.Item)
	if err := kit.Check(t, item); err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(item.Fields["labels"])
	if item.Path != "issues/12" || string(b) != `["se:package","se:wait-output"]` || item.Body != "plan of WP-12" {
		t.Fatalf("got %+v", item)
	}
	if strings.Join(f.Now(host, 12).Labels, ",") != "se:package,se:wait-output" {
		t.Fatalf("on the forge: %v", f.Now(host, 12).Labels)
	}
}

// V13 (MSG1.6): example "the dispatcher comments": the comment count goes up; the body is unchanged.
//
// Contract: CT.vc.host/issues.3
func TestIssuesComment(t *testing.T) {
	f := forge()
	got, err := ServeIssues(&issues.Once{Host: f}, host, issueAsk(t, map[string]any{"op": "comment", "number": 12,
		"body": "started in session w-12"}))
	if err != nil {
		t.Fatal(err)
	}
	item := got[0].(*msg.Item)
	if item.Path != "issues/12" || item.Body != "plan of WP-12" || f.Now(host, 12).Comments != 1 {
		t.Fatalf("got %+v, %d comments", item, f.Now(host, 12).Comments)
	}
}

// V14 (MSG1.6): error "the body changed since it was read": a write with a stale hash through a new Once (a hub
// restart) is refused with Q5, and nothing is written. The card's test.
//
// Contract: CT.vc.host/issues.4
func TestIssuesStaleHashAfterRestart(t *testing.T) {
	f := forge()
	f.Edit(host, 12, func(i *issues.Issue) { i.Body = "the person's edit" })
	_, err := ServeIssues(&issues.Once{Host: f}, host, issueAsk(t, map[string]any{"op": "write", "number": 12,
		"body": "field report of WP-12", "hash": "a1"}))
	r := kit.Refused(t, err)
	if r == nil || r.Cause != host+"#12 changed since it was read" || r.Remedy != "read the issue again, merge, write" {
		t.Fatalf("got %+v", r)
	}
	if len(f.Writes()) != 0 {
		t.Fatalf("wrote %v", f.Writes())
	}
}

// V15 (MSG1.6): the new args outside assume are refused, and nothing is written.
func TestIssuesNewArgsOutsideAssume(t *testing.T) {
	f := forge()
	for _, args := range []map[string]any{
		{"op": "label", "number": 12},
		{"op": "label", "number": 12, "add": []any{}},
		{"op": "label", "number": 12, "add": "se:x"},
		{"op": "label", "number": 12, "add": []any{""}},
		{"op": "label", "add": []any{"se:x"}},
		{"op": "label", "number": 12, "add": []any{"se:x"}, "body": "x"},
		{"op": "comment", "number": 12},
		{"op": "comment", "body": "x"},
		{"op": "read", "number": 12, "hash": "a1"},
		{"op": "write", "number": 12, "body": "x", "hash": ""},
		{"op": "write", "number": 12, "body": "x", "add": []any{"se:x"}},
	} {
		_, err := ServeIssues(&issues.Once{Host: f}, host, issueAsk(t, args))
		if r := kit.Refused(t, err); r == nil {
			t.Errorf("%v passed", args)
		}
	}
	if len(f.Writes()) != 0 {
		t.Fatalf("wrote %v", f.Writes())
	}
}

// V16 (MSG1.6 D7): the binding answers host/issues on the hub, for a caller of the wiring.
//
// Contract: CT.vc.host/issues.1 CT.vc.host/issues.5
func TestIssuesBoundOnTheHub(t *testing.T) {
	f := forge()
	h := fakehub.New(t, "vc")
	stop, err := (&Issues{Once: &issues.Once{Host: f}, Repo: host}).Serve(h.Port())
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	got, err := h.AskAs("work", "host/issues", &msg.Request{Kind: "host/issues", Actor: "worker", Session: "w-12",
		Args: map[string]any{"op": "write", "number": 12, "body": "field report of WP-12"}})
	if err != nil || len(got) != 1 || got[0].(*msg.Item).Body != "field report of WP-12" {
		t.Fatalf("got %v, %v", got, err)
	}
	var m map[string]any
	_ = json.Unmarshal(issueAsk(t, map[string]any{"op": "read", "number": 12}), &m)
	m["v"] = float64(msg.Version("request") + 1)
	newer, _ := json.Marshal(m)
	_, err = (&Issues{Once: &issues.Once{Host: f}, Repo: host}).Raw(newer)
	kit.Refused(t, err)
}
