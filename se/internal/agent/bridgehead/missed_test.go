package bridgehead

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/msg"
	"se/internal/testkit/fakehub"
)

// PS3.8 T6 (C13, G5): in a foreign project the client asks no guard: each tool call passes with no output, and no
// call counts as missed.
func TestForeignProjectPasses(t *testing.T) {
	h := fakehub.New(t, Instance) // it has no script: an ask fails the test
	foreign := barWorld()
	foreign.Delete("se.yaml")
	other := barWorld()
	_ = other.Seed("se.yaml", []byte("runme:\n  run: node $here/x.js\n"))
	m := &Missed{Tell: func(n int) { t.Errorf("%d missed calls in a foreign project", n) }}
	for _, ev := range [][]byte{
		pre("Bash", map[string]any{"command": "git push -f; se state"}),
		pre("Write", map[string]any{"file_path": "/etc/hosts", "content": "x"}),
	} {
		if code, out, errs := RunAt(ev, withBar(nil), Place{Hub: h.Hub(), Files: foreign, Missed: func() { m.add(1) }}); code != 0 || out != "" || errs != "" {
			t.Errorf("%s: %d %q %q; want a silent pass", ev, code, out, errs)
		}
	}
	m.Read = func(string, int64) (int, []string, int64, error) {
		t.Error("the transcript of a foreign project is read")
		return 0, nil, 0, nil
	}
	for name, p := range map[string]Place{"no se.yaml": {Hub: h.Hub(), Files: foreign},
		"a se.yaml of another tool": {Hub: h.Hub(), Files: other},
		"no repository":             {Hub: h.Hub(), Files: barWorld(), InRepo: func() bool { return false }}} {
		b := Bridge{Env: idEnv(""), Missed: m, At: func(string) (Place, bool) { return p, true }}
		if got := b.Route("claude", []byte(`{"session_id":"s-1","cwd":"/w","transcript_path":"/t/s-1.jsonl","hook_event_name":"PreToolUse",`+
			`"tool_name":"Bash","tool_input":{"command":"git push -f"}}`), barHeaders().Get); string(got) != `{}` {
			t.Errorf("%s: %s; want {}", name, got)
		}
	}
	m.scans.Wait()
	h.Done()
}

// PS3.8 D6 (C29 use 1): a harness that cannot change a shell call gets no shell, for an se with no chat ID would pass as the person's. The one
// that can gets the line with the ID.
func TestAHarnessThatCannotRewriteGetsNoShell(t *testing.T) {
	ev := sio.Event{Kind: "pre-tool", Dialect: "copilot", Chat: "c1", Name: "Bash", Args: `{"command": "se config show"}`}
	in, no := chatID(harness.Real{}, ev, "se config show", nil)
	if no == nil || !no.Refuse || in != "" || !strings.Contains(no.Reason, "cannot give the chat ID") || no.Remedy != "run SE's commands through the tools of se mcp" {
		t.Errorf("copilot: %q %+v; want a refusal that names se mcp", in, no)
	}
	ev.Dialect = "claude"
	if in, no := chatID(harness.Real{}, ev, "se config show", nil); no != nil || !strings.Contains(in, "se --chat c1 config show") {
		t.Errorf("claude: %q %+v", in, no)
	}
}

// A call that no rule looked at passes, and its se has the chat ID all the same: else it counts as the person's.
func TestAnUncheckedCallHasTheChatID(t *testing.T) {
	code, out, errs := RunAt(pre("Bash", map[string]any{"command": "se config show"}), withBar(nil), Place{Files: barWorld()})
	if code != 0 || errs != "" || !strings.Contains(out, "not checked") || !strings.Contains(out, " --chat ") {
		t.Errorf("%d %q %q; want a pass with the chat ID, which says that nothing was checked", code, out, errs)
	}
}

// #2943: in a foreign project the SE project that a call writes to guards its settings: a verdict of the place's
// Foreign is the answer of the call.
func TestForeignProjectWritesToAnSEProject(t *testing.T) {
	h := fakehub.New(t, Instance) // it has no script: an ask fails the test
	files := barWorld()
	files.Delete("se.yaml")
	p := Place{Hub: h.Hub(), Files: files, Foreign: func(a *msg.Action) *msg.Verdict {
		if a.Cwd != "/w/foreign" || len(a.Paths) != 1 || a.Paths[0] != "../se/se.yaml" {
			return nil
		}
		return &msg.Verdict{Guard: "settings.files", Cause: "the settings of /w/se", Remedy: "ask the person"}
	}}
	for file, want := range map[string]int{"../se/se.yaml": 2, "a.md": 0} {
		ev := []byte(`{"session_id":"s-1","cwd":"/w/foreign","hook_event_name":"PreToolUse","tool_name":"Write","tool_input":{"file_path":"` + file + `"}}`)
		if code, out, errs := RunAt(ev, withBar(nil), p); code != want || out != "" || strings.Contains(errs, "settings.files: the settings of /w/se") != (want == 2) {
			t.Errorf("%s: %d %q %q; want exit %d", file, code, out, errs, want)
		}
	}
	h.Done()
}

