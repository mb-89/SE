package bridgehead

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"se/internal/agent"
	"se/internal/agent/start"
	"se/internal/agent/statusbar"
	"se/internal/agent/typed"
	"se/internal/guard"
	sio "se/internal/io"
	harnessio "se/internal/io/harness"
	"se/internal/io/localdoor"
	"se/internal/module"
	"se/internal/msg"
	"se/internal/settings"
)

// filters is the filter table (H8, DEC-U84): the hook events the agent module catches. Any other event passes at
// once, with no hub call. PreToolUse goes to guard/check (the sentinel's name today); the session events go to
// session/events; the prompt events go to the typed commands (AB6); a tool call that ended goes to the checks (Work). Stop
// brings the agent's last message to Words.
func filters() map[string]bool {
	return map[string]bool{"PreToolUse": true, "PostToolUse": true, "PostToolUseFailure": true, "SessionStart": true, "PreCompact": true, "SessionEnd": true,
		"UserPromptSubmit": true, "UserPromptExpansion": true, "Stop": true}
}

// Caught says whether the filter table catches the hook event.
func Caught(event string) bool { return filters()[event] }

// Place is what the route needs of the workspace of an event: its hub, its files, its state folder's notes, the
// files port of the status band's feed (AB5; nil: no feed is written), the guide of its chats (AB1.4), and Prompt,
// which applies a typed prompt that SE's shell commands answer (/se-config) and gives its text; false or nil: the
// prompt is the agent's alone.
type Place struct {
	Top   string // the top folder of the workspace
	Late  bool   // At gives no place, for Git did not say in time which folder is the top
	Hub   sio.Hub
	Files start.Reader
	Notes typed.Notes
	Feed  *statusbar.Writer
	// Clock says how old the state is that a session start gives back; nil: nobody says it.
	Clock interface{ Now() time.Time }
	Guide *agent.Guide // the step context of the workspace's chats (AB1.4); nil: given at each session start only
	// InRepo says whether the folder is in a Git repository; nil: it is. Without one there is no SE project, with
	// se.yaml or not (C13).
	InRepo func() bool
	// Foreign judges a call when the folder is no SE project: a verdict that refuses it, or nil (guard.Foreign). nil:
	// each such call passes.
	Foreign func(a *msg.Action) *msg.Verdict

	Prompt func(chat, prompt string) (string, bool)
	// Work does what the elements do at the start and the end of a session, before a compaction and after an edit, and
	// gives their answer; env is the environment of the event. nil: they do nothing.
	Work func(ev sio.Event, env map[string]string) sio.Answer
	// Missed counts a call that passed with no verdict; nil: nobody counts. The route sets it from the bridge.
	Missed func()
	// Asked hears that the sentinel gets the call; nil: nobody listens. The route sets it: a call whose check began does not pass
	// without the verdict.
	Asked func()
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
	// Leaving closes when the daemon goes; nil: it stays. A tool call in hand then gets its answer before the door closes, for the
	// harness lets a call pass in silence when the connection breaks.
	Leaving <-chan struct{}
	// Shut has the folders whose project did not open in a whole wait: until it opens, each later call waits a moment only, for SE is
	// broken there and the agent must be able to repair it. nil: nobody remembers.
	Shut *sync.Map
	// At gives the place of the workspace that holds the folder cwd; false: no workspace of the hub (H9).
	At func(cwd string) (Place, bool)
	// Holder gives, for one call, what says which repository holds a path; nil: each call is of the session's folder.
	Holder func() func(abs string) (sio.Holder, bool)
	// Session tells the daemon that the harness session id is open (true) or ended (false) (HUB1.11); nil: nobody
	// listens.
	Session func(id string, open bool)
	// Seen gets each event that the filters catch, with the folder of its session; nil: nobody listens.
	Seen func(event, cwd string)
	// Missed counts the calls that passed with no verdict; nil: nobody counts.
	Missed *Missed
	// Words hears what is typed in each chat, for the settings that a person changes by word; nil: nobody listens.
	Words *settings.Words
	// Paths keeps the PATH of each open session, by its id: only the start of a session brings it, and an edit needs its
	// programs. nil: an edit has the daemon's.
	Paths *sync.Map
}

// pass gives the default answer: the call goes on.
func pass() []byte { return []byte(`{}`) }

