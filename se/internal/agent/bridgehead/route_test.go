package bridgehead

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/localdoor"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/cost"
	"se/internal/testkit/hubkit"
)

// barHeaders gives the headers of a hook from the terminal with SE's status line: the bar path of AB1.3.
func barHeaders() http.Header {
	h := http.Header{}
	h.Set(localdoor.EntrypointHeader, "cli")
	h.Set(localdoor.RoleHeader, "$SE_ROLE") // an unset variable that the harness did not expand
	return h
}

// answerOf decodes a route's answer, failing t unless it is a JSON object.
func answerOf(t *testing.T, what string, b []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("%s: answer %q is no JSON object: %v", what, b, err)
	}
	return m
}

// H-2 (card): AB1.2's recorded session through the route gives the same sentinel/check asks, verdicts and
// session/events as T1: each answer passes, and the compaction's start carries the restated state.
func TestRecordedSessionSameVerdicts(t *testing.T) {
	h := hubkit.New(t, Instance)
	h.Script(
		hubkit.Call{Name: "sentinel/check", Ask: json.RawMessage(`{"type":"action","v":1,"actor":"agent","via":"hook","tool":"bash","args":["git status"],"paths":[],"cwd":"/work/proj","session":"s-41"}`), Reply: reply(allow())},
		hubkit.Call{Name: "sentinel/check", Ask: json.RawMessage(`{"type":"action","v":1,"actor":"agent","via":"hook","tool":"bash","args":["git status"],"paths":[],"cwd":"/work/proj","act":"after the call","session":"s-41"}`), Reply: reply(allow())}, // its end
		hubkit.Call{Name: "sentinel/check", Ask: json.RawMessage(`{"type":"action","v":1,"actor":"agent","via":"hook","tool":"ToolSearch","args":[],"paths":[],"cwd":"/work/proj","session":"s-41"}`), Reply: reply(allow())},
		hubkit.Call{Name: "sentinel/check", Ask: json.RawMessage(`{"type":"action","v":1,"actor":"agent","via":"hook","tool":"mcp__se__se_ping","args":[],"paths":[],"cwd":"/work/proj","session":"s-41"}`), Reply: reply(allow())},
	)
	b := Bridge{Env: idEnv(""), At: func(cwd string) (Place, bool) {
		return Place{Hub: h.Hub(), Files: barWorld()}, cwd == "/work/proj"
	}}
	var seen []string
	for _, ev := range events(t) {
		got := b.Route("claude", ev, barHeaders().Get)
		want := `{}`
		if strings.Contains(string(ev), `"compact"`) {
			want = `{"hookSpecificOutput":{"additionalContext":"[SE] state after compaction: not known; remedy: run se once in the project to start SE's elements","hookEventName":"SessionStart"}}`
		}
		if string(got) != want {
			t.Errorf("%s: %s; want %s", kind(ev), got, want)
		}
		if k := kind(ev); k == "SessionStart" || k == "PreCompact" || k == "SessionEnd" {
			v := h.Read("session/events")
			if !v.Provided || len(v.Messages) != 1 {
				t.Fatalf("%s: session/events %+v; want one message", k, v)
			}
			s := v.Messages[0].(*msg.Session)
			if s.Role != "main" {
				t.Errorf("%s: role %q; want main for an unexpanded $SE_ROLE", k, s.Role)
			}
			seen = append(seen, s.Event)
		}
	}
	if got := strings.Join(seen, " "); got != "start compaction resume end" {
		t.Errorf("session/events read %q; want start compaction resume end", got)
	}
	h.Done()
}

// H-3: an event that no filter catches gives {} and no hub call; so does a harness SE does not read.
func TestDefaultIsPass(t *testing.T) {
	b := Bridge{Env: idEnv(""), At: func(string) (Place, bool) {
		t.Fatal("the route looked up a workspace for an event that no filter catches")
		return Place{}, false
	}}
	for _, c := range []struct{ harness, body string }{
		{"claude", `{"session_id":"s-1","cwd":"/work/proj","hook_event_name":"Stop"}`},
		{"claude", `{"session_id":"s-1","cwd":"/work/proj","hook_event_name":"Notification"}`},
		{"copilot", `{"toolName":"bash","toolArgs":"{}"}`},
	} {
		if got := b.Route(c.harness, []byte(c.body), http.Header{}.Get); string(got) != `{}` {
			t.Errorf("%s %s: %s; want {}", c.harness, c.body, got)
		}
	}
	for _, ev := range []string{"Stop", "Notification", "PermissionRequest"} {
		if Caught(ev) {
			t.Errorf("the filter table catches %s", ev)
		}
	}
	for _, ev := range []string{"PreToolUse", "PostToolUse", "SessionStart", "PreCompact", "SessionEnd", "UserPromptSubmit", "UserPromptExpansion"} {
		if !Caught(ev) {
			t.Errorf("the filter table does not catch %s", ev)
		}
	}
}

