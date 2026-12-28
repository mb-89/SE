// Package harness is the harness I/O module (C39): hook events in, hook answers out, transcripts. Real is the
// Claude Code adapter. Fake holds the events recorded from the real harness (se/tests/events/) and records each
// answer; it reads and answers through the same adapter.
package harness

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
)

var (
	// ErrUnknown: the payload is in no dialect SE reads. The caller allows and logs it (C29).
	ErrUnknown = errors.New("unknown hook payload")
	// ErrNoTranscript: the chat has no transcript (C31).
	ErrNoTranscript = errors.New("no session log; check the harness log setting")
	// ErrNoExport: Copilot writes no OpenTelemetry file export (C31, C39 error 2).
	ErrNoExport = errors.New("no session log: no Copilot OpenTelemetry file export (" + exportVar + " names no file); check the harness log setting")
)

// exportVar names the JSON-lines file of Copilot CLI's OpenTelemetry file export. Setting it turns the export on
// and selects the file exporter (GitHub Docs, "OpenTelemetry reference" for Copilot, read 9 Dec 2026). There is
// no default file.
const exportVar = "COPILOT_OTEL_FILE_EXPORTER_PATH"

// kinds maps a Claude Code hook event name to SE's kind.
func kinds() map[string]string {
	return map[string]string{
		"UserPromptExpansion": "typed-command",
		"UserPromptSubmit":    "prompt",
		"PreToolUse":          "pre-tool",
		"PostToolUse":         "post-tool",
		"SessionStart":        "session-start",
		"PreCompact":          "pre-compact",
		"SessionEnd":          "session-end",
		"Stop":                "agent-end", // the agent finished its answer (CR-13 #15): the step log (C11)
	}
}

// name gives the Claude Code hook event name of SE's kind.
func name(kind string) string {
	for n, k := range kinds() {
		if k == kind {
			return n
		}
	}
	return ""
}

// parse reads a Claude Code hook payload.
func parse(stdin []byte) (sio.Event, error) {
	ev := sio.Event{Dialect: "claude", Kind: "unknown", Raw: stdin}
	var m struct {
		Session   string          `json:"session_id"`
		Cwd       string          `json:"cwd"`
		Path      string          `json:"transcript_path"`
		Hook      string          `json:"hook_event_name"`
		Command   string          `json:"command_name"`
		CmdArgs   string          `json:"command_args"`
		Prompt    string          `json:"prompt"`
		Tool      string          `json:"tool_name"`
		ToolInput json.RawMessage `json:"tool_input"`
		Reason    string          `json:"reason"`
	}
	if err := json.Unmarshal(stdin, &m); err != nil {
		return ev, ErrUnknown
	}
	k, ok := kinds()[m.Hook]
	if m.Hook == "PostToolUseFailure" { // the end of a call whose tool failed: a shell line that gives an error did its work all the same
		k, ok = "post-tool", true
	}
	if !ok || (k == "pre-tool" || k == "post-tool") && m.Tool == "" {
		return ev, ErrUnknown
	}
	ev.Kind, ev.Chat, ev.Cwd, ev.Transcript = k, m.Session, m.Cwd, m.Path
	switch k {
	case "typed-command":
		ev.Name, ev.Args = m.Command, m.CmdArgs
	case "prompt":
		ev.Args = m.Prompt
	case "pre-tool", "post-tool":
		ev.Name, ev.Args = m.Tool, string(m.ToolInput)
	case "session-end":
		ev.Args = m.Reason
	}
	return ev, nil
}

// answer gives the Claude Code form: a block is exit 0 with {"decision":"block","reason":…} on stdout; a refusal is
// exit 2 with the reason on stderr; otherwise exit 0 and the
// context on stdout. Claude Code passes plain stdout of a tool event only to the transcript view, so the context
// of a tool event goes to the agent as JSON `hookSpecificOutput.additionalContext` (C43).
func answer(a sio.Answer) (int, string, string) {
	if a.Block { // a typed command's answer: shown to the person, no model turn (AB6 T4, SP7 t7 and t12)
		return 0, encode(map[string]any{"decision": "block", "reason": a.Reason}), ""
	}
	if a.Refuse {
		msg := a.Reason
		if a.Remedy != "" {
			msg += "; remedy: " + a.Remedy
		}
		return 2, "", msg + "\n"
	}
	if a.Notice != "" { // a line for the person (AB1.3 I6): JSON on any event, the context as additionalContext
		out := map[string]any{"systemMessage": a.Notice}
		if spec := specific(a); len(spec) > 1 {
			out["hookSpecificOutput"] = spec
		}
		return 0, encode(out), ""
	}
	if a.Context == "" && a.Input == "" || a.Event != "pre-tool" && a.Event != "post-tool" {
		return 0, a.Context, ""
	}
	return 0, encode(map[string]any{"hookSpecificOutput": specific(a)}), ""
}

