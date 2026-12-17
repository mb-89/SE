package replay

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/fakehub"
)

// The contract tests of the instance benchmark for BM1.1 (verification.md: log/append 2, log/read 2). The replay
// reads and appends through the fake hub's port; the hook client runs on the replay's own bus.

// scripted gives a fake hub of the instance benchmark whose log/read answers the lines of example "the overrides
// since the last retro".
func scripted(t *testing.T) *fakehub.Hub {
	t.Helper()
	h := fakehub.New(t, Instance)
	line := kit.Load(t, "log/the-overrides-since-the-last-retro.yaml")[0]
	read, _ := json.Marshal(map[string]any{"answer": []msg.Message{line}})
	appended, _ := json.Marshal(map[string]any{"answer": kit.Load(t, "answer/a-log-line-appended.yaml")[0]})
	h.Script(
		fakehub.Call{Name: "log/read", Ask: json.RawMessage(`{"kind": "log/read", "args": {"session": "s-41"}}`), Reply: read},
		fakehub.Call{Name: "log/append", Ask: json.RawMessage(`{"session": "replay-s-41", "kind": "operation"}`), Reply: appended},
	)
	return h
}

// run replays the recording with the fake hub's port as the replay's own.
func run(t *testing.T, h *fakehub.Hub) *Report {
	t.Helper()
	o, _ := options(guard("guard.test"))
	o.Port = h.Port()
	return replay(t, recording(t, logOf()), o)
}

// asks gives the asks the instance made on name, decoded.
func asks(t *testing.T, h *fakehub.Hub, name string) []msg.Message {
	t.Helper()
	var out []msg.Message
	for _, c := range h.Made() {
		if c.Name != name {
			continue
		}
		m, err := msg.Decode(c.Ask)
		if err != nil {
			t.Fatalf("the %s ask does not decode: %v", name, err)
		}
		out = append(out, m)
	}
	return out
}

// C1: log/append "Sends within assume": the replay's one line is a log message of a known kind with a session and
// a text.
func TestContractLogAppendWithinAssume(t *testing.T) {
	h := scripted(t)
	run(t, h)
	h.Done()
	as := asks(t, h, "log/append")
	if len(as) != 1 {
		t.Fatalf("log/append asks %+v; want one", as)
	}
	l := as[0].(*msg.Log)
	if err := kit.Check(t, l); err != nil || l.Session != "replay-s-41" || l.Kind != "operation" || !strings.Contains(l.Text, "replay of s-41") {
		t.Errorf("the log/append ask %+v (%v); want an operation of session replay-s-41 that names the replay", l, err)
	}
}

// C2: log/append "Takes the answer of example 'an operation'": the replay does not fail.
func TestContractLogAppendTakesTheAnswer(t *testing.T) {
	h := scripted(t)
	if r := run(t, h); r.Warning != "" {
		t.Errorf("warning %q; want none after the answer of example \"an operation\"", r.Warning)
	}
	h.Done()
}

// C3: log/read "Sends within assume": args hold only session (and no filter), the session is the recorded one.
func TestContractLogReadWithinAssume(t *testing.T) {
	h := scripted(t)
	run(t, h)
	h.Done()
	as := asks(t, h, "log/read")
	if len(as) != 1 {
		t.Fatalf("log/read asks %+v; want one", as)
	}
	r := as[0].(*msg.Request)
	for k := range r.Args {
		if k != "session" && k != "filter" {
			t.Errorf("log/read args hold %q; assume allows session and filter only", k)
		}
	}
	if err := kit.Check(t, r); err != nil || r.Args["session"] != "s-41" || r.Kind != "log/read" {
		t.Errorf("the log/read ask %+v (%v); want a request of kind log/read for session s-41", r, err)
	}
}

// C4: log/read "Takes the answer of example 'the overrides since the last retro'": the replay takes the override
// line and does not fail.
func TestContractLogReadTakesTheAnswer(t *testing.T) {
	h := scripted(t)
	r := run(t, h)
	h.Done()
	if r.Overrides != 1 {
		t.Errorf("overrides %d; want the 1 of the example", r.Overrides)
	}
}
