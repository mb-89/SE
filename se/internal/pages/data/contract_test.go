package data

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/testkit/fakehub"
)

// instance is the module of the wiring that this package is.
const instance = "pages"

// served gives the module on a fake hub, in the workspace ws, with the page plan registered without a rule.
func served(t *testing.T) (*fakehub.Hub, *world) {
	t.Helper()
	h := fakehub.New(t, instance)
	w := newWorld(t)
	must(t, w.list.Register(Page{Name: "plan", Kind: Vault, Content: threeNotes}))
	m := &Module{List: w.list, Workspace: "ws", Repo: "acme/app", Open: w.open(), Snap: w.doors()}
	stop, err := m.Serve(h.Port())
	must(t, err)
	t.Cleanup(stop)
	return h, w
}

// answer gives the one answer of an ask, or fails.
func answer(t *testing.T, ms []msg.Message, err error) *msg.Answer {
	t.Helper()
	must(t, err)
	if len(ms) != 1 {
		t.Fatalf("%d messages; want one answer", len(ms))
	}
	a, ok := ms[0].(*msg.Answer)
	if !ok {
		t.Fatalf("%T; want an answer", ms[0])
	}
	return a
}

// pages/open: "se cockpit" and "/se:cockpit" are answered with se-flow's link; no server starts and the element
// makes no call.
func TestContractOpenAnswersTheExamples(t *testing.T) {
	h, w := served(t)
	for _, session := range []string{"", "s-41"} {
		ask := &msg.Request{Kind: OpenName, Args: map[string]any{}, Actor: "person", Proof: "typed command", Session: session}
		ms, err := h.Ask(OpenName, ask)
		a := answer(t, ms, err)
		if want := "https://mb-89.github.io/se-flow/dev/#repos=acme/app"; a.Link != want || !strings.Contains(a.Text, want) {
			t.Errorf("session %q: %+v; want se-flow's link %s", session, a, want)
		}
	}
	if len(w.servers.starts) != 0 || len(*w.browser) != 0 {
		t.Errorf("starts %v, browser %v; want none", w.servers.starts, *w.browser)
	}
	h.Done()
	if len(h.Made()) != 0 {
		t.Errorf("calls %v; want none", h.Made())
	}
}

// pages/snapshot: "se snapshot status" is answered with a link into review/.
func TestContractSnapshotAnswersTheExample(t *testing.T) {
	h, w := served(t)
	ask := &msg.Request{Kind: SnapshotName, Args: map[string]any{"page": "status"}, Actor: "person", Proof: "typed command"}
	ms, err := h.Ask(SnapshotName, ask)
	a := answer(t, ms, err)
	if !strings.HasPrefix(a.Link, "review/status-") || w.files[a.Link] == nil || a.Text == "" {
		t.Errorf("%+v; want a link to the file in review/", a)
	}
}

// pages/snapshot: "a page with no rule" is refused with the cause of the error case.
func TestContractSnapshotRefusesAPageWithNoRule(t *testing.T) {
	h, _ := served(t)
	ask := &msg.Request{Kind: SnapshotName, Args: map[string]any{"page": "plan"}, Actor: "agent", Session: "s-41"}
	_, err := h.Ask(SnapshotName, ask)
	refusal(t, err, "the page plan has no snapshot rule")
}

// pages/snapshot: questions come back as the answer's lines, with no link; the choices give the file.
func TestContractSnapshotAsksTheQuestions(t *testing.T) {
	h, w := served(t)
	must(t, w.list.Register(Page{Name: "rows", Kind: Vault, Content: threeNotes, Rule: &keepOne{ask: true}}))
	ask := &msg.Request{Kind: SnapshotName, Args: map[string]any{"page": "rows"}, Actor: "agent", Session: "s-41"}
	ms, err := h.Ask(SnapshotName, ask)
	a := answer(t, ms, err)
	if a.Link != "" || !a.NeedsPerson || len(a.Lines) != 1 || !strings.Contains(a.Lines[0], "--choices include=yes") {
		t.Errorf("%+v; want the question as a line, no link", a)
	}
	ask.Args["choices"] = "include=yes"
	ms, err = h.Ask(SnapshotName, ask)
	if a := answer(t, ms, err); !strings.HasPrefix(a.Link, "review/rows-") {
		t.Errorf("%+v; want the file", a)
	}
	ask.Args["choices"] = "include"
	_, err = h.Ask(SnapshotName, ask)
	refusal(t, err, "include")
}

// Each request with v: 2 is refused with Q5.
func TestContractRefusesNewer(t *testing.T) {
	h, _ := served(t)
	for name, args := range map[string]map[string]any{OpenName: {}, SnapshotName: {"page": "status"}} {
		b, err := msg.Encode(&msg.Request{Kind: name, Args: args, Actor: "person", Proof: "typed command"})
		must(t, err)
		b = []byte(strings.Replace(string(b), `"v":1`, `"v":2`, 1))
		_, err = h.AskRaw(name, b)
		var r *msg.Refusal
		if !errorsAs(err, &r) || r.Cause == "" || r.Remedy == "" {
			t.Errorf("%s v2: %v; want a refusal", name, err)
		}
	}
}

// The shell reaches pages/snapshot: `se snapshot status` goes through the hub and prints the path.
func TestShellSnapshotGoesThroughTheHub(t *testing.T) {
	c := clock.NewFake(now)
	b, err := hub.OpenStatic(hub.NewStatic(clock.Real{}), c, "test", fakehub.Contracts(t), hub.Options{Wait: time.Second})
	must(t, err)
	t.Cleanup(b.Close)
	w := newWorld(t)
	p, err := b.Port(instance)
	must(t, err)
	stop, err := (&Module{List: w.list, Workspace: "ws", Open: w.open(), Snap: w.doors()}).Serve(p)
	must(t, err)
	t.Cleanup(stop)
	reg, err := resolve.Default()
	must(t, err)
	line := cli.Line{Tools: reg, Hub: b, Clock: c, Answered: func(r string) bool { return r == SnapshotName }}
	var out, errw bytes.Buffer
	code, ok := line.Run([]string{"snapshot", "status"}, &out, &errw)
	if !ok || code != 0 || !strings.Contains(out.String(), "review/status-") || len(w.reviewFiles()) != 1 {
		t.Errorf("se snapshot status: %d %v, out %q, err %q, files %v; want the path of one file", code, ok,
			out.String(), errw.String(), w.reviewFiles())
	}
}
