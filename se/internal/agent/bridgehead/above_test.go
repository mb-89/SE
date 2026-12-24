package bridgehead

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/agent"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/msg"
	"se/internal/testkit/hubkit"
)

// three is a bridge for a session in the folder /w above the SE projects ant and bee and the project cat of the flow alone.
// Each SE project is at a step of its own.
func three(t *testing.T) (b Bridge, last map[string]string, hubs map[string]*hubkit.Hub) {
	t.Helper()
	places := map[string]Place{"/w": {Files: files.NewFake(files.Rules{})}, "/w/cat": {Top: "/w/cat", Files: files.NewFake(files.Rules{})}}
	hubs = map[string]*hubkit.Hub{"ant": stepHub(t, "4.1"), "bee": stepHub(t, "6.1")}
	for n, h := range hubs {
		places["/w/"+n] = Place{Top: "/w/" + n, Hub: h.Hub(), Files: barWorld(), Guide: &agent.Guide{}}
	}
	last = map[string]string{}
	return Bridge{
		At: func(cwd string) (Place, bool) { p, ok := places[cwd]; return p, ok },
		Holder: func(abs string) (sio.Holder, bool) {
			n, _, _ := strings.Cut(strings.TrimPrefix(abs, "/w/"), "/")
			p, ok := places["/w/"+n]
			return sio.Holder{Top: p.Top, SE: n != "cat"}, ok && abs != "/w"
		},
		Above: &Above{Take: func(chat, top string) { last[chat] = top }, Last: func(chat string) string { return last[chat] },
			Same: func(a, b string) bool { return a == b },
			Below: func(string) []sio.Checkout {
				return []sio.Checkout{{Name: "ant", SE: true}, {Name: "bee", SE: true}, {Name: "cat"}}
			}},
	}, last, hubs
}

// post gives the answer to the event of the session s-1 in the folder /w.
func (b Bridge) post(t *testing.T, event string, more map[string]any) string {
	t.Helper()
	m := map[string]any{"session_id": "s-1", "hook_event_name": event, "cwd": "/w"}
	for k, v := range more {
		m[k] = v
	}
	body, _ := json.Marshal(m)
	return string(b.Route("claude", body, func(string) string { return "" }))
}

// Each call tells in which repository it works, and one that works in none changes nothing.
func TestACallAboveProjectsIsRemembered(t *testing.T) {
	b, last, hubs := three(t)
	for _, n := range []string{"ant", "bee"} { // the end of a call of the shell
		hubs[n].Script(hubkit.Call{Name: "sentinel/check", Reply: reply(allow())})
	}
	for _, c := range []struct{ line, want string }{
		{"ls", ""}, {"cd ant && ls", "/w/ant"}, {"ls", "/w/ant"}, {"git -C bee status", "/w/bee"}, {"cd cat && ls", "/w/cat"},
	} {
		b.post(t, "PostToolUse", map[string]any{"tool_name": "Bash", "tool_input": map[string]any{"command": c.line}})
		if last["s-1"] != c.want {
			t.Errorf("after %s the session worked last in %q; want %q", c.line, last["s-1"], c.want)
		}
	}
	b.post(t, "PostToolUse", map[string]any{"tool_name": "Write", "tool_input": map[string]any{"file_path": "/w/bee/a.md", "content": "x"}})
	if last["s-1"] != "/w/bee" {
		t.Errorf("after a write into bee: %q", last["s-1"])
	}
}

