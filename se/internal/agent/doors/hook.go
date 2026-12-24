package doors

import (
	"cmp"
	"encoding/json"
	"slices"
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

// Shell says whether the tool of the harness is a shell.
func Shell(tool string) bool { return shells()[tool] != "" }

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
	var in struct {
		Command  string `json:"command"`
		File     string `json:"file_path"`
		Path     string `json:"path"`
		Notebook string `json:"notebook_path"`
		State    any    `json:"state"`
		Status   any    `json:"status"`
		Method   any    `json:"method"`
		Branch   any    `json:"branch"`
		Owner    any    `json:"owner"`
		Repo     any    `json:"repo"`
		Ref      any    `json:"ref"`
	}
	_ = json.Unmarshal([]byte(ev.Args), &in)
	a := &msg.Action{Type: "action", V: 1, Actor: "agent", Via: "hook", Tool: ev.Name,
		Args: []string{}, Paths: []string{}, Cwd: ev.Cwd, Session: ev.Chat}
	if sh, ok := shells()[ev.Name]; ok {
		a.Tool, a.Args = sh, []string{in.Command}
	}
	if strings.HasPrefix(ev.Name, "mcp__") { // what the call makes of an item; its texts are marked, for the log holds the action
		for n, v := range map[string]any{"state": in.State, "status": in.Status, "method": in.Method, "branch": in.Branch, "ref": in.Ref, "owner": in.Owner, "repo": in.Repo} {
			if s, ok := v.(string); ok && s != "" {
				a.Args = append(a.Args, n+"="+s)
			}
		}
		slices.Sort(a.Args)
		if toolwords.SendsTexts(ev.Name, a.Args) { // the private check reads them, and the log does not keep them (WQ4.4)
			a.Args = append(a.Args, toolwords.Texts(json.RawMessage(ev.Args))...)
			var file struct {
				File string `json:"file"`
			}
			_ = json.Unmarshal([]byte(ev.Args), &file)
			in.File = cmp.Or(in.File, file.File)
		}
	}
	for _, p := range []string{in.File, in.Path, in.Notebook} {
		if p != "" {
			a.Paths = append(a.Paths, p)
		}
	}
	return a, true
}