// specific gives what the answer has for its event: the context for the agent, and the new input of a call.
func specific(a sio.Answer) map[string]any {
	spec := map[string]any{"hookEventName": name(a.Event)}
	if a.Context != "" {
		spec["additionalContext"] = a.Context
	}
	if a.Input != "" && a.Event == "pre-tool" {
		spec["updatedInput"] = json.RawMessage(a.Input)
	}
	return spec
}

// encode gives the hook JSON of v on one line, with no HTML escapes.
func encode(v any) string {
	var out strings.Builder
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
	return out.String()
}

// chatVar names the chat of a call of se: se sets it from its option --chat, which the door puts after each se in
// a shell call of the agent (C39 caller, CR-13 #815).
const chatVar = "SE_CHAT"

// door gives the input of the agent's shell call of a pre-tool Bash event with the command cmd in place of its own,
// the other fields as they are. No chat, not a shell call, or cmd the call's own command: "" (no rewrite). The
// answer sets no permission decision: the person's rules of the harness stay in force. Copilot's preToolUse hook
// cannot change a call: ErrNoRewrite.
func door(ev sio.Event, cmd string) (string, error) {
	var in map[string]any
	if ev.Kind != "pre-tool" || ev.Name != "Bash" || ev.Chat == "" || json.Unmarshal([]byte(ev.Args), &in) != nil {
		return "", nil
	}
	old, ok := in["command"].(string)
	switch {
	case !ok:
		return "", nil
	case ev.Dialect == "copilot":
		return "", sio.ErrNoRewrite
	case cmd == old:
		return "", nil
	}
	in["command"] = cmd
	return strings.TrimSpace(encode(in)), nil
}

// WithChat gives env with the chat named: a call of se in it is the agent's.
func WithChat(env map[string]string, chat string) map[string]string {
	out := map[string]string{chatVar: chat}
	for k, v := range env {
		if k != chatVar {
			out[k] = v
		}
	}
	return out
}

// depthVar is the Claude Code setting of the subagent spawn depth; unset counts as 1 (C39).
const depthVar = "CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH"

// SessionVar names the session to a program that Claude Code starts, such as the MCP server.
const SessionVar = "CLAUDE_CODE_SESSION_ID"

// caller gives who made a CLI call: a call with the chat variable is the agent's, and so is one that a session started with no chat
// (Within): the hook that names the chat is not installed in every session. Any other is the person's.
func caller(env map[string]string) sio.Caller {
	if c := env[chatVar]; c != "" {
		return sio.Caller{Chat: c, By: "agent"}
	}
	if slices.ContainsFunc(sio.Marks(), func(n string) bool { return env[n] != "" }) || env[sio.Spawned] != "" && !editor(env) {
		return sio.Caller{By: "agent", Within: true}
	}
	return sio.Caller{By: "person"}
}

// editor says whether the variables are those of a terminal in an editor that has an extension of Claude Code: VS Code and the
// programs made from it, or one of JetBrains. A tmux in it has a TERM_PROGRAM of its own, and keeps the other variables of VS Code. The hook of Git
// (guard/hook.sh) asks the same.
func editor(env map[string]string) bool {
	return env["TERM_PROGRAM"] == "vscode" || strings.HasPrefix(env["TERMINAL_EMULATOR"], "JetBrains") ||
		slices.ContainsFunc([]string{"VSCODE_INJECTION", "VSCODE_IPC_HOOK_CLI", "VSCODE_GIT_IPC_HANDLE"}, func(n string) bool { return env[n] != "" })
}

// spawnDepth gives the spawn depth: the setting's whole number, else 1.
func spawnDepth(env map[string]string) (int, string) {
	if d, err := strconv.Atoi(env[depthVar]); err == nil && d >= 0 {
		return d, depthVar
	}
	return 1, depthVar
}

