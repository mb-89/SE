package bridgehead

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"se/internal/agent"
	"se/internal/msg"
	"se/internal/testkit/fakehub"
)

// stepHub gives a hub whose work/state names the step and whose steps/resolved holds 6.1 and 4.1 (AB1.4).
func stepHub(t *testing.T, step string) *fakehub.Hub {
	h := fakehub.New(t, Instance)
	atStep(h, step)
	var ms []msg.Message
	for _, id := range []string{"6.1", "4.1"} {
		ms = append(ms, &msg.Step{Type: "step", V: msg.Version("step"), ID: id, Kind: "step",
			Guidance: []string{"note " + id}, Tools: []string{}, Parameters: map[string]any{},
			Templates: map[string]string{}, Texts: map[string]string{"note " + id: "Text of " + id + "."}})
	}
	h.GivenMessages(agent.StepsName, ms...)
	return h
}

func atStep(h *fakehub.Hub, step string) {
	h.GivenMessages(agent.StateName, &msg.State{Type: "state", V: 1, Kind: "status",
		Values: map[string]any{"Q": 0, "step": step}})
}

// AB1.4: a SessionStart after a compaction gives the restate lines, then the step context, in additionalContext.
func TestRunSessionStartCarriesStepContext(t *testing.T) {
	h := stepHub(t, "6.1")
	code, out, errs := RunAt(startEvent("compact"), withBar(nil), Place{Hub: h.Hub(), Files: barWorld(), Guide: &agent.Guide{}})
	got := context(t, code, out, errs)
	want := "[SE] state after compaction\nstep: 6.1\nSE step context: step 6.1\nGuidance for this step:\nnote 6.1:\nText of 6.1."
	if got != want {
		t.Errorf("context\n%q\nwant\n%q", got, want)
	}
}

// memNotes is the state folder of the agent's note, in memory.
type memNotes map[string][]byte

func (m memNotes) Read(n string) ([]byte, error) {
	if b, ok := m[n]; ok {
		return b, nil
	}
	return nil, errors.New("no note")
}
func (m memNotes) Write(n string, b []byte) error { m[n] = b; return nil }
func (m memNotes) Delete(n string) error          { delete(m, n); return nil }

// promptContext gives the added context of a UserPromptSubmit of chat s-1; "" for none.
func promptContext(t *testing.T, pl Place) string {
	t.Helper()
	code, out, errs := RunAt([]byte(`{"session_id":"s-1","hook_event_name":"UserPromptSubmit","prompt":"go on"}`), nil, pl)
	if code != 0 || errs != "" {
		t.Fatalf("prompt: exit %d, stderr %q", code, errs)
	}
	if out == "" {
		return ""
	}
	var a hookOut
	if json.Unmarshal([]byte(out), &a) != nil {
		return out
	}
	return a.Spec.Context
}

// AB1.4: a prompt with a waiting typed note and a changed step gives both texts; a prompt at the same step gives
// nothing; a prompt after the step changed gives the new block alone.
func TestRunPromptJoinsTypedNote(t *testing.T) {
	h := stepHub(t, "6.1")
	notes := memNotes{"typed-s-1.txt": []byte("- the person typed /se:cfg: done\n")}
	pl := Place{Hub: h.Hub(), Notes: notes, Guide: &agent.Guide{}}
	got := promptContext(t, pl)
	if !strings.Contains(got, "the person typed /se:cfg: done") || !strings.HasSuffix(got, "SE step context: step 6.1\n"+
		"Guidance for this step:\nnote 6.1:\nText of 6.1.") {
		t.Errorf("first prompt: context %q; want the typed note, then the block", got)
	}
	if got := promptContext(t, pl); got != "" {
		t.Errorf("prompt at the same step: context %q; want none", got)
	}
	atStep(h, "4.1")
	if got := promptContext(t, pl); !strings.HasPrefix(got, "SE step context: step 4.1\n") || strings.Contains(got, "6.1") {
		t.Errorf("prompt after the change: context %q; want the 4.1 block alone", got)
	}
}

// The text of a typed /se-config joins the step context of the same prompt: one context, and no JSON inside it.
func TestTypedTextJoinsTheStepContext(t *testing.T) {
	out := `{"hookSpecificOutput":{"additionalContext":"SE step context","hookEventName":"UserPromptSubmit"}}`
	got := addContext(out, "tests.quiet is 7")
	want := `{"hookSpecificOutput":{"additionalContext":"SE step context\ntests.quiet is 7","hookEventName":"UserPromptSubmit"}}`
	if got != want {
		t.Errorf("got %s; want %s", got, want)
	}
	if got := addContext("", "a text"); got != "a text" {
		t.Errorf("no output: %q", got)
	}
}
