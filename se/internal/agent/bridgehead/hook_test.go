package bridgehead

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"se/internal/agent/start"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/cost"
	"se/internal/testkit/hubkit"
)

// events gives the recorded session of testdata/session.jsonl, one event per line.
func events(t *testing.T) [][]byte {
	t.Helper()
	b, err := os.ReadFile("testdata/session.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	return bytes.Split(bytes.TrimSpace(b), []byte("\n"))
}

// kind gives the hook event name of a payload.
func kind(b []byte) string {
	var m struct {
		Hook string `json:"hook_event_name"`
	}
	_ = json.Unmarshal(b, &m)
	return m.Hook
}

// reply gives the scripted reply of sentinel/check with the verdict v.
func reply(v *msg.Verdict) json.RawMessage {
	v.Type, v.V = "verdict", 1
	b, _ := json.Marshal(map[string]any{"answer": v})
	return b
}

// allow is a verdict that lets the call through.
func allow() *msg.Verdict { return &msg.Verdict{Allow: true, Reason: "no rule objects"} }

// pre gives a PreToolUse event of tool with the tool input in.
func pre(tool string, in map[string]any) []byte {
	b, _ := json.Marshal(map[string]any{"session_id": "s-1", "cwd": "/work/proj", "hook_event_name": "PreToolUse",
		"tool_name": tool, "tool_input": in})
	return b
}

// static gives a hub on a static router of its own (HUB1.3) with the wait w; no responder lives on it.
func static(t *testing.T, w time.Duration) (sio.Hub, *hub.Bus) {
	t.Helper()
	b, err := hub.OpenStatic(hub.NewStatic(clock.Real{}), clock.NewFake(time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)), "proj-0000abcd",
		hubkit.Contracts(t), hub.Options{Wait: w})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	return busHub{b}, b
}

// busHub is a sio.Hub over one bus.
type busHub struct{ b *hub.Bus }

func (h busHub) Port(i string) (sio.HubPort, error) { return h.b.Port(i) }
func (h busHub) Close()                             {}

// T1 (card): a recorded session passes through: each event passes, the tool calls reach sentinel/check in order,
// and session/events reads each session event.
func TestARecordedSessionPassesThrough(t *testing.T) {
	h := hubkit.New(t, Instance)
	h.Script(
		hubkit.Call{Name: "sentinel/check", Ask: json.RawMessage(`{"type":"action","v":1,"actor":"agent","via":"hook","tool":"bash","args":["git status"],"paths":[],"cwd":"/work/proj","session":"s-41"}`), Reply: reply(allow())},
		hubkit.Call{Name: "sentinel/check", Ask: json.RawMessage(`{"type":"action","v":1,"actor":"agent","via":"hook","tool":"bash","args":["git status"],"paths":[],"cwd":"/work/proj","act":"after the call","session":"s-41"}`), Reply: reply(allow())}, // its end
		hubkit.Call{Name: "sentinel/check", Ask: json.RawMessage(`{"type":"action","v":1,"actor":"agent","via":"hook","tool":"ToolSearch","args":[],"paths":[],"cwd":"/work/proj","session":"s-41"}`), Reply: reply(allow())},
		hubkit.Call{Name: "sentinel/check", Ask: json.RawMessage(`{"type":"action","v":1,"actor":"agent","via":"hook","tool":"mcp__se__se_ping","args":[],"paths":[],"cwd":"/work/proj","session":"s-41"}`), Reply: reply(allow())},
	)
	var seen []string
	for _, ev := range events(t) {
		code, out, errs := Run(ev, withBar(nil), h.Hub(), barWorld())
		want := ""
		if strings.Contains(string(ev), `"compact"`) { // the restated state after a compaction (AB4.3)
			want = "[SE] state after compaction: not known; remedy: run se once in the project to start SE's elements"
		}
		if code != 0 || out != want || errs != "" {
			t.Errorf("%s: exit %d, stdout %q, stderr %q; want exit 0 and %q", kind(ev), code, out, errs, want)
		}
		if k := kind(ev); k == "SessionStart" || k == "PreCompact" || k == "SessionEnd" {
			v := h.Read("session/events")
			if !v.Provided || len(v.Messages) != 1 {
				t.Fatalf("%s: session/events %+v; want one message", k, v)
			}
			seen = append(seen, v.Messages[0].(*msg.Session).Event)
		}
	}
	if got := strings.Join(seen, " "); got != "start compaction resume end" {
		t.Errorf("session/events read %q; want start compaction resume end", got)
	}
	h.Done()
}

