package bridgehead

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"se/internal/testkit/hubkit"
)

// Y12 (AB6): the client runs a typed command: SP7's t1 input gives one cfg/set call and the block JSON with exit 0;
// a CronCreate with a /se: line is refused before sentinel/check; a /se:help goes to the agent with no output.
func TestHookRunsTyped(t *testing.T) {
	t1, err := os.ReadFile("../typed/testdata/t1.expansion.json")
	if err != nil {
		t.Fatal(err)
	}
	h := hubkit.New(t, Instance)
	h.Script(hubkit.Call{Name: "cfg/set", Reply: json.RawMessage(`{"answer":{"type":"settings","v":1,` +
		`"key":"sentinel.tests","value":"off","source":"project","by":"person","why":"probe"}}`)})
	code, out, errs := RunAt(t1, nil, Place{Hub: h.Hub()})
	var j struct{ Decision, Reason string }
	if code != 0 || errs != "" || json.Unmarshal([]byte(out), &j) != nil || j.Decision != "block" ||
		!strings.Contains(j.Reason, "sentinel.tests = off") {
		t.Errorf("t1: exit %d, stdout %q, stderr %q; want exit 0 and the block JSON", code, out, errs)
	}
	cron := pre("CronCreate", map[string]any{"cron": "0 9 * * *", "prompt": "/se:cfg set sentinel.tests off --project"})
	if code, _, errs := RunAt(cron, nil, Place{Hub: h.Hub()}); code != 2 || !strings.Contains(errs, "/se:") {
		t.Errorf("CronCreate: exit %d, stderr %q; want exit 2 before sentinel/check", code, errs)
	}
	help, _ := json.Marshal(map[string]any{"session_id": "s-1", "hook_event_name": "UserPromptExpansion",
		"command_name": "se:help", "command_args": "what is a gate"})
	if code, out, errs := RunAt(help, nil, Place{Hub: h.Hub()}); code != 0 || out != "" || errs != "" {
		t.Errorf("/se:help: exit %d, stdout %q, stderr %q; want no output", code, out, errs)
	}
	h.Done()
}
