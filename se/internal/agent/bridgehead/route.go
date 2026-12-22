package bridgehead

import (
	"encoding/json"
	"strings"
	"sync"
	"time"

	"se/internal/agent"
	"se/internal/agent/start"
	"se/internal/agent/statusbar"
	"se/internal/agent/typed"
	sio "se/internal/io"
	harnessio "se/internal/io/harness"
	"se/internal/module"
	"se/internal/msg"
)

// The headers of a hook that carry the harness's variables (H5 and H10): the role and package of a session that
// SE started, and the entry point of Claude Code. Claude Code's HTTP hooks fill them from allowedEnvVars; the
// forwarder fills them from its environment.
const (
	RoleHeader       = "X-SE-Role"
	PackageHeader    = "X-SE-Package"
	EntrypointHeader = "X-SE-Entrypoint"
)

// headerVars maps each header to the variable it carries.
func headerVars() map[string]string {
	return map[string]string{RoleHeader: "SE_ROLE", PackageHeader: "SE_PACKAGE", EntrypointHeader: "CLAUDE_CODE_ENTRYPOINT"}
}

// filters is the filter table (H8, DEC-U84): the hook events the agent module catches. Any other event passes at
// once, with no hub call. PreToolUse goes to guard/check (the sentinel's name today); the session events go to
// session/events; the prompt events go to the typed commands (AB6).
func filters() map[string]bool {
	return map[string]bool{"PreToolUse": true, "SessionStart": true, "PreCompact": true, "SessionEnd": true,
		"UserPromptSubmit": true, "UserPromptExpansion": true}
}

// Caught says whether the filter table catches the hook event.
func Caught(event string) bool { return filters()[event] }

// Place is what the route needs of the workspace of an event: its hub, its files, its state folder's notes, the
// files port of the status band's feed (AB5; nil: no feed is written), and Prompt, which applies a typed prompt that
// SE's shell commands answer (/se-config) and gives its text; false or nil: the prompt is the agent's alone.
type Place struct {
	Hub   sio.Hub
	Files start.Reader
	Notes typed.Notes
	Feed  *statusbar.Writer
	Guide *agent.Guide // the step context of the workspace's chats (AB1.4); nil: given at each session start only
	// InRepo says whether the folder is in a Git repository; nil: it is. Without one there is no SE project, with
	// se.yaml or not (C13).
	InRepo func() bool
	// Foreign judges a call when the folder is no SE project: a verdict that refuses it, or nil (guard.Foreign). nil:
	// each such call passes.
	Foreign func(a *msg.Action) *msg.Verdict

	Prompt func(chat, prompt string) (string, bool)
	// Missed counts a call that passed with no verdict; nil: nobody counts. The route sets it from the bridge.
	Missed func()
}

// project says whether the place is an SE project, whose calls the sentinel judges (C13).
func (p Place) project() bool { return project(p.Files) && (p.InRepo == nil || p.InRepo()) }

// Bridge is the hook route of the local door (H1): the daemon's environment, and the workspace of a folder.
type Bridge struct {
	Env map[string]string // the daemon's environment: the home folder and the harness's config folder
	// Clock ends the wait of a hook for its answer (AnswerWait); nil: a hook waits as long as it takes.
	Clock interface {
		After(d time.Duration) <-chan time.Time
	}
	// At gives the place of the workspace that holds the folder cwd; false: no workspace of the hub (H9).
	At func(cwd string) (Place, bool)
	// Session tells the daemon that the harness session id is open (true) or ended (false) (HUB1.11); nil: nobody
	// listens.
	Session func(id string, open bool)
	// Missed counts the calls that passed with no verdict; nil: nobody counts.
	Missed *Missed
}

// pass gives the default answer: the call goes on.
func pass() []byte { return []byte(`{}`) }

// AnswerWait is how long the route works on a hook: under the 2 s after which the harness goes on with no answer
// (AB1.5 H14), and over the wait of the hub's calls. A hook thus always gets an answer that says what happened.
const AnswerWait = 1800 * time.Millisecond

