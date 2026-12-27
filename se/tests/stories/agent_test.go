package stories

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/io/harness"
)

// Turn is one turn of a walk: what the person says, and what the recorded agent does then; or a command that the person
// runs: in a walk with an agent a line of the shell in the project's folder, else one command. Older: this release is the installed one before the command, as on a machine set up earlier.
// The command "session" opens an agent session in the person's folder until SE knows what is new.
// Newer: the clone that SE was installed from has a newer version to take. In: the person opens a new session for this
// turn, in this folder below the one of the walk.
type Turn struct {
	Person string `json:"person"`
	In     string `json:"in,omitempty"`
	Run    string `json:"run,omitempty"`
	Older  string `json:"older,omitempty"`
	Newer  bool   `json:"newer,omitempty"`
	// From: who sent the words, as the record of the session names them ("peer": another session); none: the person.
	// In the words and the acts {number} is the number of the last question of SE, and {question} is that question.
	From  string `json:"from,omitempty"`
	Agent []Act  `json:"agent"`
}

// Act is one act of the agent: words, or a call of a tool. Fails says that the call is refused, and the agent goes on.
type Act struct {
	Says  string         `json:"says,omitempty"`
	Tool  string         `json:"tool,omitempty"`
	Input map[string]any `json:"input,omitempty"`
	Fails bool           `json:"fails,omitempty"`
}

// Event is what a case can look at: who did it (a turn's number, from 1), its kind, and its text.
type Event struct {
	Turn int
	Kind string // "given" (SE gives the agent), "says", "call" (an se command as `se <name> <args>`, or another tool), "answer", "ran" (what a command of the person prints)
	Text string
}

// Agent works in a folder for a person. Say gives it the person's words, and it works until it waits for the person.
type Agent interface {
	Say(t testing.TB, turn int, words string)
	Open(t testing.TB, turn int, dir string) // ends the session, and opens a new one in dir with the same log
	End(t testing.TB)
	Log() []Event
}

// standIn plays Claude Code with a recorded agent.
type standIn struct {
	m     *Machine
	dir   string
	turns []Turn
	chat  string
	log   []Event
	hooks map[string][]group
	mcp   *mcp            // SE's server
	more  map[string]*mcp // the other servers, by name
}

// record is the file of the session's record.
func (a *standIn) record() string {
	return filepath.Join(a.m.Home, ".claude", "projects", harness.ProjectFolder(a.dir), a.chat+".jsonl")
}

