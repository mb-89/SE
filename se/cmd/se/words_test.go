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
	"se/internal/io/harness"
	"se/internal/msg"
	"se/internal/resolve"
)

// The daemon asks through the agent, hears the answer through its hook route and reads who sent it in the record of the
// session: a yes that the person typed opens the guard for the agent's very next call, and one of another session does not.
func TestAYesInTheChatOpensAGuard(t *testing.T) {
	for origin, opens := range map[string]bool{"human": true, "peer": false} {
		tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners)})
		if err := tree.Seed("se.yaml", []byte("project:\ncomponents:\n  se:\n    config:\n      process:\n"+
			"        guard.private.send: {value: \"off\", why: no Git here tells what the push sends, by: person}\n")); err != nil {
			t.Fatal(err)
		}
		br, b := liveOn(t, tree)
		place, _ := br.At("")
		record := filepath.Join(t.TempDir(), harness.ProjectFolder(place.Top), "s-1.jsonl")
		rows := ""
		row := func(m map[string]any) {
			t.Helper()
			m["sessionId"], m["timestamp"] = "s-1", time.Now().UTC().Format(time.RFC3339Nano)
			line, err := json.Marshal(m)
			rows += string(line) + "\n"
			if err = errors.Join(err, os.MkdirAll(filepath.Dir(record), 0o700), os.WriteFile(record, []byte(rows), 0o600)); err != nil {
				t.Fatal(err)
			}
		}
		event := func(m map[string]any) {
			t.Helper()
			m["session_id"], m["transcript_path"], m["cwd"] = "s-1", record, place.Top
			body, err := json.Marshal(m)
			if err != nil {
				t.Fatal(err)
			}
			br.Route("claude", body, noHeader)
		}
		p, err := b.Port("agent")
		if err != nil {
			t.Fatal(err)
		}
		set := func() error {
			event(map[string]any{"hook_event_name": "PreToolUse", "tool_name": "mcp__plugin_se_se__se_cfg_set", "tool_input": map[string]any{}})
			_, err := p.Call("cfg/set", &msg.Request{Kind: "cfg/set", Actor: "agent", Session: "s-1",
				Args: map[string]any{"key": "guard.git.force-push", "value": "off", "scope": "session", "why": "I need it"}})
			return err
		}
		var r *msg.Refusal
		if !errors.As(set(), &r) {
			t.Fatal("a set with no yes applies")
		}
		_, question, _ := strings.Cut(r.Remedy, "\n")
		_, answer, _ := strings.Cut(r.Expectation, "types ")
		row(map[string]any{"type": "assistant", "message": map[string]any{"role": "assistant", "content": []any{map[string]any{"type": "text", "text": question}}}})
		event(map[string]any{"hook_event_name": "Stop", "last_assistant_message": question})
		event(map[string]any{"hook_event_name": "UserPromptSubmit", "prompt": answer})
		row(map[string]any{"type": "user", "origin": map[string]any{"kind": origin}, "turnOrigin": "human", "promptSource": "sdk",
			"message": map[string]any{"role": "user", "content": answer}})
		err = set()
		if d, reason := forcePush(t, br); opens != (err == nil) || opens == (d == "deny") {
			t.Errorf("%q of %s: %v; the push: %q %s", answer, origin, err, d, reason)
		}
	}
}
