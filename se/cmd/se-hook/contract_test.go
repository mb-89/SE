package main

import (
	"testing"

	"se/internal/hub/fakehub"
	"se/internal/msg"
	"se/internal/msg/kit"
)

// The contract tests of the instance agent for AB1.2 (verification.md: session/events 3).

// C1: session/events "Writes example 'a compaction'".
func TestContractSessionEventsCompaction(t *testing.T) {
	h := fakehub.New(t, instance)
	if code, out, errs := run([]byte(`{"session_id":"s-41","hook_event_name":"PreCompact","trigger":"auto"}`), nil, h.Hub()); code != 0 || out != "" || errs != "" {
		t.Errorf("PreCompact: exit %d, stdout %q, stderr %q", code, out, errs)
	}
	v := h.Read("session/events")
	if !v.Provided || len(v.Messages) != 1 {
		t.Fatalf("session/events after a compaction: %+v; want one message", v)
	}
	kit.Sends(t, v.Messages[0], "session/a-compaction.yaml")
	h.Done()
}

// C2: session/events "Writes the default": with only events that are no session event, the value stays the
// default: no message, not provided.
func TestContractSessionEventsDefault(t *testing.T) {
	h := fakehub.New(t, instance)
	for _, ev := range []string{`{"session_id":"s-1","hook_event_name":"UserPromptSubmit","prompt":"hi"}`,
		`{"session_id":"s-1","hook_event_name":"Stop"}`,
		`{"session_id":"s-1","hook_event_name":"PostToolUse","tool_name":"Bash","tool_input":{"command":"ls"}}`} {
		run([]byte(ev), nil, h.Hub())
	}
	if v := h.Read("session/events"); v.Provided || len(v.Messages) != 0 {
		t.Errorf("session/events: %+v; want the default, not provided", v)
	}
	h.Done()
}

// C3: session/events "Writes within the invariant": each message of the recorded session meets its type and the
// kit's check.
func TestContractSessionEventsInvariant(t *testing.T) {
	h := fakehub.New(t, instance)
	for range 3 {
		h.Script(fakehub.Call{Name: "guard/check", Reply: reply(allow())})
	}
	n := 0
	for _, ev := range events(t) {
		run(ev, map[string]string{"SE_ROLE": "worker", "SE_PACKAGE": "WP-12"}, h.Hub())
		if k := kind(ev); k != "SessionStart" && k != "PreCompact" && k != "SessionEnd" {
			continue
		}
		for _, m := range h.Read("session/events").Messages {
			if err := m.(*msg.Session).Check(); err != nil {
				t.Errorf("%s: %v", kind(ev), err)
			}
			kit.Sends(t, m, "session/a-compaction.yaml")
			n++
		}
	}
	if n != 4 {
		t.Errorf("%d session messages written; want 4", n)
	}
	h.Done()
}