// checkWait is how long a tool call waits for the route: more than its project may take to open and its check may take (the wait of
// guard/check in contracts.cue), a minute each, and far less than the harness waits, for that lets the call pass in silence.
const checkWait = 130 * time.Second

// leaveGrace is how long a call in hand still waits for its verdict when the daemon goes: less than the door waits for its posts.
const leaveGrace = time.Second

// answerWait is how long a hook waits for the route: a little less than the harness waits for the answer
// (localdoor.Wait, AB1.5 H14), so that it always gets one that says what happened. The work goes on after it.
func answerWait(event string) time.Duration {
	if event == "PreToolUse" {
		return checkWait
	}
	return localdoor.Wait(event) - 200*time.Millisecond
}

// Route answers one hook post of the harness (route). A tool call whose answer does not come is refused when its check began (hung).
// Before that something else in the daemon is stuck or breaks: the call passes, so that the agent can repair
// SE, and its answer says that nobody checked it. Such a call counts once, also when the late route ends with no verdict after the answer.
func (b Bridge) Route(harness string, body []byte, header func(key string) string) []byte {
	event := localdoor.Event(body)
	var late <-chan time.Time
	if b.Clock != nil {
		late = b.Clock.After(answerWait(event))
	}
	type result struct {
		answer []byte
		broke  error
	}
	got := make(chan result, 1)
	missed := sync.OnceFunc(func() { b.Missed.add(1) })
	var asked atomic.Bool
	go func() {
		var r result
		r.broke = module.Caught(func() { r.answer = b.route(harness, body, header, missed, func() { asked.Store(true) }) })
		got <- r
	}()
	cause, broke := "no answer within "+answerWait(event).String(), false
	select {
	case r := <-got:
		if r.broke == nil {
			return r.answer
		}
		cause, broke = r.broke.Error(), true
	case <-late:
	case <-b.leaves(event):
		select {
		case r := <-got:
			if r.broke == nil {
				return r.answer
			}
			cause, broke = r.broke.Error(), true
		case <-b.Clock.After(leaveGrace):
			cause = "SE makes place for a new start of itself"
		}
	}
	if asked.Load() && event == "PreToolUse" && !broke {
		code, out, errs := harnessio.Real{}.Answer(hung("pre-tool", cause))
		return httpForm(event, code, out, errs)
	}
	if harness != "claude" {
		return pass()
	}
	a := unfinished(event, cause, body)
	if event == "PreToolUse" {
		a = unchecked("pre-tool", cause, func() { go missed() }) // the answer does not wait for the count
	}
	code, out, errs := harnessio.Real{}.Answer(a)
	return httpForm(event, code, out, errs)
}

// leaves gives what closes when the daemon goes, for a tool call; for another event nil, which never comes: nothing passes there.
func (b Bridge) leaves(event string) <-chan struct{} {
	if event != "PreToolUse" || b.Clock == nil {
		return nil
	}
	return b.Leaving
}

// unfinished is the answer of a hook whose work did not end in time, or broke. Silence would look like an edit with no
// finding, like a session that SE knows, like a typed command of SE that the agent has to do, and like a prompt with
// nothing to tell. At any other event nobody misses the work: no answer.
func unfinished(event, cause string, body []byte) sio.Answer {
	a := sio.Answer{Notice: "SE did not finish its work for the hook " + event + ": " + cause}
	switch event {
	case "PostToolUse":
		a.Event = "post-tool"
		a.Context = "[SE] not checked yet: SE did not finish the check of this edit (" + cause + "), so that it names no " +
			"finding does not mean that there is none; remedy: later, run se check on the file"
	case "SessionStart":
		a.Event = "session-start"
		a.Context = "[SE] SE did not finish the start of this session (" + cause + "); remedy: run se status, which names the next step"
	case "PreCompact":
		a.Event = "pre-compact"
	case "UserPromptSubmit":
		a.Event = "prompt"
		a.Context = "[SE] SE did not finish its work for this prompt (" + cause + "): a new step, an open look or the answer to " +
			"/se-config can be missing here; remedy: run se status, which names the step and what is open"
	case "UserPromptExpansion":
		var m struct {
			Command string `json:"command_name"`
		}
		if _ = json.Unmarshal(body, &m); !typed.Ours(m.Command) {
			return sio.Answer{}
		}
		a.Event = "typed-command"
		a.Context = "[SE] SE did not finish /" + m.Command + " (" + cause + "), and its work may go on: do not do it a second time; " +
			"remedy: run se status, which shows what is there"
	default:
		return sio.Answer{}
	}
	return a
}

