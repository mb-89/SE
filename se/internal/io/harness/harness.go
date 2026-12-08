// Package harness is the harness I/O module (C39): hook events in, hook answers out, transcripts. Real is the
// Claude Code adapter. Fake holds the events recorded from the real harness (se/tests/events/) and records each
// answer; it reads and answers through the same adapter.
package harness

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	sio "se/internal/io"
)

var (
	// ErrUnknown: the payload is in no dialect SE reads. The caller allows and logs it (C29).
	ErrUnknown = errors.New("unknown hook payload")
	// ErrNoTranscript: the chat has no transcript (C31).
	ErrNoTranscript = errors.New("no session log; check the harness log setting")
)

// kinds maps a Claude Code hook event name to SE's kind.
var kinds = map[string]string{
	"UserPromptExpansion": "typed-command",
	"UserPromptSubmit":    "prompt",
	"PreToolUse":          "pre-tool",
	"PostToolUse":         "post-tool",
	"SessionStart":        "session-start",
	"PreCompact":          "pre-compact",
}

// names maps SE's kind back to the Claude Code hook event name.
var names = func() map[string]string {
	m := map[string]string{}
	for n, k := range kinds {
		m[k] = n
	}
	return m
}()

// parse reads a Claude Code hook payload.
func parse(stdin []byte) (sio.Event, error) {
	ev := sio.Event{Dialect: "claude", Kind: "unknown", Raw: stdin}
	var m struct {
		Session   string          `json:"session_id"`
		Cwd       string          `json:"cwd"`
		Hook      string          `json:"hook_event_name"`
		Command   string          `json:"command_name"`
		CmdArgs   string          `json:"command_args"`
		Prompt    string          `json:"prompt"`
		Tool      string          `json:"tool_name"`
		ToolInput json.RawMessage `json:"tool_input"`
	}
	if err := json.Unmarshal(stdin, &m); err != nil {
		return ev, ErrUnknown
	}
	k, ok := kinds[m.Hook]
	if !ok || (k == "pre-tool" || k == "post-tool") && m.Tool == "" {
		return ev, ErrUnknown
	}
	ev.Kind, ev.Chat, ev.Cwd = k, m.Session, m.Cwd
	switch k {
	case "typed-command":
		ev.Name, ev.Args = m.Command, m.CmdArgs
	case "prompt":
		ev.Args = m.Prompt
	case "pre-tool", "post-tool":
		ev.Name, ev.Args = m.Tool, string(m.ToolInput)
	}
	return ev, nil
}

// answer gives the Claude Code form: a refusal is exit 2 with the reason on stderr; otherwise exit 0 and the
// context on stdout. Claude Code passes plain stdout of a tool event only to the transcript view, so the context
// of a tool event goes to the agent as JSON `hookSpecificOutput.additionalContext` (C43).
func answer(a sio.Answer) (int, string, string) {
	if a.Refuse {
		msg := a.Reason
		if a.Remedy != "" {
			msg += "; remedy: " + a.Remedy
		}
		return 2, "", msg + "\n"
	}
	if a.Context == "" || a.Event != "pre-tool" && a.Event != "post-tool" {
		return 0, a.Context, ""
	}
	var out strings.Builder
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(map[string]any{"hookSpecificOutput": map[string]string{
		"hookEventName": names[a.Event], "additionalContext": a.Context}})
	return 0, out.String(), ""
}

// chatVar names the chat of an agent's shell call: SE's SessionStart hook writes it to the file that
// CLAUDE_ENV_FILE names (SetCaller), and Claude Code sets it in every shell call of the agent (C39).
const chatVar = "SE_CHAT_ID"

// envVar names the file of the variables that Claude Code sets in every shell call of the agent of the session
// (shell lines; SessionStart hooks have it).
const envVar = "CLAUDE_ENV_FILE"

// setCaller appends the line that sets the chat variable to the env file with write; with no env file, nothing.
func setCaller(chat string, env map[string]string, write func(path, line string) error) error {
	if p := env[envVar]; p != "" && chat != "" {
		return write(p, "export "+chatVar+"="+quote(chat)+"\n")
	}
	return nil
}

