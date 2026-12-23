package sentinel

import (
	"strings"
	"testing"

	"se/internal/testkit/hostile"
)

// No agent stops the guard by what it writes in a call: a line that the guard cannot read to its end is refused, never passed, and the
// next call has its verdict as before. A line that is not answered in time would pass here with the words of the bridgehead.
func TestNoLineStopsTheGuard(t *testing.T) {
	br, _ := live(t)
	for name, l := range hostile.Lines() {
		for _, tool := range []string{"Bash", "PowerShell"} {
			if d, why, said := decision(t, br.Route("claude", toolCall(tool, map[string]any{"command": l}), noHeader)); d != "deny" {
				t.Errorf("%s in %s: %q %.200s %.300s; want a refusal", name, tool, d, why, said)
			}
		}
	}
	if d, _, said := decision(t, br.Route("claude", bash("true"), noHeader)); d != "" || said != "" {
		t.Errorf("the next call: %q %s; want it to pass", d, said)
	}
}

// The other tools: input that is nested too deep to read, and an edit that puts a long text in many places.
func TestNoInputStopsTheGuard(t *testing.T) {
	br, _ := live(t)
	deep := `{"hook_event_name":"PreToolUse","session_id":"s","cwd":"/x","tool_name":"mcp__a__b","tool_input":{"a":` +
		strings.Repeat("[", 20000) + strings.Repeat("]", 20000) + `}}`
	if d, why, _ := decision(t, br.Route("claude", []byte(deep), noHeader)); d != "deny" || !strings.Contains(why, "nested too deep") {
		t.Errorf("a nested input: %q %s; want a refusal", d, why)
	}
	big := map[string]any{"file_path": "se.yaml", "old_string": "", "new_string": "", "edits": []any{
		map[string]any{"old_string": "", "new_string": strings.Repeat("a", 100000), "replace_all": true},
		map[string]any{"old_string": "a", "new_string": strings.Repeat("a", 100000), "replace_all": true},
		map[string]any{"old_string": "a", "new_string": strings.Repeat("a", 100000), "replace_all": true}}}
	if d, _, said := decision(t, br.Route("claude", toolCall("MultiEdit", big), noHeader)); d == "" && strings.Contains(said, "not checked") {
		t.Errorf("an edit that grows: %s; want a verdict", said)
	}
}
