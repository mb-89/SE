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
		{"mcp__gh__issue_write", map[string]any{"state": "closed", "status": nil, "body": "a text", "issue_number": 7}, "mcp__gh__issue_write", "state=closed|text body=a text|text state=closed", ""},
		{"mcp__gh__issue_write", map[string]any{"state": 7}, "mcp__gh__issue_write", "", ""},
		{"mcp__x__push_files", map[string]any{"branch": "main", "ref": "", "message": "a text"}, "mcp__x__push_files", "branch=main|text branch=main|text message=a text|text ref=", ""},
		// A server may read the names of the inputs in any case, so the sentinel hears each of them.
		{"mcp__gh__issue_write", map[string]any{"State": "closed", "STATUS": "done", "Method": "update"}, "mcp__gh__issue_write", "method=update|state=closed|status=done|text Method=update|text STATUS=done|text State=closed", ""},
		{"mcp__x__push_files", map[string]any{"Branch": "main", "Owner": "o", "Repo": "r", "REF": "v"}, "mcp__x__push_files", "branch=main|owner=o|ref=v|repo=r|text Branch=main|text Owner=o|text REF=v|text Repo=r", ""},
		{"mcp__flow__push", map[string]any{"File": "cards/a.md"}, "mcp__flow__push", "text File=cards/a.md", "cards/a.md"},
		{"Write", map[string]any{"File_Path": "/work/proj/a.md"}, "Write", "", "/work/proj/a.md"},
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