// A prompt above the projects has the step of the one where the session worked last, with its name: once for each step.
func TestThePromptAboveProjectsHasTheStep(t *testing.T) {
	b, last, hubs := three(t)
	prompt := func() string { return b.post(t, "UserPromptSubmit", map[string]any{"prompt": "go on"}) }
	if got := prompt(); got != "{}" {
		t.Errorf("no project is known: %s", got)
	}
	for _, c := range []struct{ project, step string }{{"ant", "4.1"}, {"bee", "6.1"}} {
		last["s-1"] = "/w/" + c.project
		if got := prompt(); !strings.Contains(got, "the project "+c.project) || !strings.Contains(got, "step "+c.step) {
			t.Errorf("the prompt after work in %s: %s; want its step %s", c.project, got, c.step)
		}
		if got := prompt(); got != "{}" {
			t.Errorf("the next prompt says the same again: %s", got)
		}
	}
	atStep(hubs["bee"], "4.1")
	if got := prompt(); !strings.Contains(got, "step 4.1") {
		t.Errorf("bee went to another step: %s", got)
	}
	last["s-1"] = "/other/ant"
	if got := prompt(); got != "{}" {
		t.Errorf("a project of another folder: %s", got)
	}
	last["s-1"] = "/w/ant"
	if got := b.post(t, "SessionStart", map[string]any{"source": "resume"}); !strings.Contains(got, "the project ant") {
		t.Errorf("the start of the session: %s", got)
	}
}

// A command that the person types above the projects is for the one that --in names, else for the last; with none known it
// asks by the names. What is of no project, and what the agent does, goes on as before.
func TestATypedCommandAboveProjects(t *testing.T) {
	b, last, hubs := three(t)
	for n, h := range hubs {
		h.Script(hubkit.Call{Name: "notes/add", Reply: json.RawMessage(`{"answer":{"type":"answer","v":1,"text":"` + n + ` has it","needs_person":false}}`)})
	}
	typed := func(name, args string) string {
		return b.post(t, "UserPromptExpansion", map[string]any{"command_name": "se:" + name, "command_args": args})
	}
	if got := typed("note", "a gap"); !strings.Contains(got, "ant, bee, cat") || !strings.Contains(got, "/se:note a gap --in ant") {
		t.Errorf("no project is known: %s; want the choices", got)
	}
	if got := typed("note", "a gap --in bee"); !strings.Contains(got, "bee has it") {
		t.Errorf("--in bee: %s", got)
	}
	last["s-1"] = "/w/ant"
	if got := typed("note", "a gap"); !strings.Contains(got, "ant has it") {
		t.Errorf("after work in ant: %s", got)
	}
	for n, h := range hubs { // the words that name the project are no part of the note
		h.Done()
		if made := h.Made(); len(made) != 1 || !strings.Contains(string(made[0].Ask), `"text":"a gap"`) {
			t.Errorf("%s got %+v", n, made)
		}
	}
	last["s-1"] = ""
	if got := typed("help", ""); strings.Contains(got, "ant") {
		t.Errorf("the help is of no project: %s", got)
	}
}

