package bridgehead

import (
	"testing"

	"se/internal/msg/kit"
	"se/internal/testkit/fakehub"
)

// The contract tests of the instance agent for AB1.2 (verification.md: session/events 3).

// C1: session/events "Writes example 'a compaction'".
func TestContractSessionEventsCompaction(t *testing.T) {
	h := fakehub.New(t, Instance)
	if code, out, errs := Run([]byte(`{"session_id":"s-41","hook_event_name":"PreCompact","trigger":"auto"}`), withBar(nil), h.Hub(), barWorld()); code != 0 || out != "" || errs != "" {
		t.Errorf("PreCompact: exit %d, stdout %q, stderr %q", code, out, errs)
	}
	v := h.Read("session/events")
	if !v.Provided || len(v.Messages) != 1 {
		t.Fatalf("session/events after a compaction: %+v; want one message", v)
	}
	kit.Sends(t, v.Messages[0], "session/a-compaction.yaml")
	h.Done()
}

// C3: session/events "Writes within the invariant": each message of the recorded session meets its type and the
// kit's check.
func TestContractSessionEventsInvariant(t *testing.T) {
	h := fakehub.New(t, Instance)
	for range 4 { // three calls, and the end of the one of the shell
		h.Script(fakehub.Call{Name: "guard/check", Reply: reply(allow())})
	}
	n := 0
	for _, ev := range events(t) {
		Run(ev, withBar(map[string]string{"SE_ROLE": "worker", "SE_PACKAGE": "WP-12"}), h.Hub(), barWorld())
		if k := kind(ev); k != "SessionStart" && k != "PreCompact" && k != "SessionEnd" {
			continue
		}
		for _, m := range h.Read("session/events").Messages {
			if err := kit.Check(t, m); err != nil {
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