// openTries is how often a hook with time asks again for a workspace that still opens: each ask waits up to 1.5 s
// (hub.PartWait), so all of them end before the time of a typed command does.
const openTries = 5

// checkTries is openTries for a tool call: it waits for a project that still opens as for its check, a minute.
const checkTries = 40

// lateTries is how often a tool call asks again which project its folder is in, when Git did not say it in time.
const lateTries = 2

// open is At for the call of an SE project, which waits while the project still opens.
func (b Bridge) open(cwd string) (Place, bool) {
	p, ok := b.At(cwd)
	for tries := lateTries; !ok && p.Late && tries > 0; tries-- {
		p, ok = b.At(cwd)
	}
	if ok && p.Hub != nil && b.Shut != nil {
		b.Shut.Delete(cwd)
	}
	if !ok || p.Hub != nil || !p.project() {
		return p, ok
	}
	if b.Shut != nil {
		if _, shut := b.Shut.Load(cwd); shut {
			return p, ok
		}
	}
	for tries := checkTries; ok && p.Hub == nil && tries > 0; tries-- {
		p, ok = b.At(cwd)
	}
	if b.Shut != nil && ok && p.Hub == nil {
		b.Shut.Store(cwd, true)
	}
	return p, ok
}

// route answers one hook post of the harness: {} unless the filter table catches the event and SE answers.
// Only Claude Code's dialect is read today; another harness passes. missed counts the call as one with no verdict; asked
// hears that its check began.
func (b Bridge) route(harness string, body []byte, header func(key string) string, missed, asked func()) []byte {
	if harness != "claude" {
		return pass()
	}
	var m struct {
		Hook    string `json:"hook_event_name"`
		Cwd     string `json:"cwd"`
		Session string `json:"session_id"`
		Prompt  string `json:"prompt"`
		Command string `json:"command_name"`
		Record  string `json:"transcript_path"`
		Final   string `json:"last_assistant_message"`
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
	switch m.Hook {
	case "UserPromptSubmit":
		b.Words.Hear(m.Session, m.Cwd, m.Record, m.Prompt)
	case "Stop":
		b.Words.Final(m.Session, m.Final)
		return pass()
	case "PreToolUse": // before the tool runs: afterwards a program of the agent can have written into the record
		b.Words.Look(m.Session)
	case "SessionEnd":
		b.Words.Forget(m.Session)
	}
	if b.Seen != nil && m.Cwd != "" {
		go b.Seen(m.Hook, m.Cwd)
	}
	at := b.At
	if m.Hook == "PreToolUse" {
		at = b.open
	}
	p, ok := at(m.Cwd)
	if m.Hook == "SessionStart" || m.Hook == "UserPromptExpansion" && typed.Ours(m.Command) {
		// At waits as long as a prompt can. These two have more time, and their answer comes from the hub.
		for tries := openTries; ok && p.Hub == nil && tries > 0; tries-- {
			p, ok = b.At(m.Cwd)
		}
	}
	if !ok && p.Late && m.Hook == "PreToolUse" { // it can be an SE project: silence would look like a check
		code, out, errs := harnessio.Real{}.Answer(unchecked("pre-tool", "Git did not say in time which project "+m.Cwd+" is in", missed))
		return httpForm(m.Hook, code, out, errs)
	}
	if !ok {
		return pass()
	}
	if m.Hook == "PreToolUse" && p.Hub != nil && p.project() { // from here on nothing lets the call pass without its verdict, also what comes before the ask
		asked()
	}
	p.Missed = missed
	env := map[string]string{}
	maps.Copy(env, b.Env)
	for hd, v := range localdoor.Headers() {
		if hd != localdoor.PathHeader { // every other one is of the session that started the daemon
			delete(env, v)
		}
		if s := header(hd); s != "" && !strings.HasPrefix(s, "$") { // "$SE_ROLE": the variable was not set
			set(env, v, localdoor.Unescape(s))
		}
	}
	if b.Paths != nil {
		if path := header(localdoor.PathHeader); path != "" {
			b.Paths.Store(m.Session, localdoor.Unescape(path))
		} else if path, ok := b.Paths.Load(m.Session); ok {
			set(env, "PATH", path.(string))
		}
		if m.Hook == "SessionEnd" {
			b.Paths.Delete(m.Session)
		}
	}
	if p.project() {
		b.Missed.scan(m.Record, m.Hook, func(file string) {
			if p.Work != nil {
				args, _ := json.Marshal(map[string]string{"file_path": file})
				ev := sio.Event{Kind: "post-tool", Dialect: harness, Name: "Edit", Args: string(args), Chat: m.Session, Cwd: m.Cwd, Raw: []byte(`{}`)}
				for _, q := range b.places(ev, env, p) {
					q.work(ev, env)
				}
			}
		})
	}
	places := []Place{p}
	if ev, err := (harnessio.Real{}).Event(body); err == nil {
		places = b.places(ev, env, p)
	}
	code, out, errs := 0, "", ""
	for _, q := range places {
		q.Missed, q.Asked = missed, asked
		c, o, e := RunAt(body, env, q)
		if code, out, errs = c, both(out, o), e; code == 2 {
			break // one that refuses is enough
		}
	}
	if m.Hook == "UserPromptSubmit" && p.Prompt != nil {
		if text, ok := p.Prompt(m.Session, m.Prompt); ok { // the prompt goes on: the transcript keeps it for C04 error 4
			out = strings.TrimSpace(out + "\n" + text)
		}
	}
	return httpForm(m.Hook, code, out, errs)
}

// places gives the workspaces that the call ev is of: the SE projects that hold what it works in and what it writes, and p,
// the workspace of the session's folder, for all else. A session can work in several projects: in the folder above them it
// is in none.
func (b Bridge) places(ev sio.Event, env map[string]string, p Place) []Place {
	if b.Holder == nil || ev.Kind != "pre-tool" && ev.Kind != "post-tool" {
		return []Place{p}
	}
	kind := ev.Kind
	ev.Kind = "pre-tool"
	a, ok := Action(ev)
	if !ok {
		return []Place{p}
	}
	var out []Place
	var tops []string
	own := false
	holder, isProject, done := b.Holder(), sync.OnceValue(p.project), map[string]bool{} // a line can name thousands of files
	for _, abs := range guard.Where(a, env) {
		if done[abs] {
			continue
		}
		done[abs] = true
		if p.Top != "" && strings.HasPrefix(abs+"/", p.Top+"/") && isProject() { // no look at the disk
			own = true
			continue
		}
		h, ok := holder(abs)
		if !ok || !h.SE || h.Top == p.Top {
			own = true
			continue
		}
		if slices.Contains(tops, h.Top) {
			continue
		}
		tops = append(tops, h.Top)
		at := b.At
		if kind == "pre-tool" {
			at = b.open
		}
		switch q, ok := at(h.Top); {
		case ok && q.Top != "" && q.Top == p.Top: // the session's own project: Windows and git can write its name in two ways
			own = true
		case ok:
			out = append(out, q)
		}
	}
	if own || len(out) == 0 {
		out = append([]Place{p}, out...)
	}
	return out
}

// both gives one answer of a hook out of two that let the call pass: the context of both, and the rest of the second. The
// input that they may give in place of the call's own is the same.
func both(a, b string) string {
	if a == "" || a == b {
		return b
	}
	if b == "" {
		return a
	}
	var x, y map[string]any
	if json.Unmarshal([]byte(a), &x) != nil || json.Unmarshal([]byte(b), &y) != nil {
		return a + "\n" + b
	}
	for _, k := range []string{"systemMessage", "hookSpecificOutput"} {
		s, t := x[k], y[k]
		m, ok := s.(map[string]any)
		n, too := t.(map[string]any)
		switch {
		case t == nil:
			y[k] = s
		case ok && too:
			if c, d := m["additionalContext"], n["additionalContext"]; c != nil && d != nil && c != d {
				n["additionalContext"] = fmt.Sprint(c, "\n", d)
			} else if d == nil && c != nil {
				n["additionalContext"] = c
			}
		case s != nil && s != t:
			y[k] = fmt.Sprint(s, "\n", t)
		}
	}
	maps.DeleteFunc(y, func(_ string, v any) bool { return v == nil })
	return strings.TrimSpace(encode(y))
}

// set gives the variable name of env the value, in place of one that differs by its case: Windows writes Path.
func set(env map[string]string, name, value string) {
	maps.DeleteFunc(env, func(k, _ string) bool { return strings.EqualFold(k, name) })
	env[name] = value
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

// encode gives v as JSON with no HTML escapes.
func encode(v any) string {
	var b strings.Builder
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	_ = e.Encode(v)
	return b.String()
}