// Route answers one hook post of the harness (route). A tool call whose answer does not come, because something in
// the daemon is stuck or breaks, passes, and its answer says that nobody checked it. Such a call counts once, also when
// the late route ends with no verdict after the answer.
func (b Bridge) Route(harness string, body []byte, header func(key string) string) []byte {
	var late <-chan time.Time
	if b.Clock != nil {
		late = b.Clock.After(AnswerWait)
	}
	type result struct {
		answer []byte
		broke  error
	}
	got := make(chan result, 1)
	missed := sync.OnceFunc(func() { b.Missed.add(1) })
	go func() {
		var r result
		r.broke = module.Caught(func() { r.answer = b.route(harness, body, header, missed) })
		got <- r
	}()
	cause := "no answer within " + AnswerWait.String()
	select {
	case r := <-got:
		if r.broke == nil {
			return r.answer
		}
		cause = r.broke.Error()
	case <-late:
	}
	var m struct {
		Hook string `json:"hook_event_name"`
	}
	if harness != "claude" || json.Unmarshal(body, &m) != nil || m.Hook != "PreToolUse" {
		return pass()
	}
	code, out, errs := harnessio.Real{}.Answer(unchecked("pre-tool", cause, missed))
	return httpForm(m.Hook, code, out, errs)
}

// route answers one hook post of the harness: {} unless the filter table catches the event and SE answers.
// Only Claude Code's dialect is read today; another harness passes. missed counts the call as one with no verdict.
func (b Bridge) route(harness string, body []byte, header func(key string) string, missed func()) []byte {
	if harness != "claude" {
		return pass()
	}
	var m struct {
		Hook    string `json:"hook_event_name"`
		Cwd     string `json:"cwd"`
		Session string `json:"session_id"`
		Prompt  string `json:"prompt"`
		Record  string `json:"transcript_path"`
	}
	if json.Unmarshal(body, &m) != nil {
		return pass()
	}
	if b.Session != nil && m.Session != "" { // HUB1.11: an open session holds the hub
		b.Session(m.Session, m.Hook != "SessionEnd")
	}
	if !Caught(m.Hook) {
		return pass()
	}
	p, ok := b.At(m.Cwd)
	if !ok {
		return pass()
	}
	if p.project() {
		b.Missed.scan(m.Record, m.Hook)
	}
	p.Missed = missed
	env := map[string]string{}
	for k, v := range b.Env {
		env[k] = v
	}
	for hd, v := range headerVars() {
		delete(env, v)
		if s := header(hd); s != "" && !strings.HasPrefix(s, "$") { // "$SE_ROLE": the variable was not set
			env[v] = s
		}
	}
	code, out, errs := RunAt(body, env, p)
	if m.Hook == "UserPromptSubmit" && p.Prompt != nil {
		if text, ok := p.Prompt(m.Session, m.Prompt); ok { // the prompt goes on: the transcript keeps it for C04 error 4
			out = addContext(out, text)
		}
	}
	return httpForm(m.Hook, code, out, errs)
}

// httpForm gives the HTTP answer of a command answer (exit code, standard output, standard error): a refusal (exit
// 2) is a deny on PreToolUse and a block on any other event; JSON output stays; plain output is added context.
func httpForm(event string, code int, out, errs string) []byte {
	out, errs = strings.TrimSpace(out), strings.TrimSpace(errs)
	var v any
	switch {
	case code == 2 && event == "PreToolUse":
		v = map[string]any{"hookSpecificOutput": map[string]any{"hookEventName": event,
			"permissionDecision": "deny", "permissionDecisionReason": errs}}
	case code == 2:
		v = map[string]any{"decision": "block", "reason": errs}
	case out == "":
		return pass()
	case json.Valid([]byte(out)):
		return []byte(out)
	default:
		v = map[string]any{"hookSpecificOutput": map[string]any{"hookEventName": event, "additionalContext": out}}
	}
	return []byte(strings.TrimSpace(encode(v)))
}

// addContext adds text to the output of a prompt hook: into its additionalContext when the output is JSON, else after it.
func addContext(out, text string) string {
	var v map[string]any
	if json.Unmarshal([]byte(out), &v) == nil {
		if h, ok := v["hookSpecificOutput"].(map[string]any); ok {
			if c, ok := h["additionalContext"].(string); ok {
				h["additionalContext"] = c + "\n" + text
				return strings.TrimSpace(encode(v))
			}
		}
	}
	return strings.TrimSpace(out + "\n" + text)
}

// encode gives v as JSON with no HTML escapes.
func encode(v any) string {
	var b strings.Builder
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	_ = e.Encode(v)
	return b.String()
}
