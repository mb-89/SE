package doors

import (
	"encoding/json"
	"errors"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/msg"
)

// The pre-tool door (AB4.1, DEC-7d, DEC-U84): it asks the hub for a verdict before each tool call. The hook route
// and the ACP door (AB4.2) share it.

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
		Args: []string{}, Paths: []string{}, Session: ev.Chat}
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

// lost says whether r is the hub's own refusal that nobody answered: no hub, no responder, the wait ran out, a lost
// connection. The hub gives these as *msg.Refusal too, each with an expectation that ends in "while se runs"
// (hub/route.go, hub/start.go); a responder's refusal has none. It is no refusal of the ask (DEC-U84).
func lost(r *msg.Refusal) bool { return strings.HasSuffix(r.Expectation, " while se runs") }

// Ask asks guard/check on p for the verdict of the tool call of ev. false: the call passes with no text. That is so
// for any other event, for a port error that is no refusal (no hub, no responder, the wait ran out: a stalled hub
// never stalls the agent, DEC-U84) and for any reply that is not one verdict. A refusal of the ask refuses the
// call, fail closed (DEC-7d): its cause, expectation and remedy reach the answer unchanged.
func Ask(p sio.HubPort, ev sio.Event) (sio.Answer, bool) {
	a, ok := Action(ev)
	if !ok {
		return sio.Answer{}, false
	}
	ms, err := p.Call(GuardName, a)
	var r *msg.Refusal
	if errors.As(err, &r) && !lost(r) {
		return sio.Answer{Event: ev.Kind, Refuse: true, Reason: r.Cause + "; expected: " + r.Expectation, Remedy: r.Remedy}, true
	}
	if err != nil {
		return sio.Answer{}, false
	}
	if len(ms) != 1 {
		return sio.Answer{}, false
	}
	v, ok := ms[0].(*msg.Verdict)
	if !ok {
		return sio.Answer{}, false
	}
	if v.Allow {
		if cli.Warning(v) != "" { // a sentinel rule at warn (PS3.1, PS3.6): the call passes, the agent learns why
			return sio.Answer{Event: ev.Kind, Context: v.Reason}, true
		}
		return sio.Answer{}, false
	}
	reason := v.Cause
	if v.Guard != "" {
		reason = v.Guard + ": " + reason
	}
	if v.Expectation != "" {
		reason += "; expected: " + v.Expectation
	}
	return sio.Answer{Event: ev.Kind, Refuse: true, Reason: reason, Remedy: v.Remedy}, true
}
