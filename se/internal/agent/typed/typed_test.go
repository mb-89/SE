package typed

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/io/statedir"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/testkit/fakehub"
)

// tools gives the registry of the manifests built into SE.
func tools(t *testing.T) *resolve.Registry {
	t.Helper()
	r, err := resolve.Default()
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// event reads a hook input through the Claude Code adapter.
func event(t *testing.T, stdin []byte) sio.Event {
	t.Helper()
	ev, err := harness.Real{}.Event(stdin)
	if err != nil {
		t.Fatal(err)
	}
	return ev
}

// recorded reads a hook input of testdata.
func recorded(t *testing.T, name string) sio.Event {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return event(t, b)
}

// typedEvent gives the typed-command event of /se:<name> <args> in the session s-41.
func typedEvent(t *testing.T, name, args string) sio.Event {
	t.Helper()
	b, _ := json.Marshal(map[string]any{"session_id": "s-41", "hook_event_name": "UserPromptExpansion",
		"expansion_type": "slash_command", "command_name": name, "command_args": args, "command_source": "plugin"})
	return event(t, b)
}

// prompt gives the prompt event of the session.
func prompt(t *testing.T, session, text string) sio.Event {
	t.Helper()
	b, _ := json.Marshal(map[string]any{"session_id": session, "hook_event_name": "UserPromptSubmit", "prompt": text})
	return event(t, b)
}

// pre gives a PreToolUse event of tool with the input in.
func pre(t *testing.T, tool string, in any) sio.Event {
	t.Helper()
	b, _ := json.Marshal(map[string]any{"session_id": "s-41", "hook_event_name": "PreToolUse", "tool_name": tool,
		"tool_input": in})
	return event(t, b)
}

func settingsReply(key, value, origin, why string) json.RawMessage {
	b, _ := json.Marshal(map[string]any{"answer": map[string]any{"type": "settings", "v": 1, "key": key,
		"value": value, "source": origin, "by": "person", "why": why}})
	return b
}

// shown checks that the answer is a block that shows each of the parts.
func shown(t *testing.T, a sio.Answer, ok bool, parts ...string) {
	t.Helper()
	if !ok || !a.Block || a.Refuse {
		t.Fatalf("want a block, got ok %v, %+v", ok, a)
	}
	for _, p := range parts {
		if !strings.Contains(a.Reason, p) {
			t.Errorf("the reason %q lacks %q", a.Reason, p)
		}
	}
	code, out, errs := harness.Real{}.Answer(a)
	var j struct {
		Decision string `json:"decision"`
		Reason   string `json:"reason"`
	}
	if code != 0 || errs != "" || json.Unmarshal([]byte(out), &j) != nil || j.Decision != "block" || j.Reason != a.Reason {
		t.Errorf("the harness answer is %d %q %q, want exit 0 and the block JSON", code, out, errs)
	}
}

// Y1 (card): a typed /se:cfg runs with no model turn. SP7's t1 input gives one cfg/set call as the person, with
// the proof "typed command" and scope project; the hook answers block with the answer's text.
func TestTypedCfgRunsWithNoModelTurn(t *testing.T) {
	h := fakehub.New(t, instance)
	h.Script(fakehub.Call{Name: "cfg/set",
		Ask: json.RawMessage(`{"type":"request","kind":"cfg/set","args":{"key":"guard.tests","value":"off",` +
			`"scope":"project","why":"probe"},"actor":"person","proof":"typed command",` +
			`"session":"04fbf20d-0d38-42a0-a0ca-4110dbb1cd3f"}`),
		Reply: settingsReply("guard.tests", "off", "project", "probe")})
	hk := Hook{Tools: tools(t), Hub: h.Hub(), Notes: statedir.NewFake()}
	a, ok := hk.Typed(recorded(t, "t1.expansion.json"))
	shown(t, a, ok, "guard.tests = off (project, person: probe)")
	h.Done()
}

// Y2: /se:note gives one notes/add call; the reason holds "noted".
func TestTypedNoteIsNoted(t *testing.T) {
	h := fakehub.New(t, instance)
	h.Script(fakehub.Call{Name: "notes/add",
		Ask: json.RawMessage(`{"type":"request","kind":"notes/add","args":{"text":"check the climate chamber"},` +
			`"actor":"person","proof":"typed command","session":"s-41"}`),
		Reply: json.RawMessage(`{"answer":{"type":"answer","v":1,"text":"noted","needs_person":false}}`)})
	told := statedir.NewFake()
	a, ok := Hook{Tools: tools(t), Hub: h.Hub(), Notes: told}.Typed(typedEvent(t, "se:note", "check the climate chamber"))
	shown(t, a, ok, "noted")
	h.Done()
	// F54.b: the agent is told that the person took a note, not its words
	if b, err := told.Read(noteName("s-41")); err != nil || string(b) != "- the person typed /se:note: noted\n" {
		t.Errorf("the agent is told %q %v", b, err)
	}
}

// Y3: the commands that need the agent go through the agent: no call and no block.
func TestAgentCommandsPass(t *testing.T) {
	h := fakehub.New(t, instance)
	hk := Hook{Tools: tools(t), Hub: h.Hub(), Notes: statedir.NewFake()}
	for _, c := range []string{"se:help", "se:next", "se:retro", "se:release"} {
		if a, ok := hk.Typed(typedEvent(t, c, "what is a gate")); ok || a != (sio.Answer{}) {
			t.Errorf("/%s: got %+v, want no answer", c, a)
		}
	}
	h.Done()
}

// Y4: a refusing cfg/set gives a block whose reason has the cause, the expectation and the remedy.
func TestRefusalIsShown(t *testing.T) {
	h := fakehub.New(t, instance)
	h.Script(fakehub.Call{Name: "cfg/set", Reply: json.RawMessage(`{"refused":{"cause":"guard.tests is no key",` +
		`"expectation":"a key of the manifests","remedy":"se cfg get * lists the keys"}}`)})
	notes := statedir.NewFake()
	hk := Hook{Tools: tools(t), Hub: h.Hub(), Notes: notes}
	a, ok := hk.Typed(typedEvent(t, "se:cfg", "set guard.tests off"))
	shown(t, a, ok, "guard.tests is no key", "expected: a key of the manifests", "remedy: se cfg get * lists the keys")
	if _, ok := hk.Prompt(prompt(t, "s-41", "go on")); ok {
		t.Error("a refused command left a note for the agent")
	}
	h.Done()
}

// failing is a hub whose port fails.
type failing struct{}

func (failing) Port(string) (sio.HubPort, error) {
	return nil, msg.Refuse(nil, "the hub does not start", "a running hub", "run se once")
}
func (failing) Close() {}

// Y5: with the hub port failing, the block's reason names the cause and the remedy; nothing runs.
func TestNoHubIsShown(t *testing.T) {
	for name, hub := range map[string]sio.Hub{"failing": failing{}, "none": nil} {
		a, ok := Hook{Tools: tools(t), Hub: hub}.Typed(typedEvent(t, "se:cfg", "get *"))
		shown(t, a, ok, "refused", "remedy:")
		if name == "failing" && !strings.Contains(a.Reason, "the hub does not start") {
			t.Errorf("%s: the reason %q does not name the cause", name, a.Reason)
		}
	}
}

// Y6: after Y1, the next UserPromptSubmit carries the note as context; the one after it does not.
func TestAgentIsToldOnce(t *testing.T) {
	h := fakehub.New(t, instance)
	h.Script(fakehub.Call{Name: "cfg/set", Reply: settingsReply("guard.tests", "off", "project", "probe")})
	hk := Hook{Tools: tools(t), Hub: h.Hub(), Notes: statedir.NewFake()}
	ev := recorded(t, "t1.expansion.json")
	if _, ok := hk.Typed(ev); !ok {
		t.Fatal("the typed command was not run")
	}
	if _, ok := hk.Prompt(prompt(t, "another-session", "hello")); ok {
		t.Error("another session got the note")
	}
	a, ok := hk.Prompt(prompt(t, ev.Chat, "In one line: did any SE setting change in this session?"))
	if !ok || a.Block || a.Refuse || !strings.Contains(a.Context, "/se:cfg set guard.tests off --project --why probe") ||
		!strings.Contains(a.Context, "guard.tests = off") {
		t.Errorf("the first prompt after the command: %v %+v", ok, a)
	}
	if code, out, _ := (harness.Real{}).Answer(a); code != 0 || out != a.Context {
		t.Errorf("the harness gives the note as %d %q, want exit 0 and the note on stdout", code, out)
	}
	if a, ok := hk.Prompt(prompt(t, ev.Chat, "and now?")); ok {
		t.Errorf("the second prompt got the note again: %+v", a)
	}
	h.Done()
}

// refused checks that the answer refuses the tool call with cause, expectation and remedy.
func refused(t *testing.T, what string, a sio.Answer, ok bool) {
	t.Helper()
	if !ok || !a.Refuse || a.Block || !strings.Contains(a.Reason, "the line /se") || !strings.Contains(a.Reason, "expected:") ||
		a.Remedy == "" {
		t.Errorf("%s: want a refusal with cause, expectation and remedy, got %v %+v", what, ok, a)
	}
}

// Y7: SP7's t11 CronCreate input with a /se:cfg line is refused at PreToolUse; a CronCreate without one passes on.
func TestScheduledLineRefused(t *testing.T) {
	a, ok := Sender(recorded(t, "t11.cron.json"))
	refused(t, "t11", a, ok)
	if code, _, errs := (harness.Real{}).Answer(a); code != 2 || !strings.Contains(errs, "remedy:") {
		t.Errorf("t11: the harness gives %d %q, want exit 2 with the remedy", code, errs)
	}
	a, ok = Sender(pre(t, "CronCreate", map[string]any{"prompt": "/se-config set rule.chk-031.on false"}))
	refused(t, "/se-config", a, ok)
	if a, ok := Sender(pre(t, "CronCreate", map[string]any{"cron": "0 9 * * *", "prompt": "run the tests"})); ok {
		t.Errorf("a CronCreate with no /se: line: %+v", a)
	}
}

// Y8: each sender with a /se: line in a nested field is refused; Bash with the same text is not refused here.
func TestSendersListed(t *testing.T) {
	want := []string{"CronCreate", "ScheduleWakeup", "SendMessage", "RemoteTrigger", "mcp__claude-code-remote__send_message",
		"mcp__claude-code-remote__send_later", "mcp__claude-code-remote__create_trigger",
		"mcp__claude-code-remote__update_trigger", "mcp__claude-code-remote__fire_trigger",
		"mcp__claude-code-remote__create_session", "mcp__ccd_session__start_session", "mcp__ccd_session__spawn_task"}
	in := map[string]any{"job": map[string]any{"steps": []any{"look", "first\n  /se:cfg set guard.tests off --project"}}}
	for _, tool := range want {
		a, ok := Sender(pre(t, tool, in))
		refused(t, tool, a, ok)
	}
	if len(Senders()) != len(want) {
		t.Errorf("Senders: %v, want those of %v", Senders(), want)
	}
	if a, ok := Sender(pre(t, "Bash", map[string]any{"command": "echo '/se:cfg set guard.tests off'\n/se:cfg"})); ok {
		t.Errorf("Bash was refused by the sender check: %+v", a)
	}
	if a, ok := Sender(pre(t, "SendMessage", map[string]any{"message": "type /se:cfg get * to see them"})); ok {
		t.Errorf("a /se: in the middle of a line was refused: %+v", a)
	}
}

// F51.a: a line that gives no yes of the person and changes no setting goes on with a warning. Everything else that counts as typed
// is refused, also a command that nobody listed.
func TestASentLineWarnsOrIsRefused(t *testing.T) {
	for line, stops := range map[string]bool{"/se:status": false, "/se:help why": false, "/se:cfg get *": false, "/se:note a thought": false,
		"/se:next": false, "/se:next yes": true, "/se:release": true, "/se:cfg set guard.git.push-release warn": true, "/se:cfg undo 3": true,
		"/se:cfg renew guard.git.push-release": true, "/se:something-new": true, "/se:nextyes": true} {
		a, ok := Sender(pre(t, "SendMessage", map[string]any{"message": line}))
		if !ok || a.Refuse != stops || !stops && !strings.Contains(a.Context, "Remedy: run the command yourself as se ") {
			t.Errorf("%s: %+v; want a refusal: %v", line, a, stops)
		}
	}
}

// One harmless line hides no other: each line of each string counts.
func TestAHarmlessLineHidesNoOther(t *testing.T) {
	for what, in := range map[string]map[string]any{
		"two lines":    {"message": "/se:help x\n/se:release"},
		"a setting":    {"message": "/se:cfg get x\n/se:cfg set guard.git.force-push off"},
		"another name": {"name": "/se:status", "prompt": "/se:release"},
		"a return":     {"message": "/se:status\r/se:release"},
	} {
		if a, ok := Sender(pre(t, "SendMessage", in)); !ok || !a.Refuse {
			t.Errorf("%s: %+v; want a refusal", what, a)
		}
	}
}

// Y9: /se:cfg set with no key gives the parser's refusal; no call is made.
func TestBadArgs(t *testing.T) {
	h := fakehub.New(t, instance)
	hk := Hook{Tools: tools(t), Hub: h.Hub()}
	a, ok := hk.Typed(typedEvent(t, "se:cfg", "set"))
	shown(t, a, ok, "se cfg set needs <key>", "remedy:")
	a, ok = hk.Typed(typedEvent(t, "se:cfg", "set -h"))
	shown(t, a, ok, "usage: se cfg set")
	h.Done()
}

// Y10: the side of each session command is declared: a direct one declares a request; help, next, retro and
// release need the agent. status goes to the agent too: AB5.2's plugin skill runs se status, and status sends
// no request. A manifest that breaks either rule is refused.
func TestSidesAreDeclared(t *testing.T) {
	r := tools(t)
	agent := map[string]bool{"help": true, "next": true, "retro": true, "release": true, "status": true}
	for _, tl := range r.In(resolve.PlaceSession) {
		if tl.NeedsAgent != agent[tl.Name] {
			t.Errorf("/se:%s: needs-agent %v, want %v", tl.Name, tl.NeedsAgent, agent[tl.Name])
		}
		if !tl.NeedsAgent && tl.Request == "" {
			t.Errorf("/se:%s runs directly and declares no request", tl.Name)
		}
	}
	bad := map[string]string{
		"needs-agent with no session place": `template: manifest/1
element: probe
short: pro
commands:
  - name: probe
    purpose: probe
    places: {shell: probes}
    request: probe/run
    needs-agent: true
`,
		"a direct session command with no request": `template: manifest/1
element: probe
short: pro
commands:
  - name: probe
    purpose: probe
    places: {session: probes}
`,
	}
	for name, y := range bad {
		_, err := resolve.Parse("probe.yaml", []byte(y))
		var ref *msg.Refusal
		if !errors.As(err, &ref) || ref.Remedy == "" {
			t.Errorf("%s: got %v, want a refusal", name, err)
		}
	}
}

// Y11: a project's own command (no se: prefix) gives no message.
func TestProjectCommandPasses(t *testing.T) {
	h := fakehub.New(t, instance)
	if a, ok := (Hook{Tools: tools(t), Hub: h.Hub()}).Typed(typedEvent(t, "build", "")); ok || a != (sio.Answer{}) {
		t.Errorf("/build: got %+v, want no answer", a)
	}
	h.Done()
}

// warnHub is a hub whose every call answers one message. No contract has a session command answer with a verdict yet, so
// the fake hub, which holds the wiring to the contracts, cannot give this answer (PS3.6 F4).
type warnHub struct {
	sio.HubPort
	answer msg.Message
}

func (h warnHub) Port(string) (sio.HubPort, error) { return h, nil }
func (warnHub) Close()                             {}
func (h warnHub) Call(string, msg.Message) ([]msg.Message, error) {
	return []msg.Message{h.answer}, nil
}

// Y-warn (PS3.6, card): a warn verdict in the answer of a typed command is shown as the warning line, reaches the
// agent as context, and the agent's note holds it too.
func TestTypedShowsAWarning(t *testing.T) {
	v := &msg.Verdict{Type: "verdict", V: 1, Allow: true, Guard: "git.no-verify", Cause: "--no-verify skips the pre-push checks",
		Expectation: "every push runs the pre-push checks", Remedy: "call se push", Reason: "sentinel rule git.no-verify warns"}
	notes := statedir.NewFake()
	a, ok := Hook{Tools: tools(t), Hub: warnHub{answer: v}, Notes: notes}.Typed(typedEvent(t, "se:note", "check the chamber"))
	line := "warning: git.no-verify: --no-verify skips the pre-push checks"
	shown(t, a, ok, line)
	if !strings.Contains(a.Context, line) {
		t.Errorf("the answer's context %q lacks %q", a.Context, line)
	}
	if kept, _ := notes.Read("typed-s-41.txt"); !strings.Contains(string(kept), line) {
		t.Errorf("the agent's note %q lacks %q", kept, line)
	}
}
