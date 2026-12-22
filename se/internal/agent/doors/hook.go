package doors

import (
	"encoding/json"

	sio "se/internal/io"
	"se/internal/msg"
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
	}
	_ = json.Unmarshal([]byte(ev.Args), &in)
	a := &msg.Action{Type: "action", V: 1, Actor: "agent", Via: "hook", Tool: ev.Name,
		Args: []string{}, Paths: []string{}, Cwd: ev.Cwd, Session: ev.Chat}
	if sh, ok := shells()[ev.Name]; ok {
		a.Tool, a.Args = sh, []string{in.Command}
	}
	for _, p := range []string{in.File, in.Path, in.Notebook} {
		if p != "" {
			a.Paths = append(a.Paths, p)
		}
	}
	return a, true
}