// H-4 (route part): a cwd in no workspace of the hub passes; so does a workspace whose hub does not answer, and its
// answer says that nobody checked the call.
func TestUnknownCwdPasses(t *testing.T) {
	b := Bridge{Env: idEnv(""), At: func(string) (Place, bool) { return Place{}, false }}
	if got := b.Route("claude", pre("Bash", map[string]any{"command": "git status"}), barHeaders().Get); string(got) != `{}` {
		t.Errorf("unknown cwd: %s; want {}", got)
	}
	b.At = func(string) (Place, bool) { return Place{Hub: failing{}, Files: barWorld()}, true }
	got := b.Route("claude", pre("Bash", map[string]any{"command": "git status"}), barHeaders().Get)
	saysUnchecked(t, "no hub", got, "no hub answers")
}

// A refusing verdict is a deny with its reason; a worker's role comes from its header.
func TestRefusalIsADeny(t *testing.T) {
	h := hubkit.New(t, Instance)
	v := kit.Load(t, "verdict/a-force-push-refused.yaml")[0].(*msg.Verdict)
	h.Script(hubkit.Call{Name: "sentinel/check", Reply: reply(v)})
	b := Bridge{Env: idEnv(""), At: func(string) (Place, bool) { return Place{Hub: h.Hub(), Files: barWorld()}, true }}
	a := answerOf(t, "a refusal", b.Route("claude", pre("Bash", map[string]any{"command": "git push --force origin main"}), barHeaders().Get))
	spec, _ := a["hookSpecificOutput"].(map[string]any)
	reason, _ := spec["permissionDecisionReason"].(string)
	if spec["hookEventName"] != "PreToolUse" || spec["permissionDecision"] != "deny" || !strings.Contains(reason, v.Cause) ||
		!strings.Contains(reason, v.Remedy) {
		t.Errorf("a refusal: %v; want a deny with cause and remedy", a)
	}
	h.Done()

	w := hubkit.New(t, Instance)
	hd := barHeaders()
	hd.Set(localdoor.RoleHeader, "worker")
	hd.Set(localdoor.PackageHeader, "AB1.5")
	b.At = func(string) (Place, bool) { return Place{Hub: w.Hub(), Files: barWorld()}, true }
	b.Route("claude", []byte(`{"session_id":"s-2","cwd":"/work/proj","hook_event_name":"SessionEnd","reason":"exit"}`), hd.Get)
	if v := w.Read("session/events"); !v.Provided || v.Messages[0].(*msg.Session).Role != "worker" || v.Messages[0].(*msg.Session).Package != "AB1.5" {
		t.Errorf("a worker's end: %+v; want role worker and package AB1.5", v)
	}
}

// The answer of AB1.2 in its HTTP form: a block, a refusal, a context, a notice, and a new input of the call only before it.
func TestHTTPForm(t *testing.T) {
	for _, c := range []struct {
		event string
		a     sio.Answer
		want  string
	}{
		{"PreToolUse", sio.Answer{}, `{}`},
		{"UserPromptExpansion", sio.Answer{Block: true, Reason: "done", Context: "not read"}, `{"decision":"block","reason":"done"}`},
		{"UserPromptSubmit", sio.Answer{Refuse: true, Reason: "no"}, `{"decision":"block","reason":"no"}`},
		{"SessionStart", sio.Answer{Context: "plain"}, `{"hookSpecificOutput":{"additionalContext":"plain","hookEventName":"SessionStart"}}`},
		{"PostToolUseFailure", sio.Answer{Context: "<a>", Notice: "n", Input: "{}"}, `{"hookSpecificOutput":{"additionalContext":"<a>","hookEventName":"PostToolUseFailure"},"systemMessage":"n"}`},
		{"PreToolUse", sio.Answer{Input: `{"command":"x"}`}, `{"hookSpecificOutput":{"hookEventName":"PreToolUse","updatedInput":{"command":"x"}}}`},
		{"PreToolUse", sio.Answer{Input: "{}", Notice: "not checked"}, `{"hookSpecificOutput":{"hookEventName":"PreToolUse","updatedInput":{}},"systemMessage":"not checked"}`},
		{"PreToolUse", sio.Answer{Refuse: true, Reason: "a force push", Remedy: "push a branch"}, `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"a force push; remedy: push a branch"}}`},
	} {
		if got := string(httpForm(c.event, c.a)); got != c.want {
			t.Errorf("%s %+v: %s; want %s", c.event, c.a, got, c.want)
		}
	}
}

