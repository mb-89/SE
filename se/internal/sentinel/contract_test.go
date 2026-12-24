package sentinel

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/errid/register"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/settings"
	"se/internal/testkit/hubkit"
)

// The contract tests of the instance process for PS3.1 (sentinel/check 4, log/append 2,
// settings/effective 3).

const session = "s-41"

// served gives the element on a test hub; given names the fixture of settings/effective ("" for none).
func served(t *testing.T, given string) *hubkit.Hub {
	t.Helper()
	h := hubkit.New(t, ModuleName)
	if given != "" {
		h.Given(SettingsName, given)
	}
	e, err := New(h.Port(), session)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	stop, err := e.Serve()
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	t.Cleanup(stop)
	return h
}

// action gives an ask of sentinel/check.
func action(actor, via, tool string, args ...string) *msg.Action {
	return &msg.Action{Actor: actor, Via: via, Tool: tool, Args: args, Paths: []string{}}
}

// verdict asks sentinel/check and gives the one verdict.
func verdict(t *testing.T, h *hubkit.Hub, a *msg.Action) *msg.Verdict {
	t.Helper()
	ms, err := h.Ask(Name, a)
	if err != nil || len(ms) != 1 {
		t.Fatalf("Ask %v: %v %v", a.Args, ms, err)
	}
	v, ok := ms[0].(*msg.Verdict)
	if !ok {
		t.Fatalf("the answer is a %T, not a verdict", ms[0])
	}
	if err := kit.Check(t, v); err != nil {
		t.Errorf("the verdict breaks guarantee: %v", err)
	}
	return v
}

// logs gives the log/append asks the instance made.
func logs(t *testing.T, h *hubkit.Hub) []*msg.Log { return logsAfter(t, h, 0) }

// logsAfter gives them without the first n.
func logsAfter(t *testing.T, h *hubkit.Hub, n int) []*msg.Log {
	t.Helper()
	var out []*msg.Log
	for _, c := range h.Made() {
		if c.Name != LogName {
			continue
		}
		if n--; n >= 0 {
			continue
		}
		m, err := msg.Decode(c.Ask)
		if err != nil {
			t.Fatalf("the log ask: %v", err)
		}
		out = append(out, m.(*msg.Log))
	}
	return out
}

// C1, sentinel/check: answers example "a force push by the agent"; the answer meets guarantee and the example.
func TestContractAnswersAForcePushByTheAgent(t *testing.T) {
	h := served(t, "settings/all-defaults-from-manifests.yaml")
	v := verdict(t, h, action("agent", "hook", "git", "push", "--force", "origin", "main"))
	if v.Allow || v.Rule != "git.force-push" || !strings.Contains(v.Expectation, "se push") ||
		!strings.Contains(v.Remedy, "se push") {
		t.Errorf("the verdict: %+v; want refused by git.force-push, expectation and remedy naming se push", v)
	}
	kit.Sends(t, v, "verdict/a-force-push-refused.yaml")
	h.Done()
}

// C2, sentinel/check: error case "an unknown actor or a missing proof": the ask with actor robot is refused with Q5;
// nothing is written or logged.
func TestContractRefusesAnUnknownActor(t *testing.T) {
	h := served(t, "")
	_, err := h.AskRaw(Name, []byte(`{"type":"action","v":1,"actor":"robot","via":"hook","tool":"git","args":["push"],"paths":[]}`))
	r := kit.Refused(t, err)
	if r != nil && (!strings.Contains(r.Cause, "robot") || !strings.Contains(r.Expectation, "agent")) {
		t.Errorf("the refusal: %+v; want it to name the actor robot and the known actors", r)
	}
	if l := logs(t, h); len(l) != 0 {
		t.Errorf("the element logged %d lines", len(l))
	}
}