// T2: a refusing verdict is the answer: exit 2 with cause and remedy.
func TestARefusalIsTheAnswer(t *testing.T) {
	h := hubkit.New(t, Instance)
	v := kit.Load(t, "verdict/a-force-push-refused.yaml")[0].(*msg.Verdict)
	h.Script(hubkit.Call{Name: "sentinel/check", Reply: reply(v)})
	code, out, errs := Run(pre("Bash", map[string]any{"command": "git push --force origin main"}), withBar(nil), h.Hub(), barWorld())
	if code != 2 || out != "" || !strings.Contains(errs, v.Cause) || !strings.Contains(errs, v.Remedy) {
		t.Errorf("a refusal: exit %d, stdout %q, stderr %q; want exit 2 with cause and remedy", code, out, errs)
	}
	h.Done()
}

// What the look after a call found reaches the agent, at block and at warning, and also when the call took se.yaml away.
func TestTheLookAfterACallReachesTheAgent(t *testing.T) {
	for _, allow := range []bool{false, true} {
		h := hubkit.New(t, Instance)
		h.Script(hubkit.Call{Name: "sentinel/check", Reply: reply(&msg.Verdict{Allow: allow, Rule: "settings.files", Cause: "se.yaml changed", Expectation: "e", Remedy: "tell the person", Reason: "r"})})
		ev := bytes.Replace(pre("Bash", map[string]any{"command": "tool se.yaml"}), []byte("PreToolUse"), []byte("PostToolUse"), 1)
		if _, out, _ := Run(ev, map[string]string{}, h.Hub(), files.NewFake(files.Rules{})); !strings.Contains(out, "se.yaml changed") || !strings.Contains(out, "tell the person") {
			t.Errorf("allow %v: %q", allow, out)
		}
		h.Done()
	}
}

// serves: F51.e
//
// The line of a verdict for the person comes as a message that the harness shows, beside the context of the agent, also after a call that failed.
func TestTheLookAfterACallReachesThePerson(t *testing.T) {
	for _, event := range []string{"PostToolUse", "PostToolUseFailure"} {
		h := hubkit.New(t, Instance)
		h.Script(hubkit.Call{Name: "sentinel/check", Reply: reply(&msg.Verdict{Rule: "settings.files", Cause: "c", Expectation: "e", Remedy: "tell the person", Reason: "r",
			Person: "SE put se.yaml back; the other text is in .se/settings/kept/se.yaml.1"})})
		b := Bridge{At: func(string) (Place, bool) { return Place{Hub: h.Hub(), Files: barWorld()}, true }}
		m := answerOf(t, event, b.Route("claude", bytes.Replace(pre("Bash", map[string]any{"command": "tool se.yaml"}), []byte("PreToolUse"), []byte(event), 1), noHeader))
		spec, _ := m["hookSpecificOutput"].(map[string]any)
		agent, _ := spec["additionalContext"].(string)
		if m["systemMessage"] != "SE put se.yaml back; the other text is in .se/settings/kept/se.yaml.1" || spec["hookEventName"] != event || !strings.Contains(agent, "tell the person") {
			t.Errorf("%s: %v", event, m)
		}
		h.Done()
	}
}

