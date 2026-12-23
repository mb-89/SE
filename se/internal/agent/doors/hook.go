package doors

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/private"
	"se/internal/process/guards/shell"
)

// The pre-tool door (AB4.1, DEC-U84): the action that the hook route asks the hub about before each tool call.

// GuardName is the request the door asks (contract guard/check).
const GuardName = "guard/check"

// shells maps a shell tool of Claude Code to the shell of the action (SH1.1's finding).
func shells() map[string]string { return map[string]string{"Bash": "bash", "PowerShell": "pwsh"} }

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
		Ref      any    `json:"ref"`
		Labels   []any  `json:"labels"`
		Body     any    `json:"body"`
	}
	_ = json.Unmarshal([]byte(ev.Args), &in)
	a := &msg.Action{Type: "action", V: 1, Actor: "agent", Via: "hook", Tool: ev.Name,
		Args: []string{}, Paths: []string{}, Cwd: ev.Cwd, Session: ev.Chat}
	if sh, ok := shells()[ev.Name]; ok {
		a.Tool, a.Args = sh, []string{in.Command}
	}
	if strings.HasPrefix(ev.Name, "mcp__") { // what the call makes of an item; its texts are marked, for the log holds the action
		for n, v := range map[string]any{"state": in.State, "status": in.Status, "method": in.Method, "branch": in.Branch, "ref": in.Ref} {
			if s, ok := v.(string); ok && s != "" {
				a.Args = append(a.Args, n+"="+s)
			}
		}
		for _, l := range in.Labels {
			if s, ok := l.(string); ok && s != "" {
				a.Args = append(a.Args, "label="+s)
			}
		}
		if s, ok := in.Body.(string); ok && shell.Answers(s) {
			a.Args = append(a.Args, "answer=record") // that it is there, and no word of the text
		}
		slices.Sort(a.Args)
		if private.SendsTexts(ev.Name) { // the private check reads them, and the log does not keep them (WQ4.4)
			a.Args = append(a.Args, private.Texts(json.RawMessage(ev.Args))...)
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
