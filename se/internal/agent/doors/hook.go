package doors

import (
	"cmp"
	"encoding/json"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/msg/toolwords"
	"se/internal/sentinel"
)

// The pre-tool door (AB4.1, DEC-U84): the action that the hook route asks the hub about before each tool call.

// CheckName is the request the door asks (contract sentinel/check).
const CheckName = "sentinel/check"

// shells maps a shell tool of Claude Code to the shell of the action (SH1.1's finding).
func shells() map[string]string {
	return map[string]string{"Bash": "bash", "Monitor": "bash", "PowerShell": "pwsh"}
}

// Ended gives the action of a PostToolUse event of a shell, as the sentinel gets it when the call ended; false for any other one.
func Ended(ev sio.Event) (*msg.Action, bool) {
	if _, sh := shells()[ev.Name]; ev.Kind != "post-tool" || !sh {
		return nil, false
	}
	ev.Kind = "pre-tool"
	a, ok := Action(ev)
	if ok {
		a.Act = sentinel.After
	}
	return a, ok
}

// Action gives the action of a PreToolUse event, or false for any other event (A4).
func Action(ev sio.Event) (*msg.Action, bool) {
	if ev.Kind != "pre-tool" {
		return nil, false
	}
	in := map[string]any{}
	_ = json.Unmarshal([]byte(ev.Args), &in)
	text := func(key string) string { s, _ := in[key].(string); return s }
	a := &msg.Action{Type: "action", V: 1, Actor: "agent", Via: "hook", Tool: ev.Name,
		Args: []string{}, Paths: []string{}, Cwd: ev.Cwd, Session: ev.Chat}
	if sh, ok := shells()[ev.Name]; ok {
		a.Tool, a.Args = sh, []string{text("command")}
	}
	file := text("file_path")
	if strings.HasPrefix(ev.Name, "mcp__") { // what the call makes of an item; its texts are marked, for the log holds the action
		for _, key := range []string{"branch", "method", "owner", "ref", "repo", "state", "status"} {
			if s := text(key); s != "" {
				a.Args = append(a.Args, key+"="+s)
			}
		}
		if toolwords.SendsTexts(ev.Name) { // the private check reads them, and the log does not keep them (WQ4.4)
			a.Args = append(a.Args, toolwords.Texts(json.RawMessage(ev.Args))...)
			file = cmp.Or(file, text("file"))
		}
	}
	for _, p := range []string{file, text("path"), text("notebook_path")} {
		if p != "" {
			a.Paths = append(a.Paths, p)
		}
	}
	return a, true
}