// version gives the `version` field of the newest transcript entry that has one (Claude Code), or "".
func version(entries []string) string {
	for i := len(entries) - 1; i >= 0; i-- {
		var e struct {
			Version string `json:"version"`
		}
		if json.Unmarshal([]byte(entries[i]), &e) == nil && e.Version != "" {
			return e.Version
		}
	}
	return ""
}

// configVar names the folder of Claude Code's own files when it is not ~/.claude.
const configVar = "CLAUDE_CONFIG_DIR"

// folders gives Claude Code's own folders under env: CLAUDE_CONFIG_DIR when set, and ~/.claude.
func folders(env map[string]string) []string {
	var out []string
	if c := env[configVar]; c != "" {
		out = append(out, c)
	}
	if h := sio.Home(env); h != "" {
		out = append(out, filepath.Join(h, ".claude"))
	}
	return out
}

// dialect holds the calls that Real and Fake answer alike, through the Claude Code adapter.
type dialect struct{}

func (dialect) Event(stdin []byte) (sio.Event, error)   { return parse(stdin) }
func (dialect) Caller(env map[string]string) sio.Caller { return caller(env) }
func (dialect) Starter(env map[string]string) string {
	return cmp.Or(env[chatVar], env[SessionVar])
}
func (dialect) Door(ev sio.Event, cmd string) (string, error)  { return door(ev, cmd) }
func (dialect) SpawnDepth(env map[string]string) (int, string) { return spawnDepth(env) }
func (dialect) Folders(env map[string]string) []string         { return folders(env) }

// Real is the Claude Code adapter of the repository with the top folder Root (absolute). Config is Claude Code's
// folder (~/.claude); the transcripts of a project are <Config>/projects/<folder>/<chat>.jsonl (C39).
type Real struct {
	dialect
	Root, Config string
}

// NewReal gives the adapter of the repository root under the environment env.
func NewReal(root string, env map[string]string) Real {
	c := env[configVar]
	if h := sio.Home(env); c == "" && h != "" {
		c = filepath.Join(h, ".claude")
	}
	return Real{Root: root, Config: c}
}

// unsafe are the characters Claude Code replaces with "-" when it names the folder of a project.
var unsafe = regexp.MustCompile(`[^a-zA-Z0-9]`)

// ProjectFolder is the folder name Claude Code gives the transcripts of the project in the folder root.
func ProjectFolder(root string) string { return unsafe.ReplaceAllString(root, "-") }

// folders are the folders that hold the project's transcripts: the folder of the transcript a hook event named,
// and the project's folder under Config.
func (r Real) folders(at string) []string {
	var out []string
	if at != "" {
		out = append(out, filepath.Dir(at))
	}
	if r.Config != "" && r.Root != "" {
		out = append(out, filepath.Join(r.Config, "projects", ProjectFolder(r.Root)))
	}
	return out
}

func (Real) Answer(a sio.Answer) (int, string, string) { return answer(a) }

func (Real) Export(env map[string]string) (string, error) {
	p := env[exportVar]
	if fi, err := os.Stat(p); p == "" || err != nil || !fi.Mode().IsRegular() {
		return "", ErrNoExport
	}
	return p, nil
}

// envFileVar names the file where a Claude Code session-start hook puts the variables of the agent's shell
// (Claude Code docs, "Hooks reference", SessionStart: CLAUDE_ENV_FILE).
const envFileVar = "CLAUDE_ENV_FILE"

// pathLine is the line that puts dir first on the PATH of a shell.
func pathLine(dir string) string { return `export PATH="` + dir + `:$PATH"` }

// Path appends the export line to the file CLAUDE_ENV_FILE names.
func (Real) Path(env map[string]string, dir string) error {
	p := env[envFileVar]
	if p == "" {
		return sio.ErrNoEnvFile
	}
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.WriteString(pathLine(dir) + "\n")
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// WorkFolders reads permissions.additionalDirectories of Claude Code's settings files: the project's
// (.claude/settings.json and settings.local.json under Root) and the person's (settings.json under Config). A
// relative folder is under Root; ~/ is the home folder of env. A file that is missing or no JSON adds none. The
// folders of --add-dir and /add-dir for one session reach no hook: Claude Code does not name them (#2943).
func (r Real) WorkFolders(env map[string]string) []string {
	var files []string
	if r.Root != "" {
		files = append(files, filepath.Join(r.Root, ".claude", "settings.json"), filepath.Join(r.Root, ".claude", "settings.local.json"))
	}
	if r.Config != "" {
		files = append(files, filepath.Join(r.Config, "settings.json"))
	}
	var out []string
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		out = append(out, workFolders(b, r.Root, sio.Home(env))...)
	}
	return out
}

