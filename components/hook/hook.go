// Package hook is SE's session hook: the decisions of one host hook event, which the se binary's
// verb `session-hook` runs in-process after scripts/se_hook.sh, the launcher, found the binary and
// handed it the event (docs/start.md "Kern"). Serve reads the payload, the environment and a few
// files and decides; kern's hook answer, the programs it runs and those it starts detached are
// the World's, so a test answers each in-process.
//
//   - The host (scripts/hosts.sh, read by package hosts): a payload in camelCase is Copilot's and
//     goes on in snake_case; the project is the host's project variable, else the checkout
//     holding the payload's cwd, else the working directory.
//   - SE_HOOK_CORE=off (docs/running.md "Machine-local `~/.se/local.toml`"): no late checkout is
//     started, kern.path is not read and no core is posted to, so every event but Stop and
//     SubagentStop ends quietly and those go to stop-check.
//   - A late checkout (docs/install.md "Cloud sessions"): where the payload's cwd lies inside
//     another git checkout than the project, with an se.toml and no binary named for it yet, the
//     first hook there starts `bootstrap.sh --hook` for it, detached, claimed once per ten
//     minutes; once it has named its binary, the hooks post to that checkout's core.
//   - The claim's heartbeat (docs/settings.md "Workers"): on a PreToolUse in the project or that
//     checkout whose .se/work/beat.yaml is due by its `due` line, `work_tickets.py beat` starts
//     once, detached, its output appended to .se/work/beat.log, claimed by .se/work/beat.claim
//     for ten minutes; before it is due the hook reads that one file and starts nothing.
//   - The template gate (docs/templating.md "Templates"): a PreToolUse the triggers hand on
//     (gate.go) runs `se_templates.py gate`, whose answer wins; where it answers nothing, kern's
//     answer to the same call stands. SE_TEMPLATES_GATE=off skips the template layer only.
//   - The session's own end (components/wrapup): every event but a Stop, a SubagentStop and a
//     PreToolUse the gate answered goes to World.Wrapup in-process, whatever SE_HOOK_CORE says, as
//     it posts to no core: a PostToolUse's issue and session writes go into the session's record,
//     and a SessionEnd runs `se cleanup` as its hook.
//   - kern's answer: the hook posts the event to the core in the project (kern's `hook`), where
//     the session's start named a binary there (.se/.runtime/kern.path); a Stop or SubagentStop
//     no command answers goes to `work_tickets.py stop-check` (docs/fleet.md "Stop hook").
//   - Copilot (docs/copilot.md "What a session costs"): a Stop's payload gets the host field
//     (hosts.Table.PayloadHost), and a stop's advice, a `systemMessage`, goes to stderr with exit
//     code 2, which Copilot shows as a warning.
package hook

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"se/components/hosts"
)

// Unanswered is the exit code kern's hook answers for a Stop no command answered, which sends it
// to stop-check; StopWait is how long a Stop waits for kern, as stop-check may read GitHub.
const (
	Unanswered = 3
	StopWait   = 10 * time.Second
)

// ClaimFor is how long a claim (a late start's, a beat's) holds before it is taken anew.
const ClaimFor = 10 * time.Minute

// Program is one program the hook runs or starts: its arguments, the variables it gets beside
// the hook's own environment, its stdin (Run) or the file it reads as stdin (Start, "" for none),
// the file its output is appended to (Start, "" discards it), and where its stderr goes (Run, nil
// discards it).
type Program struct {
	Argv      []string
	Env       []string
	Stdin     []byte
	StdinFile string
	Append    string
	Stderr    io.Writer
}

// World is what the hook reaches beyond its payload and its files.
type World struct {
	// Env is the hook's environment.
	Env hosts.Lookup
	// Pwd is the working directory.
	Pwd string
	// Home is the user's home, whose .local/bin holds the uv bootstrap.sh installs.
	Home string
	// Now is the clock.
	Now func() time.Time
	// Kern posts the event to the core in root, kern's `hook` verb: with stop, waiting StopWait and
	// answering Unanswered where no command answers. It answers kern's stdout and exit code.
	Kern func(root, event string, payload []byte, stop bool) (string, int)
	// Run runs p and waits: its stdout and exit code; an error where it could not start.
	Run func(p Program) (string, int, error)
	// Start starts p detached and leaves it running.
	Start func(p Program) error
	// Look finds the program name on the search path given, "" where none.
	Look func(name, path string) string
	// Wrapup hands the event to the session's own end (components/wrapup HookEvent): the
	// project, SE's checkout and the payload; nil hands it nothing.
	Wrapup func(event, root, se string, payload []byte)
}