// write adds a row to the record of the session, as Claude Code writes it.
func (a *standIn) write(t testing.TB, r map[string]any) {
	t.Helper()
	r["sessionId"], r["timestamp"] = a.chat, time.Now().UTC().Format(time.RFC3339Nano)
	b, err := json.Marshal(r)
	if err = errors.Join(err, os.MkdirAll(filepath.Dir(a.record()), 0o755)); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(a.record(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.Write(append(b, '\n'))
	if err = errors.Join(err, f.Close()); err != nil {
		t.Fatal(err)
	}
}

// spoken gives the content of a message with one block.
func spoken(role, kind, field, text string) map[string]any {
	return map[string]any{"role": role, "content": []any{map[string]any{"type": kind, field: text}}}
}

// server is an MCP server as a manifest names it.
type server struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

// servers gives the MCP servers of a session in dir beside SE's own: those of the machine, and those of the project's .mcp.json.
func (m *Machine) servers(t testing.TB, dir string) map[string]server {
	t.Helper()
	all := maps.Clone(m.Servers)
	b, err := os.ReadFile(filepath.Join(dir, ".mcp.json"))
	if all == nil || errors.Is(err, fs.ErrNotExist) {
		return all
	}
	var project struct {
		Servers map[string]server `json:"mcpServers"`
	}
	if err := errors.Join(err, json.Unmarshal([]byte(strings.ReplaceAll(string(b), "${CLAUDE_PROJECT_DIR:-.}", dir)), &project)); err != nil {
		t.Fatal(err)
	}
	maps.Copy(all, project.Servers)
	return all
}

// group is one entry of hooks.json.
type group struct {
	Matcher string `json:"matcher"`
	Hooks   []struct {
		Type, Command, URL string
		Timeout            int
		Headers            map[string]string
	} `json:"hooks"`
}

// answer is what a hook answers, in the forms of Claude Code that SE uses.
type answer struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
	Specific struct {
		Context  string         `json:"additionalContext"`
		Decision string         `json:"permissionDecision"`
		Reason   string         `json:"permissionDecisionReason"`
		Input    map[string]any `json:"updatedInput"`
	} `json:"hookSpecificOutput"`
}

func newStandIn(t testing.TB, m *Machine, dir string, turns []Turn) *standIn {
	t.Helper()
	a := &standIn{m: m, turns: turns}
	var hooks struct {
		Hooks map[string][]group `json:"hooks"`
	}
	if err := m.plugin("hooks/hooks.json", &hooks); err != nil {
		t.Fatal(err)
	}
	a.hooks = hooks.Hooks
	a.open(t, 0, dir)
	return a
}

// open starts a session in dir: its hook, and its servers.
func (a *standIn) open(t testing.TB, turn int, dir string) {
	t.Helper()
	var manifest struct {
		Servers map[string]server `json:"mcpServers"`
	}
	if err := a.m.plugin(".claude-plugin/plugin.json", &manifest); err != nil {
		t.Fatal(err)
	}
	a.dir, a.chat = dir, fmt.Sprintf("5e55a000-0000-4000-8000-%012d", turn+1)
	a.event(t, turn, "SessionStart", map[string]any{"source": "startup"})
	a.mcp = startMCP(t, a.m, dir, a.chat, manifest.Servers["se"])
	a.more = map[string]*mcp{}
	for name, s := range a.m.servers(t, dir) {
		a.more[name] = startMCP(t, a.m, dir, a.chat, s)
	}
}

func (a *standIn) Open(t testing.TB, turn int, dir string) {
	t.Helper()
	a.close(t, turn-1)
	a.open(t, turn, dir)
}

func (a *standIn) close(t testing.TB, turn int) {
	t.Helper()
	a.mcp.stop()
	for _, s := range a.more {
		s.stop()
	}
	a.event(t, turn, "SessionEnd", map[string]any{"reason": "other"})
}

func (a *standIn) Log() []Event { return a.log }

func (a *standIn) add(turn int, kind, text string) {
	if text != "" {
		a.log = append(a.log, Event{turn, kind, text})
	}
}

// event sends a hook event to each hook of the installed plugin that takes it, as Claude Code does, and gives the
// answers together: the last input, the first refusal, and the context, which also goes to the log.
func (a *standIn) event(t testing.TB, turn int, name string, fields map[string]any) answer {
	t.Helper()
	ev := map[string]any{"hook_event_name": name, "session_id": a.chat, "cwd": a.dir, "transcript_path": a.record()}
	for k, v := range fields {
		ev[k] = v
	}
	body, _ := json.Marshal(ev)
	tool, _ := fields["tool_name"].(string)
	source, _ := fields["source"].(string)
	var all answer
	for _, g := range a.hooks[name] {
		if g.Matcher != "" && !regexp.MustCompile("^("+g.Matcher+")$").MatchString(tool+source) {
			continue
		}
		for _, h := range g.Hooks {
			out, code := "", 0
			if h.Type == "http" {
				out = post(t, h.URL, h.Timeout, h.Headers, body)
			} else {
				words := strings.Fields(h.Command)
				out, code = a.m.Run(t, a.dir, string(body), words...)
			}
			var ans answer
			if json.Unmarshal([]byte(strings.TrimSpace(out)), &ans) != nil {
				ans.Specific.Context = out
			}
			if code == 2 {
				ans.Decision, ans.Reason, ans.Specific.Context = "block", strings.TrimSpace(out), ""
			}
			if ans.Specific.Decision == "deny" {
				ans.Decision, ans.Reason = "block", ans.Specific.Reason
			}
			if ans.Decision == "block" && all.Decision == "" {
				all.Decision, all.Reason = "block", ans.Reason
			}
			if ans.Specific.Input != nil {
				all.Specific.Input = ans.Specific.Input
			}
			a.add(turn, "given", strings.TrimSpace(ans.Specific.Context))
		}
	}
	return all
}

// post sends a hook event over HTTP. In Claude Code a door that does not answer passes; here it is a fault of SE.
func post(t testing.TB, url string, timeout int, headers map[string]string, body []byte) string {
	t.Helper()
	r, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		if !strings.HasPrefix(v, "$") {
			r.Header.Set(k, v)
		}
	}
	// Claude Code waits for the hook's timeout; the few seconds more are for a busy machine. No proxy: the door is here.
	c := http.Client{Timeout: time.Duration(timeout+4) * time.Second, Transport: &http.Transport{}}
	resp, err := c.Do(r)
	if err != nil {
		t.Errorf("the door did not answer: %v", err)
		return ""
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Errorf("the door refused the hook: %s %s", resp.Status, b)
		return ""
	}
	return string(b)
}