// workFolders gives the folders of permissions.additionalDirectories in the settings file b: absolute, a relative
// one under root, ~/ under home.
func workFolders(b []byte, root, home string) []string {
	var s struct {
		Permissions struct {
			AdditionalDirectories []string `json:"additionalDirectories"`
		} `json:"permissions"`
	}
	if json.Unmarshal(b, &s) != nil {
		return nil
	}
	var out []string
	for _, d := range s.Permissions.AdditionalDirectories {
		switch rest, ok := strings.CutPrefix(d, "~/"); {
		case d == "":
		case ok && home != "":
			out = append(out, filepath.Join(home, rest))
		case ok:
		case filepath.IsAbs(d):
			out = append(out, filepath.Clean(d))
		case strings.HasPrefix(d, "/"): // Windows: a folder from the top of the drive of the project
			out = append(out, filepath.Join(filepath.VolumeName(root)+string(filepath.Separator), d))
		case root != "":
			out = append(out, filepath.Join(root, d))
		}
	}
	return out
}

// agentVar names the program that runs the agent, with its version: "claude-code_2-1-341_harness".
const agentVar = "AI_AGENT"

// named gives the version in agentVar, or "".
func named(env map[string]string) string {
	if p := strings.Split(env[agentVar], "_"); len(p) > 1 && p[0] == "claude-code" {
		return strings.ReplaceAll(p[1], "-", ".")
	}
	return ""
}

// Version reads the transcript the event named, else the chat's transcript in the project folder; a chat that starts
// has no entry yet, so its environment says it.
func (r Real) Version(env map[string]string, chat, at string) string {
	if v, err := newest(at); err == nil {
		return v
	}
	for _, d := range r.folders("") {
		if v, err := newest(filepath.Join(d, chat+".jsonl")); err == nil && chat != "" {
			return v
		}
	}
	return named(env)
}

// marksFrom is the first version of Claude Code that sets one of the marks of a session (sio.Marks) in the shell of the agent.
const marksFrom = "2.1.132"

// Unmarked says whether the version is older than that: a program that such an agent starts cannot tell it from the person.
func Unmarked(version string) bool {
	part := func(v string) (out [3]int) {
		_, _ = fmt.Sscanf(v, "%d.%d.%d", &out[0], &out[1], &out[2])
		return out
	}
	v, from := part(version), part(marksFrom)
	return v != [3]int{} && slices.Compare(v[:], from[:]) < 0
}

// tail is the part of a transcript that newest reads first, in bytes.
const tail = 64 << 10

// newest gives the version in the transcript file p. The harness writes it in nearly every entry, so the search starts
// at the end of the file, which may be long, and takes a longer part only when the part before names none.
func newest(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	size, err := f.Seek(0, io.SeekEnd)
	if err != nil {
		return "", err
	}
	for n := int64(tail); ; n *= 8 {
		b := make([]byte, min(n, size))
		if _, err := f.ReadAt(b, size-int64(len(b))); err != nil && err != io.EOF {
			return "", err
		}
		text := string(b)
		if n < size {
			_, text, _ = strings.Cut(text, "\n") // the first line may be a part of an entry
		}
		if v := version(lines(text)); v != "" || n >= size {
			return v, nil
		}
	}
}

func (r Real) Transcript(chat string) ([]string, error) {
	for _, d := range r.folders("") {
		if b, err := os.ReadFile(filepath.Join(d, chat+".jsonl")); err == nil && chat != "" {
			return lines(string(b)), nil
		}
	}
	return nil, ErrNoTranscript
}

