package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"se/internal/agent/bridgehead"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/issues"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/testkit/fakehub"
)

// busHub is a sio.Hub over one bus.
type busHub struct{ b *hub.Bus }

func (h busHub) Port(i string) (sio.HubPort, error) { return h.b.Port(i) }
func (h busHub) Close()                             {}

// live gives the bridgehead of one workspace whose bus has the sentinel started by the daemon's starter, as se hub
// runs it (PS3.7), and the bus. No owner of the settings runs.
func live(t *testing.T) (bridgehead.Bridge, *hub.Bus) {
	t.Helper()
	return liveOn(t, nil)
}

// liveOn is live with the owner of the settings, as the daemon starts it, on the files f; nil: no owner.
func liveOn(t *testing.T, f sio.Files) (bridgehead.Bridge, *hub.Bus) {
	t.Helper()
	c := clock.NewFake(time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC))
	b, err := hub.OpenStatic(hub.NewStatic(c), c, "proj-0000abcd", fakehub.Contracts(t), hub.Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	var follow func() error
	if f != nil {
		var stop func()
		follow, stop = startSettings(f, busHub{b}, c)
		t.Cleanup(stop)
	}
	top := t.TempDir()
	if err := os.WriteFile(filepath.Join(top, "se.yaml"), []byte("project:\n  name: proj\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"HOME": "/home/of-no-one"} // outside the temp folder
	t.Cleanup(startSentinel(nil, env, top, busHub{b}, follow, nil, issues.NewMeter(c.Now)))
	return bridgehead.Bridge{Env: env, At: func(cwd string) (bridgehead.Place, bool) {
		return bridgehead.Place{Hub: busHub{b}, Files: disk(nil, env, top)}, true
	}}, b
}

// bash gives a PreToolUse hook event of the Bash tool with the command line.
func bash(line string) []byte { return toolCall("Bash", map[string]any{"command": line}) }

// toolCall gives a PreToolUse hook event of the tool with its input.
func toolCall(tool string, in map[string]any) []byte {
	b, _ := json.Marshal(map[string]any{"session_id": "s-1", "hook_event_name": "PreToolUse", "tool_name": tool, "tool_input": in})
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

// VC3.4: what a chat asks GitHub, posted by the hook, is counted under its name, and github/calls says it.
func TestHookCountsTheCallsToGitHub(t *testing.T) {
	br, b := live(t)
	br.Route("claude", bash("gh api repos/acme/app/issues/7"), noHeader)
	p, err := busHub{b}.Port("shell")
	if err != nil {
		t.Fatal(err)
	}
	ms, err := p.Call("github/calls", &msg.Request{Kind: "github/calls", Args: map[string]any{}, Actor: "person"})
	if err != nil || len(ms) != 1 || !strings.Contains(ms[0].(*msg.Answer).Text, "\n  chat s-1: 1 call (gh 1)") {
		t.Errorf("%+v %v", ms, err)
	}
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

// forcePush gives the decision and the reason of a force push of the agent.
func forcePush(t *testing.T, br bridgehead.Bridge) (string, string) {
	t.Helper()
	b := br.Route("claude", bash("git push -f origin main"), noHeader)
	if string(b) == "{}" {
		return "", ""
	}
	d, reason, _ := decision(t, b)
	return d, reason
}

// A setting the person makes is in force at the very next call, with no other command between: off in se.yaml lets
// the force push through, block refuses it again. A set for the chat holds in that chat only.
func TestSettingIsInForceAtTheNextCall(t *testing.T) {
	yaml := func(level string) []byte {
		return []byte("components:\n  se:\n    config:\n      process:\n        guard.git.force-push: {value: " + level + ", why: a test}\n")
	}
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners)})
	if err := tree.Seed("se.yaml", yaml("off")); err != nil {
		t.Fatal(err)
	}
	br, b := liveOn(t, tree)
	if d, reason := forcePush(t, br); d == "deny" {
		t.Errorf("off in se.yaml: %s; want a pass", reason)
	}
	if err := tree.Seed("se.yaml", yaml("block")); err != nil {
		t.Fatal(err)
	}
	if d, _ := forcePush(t, br); d != "deny" {
		t.Errorf("block in se.yaml after off: decision %q; want a deny", d)
	}
	p, err := b.Port("agent")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ chat, want string }{{"s-2", "deny"}, {"s-1", ""}} { // the hook's chat is s-1
		if _, err := p.Call("cfg/set", &msg.Request{Kind: "cfg/set", Actor: "person", Proof: "typed command", Session: c.chat,
			Args: map[string]any{"key": "guard.git.force-push", "value": "off", "scope": "session", "why": "a test"}}); err != nil {
			t.Fatal(err)
		}
		if d, reason := forcePush(t, br); d != c.want {
			t.Errorf("off for the chat %s: decision %q (%s); want %q", c.chat, d, reason, c.want)
		}
	}
}