// Request is one hook event: its name, SE's scripts folder (the launcher's own, holding
// hosts.sh and the Python the hook runs) and the host's payload.
type Request struct {
	Event   string
	Scripts string
	Payload []byte
}

// hook is one event being decided.
type hook struct {
	w        World
	r        Request
	table    hosts.Table
	text     string
	host     string
	project  string
	checkout string
	posting  bool
}

// Serve decides one event and answers the hook's exit code, its output on stdout and stderr.
func Serve(w World, r Request, stdout, stderr io.Writer) int {
	h := &hook{w: w, r: r}
	h.table, _ = hosts.Read(filepath.Join(r.Scripts, "hosts.sh"))
	h.text, h.host = h.table.Payload(string(r.Payload), w.Env)
	var data map[string]any
	_ = json.Unmarshal([]byte(h.text), &data)
	cwd, _ := data["cwd"].(string)
	project, from := h.table.Project(w.Env, cwd, w.Pwd)
	h.project = project
	core := true
	if v, set := w.Env("SE_HOOK_CORE"); set && strings.EqualFold(v, "off") {
		core = false
	}
	if core {
		h.checkout = Checkout(cwd)
	}
	switch {
	case from == hosts.FromCwd:
		// No project variable: the session's start ran for the checkout holding the cwd.
		if h.checkout != "" {
			h.project = h.checkout
		}
	case h.checkout != "" && h.checkout != h.project:
		if isFile(runtimeFile(h.checkout, "kern.path")) {
			h.project = h.checkout
		} else {
			h.lateStart()
		}
	}
	h.posting = core && Named(h.project)
	if r.Event == "PreToolUse" {
		h.beat()
	}
	if r.Event == "Stop" || r.Event == "SubagentStop" {
		return h.stop(stdout, stderr)
	}
	if r.Event == "PreToolUse" {
		gateOff := false
		if v, _ := w.Env("SE_TEMPLATES_GATE"); strings.EqualFold(v, "off") {
			gateOff = true
		}
		claims := Claims{}
		if text, err := os.ReadFile(runtimeFile(h.project, "templates-files")); err == nil {
			claims = ReadClaims(string(text))
		}
		if Lists.Gated(ReadCall(Lists, data), gateOff, h.project, claims) {
			said := h.gate()
			if h.posting {
				if heard, _ := w.Kern(h.project, r.Event, []byte(h.text), false); said == "" {
					said = strings.TrimRight(heard, "\n")
				}
			}
			if said != "" {
				fmt.Fprintln(stdout, said)
			}
			return 0
		}
	}
	if w.Wrapup != nil {
		w.Wrapup(r.Event, h.project, filepath.Dir(r.Scripts), []byte(h.text))
	}
	if !h.posting {
		return 0
	}
	out, code := w.Kern(h.project, r.Event, []byte(h.text), false)
	io.WriteString(stdout, out)
	return code
}

// runtimeFile is a file of a checkout's runtime folder, .se/.runtime.
func runtimeFile(root, name string) string { return filepath.Join(root, ".se", ".runtime", name) }

// Named says whether the session's start named an executable binary for root in its kern.path:
// only then does the hook post to root's core.
func Named(root string) bool {
	f, err := os.Open(runtimeFile(root, "kern.path"))
	if err != nil {
		return false
	}
	defer f.Close()
	line, _ := bufio.NewReader(f).ReadString('\n')
	bin := strings.TrimRight(line, "\r\n")
	return bin != "" && executable(bin)
}

