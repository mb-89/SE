package run

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/fakehub"
)

// The contract tests of the instance benchmark for BM1.2 (verification.md: benchmark/advice 3, benchmark/history 4,
// benchmark/run 4). The always-on check of the advice's invariant is the kit's Sends on each write.

// waiting is the release/status of the examples: the release waits for the person.
var waiting = &msg.State{Stamp: msg.Stamp{Type: "state", V: 1}, Kind: "release",
	Values: map[string]any{"phase": "waiting for the person", "passes": []any{"suite"}, "fails": []any{}}}

// served gives the benchmark on a fake hub as the instance benchmark, with a one-task suite and outcomes that pass.
func served(t *testing.T) (*fakehub.Hub, *Benchmark) {
	t.Helper()
	h := fakehub.New(t, Instance)
	c := clock.NewFake(at)
	o := &outcomes{clock: c, script: map[string]Outcome{}, mins: map[string]int{}}
	b := New(h.Port(), Options{Suite: suite("t1-fix-the-typo", "Fix the typo."), Clock: c, Version: "0.4.0",
		Model: "opus-4", Outcomes: o})
	stop, err := b.Serve()
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	t.Cleanup(stop)
	return h, b
}

// runCalls are the calls of the examples "se benchmark run --no-ask" and "/se:benchmark".
const runCalls = `[
 {"name": "items/query", "ask": {"args": {"template": "benchmark-run"}}, "reply": {"answer": []}},
 {"name": "session/start", "ask": {"args": {"role": "worker", "se": "on"}}, "reply": {"answer": {"type": "session", "v": 1, "event": "start", "session": "b-1", "role": "worker", "harness": "claude-code"}}},
 {"name": "session/start", "ask": {"args": {"role": "worker", "se": "off"}}, "reply": {"answer": {"type": "session", "v": 1, "event": "start", "session": "b-2", "role": "worker", "harness": "claude-code"}}},
 {"name": "items/put", "ask": {"source": "benchmark", "args": {"template": "benchmark-run"}}, "reply": {"answer": {"type": "item", "v": 1, "path": "tools/benchmark/history/0.4.0-opus-4-1a2b3c4d.md", "template": "benchmark-run", "hash": "b1", "fields": {}, "body": ""}}}
]`

// one asks h and gives the one answer.
func one(t *testing.T, h *fakehub.Hub, name string, ask *msg.Request) *msg.Answer {
	t.Helper()
	ms, err := h.Ask(name, ask)
	if err != nil || len(ms) != 1 {
		t.Fatalf("Ask %s: %v %v", name, ms, err)
	}
	a, ok := ms[0].(*msg.Answer)
	if !ok {
		t.Fatalf("the answer is a %s", msg.NameOf(ms[0]))
	}
	kit.Sends(t, a, "answer/a-log-line-appended.yaml")
	return a
}

// TestContractRunAsks: example "se benchmark run": needs_person and the question, no call.
//
// Contract: CT.benchmark.benchmark/run.1
func TestContractRunAsks(t *testing.T) {
	h, _ := served(t)
	h.GivenMessages(ReleaseName, waiting)
	a := one(t, h, RunName, request(RunName, map[string]any{}))
	if !a.NeedsPerson || !strings.Contains(a.Text, "Run the benchmark on 0.4.0") {
		t.Errorf("the answer %+v; want needs_person and the question", a)
	}
	if m := h.Made(); len(m) != 0 {
		t.Errorf("the element made calls: %+v", m)
	}
	h.Done()
}

// TestContractRunNoAsk: example "se benchmark run --no-ask": the scripted calls in order; the answer names the
// record.
//
// Contract: CT.benchmark.benchmark/run.2
func TestContractRunNoAsk(t *testing.T) {
	h, _ := served(t)
	h.ScriptJSON([]byte(runCalls))
	a := one(t, h, RunName, request(RunName, map[string]any{"no_ask": true}))
	if !strings.Contains(a.Text, "tools/benchmark/history/") {
		t.Errorf("the answer %q; want the record's path", a.Text)
	}
	h.Done()
}

// TestContractRunFromTheAgent: example "/se:benchmark": the agent's ask after the person's yes runs the same.
//
// Contract: CT.benchmark.benchmark/run.3
func TestContractRunFromTheAgent(t *testing.T) {
	h, _ := served(t)
	h.ScriptJSON([]byte(runCalls))
	ask := &msg.Request{Stamp: msg.Stamp{Type: "request", V: 1}, Kind: RunName, Args: map[string]any{"no_ask": true},
		Actor: "agent", Session: "s-41"}
	a := one(t, h, RunName, ask)
	if !strings.Contains(a.Text, "tools/benchmark/history/") {
		t.Errorf("the answer %q; want the record's path", a.Text)
	}
	h.Done()
}

