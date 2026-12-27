package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"se/internal/io/files"
	"se/internal/msg"
	"se/internal/resolve"
)

// The daemon hears an order through its hook route and reads who sent it in the record of the session: the person's own
// words open the guard for the agent's very next call, and those of another session do not.
func TestAnOrderInTheChatOpensAGuard(t *testing.T) {
	const order = "Switch off guard.git.force-push for this chat"
	for origin, opens := range map[string]bool{"human": true, "peer": false} {
		tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners)})
		if err := tree.Seed("se.yaml", []byte("project:\n")); err != nil {
			t.Fatal(err)
		}
		br, b := liveOn(t, tree)
		record := filepath.Join(t.TempDir(), "s-1.jsonl")
		if err := os.WriteFile(record, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		event := func(m map[string]any) {
			t.Helper()
			m["session_id"], m["transcript_path"] = "s-1", record
			body, err := json.Marshal(m)
			if err != nil {
				t.Fatal(err)
			}
			br.Route("claude", body, noHeader)
		}
		event(map[string]any{"hook_event_name": "UserPromptSubmit", "prompt": order})
		row, err := json.Marshal(map[string]any{"type": "user", "sessionId": "s-1", "timestamp": time.Now().UTC().Format(time.RFC3339Nano),
			"origin": map[string]any{"kind": origin}, "turnOrigin": "human", "promptSource": "sdk", "message": map[string]any{"role": "user", "content": order}})
		if err == nil {
			err = os.WriteFile(record, append(row, '\n'), 0o600)
		}
		if err != nil {
			t.Fatal(err)
		}
		event(map[string]any{"hook_event_name": "PreToolUse", "tool_name": "mcp__plugin_se_se__se_cfg_set", "tool_input": map[string]any{}})
		p, err := b.Port("agent")
		if err != nil {
			t.Fatal(err)
		}
		_, err = p.Call("cfg/set", &msg.Request{Kind: "cfg/set", Actor: "agent", Session: "s-1",
			Args: map[string]any{"key": "guard.git.force-push", "value": "off", "scope": "session", "why": "I need it"}})
		var r *msg.Refusal
		d, reason := forcePush(t, br)
		switch {
		case opens && (err != nil || d == "deny"):
			t.Errorf("the person's order: %v; the push: %q %s", err, d, reason)
		case !opens && (!errors.As(err, &r) || d != "deny" || !strings.Contains(r.Remedy, "Set guard.git.force-push to off for this chat?")):
			t.Errorf("words of another session: %v; the push: %q", err, d)
		}
	}
}