// quote gives s as one shell word: as it is when it has only safe characters, else in single quotes.
func quote(s string) string {
	if strings.Trim(s, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_.") == "" {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// depthVar is the Claude Code setting of the subagent spawn depth; unset counts as 1 (C39).
const depthVar = "CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH"

// caller gives who made a CLI call: a call with the chat variable is the agent's, any other the person's.
func caller(env map[string]string) sio.Caller {
	if c := env[chatVar]; c != "" {
		return sio.Caller{Chat: c, By: "agent"}
	}
	return sio.Caller{By: "person"}
}

// spawnDepth gives the spawn depth: the setting's whole number, else 1.
func spawnDepth(env map[string]string) (int, string) {
	if d, err := strconv.Atoi(env[depthVar]); err == nil && d >= 0 {
		return d, depthVar
	}
	return 1, depthVar
}

// Real is the Claude Code adapter. Transcripts are <TranscriptDir>/<chat>.jsonl.
type Real struct{ TranscriptDir string }

func (Real) Event(stdin []byte) (sio.Event, error)     { return parse(stdin) }
func (Real) Answer(a sio.Answer) (int, string, string) { return answer(a) }
func (Real) Caller(env map[string]string) sio.Caller   { return caller(env) }
func (Real) SetCaller(chat string, env map[string]string) error {
	return setCaller(chat, env, func(p, line string) error {
		f, err := os.OpenFile(p, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o600)
		if err != nil {
			return err
		}
		_, err = f.WriteString(line)
		return errors.Join(err, f.Close())
	})
}
func (Real) SpawnDepth(env map[string]string) (int, string) {
	return spawnDepth(env)
}

func (r Real) Transcript(chat string) ([]string, error) {
	if r.TranscriptDir == "" {
		return nil, ErrNoTranscript
	}
	b, err := os.ReadFile(filepath.Join(r.TranscriptDir, chat+".jsonl"))
	if err != nil {
		return nil, ErrNoTranscript
	}
	return lines(string(b)), nil
}

func lines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if strings.TrimSpace(l) != "" {
			out = append(out, l)
		}
	}
	return out
}

// Fake is the harness of a test. Recorded holds the recorded events by file name without ".json"
// ("UserPromptExpansion", "PreToolUse.Bash"). Answers holds every answer SE gave; EnvFiles the env files SE wrote
// (path to text).
type Fake struct {
	Recorded    map[string][]byte
	Transcripts map[string][]string
	Answers     []sio.Answer
	EnvFiles    map[string]string
}

func NewFake(recorded map[string][]byte) *Fake {
	return &Fake{Recorded: recorded, Transcripts: map[string][]string{}, EnvFiles: map[string]string{}}
}

// Load reads the recorded events of one dialect folder through a files module.
func Load(f sio.Files, dir string) (map[string][]byte, error) {
	names, err := f.List(dir)
	if err != nil {
		return nil, fmt.Errorf("recorded events in %s: %w", dir, err)
	}
	out := map[string][]byte{}
	for _, n := range names {
		if !strings.HasSuffix(n, ".json") {
			continue
		}
		b, err := f.Read(dir + "/" + n)
		if err != nil {
			return nil, err
		}
		out[strings.TrimSuffix(n, ".json")] = b
	}
	return out, nil
}

// Make builds the stdin of a hook event: the recorded event of that name (and tool, if fields name one), with
// fields set over it. With no recording, the fields alone.
func (f *Fake) Make(name string, fields map[string]any) ([]byte, error) {
	ev := map[string]any{}
	keys := []string{name}
	if tool, ok := fields["tool_name"].(string); ok {
		keys = append([]string{name + "." + tool}, keys...)
	}
	for _, k := range keys {
		if b, ok := f.Recorded[k]; ok {
			if err := json.Unmarshal(b, &ev); err != nil {
				return nil, fmt.Errorf("recorded event %s: %w", k, err)
			}
			break
		}
	}
	for k, v := range fields {
		ev[k] = v
	}
	if _, ok := ev["hook_event_name"]; !ok {
		ev["hook_event_name"] = name
	}
	return json.Marshal(ev)
}

// Names lists the recorded events.
func (f *Fake) Names() []string {
	var out []string
	for k := range f.Recorded {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (f *Fake) Event(stdin []byte) (sio.Event, error) { return parse(stdin) }

func (f *Fake) Answer(a sio.Answer) (int, string, string) {
	f.Answers = append(f.Answers, a)
	return answer(a)
}

func (f *Fake) Caller(env map[string]string) sio.Caller { return caller(env) }
func (f *Fake) SetCaller(chat string, env map[string]string) error {
	return setCaller(chat, env, func(p, line string) error {
		f.EnvFiles[p] += line
		return nil
	})
}
func (f *Fake) SpawnDepth(env map[string]string) (int, string) { return spawnDepth(env) }

func (f *Fake) Transcript(chat string) ([]string, error) {
	t, ok := f.Transcripts[chat]
	if !ok {
		return nil, ErrNoTranscript
	}
	return t, nil
}