func isFile(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.Mode().IsRegular()
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// Checkout is the git checkout holding dir, the first folder up from it with a .git, where it
// holds an se.toml; "" where it holds none or no folder up has a .git. The walk cuts the last
// part after `/` or `\` and stops at the first part, as the hook's shell did.
func Checkout(dir string) string {
	for dir != "" {
		if exists(filepath.Join(dir, ".git")) {
			if isFile(filepath.Join(dir, "se.toml")) {
				return dir
			}
			return ""
		}
		i := strings.LastIndexAny(dir, `/\`)
		if i < 0 {
			return ""
		}
		dir = dir[:i]
	}
	return ""
}

// Claim takes the claim at path where none stands younger than ClaimFor: it removes an old one
// and writes its own, which no other hook writes at the same time.
func Claim(path string, now time.Time) bool {
	if st, err := os.Stat(path); err == nil && now.Sub(st.ModTime()) < ClaimFor {
		return false
	}
	os.Remove(path)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return false
	}
	return f.Close() == nil
}

// path is the search path a program bootstrap.sh installs is found on: ~/.local/bin first.
func (h *hook) path() string {
	given, _ := h.w.Env("PATH")
	return filepath.Join(h.w.Home, ".local", "bin") + string(os.PathListSeparator) + given
}

func (h *hook) script(name string) string { return h.r.Scripts + "/" + name }

// lateStart starts the late checkout's start, claimed: `bootstrap.sh --hook` for it, as
// SessionStart would have, the payload on its stdin.
func (h *hook) lateStart() {
	folder := filepath.Join(h.checkout, ".se", ".runtime")
	if os.MkdirAll(folder, 0o755) != nil || !Claim(filepath.Join(folder, "late-start.claim"), h.w.Now()) {
		return
	}
	given, _ := h.w.Env("PATH")
	bash := h.w.Look("bash", given)
	payload := filepath.Join(folder, "late-start.json")
	if bash == "" || os.WriteFile(payload, []byte(h.text), 0o644) != nil {
		return
	}
	_ = h.w.Start(Program{Argv: []string{bash, h.script("bootstrap.sh"), "--hook"},
		Env: []string{"CLAUDE_PROJECT_DIR=" + h.checkout}, StdinFile: payload})
}

var dueLine = regexp.MustCompile(`^due: ([0-9]+)`)

// Due reads a beat record's `due` line, its last; false where it has none.
func Due(record string) (int64, bool) {
	var due int64
	found := false
	for _, line := range strings.Split(record, "\n") {
		if m := dueLine.FindStringSubmatch(line); m != nil {
			if n, err := strconv.ParseInt(m[1], 10, 64); err == nil {
				due, found = n, true
			}
		}
	}
	return due, found
}

// beat starts the claim's heartbeat in the project and the checkout holding the cwd, each once,
// where its record is due.
func (h *hook) beat() {
	for _, worked := range []string{h.project, h.checkout} {
		if worked == "" {
			continue
		}
		h.beatIn(worked)
		if worked == h.checkout {
			break
		}
	}
}

func (h *hook) beatIn(worked string) {
	work := filepath.Join(worked, ".se", "work")
	record, err := os.ReadFile(filepath.Join(work, "beat.yaml"))
	if err != nil {
		return
	}
	due, ok := Due(string(record))
	if !ok || h.w.Now().Unix() < due || !Claim(filepath.Join(work, "beat.claim"), h.w.Now()) {
		return
	}
	path := h.path()
	uv := h.w.Look("uv", path)
	if uv == "" {
		return
	}
	_ = h.w.Start(Program{Argv: []string{uv, "run", "--no-project", "--python", ">=3.11", "python",
		h.script("work_tickets.py"), "beat", "--worktree", worked}, Env: []string{"PATH=" + path},
		Append: filepath.Join(work, "beat.log")})
}

// gate is the gate's answer for the payload: through uv where bootstrap.sh installs it, without a
// Python download, else python3 at 3.11 or later; without either it passes and says so in the
// project's log, as the gate itself does.
func (h *hook) gate() string {
	script := h.script("se_templates.py")
	path := h.path()
	var argv []string
	if uv := h.w.Look("uv", path); uv != "" {
		argv = []string{uv, "run", "--no-project", "--no-python-downloads", "--python", ">=3.11", "python", script, "gate"}
	} else if python := h.w.Look("python3", path); python != "" && h.recent(python) {
		argv = []string{python, script, "gate"}
	} else {
		folder := filepath.Join(h.project, ".se", ".runtime")
		if os.MkdirAll(folder, 0o755) == nil {
			if f, err := os.OpenFile(filepath.Join(folder, "templates-gate.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
				fmt.Fprintf(f, "%s passed unjudged: no Python 3.11 or later (uv or python3)\n", h.w.Now().UTC().Format("2006-01-02T15:04:05Z"))
				f.Close()
			}
		}
		return ""
	}
	out, _, err := h.w.Run(Program{Argv: argv, Env: []string{"PATH=" + path}, Stdin: []byte(h.text)})
	if err != nil {
		return ""
	}
	return strings.TrimRight(out, "\n")
}

// recent says whether python is 3.11 or later.
func (h *hook) recent(python string) bool {
	_, code, err := h.w.Run(Program{Argv: []string{python, "-c", "import sys; sys.exit(sys.version_info < (3, 11))"}})
	return err == nil && code == 0
}

// stop answers a Stop or SubagentStop: kern's answer, else stop-check's, as the host reads it.
func (h *hook) stop(stdout, stderr io.Writer) int {
	text := h.text
	if h.host == "copilot" {
		text = WithHost(text, h.table.PayloadHost())
	}
	if h.posting {
		said, code := h.w.Kern(h.project, h.r.Event, []byte(text), true)
		if code != Unanswered {
			return h.answer(strings.TrimRight(said, "\n"), stdout, stderr)
		}
	}
	path := h.path()
	uv := h.w.Look("uv", path)
	if uv == "" {
		fmt.Fprintf(stderr, "se session-hook: no uv on %s for work_tickets.py stop-check\n", path)
		return 127
	}
	check := Program{Argv: []string{uv, "run", "--no-project", "--python", ">=3.11", "python",
		h.script("work_tickets.py"), "stop-check"}, Env: []string{"PATH=" + path}, Stdin: []byte(text), Stderr: stderr}
	out, code, err := h.w.Run(check)
	if err != nil {
		fmt.Fprintf(stderr, "se session-hook: stop-check: %v\n", err)
		return 127
	}
	if h.host == "copilot" {
		return h.answer(strings.TrimRight(out, "\n"), stdout, stderr)
	}
	io.WriteString(stdout, out)
	return code
}

// WithHost is a Copilot Stop's payload with the host field first in its object,
// `{"<field>":"copilot",...}`; a payload without an object stays as it is.
func WithHost(text, field string) string {
	open := strings.Index(text, "{")
	if open < 0 || field == "" {
		return text
	}
	rest := text[open+1:]
	comma := ","
	if strings.HasPrefix(strings.TrimLeft(rest, " \t\r\n"), "}") {
		comma = ""
	}
	return text[:open] + `{"` + field + `":"copilot"` + comma + rest
}

const advice = `{"systemMessage": "`

// answer writes an answer as the host reads it: under Copilot a systemMessage, the check's
// advice, goes to stderr with exit code 2 (Advice); every other answer is printed as it is.
func (h *hook) answer(said string, stdout, stderr io.Writer) int {
	if h.host == "copilot" {
		if text, ok := Advice(said); ok {
			fmt.Fprintln(stderr, text)
			return 2
		}
	}
	if said != "" {
		fmt.Fprintln(stdout, said)
	}
	return 0
}

// Advice is the text of an answer that is a systemMessage alone, as json.dumps writes it: `\"`
// and then `\\`, `\n`, `\t` and `\r` unescaped, as the hook's shell printed it, a `\uXXXX` left as
// it is; false for every other answer.
func Advice(said string) (string, bool) {
	if !strings.HasPrefix(said, advice) || !strings.HasSuffix(said, `"}`) || len(said) < len(advice)+2 {
		return "", false
	}
	text := strings.ReplaceAll(said[len(advice):len(said)-2], `\"`, `"`)
	var b strings.Builder
	for i := 0; i < len(text); i++ {
		if text[i] != '\\' || i+1 == len(text) {
			b.WriteByte(text[i])
			continue
		}
		switch text[i+1] {
		case '\\':
			b.WriteByte('\\')
		case 'n':
			b.WriteByte('\n')
		case 't':
			b.WriteByte('\t')
		case 'r':
			b.WriteByte('\r')
		default:
			b.WriteByte('\\')
			b.WriteByte(text[i+1])
		}
		i++
	}
	return b.String(), true
}