// R-2 (card, normal tier): one PreToolUse through the local door and the route to an allowing sentinel/check costs
// under 5 ms, counted in instructions (DEC-U38). The socket and the harness are not counted; the forwarder's own
// cost is R-2 of se-hook (SE_REAL=1).
func TestRouteCost(t *testing.T) {
	const budget, n = 5 * time.Millisecond, 200
	h := allowingBus(t)
	tok := strings.Repeat("ab", 32)
	d := localdoor.New(localdoor.Config{Port: 27190, Token: tok})
	b := Bridge{Env: idEnv(""), At: func(string) (Place, bool) { return Place{Hub: h, Files: barWorld()}, true }}
	d.Handle("hook", b.Route)
	ev := pre("Bash", map[string]any{"command": "git status"})
	call := func() string {
		r := httptest.NewRequest(http.MethodPost, "/hook/claude", bytes.NewReader(ev))
		r.Host = "127.0.0.1:27190"
		r.Header.Set("Authorization", "Bearer "+tok)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		d.ServeHTTP(w, r)
		return w.Body.String()
	}
	for range n {
		if got := call(); got != `{}` {
			t.Fatalf("a PreToolUse: %s; want {}", got)
		}
	}
	cost.AtMost(t, "200 calls", n*budget, func() {
		for range n {
			call()
		}
	})
}

// T2 (HUB1.11): the route tells the daemon of each session: SessionStart and any later event open it or keep it
// open, SessionEnd ends it. An event with no session_id tells nothing.
func TestRouteTellsTheSessions(t *testing.T) {
	h := hubkit.New(t, Instance)
	h.Script(hubkit.Call{Name: "sentinel/check", Reply: reply(allow())})
	var told []string
	b := Bridge{Env: idEnv(""), At: func(cwd string) (Place, bool) { return Place{Hub: h.Hub(), Files: barWorld()}, true },
		Session: func(id string, open bool) {
			told = append(told, id+map[bool]string{true: " open", false: " end"}[open])
		}}
	for _, ev := range []string{
		`{"session_id":"s-1","cwd":"/work/proj","hook_event_name":"SessionStart","source":"startup"}`,
		`{"session_id":"s-1","cwd":"/work/proj","hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"git status"}}`,
		`{"cwd":"/work/proj","hook_event_name":"UserPromptSubmit","prompt":"hi"}`,
		`{"session_id":"s-1","cwd":"/work/proj","hook_event_name":"SessionEnd","reason":"exit"}`,
	} {
		b.Route("claude", []byte(ev), barHeaders().Get)
	}
	if want := []string{"s-1 open", "s-1 open", "s-1 end"}; !slices.Equal(told, want) {
		t.Errorf("told %q; want %q", told, want)
	}
}

// The daemon inherits the variables of the session that started it. A hook of another session that sends none is no
// worker of that session, and a hook that sends one is what it says.
func TestTheDaemonsRoleIsNotTheCallers(t *testing.T) {
	h := hubkit.New(t, Instance)
	env := idEnv("")
	for _, v := range localdoor.Headers() {
		env[v] = "of-the-daemon"
	}
	b := Bridge{Env: env, At: func(string) (Place, bool) { return Place{Hub: h.Hub(), Files: barWorld()}, true }}
	for sent, want := range map[string]string{"": "main", "$SE_ROLE": "main", "worker": "worker"} {
		header := http.Header{}
		if sent != "" {
			header.Set(localdoor.RoleHeader, sent)
		}
		b.Route("claude", startEvent("startup"), header.Get)
		v := h.Read("session/events")
		if len(v.Messages) != 1 {
			t.Fatalf("%q: session/events %+v", sent, v)
		}
		if s := v.Messages[0].(*msg.Session); s.Role != want || strings.Contains(s.Package, "daemon") {
			t.Errorf("a hook with the role header %q: role %q, package %q; want %s", sent, s.Role, s.Package, want)
		}
	}
	for v, was := range env { // the route changes no variable of the daemon
		if v == "SE_ROLE" && was != "of-the-daemon" {
			t.Errorf("%s of the daemon is %q now", v, was)
		}
	}
}