// newer gives the ask of kind with v: 2.
func newer(t *testing.T, kind string) []byte {
	t.Helper()
	b, err := json.Marshal(map[string]any{"type": "request", "v": msg.Version("request") + 1, "kind": kind,
		"args": map[string]any{}, "actor": "person", "proof": "typed command"})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestContractRunRefusesNewer: the first example's ask with v: 2 is refused with Q5.
//
// Contract: CT.benchmark.benchmark/run.4
func TestContractRunRefusesNewer(t *testing.T) {
	h, _ := served(t)
	_, err := h.AskRaw(RunName, newer(t, RunName))
	kit.Refused(t, err)
}

// history asks benchmark/history with args, the scripted items/query ask given.
func history(t *testing.T, args map[string]any, query string) {
	t.Helper()
	h, _ := served(t)
	h.ScriptJSON([]byte(`[{"name": "items/query", "ask": {"args": ` + query + `}, "reply": {"answer": []}}]`))
	a := one(t, h, HistoryName, request(HistoryName, args))
	if a.Text == "" {
		t.Errorf("the answer is empty; want a line that says no run is recorded")
	}
	h.Done()
}

// TestContractHistory: example "the history".
//
// Contract: CT.benchmark.benchmark/history.1
func TestContractHistory(t *testing.T) { history(t, map[string]any{}, `{}`) }

// TestContractHistoryHead: example "the last three runs".
//
// Contract: CT.benchmark.benchmark/history.2
func TestContractHistoryHead(t *testing.T) { history(t, map[string]any{"head": 3}, `{}`) }

// TestContractHistoryFilter: example "a filter": the filter goes to items/query unchanged.
//
// Contract: CT.benchmark.benchmark/history.3
func TestContractHistoryFilter(t *testing.T) {
	f := "status: released and model: opus*"
	history(t, map[string]any{"filter": f}, `{"filter": "`+f+`"}`)
}

// TestContractHistoryRefusesNewer: the first example's ask with v: 2 is refused with Q5.
//
// Contract: CT.benchmark.benchmark/history.4
func TestContractHistoryRefusesNewer(t *testing.T) {
	h, _ := served(t)
	_, err := h.AskRaw(HistoryName, newer(t, HistoryName))
	kit.Refused(t, err)
}

// advise runs one advice of b on h and gives the value h reads.
func advise(t *testing.T, h *fakehub.Hub, b *Benchmark) []msg.Message {
	t.Helper()
	if err := b.Advise(); err != nil {
		t.Fatalf("Advise: %v", err)
	}
	return h.Read(AdviceName).Messages
}

// TestContractAdviceAtTheRelease: example "advice at the release of 0.4.0": run, the person needed.
//
// Contract: CT.benchmark.benchmark/advice.1
func TestContractAdviceAtTheRelease(t *testing.T) {
	h := fakehub.New(t, Instance)
	b := New(h.Port(), Options{Suite: suite("t1", "x"), Clock: h.Clock(), Version: "0.4.0", Model: "opus-4"})
	h.GivenMessages(ReleaseName, waiting)
	h.ScriptJSON([]byte(`[{"name": "items/query", "ask": {"args": {"template": "benchmark-run"}}, "reply": {"answer": []}}]`))
	ms := advise(t, h, b)
	if len(ms) != 1 {
		t.Fatalf("the advice %+v; want one answer", ms)
	}
	a := ms[0].(*msg.Answer)
	if !a.NeedsPerson || !strings.HasPrefix(a.Text, "Run") {
		t.Errorf("the advice %+v; want run, the person needed", a)
	}
	kit.Sends(t, a, "answer/advice-at-the-release-of-0.4.0.yaml")
	h.Done()
}

// TestContractAdviceDefault: with only the default of release/status, the advice is the default: empty.
//
// Contract: CT.benchmark.benchmark/advice.2
func TestContractAdviceDefault(t *testing.T) {
	h := fakehub.New(t, Instance)
	def := h.Read(AdviceName)
	b := New(h.Port(), Options{Suite: suite("t1", "x"), Clock: h.Clock(), Version: "0.4.0", Model: "opus-4"})
	if err := b.Advise(); err != nil {
		t.Fatalf("Advise: %v", err)
	}
	if got := h.Read(AdviceName); len(got.Messages) != len(def.Messages) || len(got.Messages) != 0 {
		t.Errorf("the advice %+v; want the default %+v", got.Messages, def.Messages)
	}
	if m := h.Made(); len(m) != 0 {
		t.Errorf("the element made calls: %+v", m)
	}
}
