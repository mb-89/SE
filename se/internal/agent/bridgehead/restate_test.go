package bridgehead

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/testkit/fakehub"
)

// T1 (the card): after a PreCompact, the SessionStart of the compaction starts the next turn with the state.
func TestCompactionStartsWithState(t *testing.T) {
	h := fakehub.New(t, Instance)
	h.GivenMessages("work/state", &msg.State{Type: "state", V: 1, Kind: "status",
		Values: map[string]any{"Q": 3, "N": 0, "S": 0, "I": 0, "W": 0, "E": 1, "C": 0, "step": "3.2 done, next 3.3"}})
	h.GivenMessages("findings/checks", &msg.Finding{Type: "finding", V: 1, ID: "a", Rule: "links.missing",
		Severity: "error", Path: "docs/plan.md", Line: 14, Cause: "c", Expectation: "e", Remedy: "r", Link: "l"})
	env := withBar(map[string]string{"SE_PACKAGE": "AB4.3"})
	if code, out, errs := Run([]byte(`{"session_id":"s-1","hook_event_name":"PreCompact","trigger":"auto"}`), env, h.Hub(), barWorld()); code != 0 || errs != "" || out != "" {
		t.Errorf("PreCompact: exit %d, stdout %q, stderr %q", code, out, errs)
	}
	code, out, errs := Run(startEvent("compact"), env, h.Hub(), barWorld())
	want := "[SE] state after compaction: package AB4.3\nstep: 3.2 done, next 3.3\nwaiting for you: 3 items\n" +
		"open: error links.missing docs/plan.md:14"
	if got := context(t, code, out, errs); got != want {
		t.Errorf("SessionStart compact: context\n%q\nwant\n%q", got, want)
	}
}

// T2: a resume restates; a new start and a clear do not.
func TestResumeRestatesStartDoesNot(t *testing.T) {
	h := fakehub.New(t, Instance)
	h.GivenMessages("work/state", &msg.State{Type: "state", V: 1, Kind: "status",
		Values: map[string]any{"Q": 0, "N": 0, "S": 0, "I": 0, "W": 0, "E": 0, "C": 0, "step": "3.2 done, next 3.3"}})
	code, out, errs := Run(startEvent("resume"), withBar(nil), h.Hub(), barWorld())
	if got := context(t, code, out, errs); !strings.HasPrefix(got, "[SE] state after resume\nstep: 3.2 done, next 3.3") {
		t.Errorf("resume: context %q; want the restate", got)
	}
	for _, src := range []string{"startup", "clear"} {
		code, out, errs := Run(startEvent(src), withBar(nil), h.Hub(), barWorld())
		if code != 0 || errs != "" || strings.Contains(out, "state after") {
			t.Errorf("%s: exit %d, stdout %q, stderr %q; want no restate", src, code, out, errs)
		}
	}
}

// T7: a port that fails: the start passes with no text (DEC-U84).
func TestPortErrorPasses(t *testing.T) {
	if code, out, errs := Run(startEvent("compact"), withBar(nil), failing{}, barWorld()); code != 0 || out != "" || errs != "" {
		t.Errorf("no hub, SessionStart compact: exit %d, stdout %q, stderr %q; want a silent pass", code, out, errs)
	}
}

// context gives the added context of a SessionStart answer (hook JSON or plain text), failing t unless it is exit 0
// with no error output.
func context(t *testing.T, code int, out, errs string) string {
	t.Helper()
	if code != 0 || errs != "" || out == "" {
		t.Fatalf("exit %d, stdout %q, stderr %q; want exit 0 and the added context", code, out, errs)
	}
	var a hookOut
	if json.Unmarshal([]byte(out), &a) == nil {
		return a.Spec.Context
	}
	return out // a SessionStart's plain standard output is context too
}