func (a *standIn) Say(t testing.TB, turn int, words string) {
	t.Helper()
	words = a.filled(words)
	if name, args, ok := strings.Cut(words, " "); ok && strings.HasPrefix(name, "/") {
		if ans := a.event(t, turn, "UserPromptExpansion", map[string]any{"command_name": name[1:], "command_args": args, "prompt": words}); ans.Decision == "block" {
			a.add(turn, "answer", ans.Reason) // SE answered the typed command itself: no turn of the agent runs
			return
		}
	}
	a.event(t, turn, "UserPromptSubmit", map[string]any{"prompt": words})
	if turn > len(a.turns) {
		t.Fatalf("the walk has no turn %d", turn)
	}
	said := a.turns[turn-1]
	row := map[string]any{"type": "user", "origin": map[string]any{"kind": cmp.Or(said.From, "human")}, "turnOrigin": "human", "promptSource": "sdk", "sentAtMs": time.Now().UnixMilli() + 1, "message": map[string]any{"role": "user", "content": words}}
	a.write(t, row)
	final := ""
	for _, act := range said.Agent {
		if act.Tool == "" {
			act.Says = a.filled(act.Says)
			a.write(t, map[string]any{"type": "assistant", "message": spoken("assistant", "text", "text", act.Says)})
			a.add(turn, "says", act.Says)
			final = act.Says
			continue
		}
		out, refused := a.call(t, turn, act)
		a.add(turn, "answer", out)
		a.write(t, map[string]any{"type": "user", "message": spoken("user", "tool_result", "content", out)})
		if refused != act.Fails {
			t.Fatalf("turn %d, %s %v: refused %v, the walk says %v:\n%s", turn, act.Tool, act.Input, refused, act.Fails, out)
		}
	}
	a.event(t, turn, "Stop", map[string]any{"last_assistant_message": final})
}

// asks finds the question of SE in an answer.
var asks = regexp.MustCompile(`Set \S+ from .* type: yes (\d\d)\. A yes does this and nothing else\.|Is step .* SE keeps your next message as your answer\.`)

// filled gives a text of the walk with the last question of SE, whose number nobody knows before.
func (a *standIn) filled(text string) string {
	question, number := "", ""
	for _, e := range a.log {
		if m := asks.FindStringSubmatch(e.Text); e.Kind == "answer" && m != nil {
			question, number = m[0], m[1]
		}
	}
	return strings.NewReplacer("{question}", question, "{number}", number).Replace(text)
}

// call runs one tool of the agent between its hooks.
func (a *standIn) call(t testing.TB, turn int, act Act) (out string, refused bool) {
	t.Helper()
	a.add(turn, "call", callText(act.Tool, act.Input))
	in := act.Input
	for _, k := range []string{"file_path"} {
		if p, ok := in[k].(string); ok && !filepath.IsAbs(p) {
			in[k] = filepath.Join(a.dir, filepath.FromSlash(p))
		}
	}
	fields := map[string]any{"tool_name": act.Tool, "tool_input": in, "tool_use_id": fmt.Sprintf("toolu_%d", len(a.log))}
	ans := a.event(t, turn, "PreToolUse", fields)
	if ans.Decision == "block" {
		return ans.Reason, true
	}
	if ans.Specific.Input != nil {
		in = ans.Specific.Input
	}
	name, tool, _ := strings.Cut(strings.TrimPrefix(act.Tool, "mcp__"), "__")
	switch {
	case a.more[name] != nil:
		out, refused = a.more[name].call(t, tool, in)
	case strings.HasPrefix(act.Tool, "mcp__plugin_se_se__"):
		out, refused = a.mcp.call(t, strings.TrimPrefix(act.Tool, "mcp__plugin_se_se__"), in)
	case act.Tool == "Bash":
		cmd, _ := in["command"].(string)
		var code int
		out, code = a.m.Run(t, a.dir, "", "sh", "-c", cmd)
		refused = code != 0
	case act.Tool == "Write":
		p, _ := in["file_path"].(string)
		text, _ := in["content"].(string)
		if err := errors.Join(os.MkdirAll(filepath.Dir(p), 0o755), os.WriteFile(p, []byte(text), 0o644)); err != nil {
			t.Fatal(err)
		}
	default:
		t.Fatalf("the stand-in has no tool %s", act.Tool)
	}
	if !refused {
		a.event(t, turn, "PostToolUse", fields)
	}
	return out, refused
}