// With no owner of the settings the rule holds at its default level, and the refusal says that no setting was read.
func TestNoSettingsIsSaid(t *testing.T) {
	br, _ := live(t)
	if d, reason := forcePush(t, br); d != "deny" || !strings.Contains(reason, "not checked: settings/effective is missing") {
		t.Errorf("no owner: decision %q, reason %q; want a deny that says it", d, reason)
	}
}

// A key that SE itself writes in se.yaml is no unknown key: se id adds the prefix of a project there.
func TestAKeyWithItsOwnReaderIsNoFinding(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners)})
	if err := tree.Seed("se.yaml", []byte("project:\nids.prefixes.XYZ: an example\nrule.trc-001.on: false\nnope: 1\n")); err != nil {
		t.Fatal(err)
	}
	_, b := liveOn(t, tree)
	p, err := b.Port("agent")
	if err != nil {
		t.Fatal(err)
	}
	v, err := p.Read("findings/*")
	if err != nil || len(v.Messages) != 1 || !strings.Contains(v.Messages[0].(*msg.Finding).Cause, "nope") {
		t.Errorf("%+v %v; want one finding, on the key nope", v.Messages, err)
	}
}

// PS3.8: the daemon gives the sentinel the files, the harness and the environment of the workspace: a write of the
// settings and a write outside the repository are refused, and se gets the chat ID.
func TestHookJudgesWrites(t *testing.T) {
	br, _ := live(t)
	for _, c := range []struct {
		ev   []byte
		rule string
	}{
		{toolCall("Write", map[string]any{"file_path": "se.yaml", "content": "x"}), "settings.files"},
		{toolCall("Edit", map[string]any{"file_path": "/etc/hosts"}), "files.outside"},
		{bash("echo x > ~/x"), "files.outside"},
		{bash("se config set a b"), "settings.agent-change"},
	} {
		if d, reason, _ := decision(t, br.Route("claude", c.ev, noHeader)); d != "deny" || !strings.HasPrefix(reason, c.rule+": ") {
			t.Errorf("%s: decision %q, reason %q; want a deny by %s", c.ev, d, reason, c.rule)
		}
	}
	for _, ev := range [][]byte{toolCall("Read", map[string]any{"file_path": "/etc/hosts"}), toolCall("Write", map[string]any{"file_path": "a.md"})} {
		if got := string(br.Route("claude", ev, noHeader)); got != "{}" {
			t.Errorf("%s: %s; want {}", ev, got)
		}
	}
	if got := string(br.Route("claude", bash("se state"), noHeader)); !strings.Contains(got, `"command":"se --chat s-1 state"`) {
		t.Errorf("se state: %s; want the chat ID", got)
	}
}

// C13: a folder that becomes a repository while the daemon runs (se new) is an SE project from then on; a yes is kept.
func TestUntilYes(t *testing.T) {
	asked, repo := 0, false
	in := untilYes(func() bool { asked++; return repo })
	first := in()
	repo = true
	if first || !in() || !in() || asked != 2 {
		t.Errorf("first %t, then %t after %d asks; want no, then yes, with 2 asks", first, in(), asked)
	}
}

// DEC-U84: the calls with no verdict are a machine finding, so se status shows their number.
func TestUnansweredFinding(t *testing.T) {
	f := unanswered(3)
	if f.Rule != "guard.unanswered" || f.ID == "" || f.Severity != "warning" || !strings.HasSuffix(f.Cause, ": 3") || !strings.Contains(f.Remedy, "(3 calls ") || f.Link == "" {
		t.Errorf("%+v", f)
	}
}