// T2b (PS3.1): a verdict that lets the call through with a warning passes, and its reason reaches the agent as the
// context of the tool event.
func TestAWarningReachesTheAgent(t *testing.T) {
	h := hubkit.New(t, Instance)
	v := &msg.Verdict{Allow: true, Rule: "git.no-verify", Cause: "--no-verify skips the pre-push checks",
		Expectation: "every push runs the pre-push checks", Remedy: "call se push",
		Reason: "sentinel rule git.no-verify warns and lets the action through: --no-verify skips the pre-push checks"}
	h.Script(hubkit.Call{Name: "sentinel/check", Reply: reply(v)})
	code, out, errs := Run(pre("Bash", map[string]any{"command": "git push --no-verify"}), withBar(nil), h.Hub(), barWorld())
	var a struct {
		Spec struct {
			Context string `json:"additionalContext"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal([]byte(out), &a); code != 0 || errs != "" || err != nil || a.Spec.Context != v.Reason {
		t.Errorf("a warning: exit %d, stdout %q, stderr %q; want exit 0 and the reason as context", code, out, errs)
	}
	h.Done()
}

// failing is a hub that cannot open a port.
type failing struct{}

func (failing) Port(string) (sio.HubPort, error) {
	return nil, errors.New("no hub answers at 127.0.0.1:4222")
}
func (failing) Close() {}

// T6: the session message of each session event and the role from the environment.
func TestTheSessionMessage(t *testing.T) {
	for _, c := range []struct {
		raw   string
		env   map[string]string
		event string
		role  string
		pkg   string
	}{
		{`{"session_id":"s-1","hook_event_name":"SessionStart","source":"startup"}`, nil, "start", "main", ""},
		{`{"session_id":"s-1","hook_event_name":"SessionStart","source":"clear"}`, nil, "start", "main", ""},
		{`{"session_id":"s-1","hook_event_name":"SessionStart","source":"resume"}`, nil, "resume", "main", ""},
		{`{"session_id":"s-1","hook_event_name":"SessionStart","source":"compact"}`, nil, "resume", "main", ""},
		{`{"session_id":"s-1","hook_event_name":"PreCompact","trigger":"auto"}`, nil, "compaction", "main", ""},
		{`{"session_id":"s-1","hook_event_name":"SessionEnd","reason":"clear"}`, map[string]string{"SE_ROLE": "worker", "SE_PACKAGE": "WP-12"}, "end", "worker", "WP-12"},
	} {
		ev, err := harness.Real{}.Event([]byte(c.raw))
		if err != nil {
			t.Fatalf("%s: %v", c.raw, err)
		}
		s, ok := session(ev, c.env)
		if !ok || s == nil {
			t.Errorf("%s: no session message", c.raw)
			continue
		}
		if s.Event != c.event || s.Role != c.role || s.Package != c.pkg || s.Session != "s-1" || s.Harness != "claude" {
			t.Errorf("%s: %+v; want event %s, role %s, package %q", c.raw, s, c.event, c.role, c.pkg)
		}
		if err := kit.Check(t, s); err != nil {
			t.Errorf("%s: the message breaks its type: %v", c.raw, err)
		}
	}
	for _, raw := range []string{`{"session_id":"s-1","hook_event_name":"UserPromptSubmit","prompt":"x"}`,
		`{"session_id":"s-1","hook_event_name":"Stop"}`} {
		ev, _ := harness.Real{}.Event([]byte(raw))
		if s, ok := session(ev, nil); ok {
			t.Errorf("%s: %+v; want no session message", raw, s)
		}
	}
}

// T8 (card): a PreToolUse round trip through the client and the bus costs at most half of 50 ms in the normal
// tier, counted in instructions (internal/testkit/cost). The wall time is in overhaul_test.go; the real program
// with a real hub is R1 (SE_REAL=1).
func TestUnderTheBudget(t *testing.T) {
	const budget, n = 50 * time.Millisecond, 200
	h := allowingBus(t)
	ev := pre("Bash", map[string]any{"command": "git status"})
	for range n {
		if code, out, errs := Run(ev, withBar(nil), h, barWorld()); code != 0 || out != "" || errs != "" {
			t.Fatalf("exit %d, stdout %q, stderr %q; want a silent pass", code, out, errs)
		}
	}
	cost.AtMost(t, "200 calls", n*budget/2, func() {
		for range n {
			Run(ev, withBar(nil), h, barWorld())
		}
	})
}

// allowingBus gives a hub whose sentinel/check allows every action.
func allowingBus(t *testing.T) sio.Hub {
	t.Helper()
	h, b := static(t, Wait)
	p, err := b.Port("sentinel")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Answer("sentinel/check", func(msg.Message) ([]msg.Message, error) { return []msg.Message{allow()}, nil }); err != nil {
		t.Fatal(err)
	}
	return h
}

// T6 (PS3.7, the person): with the sentinel down the call passes, so that a broken SE can be repaired. It never passes
// in silence: the agent and the person read that nobody checked it. No responder of sentinel/check, a refusal of the ask,
// and a workspace that does not open are alike.
func TestSentinelDownPassesAndSaysSo(t *testing.T) {
	h, _ := static(t, Wait)
	f := hubkit.New(t, Instance)
	no := hubkit.Call{Name: "sentinel/check", Reply: json.RawMessage(`{"refused":{"cause":"the settings cannot be read","expectation":"a settings value","remedy":"se doctor"}}`)}
	f.Script(no, no) // the second one: a call that does nothing gets no verdict either, so SE is the cause
	for _, c := range []struct {
		what, cause string
		hub         sio.Hub
	}{{"no responder", "no responder answers sentinel/check", h}, {"a refusal", "the settings cannot be read", f.Hub()},
		{"no workspace", "does not open", nil}} {
		code, out, errs := Run(pre("Bash", map[string]any{"command": "git push -f"}), withBar(nil), c.hub, barWorld())
		if code != 0 || errs != "" || strings.Contains(out, "permissionDecision") {
			t.Errorf("%s: exit %d, stdout %q, stderr %q; want a pass", c.what, code, out, errs)
		}
		saysUnchecked(t, c.what, []byte(out), c.cause)
	}
	f.Done()
}

// A call that the sentinel cannot judge while it judges others is refused, whatever breaks: else an agent could write one that passes. So
// is a call that nobody can read.
func TestACallThatBreaksTheSentinelIsRefused(t *testing.T) {
	f := hubkit.New(t, Instance)
	f.Script(hubkit.Call{Name: "sentinel/check", Reply: json.RawMessage(`{"refused":{"cause":"panic: planted","expectation":"a verdict","remedy":"none"}}`)},
		hubkit.Call{Name: "sentinel/check", Reply: reply(allow())})
	missed := 0
	code, _, errs := RunAt(pre("Bash", map[string]any{"command": "git push -f"}), withBar(nil), Place{Hub: f.Hub(), Files: barWorld(), Missed: func() { missed++ }})
	if code != 2 || !strings.Contains(errs, "panic: planted") || missed != 0 {
		t.Errorf("a call that breaks the sentinel: exit %d, %s, %d counted; want a refusal", code, errs, missed)
	}
	f.Done()
	broken := Bridge{At: func(cwd string) (Place, bool) { return Place{Files: barWorld()}, true }}
	for what, body := range map[string][]byte{"no JSON": []byte(`{"hook_event_name":`), "too deep": []byte(`{"hook_event_name":"PreToolUse","tool_input":` + strings.Repeat("[", 20000) + strings.Repeat("]", 20000) + `}`)} {
		if got := string(broken.Route("claude", body, http.Header{}.Get)); !strings.Contains(got, `"permissionDecision":"deny"`) {
			t.Errorf("%s: %s; want a refusal", what, got)
		}
	}
}

// A text that is so long that the sentinel does not end in time does not pass: else an agent could write one that no rule sees. A short one
// is not the cause: it passes and says so.
func TestATextTooLongToJudgeIsRefused(t *testing.T) {
	for line, refused := range map[string]bool{strings.Repeat("git -C a push;", 100) + "git push -f": true, "git push -f": false} {
		f := hubkit.New(t, Instance)
		late := hubkit.Call{Name: "sentinel/check", Reply: json.RawMessage(`{"refused":{"id":"hub-006","cause":"the responder of sentinel/check did not answer","expectation":"a verdict","remedy":"none"}}`)}
		if f.Script(late); !refused {
			f.Script(late) // a call that does nothing waits behind this one
		}
		code, out, errs := Run(pre("Bash", map[string]any{"command": line}), withBar(nil), f.Hub(), barWorld())
		if refused && (code != 2 || !strings.Contains(errs, "a shorter line, a script in a file")) || !refused && !strings.Contains(out, "[SE] not checked") {
			t.Errorf("%.20s: exit %d, %s %s; want it refused: %v", line, code, out, errs, refused)
		}
		f.Done()
	}
}

// saysUnchecked fails t unless the hook answer b tells the agent and the person that the call was not checked, and why.
func saysUnchecked(t *testing.T, what string, b []byte, cause string) {
	t.Helper()
	var a struct {
		Person string `json:"systemMessage"`
		Spec   struct {
			Agent string `json:"additionalContext"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal(b, &a); err != nil {
		t.Errorf("%s: %q is no hook JSON: %v", what, b, err)
		return
	}
	if !strings.Contains(a.Spec.Agent, "not checked") || !strings.Contains(a.Spec.Agent, cause) ||
		!strings.Contains(a.Person, "did not check") || !strings.Contains(a.Person, cause) {
		t.Errorf("%s: the agent reads %q, the person %q; want both to say it was not checked, and %q", what, a.Spec.Agent, a.Person, cause)
	}
}

// A hook gets its answer before the harness stops waiting, whatever in the daemon is stuck or breaks: a tool call
// passes, says that it was not checked and counts as one with no verdict; any other event passes.
func TestAHookAlwaysGetsAnAnswer(t *testing.T) {
	never := make(chan struct{})
	defer close(never)
	c := clock.NewFake(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	told := make(chan int, 9)
	missed := &Missed{Tell: func(n int) { told <- n }}
	stuck := Bridge{Clock: due{c}, Missed: missed, At: func(string) (Place, bool) { <-never; return Place{}, false }}
	broken := Bridge{Missed: missed, At: func(string) (Place, bool) { panic("planted") }}
	tool := pre("Bash", map[string]any{"command": "git push -f"})
	saysUnchecked(t, "stuck", stuck.Route("claude", tool, noHeader), "no answer within 1.8s")
	saysUnchecked(t, "broken", broken.Route("claude", tool, noHeader), "planted")
	end := []byte(`{"session_id":"s-1","hook_event_name":"SessionEnd","reason":"exit"}`)
	if got := string(broken.Route("claude", end, noHeader)); got != "{}" {
		t.Errorf("the end of a session: %s; want {}", got)
	}
	if n := <-told + <-told; n != 3 || len(told) > 0 {
		t.Errorf("the counts give %d, and %d more; want 1 and 2, for the two tool calls", n, len(told))
	}
	deaf := Bridge{Missed: &Missed{Tell: func(int) { <-never }}, At: func(string) (Place, bool) { panic("planted") }}
	for range 2 { // nobody takes the count
		saysUnchecked(t, "deaf", deaf.Route("claude", tool, noHeader), "planted")
	}
	// Silence would look like an edit with no finding, and like a session that SE knows.
	for event, want := range map[string]string{"PostToolUse": "not checked yet", "SessionStart": "se status", "PreCompact": "",
		"UserPromptExpansion": "/se:new", "UserPromptSubmit": "se status"} {
		m := answerOf(t, event, stuck.Route("claude", []byte(`{"session_id":"s-1","tool_name":"Edit","command_name":"se:new","hook_event_name":"`+event+`"}`), noHeader))
		person, _ := m["systemMessage"].(string)
		spec, _ := m["hookSpecificOutput"].(map[string]any)
		agent, _ := spec["additionalContext"].(string)
		if !strings.Contains(person, "did not finish") || !strings.Contains(person, "no answer within") || !strings.Contains(agent, want) || (agent == "") != (want == "") {
			t.Errorf("%s: %v; want both to know that SE did not finish", event, m)
		}
	}
	other := []byte(`{"session_id":"s-1","hook_event_name":"UserPromptExpansion","command_name":"build"}`)
	if got := string(stuck.Route("claude", other, noHeader)); got != "{}" {
		t.Errorf("a typed command that is not SE's: %s; want {}", got)
	}
	for _, name := range []string{"Bash", "PowerShell", "mcp__plugin_se_se__se_new"} { // no check follows their end
		shell := []byte(`{"session_id":"s-1","hook_event_name":"PostToolUse","tool_name":"` + name + `"}`)
		if got := string(stuck.Route("claude", shell, noHeader)); got != "{}" {
			t.Errorf("the end of %s: %s; want {}", name, got)
		}
	}
}

// A project whose workspace opens slowly, as on a machine where each start of a program takes long: a session start and a
// typed command of SE ask again, for they have the time. A prompt does not wait, and says what can be missing.
func TestASlowProjectIsAskedAgain(t *testing.T) {
	h := hubkit.New(t, Instance)
	h.GivenMessages("work/state", &msg.State{Type: "state", V: 1, Kind: "status",
		Values: map[string]any{"Q": 0, "N": 0, "S": 0, "I": 0, "W": 0, "E": 0, "C": 0, "step": "red"}})
	for _, c := range []struct {
		event       string
		slow, asked int
		want, not   string
	}{
		{`"hook_event_name":"SessionStart","source":"resume"`, 3, 4, "step: red", "did not finish"},
		{`"hook_event_name":"SessionStart","source":"resume"`, 99, 1 + openTries, "did not finish", "step: red"},
		{`"hook_event_name":"UserPromptExpansion","command_name":"se:note","command_args":"x"`, 99, 1 + openTries, "no hub", "{}"},
		{`"hook_event_name":"UserPromptExpansion","command_name":"build"`, 99, 1, "{}", "no hub"},
		{`"hook_event_name":"UserPromptSubmit","prompt":"x"`, 99, 1, "did not finish", "{}"},
	} {
		asked := 0
		b := Bridge{Env: idEnv("cli"), At: func(string) (Place, bool) {
			asked++
			p := Place{Files: barWorld()}
			if asked > c.slow {
				p.Hub = h.Hub()
			}
			return p, true
		}}
		got := string(b.Route("claude", []byte(`{"session_id":"s-1",`+c.event+`}`), noHeader))
		if asked != c.asked || !strings.Contains(got, c.want) || strings.Contains(got, c.not) {
			t.Errorf("%s, open at ask %d: %d asks, %s; want %d asks and %q, not %q", c.event, c.slow+1, asked, got, c.asked, c.want, c.not)
		}
	}
}

func noHeader(string) string { return "" }

// due is a clock whose waits are over at once.
type due struct{ *clock.Fake }

func (d due) After(time.Duration) <-chan time.Time {
	c := make(chan time.Time, 1)
	c <- d.Now()
	return c
}

// The state that a resumed session gets back says how old Q is, by the clock of the place.
func TestAResumeSaysHowOldQIs(t *testing.T) {
	h := hubkit.New(t, Instance)
	h.GivenMessages("work/state", &msg.State{Type: "state", V: 1, Kind: "status", Values: map[string]any{"Q": 5, "queued": "2026-12-10T09:00:00Z"}})
	_, out, _ := RunAt([]byte(`{"session_id":"s-41","hook_event_name":"SessionStart","source":"resume"}`), withBar(nil),
		Place{Hub: h.Hub(), Files: barWorld(), Clock: clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))})
	if !strings.Contains(out, "waiting for you: 5 items (Q is 4 days old)") {
		t.Errorf("%q", out)
	}
}

// A call in the moment in which the sentinel starts, such as right after se new, waits for it and is checked: a push by hand did
// not go out unread.
func TestACallWaitsForASentinelThatStarts(t *testing.T) {
	h, b := static(t, Wait)
	p, err := b.Port("sentinel")
	if err != nil {
		t.Fatal(err)
	}
	v := kit.Load(t, "verdict/a-force-push-refused.yaml")[0].(*msg.Verdict)
	started := make(chan error, 1)
	go func() {
		<-clock.Real{}.After(200 * time.Millisecond)
		_, err := p.Answer("sentinel/check", func(msg.Message) ([]msg.Message, error) { return []msg.Message{v}, nil })
		started <- err
	}()
	code, out, errs := Run(pre("Bash", map[string]any{"command": "git push --force origin main"}), withBar(nil), h, barWorld())
	if err := <-started; err != nil {
		t.Fatal(err)
	}
	if code != 2 || !strings.Contains(errs, v.Cause) {
		t.Errorf("exit %d, stdout %q, stderr %q; want the refusal of the sentinel", code, out, errs)
	}
}

// Run answers one hook event on h, with fs to read the files of the identity at a session start (AB1.3).
func Run(stdin []byte, env map[string]string, h sio.Hub, fs start.Reader) (int, string, string) {
	return RunAt(stdin, env, Place{Hub: h, Files: fs})
}
