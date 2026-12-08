package harness

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
)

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
	envFile    func(path string) string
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
	t.Run("an unknown payload is allowed and named", func(t *testing.T) {
		for _, p := range []string{`{"toolName":"bash"}`, `{"hook_event_name":"PreToolUse","dialect":"unknown"}`} {
			e, err := make(t).h.Event([]byte(p))
			if !errors.Is(err, ErrUnknown) || e.Kind != "unknown" || err.Error() != "unknown hook payload" {
				t.Fatalf("%s: %+v %v", p, e, err)
			}
		}
	})
	t.Run("a refusal is exit 2 with the reason on stderr", func(t *testing.T) {
		code, out, errOut := make(t).h.Answer(sio.Answer{Refuse: true, Reason: "refused: --no-verify skips the landing checks (A8)", Remedy: "se land"})
		if code != 2 || out != "" || errOut != "refused: --no-verify skips the landing checks (A8); remedy: se land\n" {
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
		if c := h.Caller(map[string]string{"SE_CHAT_ID": "f933"}); c != (sio.Caller{Chat: "f933", By: "agent"}) {
			t.Fatalf("with a chat: %+v", c)
		}
		for _, env := range []map[string]string{nil, {"SE_CHAT_ID": ""}, {"SE_CALLER": "agent"}} {
			if c := h.Caller(env); c != (sio.Caller{By: "person"}) {
				t.Fatalf("%v: %+v", env, c)
			}
		}
	})
	t.Run("caller: the session start makes every later shell call of the agent carry the chat", func(t *testing.T) {
		r := make(t)
		p := r.dir + "/env.sh"
		for _, chat := range []string{"f933a41e-384d-426c-a5bc-87fbf7a7e607", "it's"} {
			if err := r.h.SetCaller(chat, map[string]string{"CLAUDE_ENV_FILE": p}); err != nil {
				t.Fatal(err)
			}
		}
		want := "export SE_CHAT_ID=f933a41e-384d-426c-a5bc-87fbf7a7e607\nexport SE_CHAT_ID='it'\\''s'\n"
		if got := r.envFile(p); got != want {
			t.Fatalf("env file %q, want %q", got, want)
		}
		if err := r.h.SetCaller("c1", map[string]string{}); err != nil {
			t.Fatalf("no env file: %v", err)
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
}

func TestFake(t *testing.T) {
	suite(t, func(t *testing.T) rig {
		f := NewFake(recorded(t))
		return rig{f, func(chat string, l []string) { f.Transcripts[chat] = l }, "/harness", func(p string) string { return f.EnvFiles[p] }}
	})
}

func TestReal(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	suite(t, func(t *testing.T) rig {
		d := t.TempDir()
		return rig{Real{TranscriptDir: d}, func(chat string, l []string) {
			s := ""
			for _, x := range l {
				s += x + "\n"
			}
			if err := os.WriteFile(filepath.Join(d, chat+".jsonl"), []byte(s), 0o644); err != nil {
				t.Fatal(err)
			}
		}, t.TempDir(), func(p string) string {
			b, _ := os.ReadFile(p)
			return string(b)
		}}
	})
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
