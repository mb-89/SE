package bridgehead

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/agent"
	sio "se/internal/io"
	"se/internal/io/files"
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
	b, last, _ := three(t)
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
