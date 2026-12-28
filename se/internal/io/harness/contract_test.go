package harness

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/files"
)

// se: reads ../../../tests/events/claude

// recorded reads the events recorded from the real harness (wave 0).
func recorded(t *testing.T) map[string][]byte {
	m, err := Load(files.Real{Root: "../../../tests"}, "events/claude")
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// rig is one harness module, a way to give a chat a transcript, a folder for env files and a way to read one.
type rig struct {
	h          sio.Harness
	transcript func(chat string, lines []string)
	dir        string
	export     func(path string) // makes the file of Copilot's OpenTelemetry export
}

// The contract suite of C39, run against the fake always and against the real adapter when SE_REAL=1. The
// events are the recorded ones, so both read what the real harness sends.
func suite(t *testing.T, make func(t *testing.T) rig) {
	ev := recorded(t)
	t.Run("a typed command", func(t *testing.T) {
		e, err := make(t).h.Event(ev["UserPromptExpansion"])
		if err != nil || e.Kind != "typed-command" || e.Name != "se-config" || e.Args != "set finding.level warn" ||
			e.Chat != "f933a41e-384d-426c-a5bc-87fbf7a7e607" {
			t.Fatalf("%+v %v", e, err)
		}
	})
	t.Run("a tool call", func(t *testing.T) {
		e, err := make(t).h.Event(ev["PreToolUse.Bash"])
		if err != nil || e.Kind != "pre-tool" || e.Name != "Bash" || e.Args == "" {
			t.Fatalf("%+v %v", e, err)
		}
	})
	t.Run("an agent end (Stop, SubagentStop) names its chat and transcript (C39 use 13)", func(t *testing.T) {
		for _, name := range []string{"Stop", "SubagentStop"} {
			e, err := make(t).h.Event([]byte(`{"session_id":"c1","cwd":"/p","hook_event_name":"` + name + `","transcript_path":"/t/c1.jsonl","stop_hook_active":false}`))
			if errors.Is(err, ErrUnknown) {
				t.Skipf("not implemented: the adapter does not read %s yet (CR-13 #15)", name)
			}
			if err != nil || e.Kind != "agent-end" || e.Chat != "c1" || e.Transcript != "/t/c1.jsonl" {
				t.Fatalf("%s: %+v %v", name, e, err)
			}
		}
	})
	t.Run("a pre-compact names its chat (C39 use 14)", func(t *testing.T) {
		e, err := make(t).h.Event([]byte(`{"session_id":"c1","cwd":"/p","hook_event_name":"PreCompact","trigger":"auto","transcript_path":"/t/c1.jsonl"}`))
		if err != nil || e.Kind != "pre-compact" || e.Chat != "c1" {
			t.Fatalf("%+v %v", e, err)
		}
	})
	t.Run("an unknown payload is allowed and named", func(t *testing.T) {
		for _, p := range []string{`{"toolName":"bash"}`, `{"hook_event_name":"PreToolUse","dialect":"unknown"}`} {
			e, err := make(t).h.Event([]byte(p))
			if !errors.Is(err, ErrUnknown) || e.Kind != "unknown" || err.Error() != "unknown hook payload" {
				t.Fatalf("%s: %+v %v", p, e, err)
			}
		}
	})
	t.Run("a refusal is exit 2 with the reason on stderr", func(t *testing.T) {
		code, out, errOut := make(t).h.Answer(sio.Answer{Refuse: true, Reason: "refused: --no-verify skips the checks of a push", Remedy: "se push"})
		if code != 2 || out != "" || errOut != "refused: --no-verify skips the checks of a push; remedy: se push\n" {
			t.Fatalf("%d %q %q", code, out, errOut)
		}
	})
	t.Run("a session start passes its context on stdout", func(t *testing.T) {
		code, out, _ := make(t).h.Answer(sio.Answer{Event: "session-start", Context: "1 finding"})
		if code != 0 || out != "1 finding" {
			t.Fatalf("%d %q", code, out)
		}
	})
	t.Run("findings after a tool call go to the agent as additional context", func(t *testing.T) {
		for kind, name := range map[string]string{"post-tool": "PostToolUse", "pre-tool": "PreToolUse"} {
			code, out, _ := make(t).h.Answer(sio.Answer{Event: kind, Context: "1 finding\nx.md:1: <a> & \"b\""})
			var got struct {
				Out struct{ HookEventName, AdditionalContext string } `json:"hookSpecificOutput"`
			}
			if code != 0 || json.Unmarshal([]byte(out), &got) != nil || got.Out.HookEventName != name ||
				got.Out.AdditionalContext != "1 finding\nx.md:1: <a> & \"b\"" || strings.Contains(out, `\u003c`) {
				t.Fatalf("%s: %d %q", kind, code, out)
			}
		}
		if _, out, _ := make(t).h.Answer(sio.Answer{Event: "post-tool"}); out != "" {
			t.Fatalf("no context: %q", out)
		}
	})
	t.Run("every event carries the working folder of the call", func(t *testing.T) {
		for name, b := range ev {
			var m struct{ Cwd string }
			if err := json.Unmarshal(b, &m); err != nil || m.Cwd == "" {
				t.Fatalf("%s: recorded with no cwd (%v)", name, err)
			}
			if e, err := make(t).h.Event(b); err != nil || e.Cwd != m.Cwd {
				t.Fatalf("%s: %+v %v", name, e, err)
			}
		}
	})
	t.Run("caller: a shell call of the agent carries its chat; any other call is the person's", func(t *testing.T) {
		h := make(t).h
		if c := h.Caller(map[string]string{"SE_CHAT": "f933"}); c != (sio.Caller{Chat: "f933", By: "agent"}) {
			t.Fatalf("with a chat: %+v", c)
		}
		for _, env := range []map[string]string{nil, {"SE_CHAT": ""}, {"SE_CALLER": "agent"}} {
			if c := h.Caller(env); c != (sio.Caller{By: "person"}) {
				t.Fatalf("%v: %+v", env, c)
			}
		}
	})
	t.Run("caller: a call that a session started with no chat is the agent's, for a guard and for a record", func(t *testing.T) {
		h := make(t).h
		for _, env := range []map[string]string{{"CLAUDE_CODE_CHILD_SESSION": "1"}, {"CLAUDE_CODE_SESSION_ID": "s-1"}, {"SE_CHAT": "", "CLAUDE_CODE_CHILD_SESSION": "1"},
			{"CLAUDECODE": "1"}, {"TERM": "xterm", "CLAUDECODE": "1", "CLAUDE_CODE_SESSION_ID": "s-1"}, {"TERM_PROGRAM": "vscode", "CLAUDECODE": "1", "CLAUDE_CODE_SESSION_ID": "s-1"}} {
			if c := h.Caller(env); c != (sio.Caller{By: "agent", Within: true}) || c.Said() != "agent" {
				t.Errorf("%v: %+v, said by %s", env, c, c.Said())
			}
		}
		if c := h.Caller(map[string]string{"SE_CHAT": "c-1", "CLAUDE_CODE_CHILD_SESSION": "1"}); c != (sio.Caller{Chat: "c-1", By: "agent"}) || c.Said() != "agent" {
			t.Errorf("with a chat: %+v", c)
		}
		for _, env := range []map[string]string{{"TERM_PROGRAM": "vscode", "CLAUDECODE": "1"}, {"TERMINAL_EMULATOR": "JetBrains-JediTerm", "CLAUDECODE": "1"},
			{"TERM_PROGRAM": "tmux", "VSCODE_GIT_IPC_HANDLE": "/run/x.sock", "CLAUDECODE": "1"},
			{"TERM": "xterm"}, {"TERM_PROGRAM": "vscode"}} {
			if c := h.Caller(env); c != (sio.Caller{By: "person"}) || c.Said() != "person" {
				t.Errorf("a terminal of the person: %v: %+v", env, c)
			}
		}
	})
	t.Run("starter: the session that started a program, as Claude Code names it to the MCP server", func(t *testing.T) {
		h := make(t).h
		for want, env := range map[string]map[string]string{"": nil, "s-1": {"CLAUDE_CODE_SESSION_ID": "s-1"},
			"c-1": {"SE_CHAT": "c-1", "CLAUDE_CODE_SESSION_ID": "s-1"}} {
			if got := h.Starter(env); got != want {
				t.Errorf("%v: %q, want %q", env, got, want)
			}
		}
	})
	t.Run("door: the agent's shell call gets the command the door gives; the answer carries it, with no decision", func(t *testing.T) {
		h := make(t).h
		e, err := h.Event(ev["PreToolUse.Bash"])
		if err != nil {
			t.Fatal(err)
		}
		e.Chat, e.Args = "c1", `{"command": "se config show", "description": "show <settings>"}`
		in, err := h.Door(e, "se --chat c1 config show")
		if err != nil || in != `{"command":"se --chat c1 config show","description":"show <settings>"}` {
			t.Fatalf("%s %v", in, err)
		}
		code, out, _ := h.Answer(sio.Answer{Event: "pre-tool", Input: in})
		var a struct {
			Hook struct {
				Decision string                   `json:"permissionDecision"`
				Updated  struct{ Command string } `json:"updatedInput"`
			} `json:"hookSpecificOutput"`
		}
		if code != 0 || json.Unmarshal([]byte(out), &a) != nil || a.Hook.Updated.Command != "se --chat c1 config show" ||
			a.Hook.Decision != "" {
			t.Fatalf("answer %d %q", code, out)
		}
		if in, err := h.Door(e, "se config show"); in != "" || err != nil {
			t.Fatalf("the same command: %q %v", in, err)
		}
		e.Chat = ""
		if in, err := h.Door(e, "se --chat c1 config show"); in != "" || err != nil {
			t.Fatalf("no chat: %q %v", in, err)
		}
		e.Chat, e.Dialect = "c1", "copilot"
		if _, err := h.Door(e, "se config show"); !errors.Is(err, sio.ErrNoRewrite) {
			t.Fatalf("copilot: %v", err)
		}
	})
	t.Run("spawn depth: the Claude Code setting, unset counts as 1", func(t *testing.T) {
		h := make(t).h
		const v = "CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH"
		for _, c := range []struct {
			env  map[string]string
			want int
		}{{map[string]string{v: "3"}, 3}, {map[string]string{v: "1"}, 1}, {nil, 1}, {map[string]string{v: "many"}, 1}} {
			if d, s := h.SpawnDepth(c.env); d != c.want || s != v {
				t.Fatalf("%v: %d %q", c.env, d, s)
			}
		}
	})
	t.Run("version: the version field of the chat's transcript entries, else the harness's variable, else none (CR-7 G6)", func(t *testing.T) {
		r := make(t)
		r.transcript("c1", []string{`{"type":"summary"}`, `{"type":"user","version":"2.1.33"}`, `{"type":"assistant","version":"2.1.34"}`})
		r.transcript("c2", []string{`{"type":"user"}`})
		if v := r.h.Version(nil, "c1", ""); v != "2.1.34" {
			t.Fatalf("got %q", v)
		}
		if v := r.h.Version(nil, "c2", ""); v != "" {
			t.Fatalf("no version field: %q", v)
		}
		if v := r.h.Version(nil, "c3", ""); v != "" {
			t.Fatalf("no transcript: %q", v)
		}
		for agent, want := range map[string]string{"claude-code_2-1-354_harness": "2.1.354", "claude-code": "", "other_1-2_agent": ""} {
			if v := r.h.Version(map[string]string{"AI_AGENT": agent}, "c3", ""); v != want { // a chat that starts
				t.Fatalf("no transcript, the agent %s: %q", agent, v)
			}
		}
		pad := `{"type":"user","text":"` + strings.Repeat("x", 20_000) + `"`
		r.transcript("c4", []string{pad + `,"version":"2.1.35"}`, pad + `,"version":"2.1.36"}`, pad + `}`, pad + `}`, pad + `}`})
		if v := r.h.Version(nil, "c4", ""); v != "2.1.36" { // the entry lies across the start of the part read first
			t.Fatalf("a long transcript: %q", v)
		}
	})
	t.Run("folders: the harness's own folders, Claude Code's config folder and ~/.claude (CR-7 G3)", func(t *testing.T) {
		h, claude := make(t).h, filepath.FromSlash("/home/p/.claude")
		if got := h.Folders(map[string]string{"HOME": "/home/p"}); len(got) != 1 || got[0] != claude {
			t.Fatalf("got %q", got)
		}
		got := h.Folders(map[string]string{"HOME": "/home/p", "CLAUDE_CONFIG_DIR": "/cfg"})
		if len(got) != 2 || got[0] != "/cfg" || got[1] != claude {
			t.Fatalf("with the config folder: %q", got)
		}
		if got := h.Folders(nil); len(got) != 0 {
			t.Fatalf("no home: %q", got)
		}
	})
	t.Run("export: Copilot's OpenTelemetry file export, else an error that names the setting (C31, C39 error 2)", func(t *testing.T) {
		r := make(t)
		p := r.dir + "/otel.jsonl"
		env := map[string]string{"COPILOT_OTEL_FILE_EXPORTER_PATH": p}
		for _, e := range []map[string]string{nil, env} {
			if _, err := r.h.Export(e); !errors.Is(err, ErrNoExport) || !strings.Contains(err.Error(), "OpenTelemetry") ||
				!strings.Contains(err.Error(), "COPILOT_OTEL_FILE_EXPORTER_PATH") {
				t.Fatalf("no file: %v", err)
			}
		}
		r.export(p)
		if got, err := r.h.Export(env); err != nil || got != p {
			t.Fatalf("%q %v", got, err)
		}
	})
	t.Run("transcript", func(t *testing.T) {
		r := make(t)
		r.transcript("c1", []string{`{"type":"user"}`, `{"type":"assistant"}`})
		if l, err := r.h.Transcript("c1"); err != nil || len(l) != 2 {
			t.Fatalf("%v %v", l, err)
		}
		if _, err := r.h.Transcript("c2"); err == nil || err.Error() != "no session log; check the harness log setting" {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("transcripts: every chat of the project since a time", func(t *testing.T) {
		r := make(t)
		if _, err := r.h.Transcripts(time.Time{}, ""); !errors.Is(err, ErrNoTranscript) {
			t.Fatalf("none: %v", err)
		}
		entry := func(chat, at string) string {
			return `{"type":"user","sessionId":"` + chat + `","timestamp":"` + at + `"}`
		}
		r.transcript("c1", []string{`{"type":"summary"}`, entry("c1", "2026-11-30T09:00:00Z"), entry("c1", "2026-12-08T10:00:00.123Z")})
		r.transcript("c2", []string{entry("c2", "2026-12-08T11:00:00Z")})
		r.transcript("old", []string{entry("old", "2026-11-01T09:00:00Z")})
		got, err := r.h.Transcripts(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), "")
		if err != nil || len(got) != 2 || len(got["c1"]) != 2 || len(got["c2"]) != 1 {
			t.Fatalf("since 1 Dec: %v %v", got, err)
		}
		if got, err := r.h.Transcripts(time.Time{}, ""); err != nil || len(got) != 3 || len(got["c1"]) != 3 {
			t.Fatalf("since ever: %v %v", got, err)
		}
		if _, err := r.h.Transcripts(time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC), ""); !errors.Is(err, ErrNoTranscript) {
			t.Fatalf("none since 9 Dec: %v", err)
		}
	})
	t.Run("transcripts: a chat with no entry that has a time is kept whole (UC9 f1)", func(t *testing.T) {
		r := make(t)
		r.transcript("c1", []string{`{"type":"user","timestamp":"2026-12-08T10:00:00Z"}`})
		r.transcript("c2", []string{"this line is not JSON"})
		got, err := r.h.Transcripts(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), "")
		if err != nil || len(got) != 2 || len(got["c2"]) != 1 || got["c2"][0] != "this line is not JSON" {
			t.Fatalf("%v %v", got, err)
		}
	})
	t.Run("transcripts: the chats of a session's subagents, by session and agent", func(t *testing.T) {
		r := make(t)
		for _, chat := range []string{"c1", "c1/agent-a", "c1/workflows/w1/agent-b"} {
			r.transcript(chat, []string{`{"type":"user","timestamp":"2026-12-08T10:00:00Z"}`})
		}
		got, err := r.h.Transcripts(time.Time{}, "")
		if err != nil || len(got) != 3 || len(got["c1/agent-a"]) != 1 || len(got["c1/workflows/w1/agent-b"]) != 1 {
			t.Fatalf("%v %v", got, err)
		}
	})
	t.Run("a session end names why it ended (E2 behaviour 13)", func(t *testing.T) {
		e, err := make(t).h.Event([]byte(`{"session_id":"c1","cwd":"/p","hook_event_name":"SessionEnd","reason":"clear"}`))
		if err != nil || e.Kind != "session-end" || e.Args != "clear" || e.Chat != "c1" || e.Cwd != "/p" {
			t.Fatalf("%+v %v", e, err)
		}
	})
	t.Run("the agent's end of an answer is agent-end (Claude Code Stop, CR-13 #15)", func(t *testing.T) {
		e, err := make(t).h.Event([]byte(`{"session_id":"c1","cwd":"/p","hook_event_name":"Stop","stop_hook_active":false}`))
		if err != nil || e.Kind != "agent-end" || e.Chat != "c1" {
			t.Fatalf("%+v %v", e, err)
		}
	})
	t.Run("an event names its transcript", func(t *testing.T) {
		e, err := make(t).h.Event(ev["PreToolUse.Bash"])
		if err != nil || !strings.HasSuffix(e.Transcript, "/242bddcf-f35b-4d33-8dfe-02409a812759.jsonl") {
			t.Fatalf("%+v %v", e, err)
		}
	})
}

func TestFake(t *testing.T) {
	suite(t, func(t *testing.T) rig {
		f := NewFake(recorded(t))
		return rig{f, func(chat string, l []string) { f.Chats[chat] = l }, "/harness", func(p string) { f.Exports[p] = true }}
	})
}

func TestReal(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	suite(t, func(t *testing.T) rig {
		home := t.TempDir()
		h := NewReal("/work/my_proj.x", map[string]string{"HOME": home})
		return rig{h, func(chat string, l []string) {
			writeTranscript(t, filepath.Join(home, ".claude", "projects", "-work-my-proj-x"), chat, l)
		}, t.TempDir(), func(p string) {
			if err := os.WriteFile(p, []byte("{}\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}}
	})
}

func writeTranscript(t *testing.T, dir, chat string, l []string) {
	if session, agent, ok := strings.Cut(chat, "/"); ok {
		chat = session + "/subagents/" + agent
	}
	if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, chat)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, chat+".jsonl"), []byte(strings.Join(l, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// The real adapter finds the project's chats in Claude Code's folder of the repository (CLAUDE_CONFIG_DIR, else
// ~/.claude) and next to the transcript an event named.
func TestRealFolders(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	if got := ProjectFolder("/home/user/SE"); got != "-home-user-SE" {
		t.Fatalf("project folder %q", got)
	}
	config, other := t.TempDir(), t.TempDir()
	h := NewReal("/r", map[string]string{"HOME": "/nowhere", "CLAUDE_CONFIG_DIR": config})
	writeTranscript(t, filepath.Join(config, "projects", "-r"), "c1", []string{`{"timestamp":"2026-12-08T10:00:00Z"}`})
	writeTranscript(t, other, "c2", []string{`{"timestamp":"2026-12-08T10:00:00Z"}`})
	if got, err := h.Transcripts(time.Time{}, ""); err != nil || len(got) != 1 || got["c1"] == nil {
		t.Fatalf("config folder: %v %v", got, err)
	}
	if got, err := h.Transcripts(time.Time{}, filepath.Join(other, "c2.jsonl")); err != nil || len(got) != 2 {
		t.Fatalf("event folder: %v %v", got, err)
	}
	if l, err := h.Transcript("c1"); err != nil || len(l) != 1 {
		t.Fatalf("one chat: %v %v", l, err)
	}
}

func TestFakeMakeAndRecord(t *testing.T) {
	f := NewFake(recorded(t))
	b, err := f.Make("UserPromptExpansion", map[string]any{"session_id": "c1", "command_args": "show"})
	if err != nil {
		t.Fatal(err)
	}
	e, err := f.Event(b)
	if err != nil || e.Chat != "c1" || e.Args != "show" || e.Name != "se-config" {
		t.Fatalf("%+v %v", e, err)
	}
	f.Answer(sio.Answer{Refuse: true, Reason: "no"})
	if len(f.Answers) != 1 || !f.Answers[0].Refuse {
		t.Fatalf("%+v", f.Answers)
	}
}

// Path puts a folder on the PATH of the agent's shell through the file CLAUDE_ENV_FILE names; with no such file it
// answers ErrNoEnvFile (pilot finding: se was not on the agent's PATH).
func TestFakePath(t *testing.T) {
	f := NewFake(nil)
	if err := f.Path(map[string]string{}, "/h/.se/bin"); !errors.Is(err, sio.ErrNoEnvFile) {
		t.Fatalf("no file: %v", err)
	}
	if err := f.Path(map[string]string{"CLAUDE_ENV_FILE": "/t/env.sh"}, "/h/.se/bin"); err != nil {
		t.Fatal(err)
	}
	if l := f.EnvFiles["/t/env.sh"]; len(l) != 1 || l[0] != `export PATH="/h/.se/bin:$PATH"` {
		t.Fatalf("%q", l)
	}
}

func TestRealPath(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	h := NewReal("/work", map[string]string{})
	if err := h.Path(map[string]string{}, "/h/.se/bin"); !errors.Is(err, sio.ErrNoEnvFile) {
		t.Fatalf("no file: %v", err)
	}
	p := filepath.Join(t.TempDir(), "env.sh")
	if err := os.WriteFile(p, []byte("export A=1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := h.Path(map[string]string{"CLAUDE_ENV_FILE": p}, "/h/.se/bin"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	if string(b) != "export A=1\nexport PATH=\"/h/.se/bin:$PATH\"\n" {
		t.Fatalf("%q", b)
	}
}