func (r Real) Transcripts(since time.Time, at string) (map[string][]string, error) {
	all := map[string][]string{}
	for _, d := range r.folders(at) {
		for _, n := range chatFiles(d) {
			rel, _ := filepath.Rel(d, strings.TrimSuffix(n, ".jsonl"))
			chat := strings.Replace(filepath.ToSlash(rel), "/subagents/", "/", 1)
			if _, ok := all[chat]; ok {
				continue
			}
			if fi, err := os.Stat(n); err != nil || fi.ModTime().Before(since) {
				continue // not written since then: it holds no entry to keep, and is not opened
			}
			if b, err := os.ReadFile(n); err == nil {
				all[chat] = lines(string(b))
			}
		}
	}
	return after(all, since)
}

// chatFiles gives the transcripts in the project folder d: one per session, and those of its subagents in
// <session>/subagents, at any depth.
func chatFiles(d string) []string {
	names, _ := filepath.Glob(filepath.Join(d, "*.jsonl"))
	folders, _ := filepath.Glob(filepath.Join(d, "*", "subagents"))
	for _, f := range folders {
		_ = filepath.WalkDir(f, func(p string, e fs.DirEntry, err error) error {
			if err == nil && !e.IsDir() && strings.HasPrefix(e.Name(), "agent-") && strings.HasSuffix(p, ".jsonl") {
				names = append(names, p)
			}
			return nil
		})
	}
	return names
}

// after keeps the entries at or after since of each chat, and the chats with one; an entry with no time (or one
// that is not JSON) stays with its chat. A chat with no entry that has a time is kept whole: its time is not known,
// and the reader names what it cannot read (UC9 f1). None left: ErrNoTranscript.
func after(all map[string][]string, since time.Time) (map[string][]string, error) {
	out := map[string][]string{}
	for chat, ls := range all {
		var kept []string
		recent, timed := false, false
		for _, l := range ls {
			var e struct {
				Timestamp time.Time `json:"timestamp"`
			}
			switch {
			case json.Unmarshal([]byte(l), &e) != nil || e.Timestamp.IsZero():
				kept = append(kept, l)
			case !e.Timestamp.Before(since):
				kept, recent, timed = append(kept, l), true, true
			default:
				timed = true
			}
		}
		if recent || !timed && len(kept) > 0 {
			out[chat] = kept
		}
	}
	if len(out) == 0 {
		return nil, ErrNoTranscript
	}
	return out, nil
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
// ("UserPromptExpansion", "PreToolUse.Bash"). Chats holds the transcript of each chat of the project; Answers every
// answer SE gave; Exports the files of Copilot's OpenTelemetry
// export that exist.
type Fake struct {
	dialect
	Recorded map[string][]byte
	Chats    map[string][]string
	Answers  []sio.Answer
	Exports  map[string]bool
	EnvFiles map[string][]string // the lines Path wrote, by file
	Work     []string            // the working folders the person added to the session (WorkFolders)
	mu       sync.Mutex          // held while Answers or EnvFiles grows: two hooks may come at the same time
}

// WorkFolders gives Work.
func (f *Fake) WorkFolders(map[string]string) []string { return f.Work }

func NewFake(recorded map[string][]byte) *Fake {
	return &Fake{Recorded: recorded, Chats: map[string][]string{}, Exports: map[string]bool{}, EnvFiles: map[string][]string{}}
}

// Path keeps the export line under the file CLAUDE_ENV_FILE names.
func (f *Fake) Path(env map[string]string, dir string) error {
	p := env[envFileVar]
	if p == "" {
		return sio.ErrNoEnvFile
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.EnvFiles[p] = append(f.EnvFiles[p], pathLine(dir))
	return nil
}

func (f *Fake) Export(env map[string]string) (string, error) {
	if p := env[exportVar]; f.Exports[p] {
		return p, nil
	}
	return "", ErrNoExport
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
	return slices.Sorted(maps.Keys(f.Recorded))
}

func (f *Fake) Answer(a sio.Answer) (int, string, string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Answers = append(f.Answers, a)
	return answer(a)
}

func (f *Fake) Version(env map[string]string, chat, _ string) string {
	return cmp.Or(version(f.Chats[chat]), named(env))
}

func (f *Fake) Transcript(chat string) ([]string, error) {
	t, ok := f.Chats[chat]
	if !ok {
		return nil, ErrNoTranscript
	}
	return t, nil
}

// Transcripts gives the chats since the time; the fake holds the project's chats only.
func (f *Fake) Transcripts(since time.Time, _ string) (map[string][]string, error) {
	return after(f.Chats, since)
}
