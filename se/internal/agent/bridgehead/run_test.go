package bridgehead

import (
	"encoding/json"

	"se/internal/io/harness"
)

// RunAt answers one hook event at the place p in the form that goes to the harness (httpForm): a refusal is code 2 with its reason, and out
// is the JSON of any other answer, "" for one that says nothing.
func RunAt(stdin []byte, env map[string]string, p Place) (code int, out, errs string) {
	ev, err := harness.Real{}.Event(stdin)
	if err != nil {
		return 0, "", ""
	}
	b := httpForm(kind(stdin), p.Answer(ev, env))
	var a struct {
		Spec struct {
			Permission string `json:"permissionDecision"`
			Reason     string `json:"permissionDecisionReason"`
		} `json:"hookSpecificOutput"`
	}
	if _ = json.Unmarshal(b, &a); a.Spec.Permission == "deny" {
		return 2, "", a.Spec.Reason
	}
	if string(b) == "{}" {
		return 0, "", ""
	}
	return 0, string(b), ""
}

// told is the answer of a session start that only gives the agent the text.
func told(text string) string {
	b, _ := json.Marshal(map[string]any{"hookSpecificOutput": map[string]any{"hookEventName": "SessionStart", "additionalContext": text}})
	return string(b)
}
