package doors

import (
	"encoding/json"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/msg/kit"
)

// pre gives the PreToolUse event of tool with the tool input in.
func pre(t *testing.T, tool string, in map[string]any) sio.Event {
	t.Helper()
	b, _ := json.Marshal(map[string]any{"session_id": "s-1", "cwd": "/work/proj", "hook_event_name": "PreToolUse",
		"tool_name": tool, "tool_input": in})
	ev, err := harness.Real{}.Event(b)
	if err != nil {
		t.Fatal(err)
	}
	return ev
}

// T5: the action of a tool event (moved from the bridgehead).
func TestTheAction(t *testing.T) {
	for _, c := range []struct {
		tool       string
		in         map[string]any
		want, args string
		paths      string
	}{
		{"Bash", map[string]any{"command": "git status"}, "bash", "git status", ""},
		{"PowerShell", map[string]any{"command": "Get-Date"}, "pwsh", "Get-Date", ""},
		{"Monitor", map[string]any{"command": "tail -f a.log"}, "bash", "tail -f a.log", ""},
		{"Edit", map[string]any{"file_path": "/work/proj/docs/a.md", "old_string": "a"}, "Edit", "", "/work/proj/docs/a.md"},
		{"Glob", map[string]any{"pattern": "*.go", "path": "/work/proj"}, "Glob", "", "/work/proj"},
		{"mcp__gh__issue_write", map[string]any{"state": "closed", "status": nil, "body": "a text", "issue_number": 7}, "mcp__gh__issue_write", "state=closed", ""},
		{"mcp__gh__issue_write", map[string]any{"state": 7}, "mcp__gh__issue_write", "", ""},
		{"mcp__x__push_files", map[string]any{"branch": "main", "ref": "", "message": "a text"}, "mcp__x__push_files", "branch=main", ""},
		{"mcp__x__merge_pull_request", map[string]any{"commit_title": "a title", "commit_message": "a text\n\nSE-Step: 5.2\nSE-Blessed: kim"}, "mcp__x__merge_pull_request", "record=SE-Blessed", ""},
		{"mcp__x__create_pull_request", map[string]any{"title": "a title", "body": "SE-Fits: R1"}, "mcp__x__create_pull_request", "record=SE-Fits", ""},
		{"mcp__x__create_pull_request", map[string]any{"title": "a title", "body": "what SE-Fits: means"}, "mcp__x__create_pull_request", "", ""},
		{"mcp__x__create_or_update_file", map[string]any{"message": "a text", "content": "SE-Fits: R1"}, "mcp__x__create_or_update_file", "", ""},
		{"mcp__se__se_ping", map[string]any{}, "mcp__se__se_ping", "", ""},
	} {
		a, ok := Action(pre(t, c.tool, c.in))
		if !ok || a == nil {
			t.Errorf("%s: no action", c.tool)
			continue
		}
		if a.Tool != c.want || strings.Join(a.Args, "|") != c.args || strings.Join(a.Paths, "|") != c.paths ||
			a.Actor != "agent" || a.Via != "hook" {
			t.Errorf("%s: %+v; want tool %s, args %q, paths %q", c.tool, a, c.want, c.args, c.paths)
		}
		if err := kit.Check(t, a); err != nil {
			t.Errorf("%s: the action breaks its type: %v", c.tool, err)
		}
	}
}
