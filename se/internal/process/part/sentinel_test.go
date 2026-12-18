package part

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"se/internal/agent/bridgehead"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/testkit/fakehub"
)

// busHub is a sio.Hub over one bus.
type busHub struct{ b *hub.Bus }

func (h busHub) Port(i string) (sio.HubPort, error) { return h.b.Port(i) }
func (h busHub) Close()                             {}

// live gives the bridgehead of one workspace whose bus has the sentinel started by the daemon's starter, as se hub
// runs it (PS3.7), and the bus.
func live(t *testing.T) (bridgehead.Bridge, *hub.Bus) {
	t.Helper()
	c := clock.NewFake(time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC))
	b, err := hub.OpenStatic(hub.NewStatic(c), c, "proj-0000abcd", fakehub.Contracts(t), hub.Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	stop := startSentinel("/work/proj", busHub{b})
	t.Cleanup(stop)
	return bridgehead.Bridge{At: func(cwd string) (bridgehead.Place, bool) {
		return bridgehead.Place{Hub: busHub{b}}, cwd == "/work/proj"
	}}, b
}

// bash gives a PreToolUse hook event of the Bash tool with the command line.
func bash(line string) []byte {
	b, _ := json.Marshal(map[string]any{"session_id": "s-1", "cwd": "/work/proj", "hook_event_name": "PreToolUse",
		"tool_name": "Bash", "tool_input": map[string]any{"command": line}})
	return b
}

// decision gives the permission decision, its reason and the context of a hook answer.
func decision(t *testing.T, b []byte) (string, string, string) {
	t.Helper()
	var a struct {
		Spec struct {
			Decision string `json:"permissionDecision"`
			Reason   string `json:"permissionDecisionReason"`
			Context  string `json:"additionalContext"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal(b, &a); err != nil {
		t.Fatalf("answer %q is no hook JSON: %v", b, err)
	}
	return a.Spec.Decision, a.Spec.Reason, a.Spec.Context
}

func noHeader(string) string { return "" }

// T2 (PS3.7, card): a force push of the agent, posted by the hook, is refused by the sentinel with its rule, cause
// and remedy.
func TestHookForcePushRefused(t *testing.T) {
	br, _ := live(t)
	d, reason, _ := decision(t, br.Route("claude", bash("git push -f origin main"), noHeader))
	if d != "deny" || !strings.Contains(reason, "git.force-push") || !strings.Contains(reason, "se push") {
		t.Errorf("git push -f: decision %q, reason %q; want a deny by git.force-push with its remedy", d, reason)
	}
	if got := string(br.Route("claude", bash("git status"), noHeader)); got != "{}" {
		t.Errorf("git status: %s; want {}", got)
	}
}

// T3 (PS3.7, the person's change): git push --no-verify is refused at the shipped level; at warn it passes and
// the agent learns why.
func TestHookNoVerifyRefused(t *testing.T) {
	br, b := live(t)
	d, reason, _ := decision(t, br.Route("claude", bash("git push --no-verify origin main"), noHeader))
	if d != "deny" || !strings.Contains(reason, "git.no-verify") {
		t.Errorf("--no-verify: decision %q, reason %q; want a deny by git.no-verify", d, reason)
	}
	p, err := b.Port("settings")
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Write("settings/effective", &msg.Settings{Key: "guard.git.no-verify", Value: "warn", Source: "project",
		By: "person"}); err != nil {
		t.Fatal(err)
	}
	d, _, ctx := decision(t, br.Route("claude", bash("git push --no-verify origin main"), noHeader))
	if d == "deny" || !strings.Contains(ctx, "git.no-verify warns") {
		t.Errorf("--no-verify at warn: decision %q, context %q; want a pass with the reason", d, ctx)
	}
}
