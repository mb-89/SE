// Package shell runs the shell rules of SH1.1 as a Claude Code PreToolUse hook in the build sessions (SH1.2). It is
// interim: the process element's guard/check (PS3) and the pre-tool hook that asks the hub (AB4.1) replace it.
package shell

import (
	"encoding/json"
	"strings"

	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/msg"
	rules "se/internal/process/guards/shell"
)

// OffVar names the person's switch: a comma list of rule names, or "all". The harness settings set it, so the
// agent's shell call cannot (H7).
const OffVar = "SE_SHELL_GUARD_OFF"

// tools maps a shell tool of Claude Code to the shell of the action (H4). Git Bash on Windows is bash.
func tools() map[string]string { return map[string]string{"Bash": "bash", "PowerShell": "pwsh"} }

// Hook answers one hook event: the exit code, standard output and standard error for the harness. A refusal is
// exit 2 with the guard id, cause, expectation and remedy; anything else passes with no output (fail open, H6).
func Hook(stdin []byte, env map[string]string) (int, string, string) {
	h := harness.Real{}
	ev, err := h.Event(stdin)
	if err != nil {
		return 0, "", ""
	}
	a, ok := Action(ev)
	if !ok {
		return 0, "", ""
	}
	v := rules.Rules{}.Check(a) // the pwsh version is not known here (H5)
	if v == nil || v.Allow || off(env, v.Guard) {
		return 0, "", ""
	}
	return h.Answer(sio.Answer{Event: ev.Kind, Refuse: true,
		Reason: v.Guard + ": " + v.Cause + "; expected: " + v.Expectation + "; why: " + v.Reason, Remedy: v.Remedy})
}

// Action gives the action of a shell call event (a PreToolUse of Bash or PowerShell with a command), or false.
func Action(ev sio.Event) (*msg.Action, bool) {
	tool, ok := tools()[ev.Name]
	if ev.Kind != "pre-tool" || !ok {
		return nil, false
	}
	var in struct {
		Command string `json:"command"`
	}
	if json.Unmarshal([]byte(ev.Args), &in) != nil || strings.TrimSpace(in.Command) == "" {
		return nil, false
	}
	return &msg.Action{Stamp: msg.Stamp{Type: "action", V: 1}, Actor: "agent", Via: "hook", Tool: tool,
		Args: []string{in.Command}, Paths: []string{}}, true
}

// off tells whether the person switched the rule of guard off in env.
func off(env map[string]string, guard string) bool {
	rule := strings.TrimPrefix(guard, rules.Guard+".")
	for _, r := range strings.Split(env[OffVar], ",") {
		if r = strings.TrimSpace(r); r == "all" || r == rule {
			return true
		}
	}
	return false
}