// The elements' answer to the start of a session comes before the identity; an edit gives their answer alone, and its
// environment is the session's: the daemon's own agent, role and file for the shell are of another session.
func TestTheWorkOfTheElements(t *testing.T) {
	h := hubkit.New(t, Instance)
	daemon := idEnv("")
	daemon["Path"], daemon["AI_AGENT"], daemon["CLAUDE_ENV_FILE"] = "/daemon", "old", "/old" // Windows writes Path
	var got map[string]string
	b := Bridge{Env: daemon, Paths: new(sync.Map), At: func(string) (Place, bool) {
		return Place{Hub: h.Hub(), Files: barWorld(), Work: func(ev sio.Event, env map[string]string) sio.Answer {
			got = env
			return sio.Answer{Event: ev.Kind, Context: "work " + ev.Kind, Notice: "to the person"}
		}}, true
	}}
	hd := http.Header{}
	hd.Set(localdoor.PathHeader, "/Jos%C3%A9")
	hd.Set(localdoor.AgentHeader, "new")
	context := func(event, more string) string {
		a := answerOf(t, event, b.Route("claude", []byte(`{"session_id":"s-1","cwd":"/w","hook_event_name":"`+event+`"`+more+`}`), hd.Get))
		if a["systemMessage"] == nil || !strings.HasPrefix(a["systemMessage"].(string), "to the person") {
			t.Errorf("%s: %v; want the notice", event, a)
		}
		spec, _ := a["hookSpecificOutput"].(map[string]any)
		text, _ := spec["additionalContext"].(string)
		return text
	}
	if text := context("SessionStart", `,"source":"startup"`); !strings.HasPrefix(text, "work session-start\n") || !strings.Contains(text, "SE") {
		t.Errorf("a start says %q; want the work of the elements, then the identity", text)
	}
	if got["PATH"] != "/Jos\u00e9" || got["Path"] != "" || got["AI_AGENT"] != "new" || got["CLAUDE_ENV_FILE"] != "" {
		t.Errorf("the start's environment: %v; want the session's", got)
	}
	hd.Del(localdoor.PathHeader)
	const edit = `,"tool_name":"Edit","tool_input":{"file_path":"a.md"}`
	if text := context("PostToolUse", edit); text != "work post-tool" || got["PATH"] != "/Jos\u00e9" {
		t.Errorf("an edit says %q with the PATH %q; want the work alone, with the PATH that the start brought", text, got["PATH"])
	}
	context("SessionEnd", "")
	if context("PostToolUse", edit); got["PATH"] != "" || got["Path"] != "/daemon" {
		t.Errorf("an edit of a session whose start this daemon did not see: %v; want the daemon's PATH", got)
	}
}

// What SE found after its answer to an edit goes out once, and only with an answer that the agent reads: a refusal and the
// end of a session leave it for the next one. An answer that came too late takes nothing.
func TestTheLateTextGoesWithAnAnswerThatTheAgentReads(t *testing.T) {
	refuses := kit.Load(t, "verdict/a-force-push-refused.yaml")[0].(*msg.Verdict)
	const bash = `"hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"ls"}`
	for name, c := range map[string]struct {
		event string
		judge *msg.Verdict // nil: nobody asks the sentinel
		slow  bool
		takes bool
	}{
		"a call that goes on":    {event: bash, judge: allow(), takes: true},
		"a refused call":         {event: bash, judge: refuses},
		"an edit":                {event: `"hook_event_name":"PostToolUse","tool_name":"Edit","tool_input":{"file_path":"a.md"}`, takes: true},
		"an edit answered late":  {event: `"hook_event_name":"PostToolUse","tool_name":"Edit","tool_input":{"file_path":"a.md"}`, slow: true},
		"a prompt":               {event: `"hook_event_name":"UserPromptSubmit","prompt":"go on"`, takes: true},
		"a start":                {event: `"hook_event_name":"SessionStart","source":"compact"`, takes: true},
		"the end of the session": {event: `"hook_event_name":"SessionEnd","reason":"exit"`},
		"what the person typed":  {event: `"hook_event_name":"UserPromptExpansion","command_name":"se:status"`},
		"the context goes":       {event: `"hook_event_name":"PreCompact","trigger":"auto"`},
	} {
		t.Run(name, func(t *testing.T) {
			h := hubkit.New(t, Instance)
			if c.judge != nil {
				h.Script(hubkit.Call{Name: "sentinel/check", Reply: reply(c.judge)})
			}
			taken, clk, held := 0, clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)), make(chan bool)
			b := Bridge{Env: idEnv(""), Clock: clk, Late: func(chat, _ string, _ bool) string {
				if chat != "s-1" {
					t.Errorf("asked for the chat %q", chat)
				}
				taken++
				return "[SE] checked now"
			}, At: func(string) (Place, bool) {
				return Place{Hub: h.Hub(), Files: barWorld(), Work: func(ev sio.Event, _ map[string]string) sio.Answer {
					if c.slow {
						clk.Advance(time.Minute)
						<-held
					}
					return sio.Answer{Event: ev.Kind, Context: "the work"}
				}}, true
			}}
			a := string(b.Route("claude", []byte(`{"session_id":"s-1","cwd":"/work/proj",`+c.event+`}`), barHeaders().Get))
			close(held)
			if says := strings.Contains(a, "[SE] checked now"); says != c.takes || (taken == 1) != c.takes {
				t.Errorf("the answer %s takes the text %d times; want it there: %v", a, taken, c.takes)
			}
			if answerOf(t, name, []byte(a)); c.event != bash && c.takes && !strings.Contains(a, "the work") {
				t.Errorf("the answer %s has lost its own text", a)
			}
		})
	}
}