// C3, sentinel/check: error case "a missing proof": the texts of the case; nothing is written or logged.
func TestContractRefusesAMissingProof(t *testing.T) {
	h := served(t, "")
	a := action("person", "page", "se", "work", "bless")
	a.Act = "work/bless"
	_, err := h.Ask(Name, a)
	r := kit.Refused(t, err)
	want := *msg.Refuse(nil, "a reserved act without the proof of a person",
		"a reserved act carries a page button, a shell prompt or a typed command",
		"press the button on the page, or answer the shell prompt")
	if r != nil && (r.Cause != want.Cause || r.Expectation != want.Expectation || r.Remedy != want.Remedy) {
		t.Errorf("the refusal: %+v; want %+v", r, want)
	}
	if l := logs(t, h); len(l) != 0 {
		t.Errorf("the element logged %d lines", len(l))
	}
}

// C4, sentinel/check: the first example's ask with v: 2 is refused with Q5.
func TestContractRefusesNewer(t *testing.T) {
	h := served(t, "")
	_, err := h.AskRaw(Name, kit.Newer(t, "action/a-force-push-by-the-agent.yaml"))
	kit.Refused(t, err)
}

// C5, C6, log/append: the ask of a refusal is within assume; the instance takes the answer of "an operation".
func TestContractLogAppend(t *testing.T) {
	h := served(t, "")
	h.Script(hubkit.Call{Name: LogName, Ask: json.RawMessage(`{"session":"s-41","kind":"finding"}`),
		Reply: json.RawMessage(`{"answer":{"text":"","needs_person":false}}`)})
	v := verdict(t, h, action("agent", "hook", "git", "push", "--force", "origin", "main"))
	if v.Allow {
		t.Errorf("the verdict allows a force push: %+v", v)
	}
	l := logs(t, h)
	if len(l) != 1 {
		t.Fatalf("%d log lines; want 1", len(l))
	}
	if err := kit.Check(t, l[0]); err != nil {
		t.Errorf("the log ask is outside assume: %v", err)
	}
	if l[0].Text != "git.force-push git push --force origin main" {
		t.Errorf("the log text: %q", l[0].Text)
	}
	kit.Sends(t, l[0], "log/a-refused-action.yaml")
	h.Done()
}

// C7, settings/effective: no writer answers; the reader gets the default, not provided; each rule has the level of
// its manifest.
func TestContractSettingsReadsTheDefault(t *testing.T) {
	h := served(t, "")
	v, err := h.Port().Read(SettingsName)
	if err != nil || v.Provided {
		t.Fatalf("Read: %+v %v; want the default, not provided", v, err)
	}
	sw, err := settings.InForce(v, "")
	if err != nil {
		t.Fatalf("InForce on the default: %v", err)
	}
	for g, want := range map[string]string{"git.force-push": "block", "git.no-verify": "block",
		"git.hooks-path": "block", "shell.nested": "block", "tests.direct": "block"} {
		if s := sw["rule."+ruleOf(g)+".level"]; s == nil || s.Value != want {
			t.Errorf("%s in the default: %+v; want %s", g, s, want)
		}
	}
	if verdict(t, h, action("agent", "hook", "git", "push", "--force")).Allow {
		t.Errorf("with the default a force push is allowed")
	}
}

// C8, settings/effective: the reader takes example "a session setting" (MSG1 Expects).
func TestContractSettingsReadsTheExample(t *testing.T) {
	h := served(t, "settings/a-session-setting.yaml")
	v, err := h.Port().Read(SettingsName)
	if err != nil || !v.Provided {
		t.Fatalf("Read: %+v %v", v, err)
	}
	if _, err := settings.InForce(v, ""); err != nil {
		t.Errorf("InForce: %v", err)
	}
	kit.Expects(t, func(m msg.Message) error {
		_, err := settings.InForce(sio.Value{Name: SettingsName, Messages: []msg.Message{m}, Provided: true}, "")
		return err
	}, "settings/a-session-setting.yaml", "key", "value")
}

// C9, settings/effective: the example message with v: 2 is refused with Q5.
func TestContractSettingsRefusesNewer(t *testing.T) {
	_, err := msg.Decode(kit.Newer(t, "settings/a-session-setting.yaml"))
	kit.Refused(t, err)
}

// ruleOf gives the ID of the rule name.
func ruleOf(name string) string { return register.RuleID(name) }