// DEC-U84: a call with no verdict passes, and SE counts it. A call made while no daemon ran is counted from the
// transcript of its session, once: at the first event of the session, then at each event that is no tool call. The files
// edited then get the work that follows an edit.
func TestCallsWithNoVerdictAreCounted(t *testing.T) {
	var told []int
	var reads []int64
	size, found, broken := int64(100), 3, false
	answered := make(chan bool, 1) // the answer of a call does not wait for the read
	m := &Missed{Tell: func(n int) { told = append(told, n) }, Read: func(p string, from int64) (int, []string, int64, error) {
		if p != "/t/s-1.jsonl" {
			t.Errorf("the transcript %q; want the event's", p)
		}
		<-answered
		reads = append(reads, from)
		if broken {
			return 0, []string{"/work/proj/no.md"}, from, errors.New("no file")
		}
		n := found
		found = 0
		return n, []string{fmt.Sprintf("/work/proj/%d.md", from)}, size, nil
	}}
	var worked []string
	work := func(ev sio.Event, _ map[string]string) sio.Answer {
		if ev.Kind != "post-tool" || ev.Name != "Edit" || ev.Chat != "s-1" || ev.Cwd != "/work/proj" {
			t.Errorf("work on %+v; want that of an edit in the session", ev)
		}
		worked = append(worked, ev.Args)
		return sio.Answer{Event: ev.Kind}
	}
	b := Bridge{Env: idEnv(""), Missed: m, At: func(string) (Place, bool) { return Place{Hub: failing{}, Files: barWorld(), Work: work}, true }}
	route := func(event, more string) {
		got := b.Route("claude", []byte(`{"session_id":"s-1","cwd":"/work/proj","transcript_path":"/t/s-1.jsonl","hook_event_name":"`+event+`"`+more+`}`),
			barHeaders().Get)
		if event == "PreToolUse" {
			saysUnchecked(t, event, got, "no hub answers")
		} else if string(got) != `{}` {
			t.Errorf("%s: %s; want {}", event, got)
		}
		answered <- true
		m.scans.Wait()
		select { // an event with no read
		case <-answered:
		default:
		}
	}
	bash := `,"tool_name":"Bash","tool_input":{"command":"git push -f"}`
	route("PreToolUse", bash) // this one, then 3 of the transcript
	route("PreToolUse", bash) // this one; the transcript is not read again
	size, found = 180, 2
	route("UserPromptSubmit", `,"prompt":"go on"`)
	broken = true
	route("UserPromptSubmit", `,"prompt":"go on"`)
	if want := []int{1, 4, 5, 7}; !slices.Equal(told, want) {
		t.Errorf("told %v; want %v", told, want)
	}
	if want := []int64{0, 100, 180}; !slices.Equal(reads, want) {
		t.Errorf("read from %v; want %v", reads, want)
	}
	if want := []string{`{"file_path":"/work/proj/0.md"}`, `{"file_path":"/work/proj/100.md"}`}; !slices.Equal(worked, want) {
		t.Errorf("worked on %q; want %q", worked, want)
	}
}

// A tool call whose workspace the daemon cannot open has no guard: it passes, says so and counts. A session
// start says so too, and does not count.
func TestACallWithNoWorkspaceIsCounted(t *testing.T) {
	var told []int
	b := Bridge{Env: idEnv(""), Missed: &Missed{Tell: func(n int) { told = append(told, n) }}, At: func(string) (Place, bool) { return Place{Files: barWorld()}, true }}
	for _, event := range []string{"PreToolUse", "SessionStart"} {
		got := b.Route("claude", []byte(`{"session_id":"s-1","cwd":"/work/proj","hook_event_name":"`+event+`","tool_name":"Bash","tool_input":{"command":"ls"}}`),
			barHeaders().Get)
		if event == "PreToolUse" {
			saysUnchecked(t, event, got, "does not open")
		} else if !strings.Contains(string(got), "did not finish the start") {
			t.Errorf("%s: %s; want the agent to know that SE did not finish", event, got)
		}
	}
	if !slices.Equal(told, []int{1}) {
		t.Errorf("told %v; want the tool call only", told)
	}
}
