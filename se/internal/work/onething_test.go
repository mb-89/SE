package work

import (
	"strings"
	"testing"
	"time"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/tally"
	"se/internal/work/known"
	"se/internal/work/state"
)

// notKnown is the need of an answer when SE has no queue.
const notKnown = "need: none known, for this repository has no cards of se-flow"

// packages gives the value work/packages with one package for each state, WP-1 first.
func packages(states ...string) sio.Value {
	v := sio.Value{Name: known.PackagesName, Provided: true}
	for i, s := range states {
		id := "acme/app#" + string(rune('1'+i))
		v.Messages = append(v.Messages, &msg.Package{Type: "package", V: msg.Version("package"), ID: id, Issue: id, State: s})
	}
	return v
}

// Story 15: se next names the comments of a review that wait, and on which document, also where se-flow has the next step. A note with
// no file is none of them.
//
// serves: F59.c
func TestNextNamesTheCommentsThatWait(t *testing.T) {
	open := []*msg.Note{{ID: "n-3", Path: "docs/shape.md"}, {ID: "n-2"}, {ID: "n-1", Path: "docs/shape.md"}, {ID: "n-4", Path: "docs/need.md"}}
	says := api.CommentsWait(open)
	if !strings.HasPrefix(says, "comments wait: 1 on docs/need.md (n-4), 2 on docs/shape.md (n-1, n-3); ") {
		t.Errorf("%q", says)
	}
	if got := api.CommentsWait(open, "docs/shape.md", "a.md"); !strings.HasPrefix(got, "comments wait: 2 on docs/shape.md (n-1, n-3); ") {
		t.Errorf("of the files of a step: %q", got)
	}
	for _, a := range []Answer{{Next: "shape", Comments: says}, {Flow: true, Comments: says}, {Done: true, Comments: says}} {
		if !strings.Contains(a.Text(), says) {
			t.Errorf("%q", a.Text())
		}
	}
	if got := api.CommentsWait(open[1:2]) + api.CommentsWait(open, "a.md"); got != "" {
		t.Errorf("no comments: %q", got)
	}
}

// F7.e: every answer ends with the need or none, whatever stands before it.
func TestEveryAnswerEndsWithTheNeed(t *testing.T) {
	queues := map[string]Need{
		"need: bless or send back the design of acme/app#1": OneThing(packages("input waiting"), time.Time{}),
		"need: none": OneThing(packages(), time.Time{}),
		notKnown:     OneThing(sio.Value{Name: known.PackagesName}, time.Time{}),
	}
	for name, a := range map[string]Answer{
		"next":     {Next: "3.1", Then: []string{"3.2"}},
		"done":     {Done: true},
		"behind":   {Behind: "behind: origin/main has 2 commits", Next: "3.1"},
		"broken":   {Broken: []Fault{{Cause: "x", Remedy: "y"}}},
		"foreign":  {Foreign: "app"},
		"flow":     {Flow: true, Broken: []Fault{{Cause: "x", Remedy: "y"}}},
		"handover": {Done: true, Handover: HandoverPath},
	} {
		for want, need := range queues {
			a.Need = need
			lines := strings.Split(a.Text(), "\n")
			if last := lines[len(lines)-1]; last != want || strings.Count(a.Text(), "need: ") != 1 || len(lines) < 2 {
				t.Errorf("%s: %q; want the last line %q", name, a.Text(), want)
			}
		}
	}
}

// F7.e: one issue that waits is named with what to do. Of more, SE says how many, and that se-flow has their order: it makes
// none of its own. The need speaks of a wait exactly when Q does.
func TestTheNeedAndQAgree(t *testing.T) {
	read := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	newer := packages("input waiting")
	newer.Messages[0].(*msg.Package).V = msg.Version("package") + 1
	for _, c := range []struct {
		v    sio.Value
		read time.Time
		want string
	}{
		{packages("merged", "output waiting", "ready"), time.Time{}, "need: bless or send back the output of acme/app#2"},
		{packages("input waiting"), read, "need: bless or send back the design of acme/app#1 (se-flow read the issues on 2026-12-14 at 09:00 UTC)"},
		{packages("input waiting", "output waiting", "output waiting"), time.Time{}, "need: bless or send back an issue: 3 wait for you, and the command waiting of se-flow names the most valuable one"},
		{packages("merged", "ready"), time.Time{}, "need: none"},
		{packages(), read, "need: none (se-flow read the issues on 2026-12-14 at 09:00 UTC)"},
		{sio.Value{Name: known.PackagesName}, read, notKnown},
		{newer, read, "need: not known: work/packages holds a package message of version 2; this SE reads version 1"},
	} {
		n := OneThing(c.v, c.read)
		if n.Line() != c.want {
			t.Errorf("%q; want %q", n.Line(), c.want)
		}
		q, _ := tally.Queue(c.v)
		if count, _ := q.(int); (count > 0) != (n.Waiting > 0) || n.Waiting != count {
			t.Errorf("Q is %v and the need counts %d", q, n.Waiting)
		}
	}
}

// F7.e, F7.a: what se next shows ends with the need, and two asks give the same. needs_person says whether something
// waits. The queue of another repository is no need here.
func TestTheShownAnswerEndsWithTheNeed(t *testing.T) {
	for _, flow := range []bool{false, true} {
		x := newBus(t, newRig(t))
		if flow {
			_ = x.tree.Seed(state.FlowTool, []byte("the tool"))
		}
		x.resolved()
		saved := known.Waiting{}
		x.m.Queue = func() known.Waiting { return saved }
		x.start()
		want := func(line string, needs bool) {
			t.Helper()
			x.minute()
			a := x.asked()
			if got := cli.Show(a); !strings.HasSuffix(got, "\n"+line) || got != cli.Show(x.asked()) || a.NeedsPerson != needs {
				t.Errorf("flow %v: se next shows %q, needs_person %v; want the last line %q, %v", flow, got, a.NeedsPerson, line, needs)
			}
		}
		want(notKnown, false)
		saved = known.WaitingIn([]byte(savedTwo))
		saved.Packages = saved.Packages[1:]
		want("need: bless or send back the output of acme/lib#3 (se-flow read the issues on 2026-12-14 at 09:00 UTC)", true)
		saved = known.Waiting{File: "acme__fork.waiting.json"}
		want(notKnown, false)
		saved = known.Waiting{File: "acme__fork.waiting.json", Read: time.Date(2026, 12, 14, 11, 0, 0, 0, time.UTC), Packages: []msg.Message{}}
		want("need: none (se-flow read the issues on 2026-12-14 at 11:00 UTC)", false)
	}
}