func (a *standIn) End(t testing.TB) { a.close(t, len(a.turns)+1) }

// callText gives a call as a case reads it: a command of SE is `se <name> <values>`, also when it is a tool of the MCP
// server, so a case does not ask which of the two the agent took.
func callText(tool string, in map[string]any) string {
	if name, ok := strings.CutPrefix(tool, "mcp__plugin_se_se__se_"); ok {
		s := "se " + strings.ReplaceAll(name, "_", " ")
		for _, k := range slices.Sorted(keys(in)) {
			s += " " + fmt.Sprint(in[k])
		}
		return s
	}
	if cmd, ok := in["command"].(string); ok && tool == "Bash" {
		return cmd
	}
	b, _ := json.Marshal(in)
	return tool + " " + string(b)
}

func keys(m map[string]any) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

// mcp is the agent's side of the MCP server of the plugin.
type mcp struct {
	in  io.WriteCloser
	out *bufio.Scanner
	cmd *exec.Cmd
	id  int
}

func startMCP(t testing.TB, m *Machine, dir, chat string, s server) *mcp {
	t.Helper()
	c := exec.Command(m.find(s.Command), s.Args...)
	c.Dir, c.Env = dir, append(slices.Clone(m.Env), "CLAUDE_CODE_SESSION_ID="+chat) // as Claude Code starts it
	in, err := c.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := c.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Start(); err != nil {
		t.Fatalf("the MCP server %s: %v", s.Command, err)
	}
	a := &mcp{in: in, out: bufio.NewScanner(out), cmd: c}
	a.out.Buffer(nil, 16<<20)
	a.ask(t, "initialize", map[string]any{"protocolVersion": "2025-06-18"})
	return a
}

func (s *mcp) ask(t testing.TB, method string, params any) json.RawMessage {
	t.Helper()
	s.id++
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": s.id, "method": method, "params": params})
	if _, err := s.in.Write(append(b, '\n')); err != nil {
		t.Fatalf("%s: %v", method, err)
	}
	for s.out.Scan() {
		var r struct {
			ID     int             `json:"id"`
			Result json.RawMessage `json:"result"`
			Error  json.RawMessage `json:"error"`
		}
		if json.Unmarshal(s.out.Bytes(), &r) == nil && r.ID == s.id {
			if r.Error != nil {
				t.Fatalf("%s %s: %s", method, b, r.Error)
			}
			return r.Result
		}
	}
	t.Fatalf("%s: the MCP server ended", method)
	return nil
}

// Tools gives the names of the tools that the server offers.
func (s *mcp) Tools(t testing.TB) []string {
	t.Helper()
	var l struct{ Tools []struct{ Name string } }
	if err := json.Unmarshal(s.ask(t, "tools/list", map[string]any{}), &l); err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, x := range l.Tools {
		out = append(out, x.Name)
	}
	return out
}

func (s *mcp) call(t testing.TB, name string, args map[string]any) (string, bool) {
	t.Helper()
	var r struct {
		Content []struct{ Text string }
		IsError bool
	}
	if err := json.Unmarshal(s.ask(t, "tools/call", map[string]any{"name": name, "arguments": args}), &r); err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, c := range r.Content {
		out = append(out, c.Text)
	}
	return strings.Join(out, "\n"), r.IsError
}

func (s *mcp) stop() { _ = s.in.Close(); _ = s.cmd.Wait() }