// sent gives the input that the answer of a tool call puts in place of the call's own; "" for none.
func sent(t *testing.T, answer, key string) string {
	t.Helper()
	var a struct {
		Spec struct {
			Input map[string]any `json:"updatedInput"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal([]byte(answer), &a); err != nil {
		t.Fatalf("%s: %v", answer, err)
	}
	s, _ := a.Spec.Input[key].(string)
	return s
}

// A call of se from the folder above is judged by the sentinel of the project that it is for, with that answer in the call, and
// by no other. A call that nobody can place is judged by each. se then does what the call says.
func TestTheSentinelOfTheProjectJudgesSe(t *testing.T) {
	const off = "se cfg set rule.prc-016.level off --project --why "
	for _, c := range []struct{ last, line, judges, sent string }{
		{"/w/bee", "se next", "bee", "se --chat s-1 --in bee next"},
		{"/w/bee", off + "ant", "bee", ""}, {"", off + "ant", "", ""}, {"/w/bee", "se --in ant cfg set sentinel.x off", "ant", ""},
		{"/w/bee", "se check ant/a.md", "ant", "se --chat s-1 --in ant check ant/a.md"},
		{"", "se check ant/a.md bee/b.md", "ant bee", "se --chat s-1 check ant/a.md bee/b.md"},
		{"", "se status", "ant bee", "se --chat s-1 status"}, {"", "se next", "", ""}, {"/w/bee", "se version", "", ""},
		{"/w/bee", "ls; FOO=1 se next | cat; se note x", "bee", "ls; FOO=1 se --chat s-1 --in bee next | cat; se --chat s-1 --in bee note x"},
		{"/w/bee", "cd ant && se next", "ant", "cd ant && se --chat s-1 next"}, {"/w/cat", "se next", "", ""},
		{"/w/bee", "cd $X && se next", "ant bee", "cd $X && se --chat s-1 next"},
		{"", "$(which se) push", "ant bee", ""}, {"/w/bee", "$SE note x", "ant bee", ""}, // it can be se, so each project judges
		{"", "sh -c 'se check ant/a.md'", "ant", ""}, {"/w/bee", "sh -c 'se next'", "", ""}, // no option can be put there, so se asks
	} {
		b, last, hubs := three(t)
		last["s-1"] = c.last
		v := allow()
		if strings.Contains(c.line, "cfg set") {
			v = &msg.Verdict{Rule: "settings", Cause: "only the person changes settings", Expectation: "a person", Reason: "no", Remedy: "type it"}
		}
		for _, h := range hubs {
			h.Script(hubkit.Call{Name: "sentinel/check", Reply: reply(v)})
		}
		got := b.post(t, "PreToolUse", map[string]any{"tool_name": "Bash", "tool_input": map[string]any{"command": c.line}})
		var judges []string
		for _, n := range []string{"ant", "bee"} {
			if len(hubs[n].Made()) > 0 {
				judges = append(judges, n)
			}
		}
		if strings.Join(judges, " ") != c.judges || sent(t, got, "command") != c.sent {
			t.Errorf("%s after work in %q: judged by %v, sent %q; want %s and %q", c.line, c.last, judges, sent(t, got, "command"), c.judges, c.sent)
		}
		if strings.Contains(c.line, "cfg set") && c.judges != "" && !strings.Contains(got, "deny") {
			t.Errorf("%s: %s; want a refusal", c.line, got)
		}
	}
}

// A tool of SE's server is for one project too: its sentinel judges the call, and the call names it.
func TestTheSentinelOfTheProjectJudgesATool(t *testing.T) {
	for _, c := range []struct{ last, tool, project, judges, sent string }{
		{"/w/bee", "mcp__plugin_se_se__se_next", "", "bee", "bee"}, {"/w/bee", "mcp__plugin_se_se__se_cfg_set", "ant", "ant", ""},
		{"", "mcp__plugin_se_se__se_next", "", "", ""}, {"/w/bee", "mcp__plugin_se_se__se_help", "", "", ""},
		{"/w/bee", "mcp__github__se_next", "", "", ""}, {"/w/bee", "mcp__se__se_push", "", "bee", "bee"},
	} {
		b, last, hubs := three(t)
		last["s-1"] = c.last
		for _, h := range hubs {
			h.Script(hubkit.Call{Name: "sentinel/check", Reply: reply(allow())})
		}
		in := map[string]any{"text": "x"}
		if c.project != "" {
			in["project"] = c.project
		}
		got := b.post(t, "PreToolUse", map[string]any{"tool_name": c.tool, "tool_input": in})
		judges := ""
		for n, h := range hubs {
			if len(h.Made()) > 0 {
				judges += n
			}
		}
		if judges != c.judges || sent(t, got, "project") != c.sent || c.sent != "" && sent(t, got, "text") != "x" {
			t.Errorf("%s for %q after work in %q: judged by %q, sent %s; want %q and %q", c.tool, c.project, c.last, judges, got, c.judges, c.sent)
		}
	}
}

// A call whose input is null is no call that SE breaks at: the sentinel judges it, and the tool refuses it.
func TestAToolWithNoInputAboveProjects(t *testing.T) {
	b, last, hubs := three(t)
	last["s-1"] = "/w/bee"
	hubs["bee"].Script(hubkit.Call{Name: "sentinel/check", Reply: reply(allow())})
	got := b.post(t, "PreToolUse", map[string]any{"tool_name": "mcp__se__se_next", "tool_input": nil})
	if got != "{}" || len(hubs["bee"].Made()) != 1 {
		t.Errorf("%s after %d questions; want {} after one", got, len(hubs["bee"].Made()))
	}
}
