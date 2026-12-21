package doors

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/fakehub"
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

// reply gives the scripted reply of guard/check with the verdict v.
func reply(v *msg.Verdict) json.RawMessage {
	v.Type, v.V = "verdict", 1
	b, _ := json.Marshal(map[string]any{"answer": v})
	return b
}

// refusal gives the scripted refusal of guard/check.
func refusal(r msg.Refusal) json.RawMessage {
	b, _ := json.Marshal(map[string]any{"refused": r})
	return b
}

// T1: a blocked tool call is refused, with the guard, the cause and the remedy.
func TestABlockedToolCallIsRefused(t *testing.T) {
	h := fakehub.New(t, "agent")
	v := &msg.Verdict{Guard: "git.force-push", Cause: "a force push rewrites the shared history",
		Expectation: "every push goes through se push", Remedy: "call se push"}
	h.Script(fakehub.Call{Name: "guard/check", Reply: reply(v)})
	a, ok := Ask(h.Port(), pre(t, "Bash", map[string]any{"command": "git push --force origin main"}))
	if !ok || !a.Refuse || a.Event != "pre-tool" || !strings.Contains(a.Reason, "git.force-push") ||
		!strings.Contains(a.Reason, v.Cause) || !strings.Contains(a.Remedy, "se push") {
		t.Errorf("answer %+v, %v; want a refusal with the guard, the cause and se push", a, ok)
	}
	h.Done()
}

// T2: a verdict that allows with a guard is context, no refusal.
func TestAWarningIsContext(t *testing.T) {
	h := fakehub.New(t, "agent")
	v := &msg.Verdict{Allow: true, Guard: "git.no-verify", Cause: "--no-verify skips the checks", Reason: "rule git.no-verify warns"}
	h.Script(fakehub.Call{Name: "guard/check", Reply: reply(v)})
	a, ok := Ask(h.Port(), pre(t, "Bash", map[string]any{"command": "git push --no-verify"}))
	if !ok || a.Refuse || a.Context != v.Reason {
		t.Errorf("answer %+v, %v; want the reason as context and no refusal", a, ok)
	}
	h.Done()
}

// down is a port whose every call fails with err.
type down struct {
	sio.HubPort
	err   error
	calls int
}

func (d *down) Call(string, msg.Message) ([]msg.Message, error) { d.calls++; return nil, d.err }

// T3: with no hub the call passes.
func TestNoHubPasses(t *testing.T) {
	p := &down{err: errors.New("no hub answers at 127.0.0.1:4222")}
	if a, ok := Ask(p, pre(t, "Bash", map[string]any{"command": "git status"})); ok {
		t.Errorf("answer %+v; want the call to pass", a)
	}
	if p.calls != 1 {
		t.Errorf("%d calls; want 1", p.calls)
	}
}

// T4: an event that is no tool call makes no hub call.
func TestNotAToolCall(t *testing.T) {
	p := &down{}
	ev, err := harness.Real{}.Event([]byte(`{"session_id":"s-1","hook_event_name":"SessionStart","source":"startup"}`))
	if err != nil {
		t.Fatal(err)
	}
	if a, ok := Ask(p, ev); ok || p.calls != 0 {
		t.Errorf("answer %+v, %d calls; want a pass and no call", a, p.calls)
	}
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
		{"Edit", map[string]any{"file_path": "/work/proj/docs/a.md", "old_string": "a"}, "Edit", "", "/work/proj/docs/a.md"},
		{"Glob", map[string]any{"pattern": "*.go", "path": "/work/proj"}, "Glob", "", "/work/proj"},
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

// T6: the hub's own refusals that nobody answered pass the call; they are no refusal of the ask.
func TestAHubThatDoesNotAnswerPasses(t *testing.T) {
	for _, r := range []msg.Refusal{
		{Cause: "no responder answers guard/check", Expectation: "process answers guard/check while se runs", Remedy: "run the command again"},
		{Cause: "the connection to the hub failed: EOF", Expectation: "the hub answers while se runs", Remedy: "run the command again"},
	} {
		p := &down{err: &r}
		if a, ok := Ask(p, pre(t, "Bash", map[string]any{"command": "git push -f"})); ok {
			t.Errorf("%q: answer %+v; want the call to pass", r.Cause, a)
		}
	}
}
