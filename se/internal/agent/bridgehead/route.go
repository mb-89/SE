package bridgehead

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"se/internal/agent"
	"se/internal/agent/doors"
	"se/internal/agent/start"
	"se/internal/agent/statusbar"
	"se/internal/agent/typed"
	sio "se/internal/io"
	harnessio "se/internal/io/harness"
	"se/internal/io/localdoor"
	"se/internal/module/host"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/sentinel"
)

// filters is the filter table (H8, DEC-U84): the hook events the agent module catches. Any other event passes at
// once, with no hub call. PreToolUse goes to sentinel/check (the sentinel's name today); the session events go to
// session/events; the prompt events go to the typed commands (AB6); a tool call that ended goes to the checks (Work); the
// end of a turn goes to the check of its message (Turns).
func filters() map[string]bool {
	return map[string]bool{"PreToolUse": true, "PostToolUse": true, "PostToolUseFailure": true, "SessionStart": true, "PreCompact": true, "SessionEnd": true,
		"UserPromptSubmit": true, "UserPromptExpansion": true, "Stop": true}
}

// Caught says whether the filter table catches the hook event.
func Caught(event string) bool { return filters()[event] }

// Place is what the route needs of the workspace of an event: its hub, its files, its state folder's notes, the
// files port of the status band's feed (AB5; nil: no feed is written), the guide of its chats (AB1.4), and Prompt,
// which gives what SE says to a typed prompt (where /se-config went, the open looks); false or nil: the
// prompt is the agent's alone.
type Place struct {
	Top   string // the top folder of the workspace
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
	// Foreign judges a call when the folder is no SE project: a verdict that refuses it, or nil (sentinel.Foreign). nil:
	// each such call passes.
	Foreign func(a *msg.Action) *msg.Verdict
	// Mark reads the mark of the backlog on a page; nil: no call is judged for it.
	Mark doors.Reader

	Prompt func(chat, prompt string) (string, bool)
	// Used hears the name of each typed command that SE answers, for the op log; nil: nobody.
	Used func(name string)
	// Tools gives the commands that a person can type in the project; nil: those of SE alone.
	Tools func() (*resolve.Registry, error)
	// Work does what the elements do at the start and the end of a session, before a compaction and after an edit, and
	// gives their answer. Before a prompt and a typed command of SE it brings back the settings of the chat; Block: they are not
	// back, so the command does not run. env is the environment of the event. nil: they do nothing.
	Work func(ev sio.Event, env map[string]string) sio.Answer
	// Passed keeps in the log of the project that n calls passed with no verdict, because of cause; nil: nobody keeps it.
	Passed func(n int, cause string)
	// Missed counts a call that passed with no verdict; nil: nobody counts. The route sets it from the bridge.
	Missed func()
	// Turns has the last message of a turn checked; nil: nobody checks it. The route sets it from the bridge.
	Turns *Turns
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
	// Holder gives the repository that holds a path; nil: each call is of the session's folder.
	Holder func(abs string) (sio.Holder, bool)
	// Above is for a session in a folder above several projects; nil: its acts are of no project.
	Above *Above
	// Scans says whether SE has projects below the folder, so that the calls of a session there count too (Missed); nil: no.
	Scans func(cwd string) bool
	// Session tells the daemon that the harness session id is open (true) or ended (false) (HUB1.11); nil: nobody
	// listens.
	Session func(id string, open bool)
	// Seen gets each event that the filters catch, with the folder of its session; nil: nobody listens.
	Seen func(event, cwd string)
	// Missed counts the calls that passed with no verdict; nil: nobody counts.
	Missed *Missed
	// Paths keeps the PATH of each open session, by its id: only the start of a session brings it, and an edit needs its
	// programs. nil: an edit has the daemon's.
	Paths *sync.Map
	// Late gives what SE found for the agent of the chat after its answers to the edits, once: it goes to the agent with the next answer. agent
	// is the subagent, "" for the agent of the session; all takes that of each subagent too. "" for nothing; nil: SE says all at once.
	Late func(chat, agent string, all bool) string
	// Turns keeps what SE knows of the turn of each chat, for the check of its last message; nil: no message is checked.
	Turns *Turns
	// Calls keeps the shell calls whose end SE did not hear; nil: nobody looks after them.
	Calls *Calls
}

// pass gives the default answer: the call goes on.
func pass() []byte { return []byte(`{}`) }

// answerWait is how long a hook waits for the route: a little less than the harness waits for the answer
// (localdoor.Wait, AB1.5 H14), so that it always gets one that says what happened. The work goes on after it.
func answerWait(event string) time.Duration { return localdoor.Wait(event) - 200*time.Millisecond }

// Route answers one hook post of the harness (route). A tool call whose answer does not come, because something in
// the daemon is stuck or breaks, passes, and its answer says that nobody checked it. Such a call counts once, also when
// the late route ends with no verdict after the answer.
func (b Bridge) Route(harness string, body []byte, header func(key string) string) []byte {
	event := localdoor.Event(body)
	if event == "" && harness == "claude" && len(body) > 0 {
		return refused("the call cannot be read: it is no JSON that names its event, or it is nested too deep")
	}
	var late <-chan time.Time
	if b.Clock != nil {
		late = b.Clock.After(answerWait(event))
	}
	type result struct {
		answer []byte
		broke  error
	}
	got := make(chan result, 1)
	missed := sync.OnceFunc(func() {
		b.Missed.add(1)
		if b.Missed != nil { // no answer waits for the line, and none breaks with it
			b.Missed.scans.Go(func() { _ = host.Caught(func() { b.passed(body) }) })
		}
	})
	go func() {
		var r result
		r.broke = host.Caught(func() { r.answer = b.route(harness, body, header, missed) })
		got <- r
	}()
	cause := "no answer within " + answerWait(event).String()
	select {
	case r := <-got:
		if r.broke == nil {
			return b.withLate(harness, event, body, r.answer)
		}
		cause = r.broke.Error()
		if event == "PreToolUse" && harness == "claude" && host.Caught(func() { b.route(harness, still(body), header, func() {}) }) == nil {
			return refused(cause) // SE judges a call that does nothing, so this one is the cause
		}
	case <-late:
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

// withLate gives the answer to the event of body with what Late has for its chat. Only an answer that the agent reads takes
// it: one to a call that goes on, or to a prompt. The answer is on its way then, so it is not lost with one that came too late. At a
// prompt no subagent works in the foreground, so the agent of the session hears what is left of theirs.
func (b Bridge) withLate(harness, event string, body, answer []byte) []byte {
	if harness != "claude" || !slices.Contains([]string{"PreToolUse", "PostToolUse", "UserPromptSubmit", "SessionStart"}, event) {
		return answer
	}
	var m struct {
		Session string `json:"session_id"`
		Agent   string `json:"agent_id"`
	}
	var a struct {
		Decision string `json:"decision"`
		Spec     struct {
			Permission string `json:"permissionDecision"`
		} `json:"hookSpecificOutput"`
	}
	if json.Unmarshal(body, &m) != nil || m.Session == "" || json.Unmarshal(answer, &a) != nil || a.Decision != "" || a.Spec.Permission != "" {
		return answer
	}
	text := ""
	if b.Late != nil {
		text = b.Late(m.Session, m.Agent, event == "UserPromptSubmit")
	}
	if event == "UserPromptSubmit" {
		text = strings.Trim(text+"\n"+b.Turns.Hint(m.Session), "\n")
	}
	if text == "" {
		return answer
	}
	return []byte(both(string(httpForm(event, 0, text, "")), string(answer)))
}

// refused is the answer to a tool call that SE cannot judge, because of cause, while it judges others.
func refused(cause string) []byte {
	code, out, errs := harnessio.Real{}.Answer(unjudged("pre-tool", cause))
	return httpForm("PreToolUse", code, out, errs)
}

// still gives the tool call of body with a line that does nothing in place of its own.
func still(body []byte) []byte {
	m := map[string]json.RawMessage{}
	_ = json.Unmarshal(body, &m)
	m["tool_name"], m["tool_input"] = json.RawMessage(`"Bash"`), json.RawMessage(`{"command":"true"}`)
	b, _ := json.Marshal(m)
	return b
}

// passed keeps in the log of its project that the tool call of body passed with no verdict.
func (b Bridge) passed(body []byte) {
	var m struct {
		Cwd string `json:"cwd"`
	}
	if json.Unmarshal(body, &m) != nil || m.Cwd == "" {
		return
	}
	if p, ok := b.At(m.Cwd); ok && p.project() && p.Passed != nil {
		p.Passed(1, "the sentinel gave no verdict in time")
	}
}

// scan counts the calls of the transcript that got no answer, and gives the checks each file that such an edit wrote.
func (b Bridge) scan(harness, transcript, event, session, cwd string, env map[string]string, p Place) {
	b.Missed.scan(transcript, event, func(n int) {
		if p.Passed != nil {
			p.Passed(n, "SE did not run, or its parts did not")
		}
	}, func(file string) {
		if p.Work == nil {
			return
		}
		args, _ := json.Marshal(map[string]string{"file_path": file})
		ev := sio.Event{Kind: "post-tool", Dialect: harness, Name: "Edit", Args: string(args), Chat: session, Cwd: cwd, Raw: []byte(`{}`)}
		for _, q := range b.places(ev, env, p) {
			q.work(ev, env)
		}
	})
}

// unfinished is the answer of a hook whose work did not end in time, or broke. Silence would look like an edit with no
// finding, like a session that SE knows, like a typed command of SE that the agent has to do, and like a prompt with
// nothing to tell. At any other event nobody misses the work: no answer.
func unfinished(event, cause string, body []byte) sio.Answer {
	a := sio.Answer{Notice: "SE did not finish its work for the hook " + event + ": " + cause}
	switch event {
	case "PostToolUse":
		var m struct {
			Tool string `json:"tool_name"`
		}
		if _ = json.Unmarshal(body, &m); !slices.Contains([]string{"Write", "Edit", "MultiEdit"}, m.Tool) {
			return sio.Answer{} // no check follows the end of another tool
		}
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
		a.Context = "[SE] SE did not finish its work for this prompt (" + cause + "): a new step or an open look can be missing here; remedy: run se status, which names the step and what is open"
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
		Command string `json:"command_name"`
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
	if b.Seen != nil && m.Cwd != "" {
		go b.Seen(m.Hook, m.Cwd)
	}
	var began call
	if strings.HasPrefix(m.Hook, "PostToolUse") { // the call can have led the session to another folder
		if began = b.Calls.ends(body); began.cwd != "" && began.cwd != m.Cwd {
			m.Cwd, body = began.cwd, put(body, "cwd", began.cwd)
		}
	}
	p, ok := b.At(m.Cwd)
	if m.Hook == "SessionStart" || m.Hook == "UserPromptExpansion" && typed.Ours(m.Command) {
		// At waits as long as a prompt can. These two have more time, and their answer comes from the hub.
		for tries := openTries; ok && p.Hub == nil && tries > 0; tries-- {
			p, ok = b.At(m.Cwd)
		}
	}
	if !ok {
		return pass()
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
	if p.project() || b.Scans != nil && b.Scans(m.Cwd) {
		b.scan(harness, m.Record, m.Hook, m.Session, m.Cwd, env, p)
	}
	before := "" // what calls left that ended with no word
	if kind := map[string]string{"UserPromptSubmit": "prompt", "SessionEnd": "session-end", "PreToolUse": "pre-tool"}[m.Hook]; b.Calls != nil && kind != "" {
		before = b.unended(kind, m.Session)
	}
	asked := body
	places := []Place{p}
	input := "" // the input of a tool of SE, with its project
	ev, err := (harnessio.Real{}).Event(body)
	if err == nil {
		b.Turns.heard(ev)
		q, typed, asks := b.typedAbove(ev, p)
		if asks != nil {
			code, out, errs := harnessio.Real{}.Answer(*asks)
			return httpForm(m.Hook, code, out, errs)
		}
		if typed.Args != ev.Args {
			body = put(body, "command_args", typed.Args)
		}
		tops, act := b.acts(ev, env)
		places = b.places(ev, env, q)
		for _, top := range tops { // the projects for which the call runs se judge it too
			if q, ok := b.At(filepath.FromSlash(top)); ok && !slices.ContainsFunc(places, func(o Place) bool { return o.Top != "" && o.Top == q.Top }) {
				places = append(places, q)
			}
		}
		places = b.also(places, began.tops)
		if act.Args != ev.Args { // the sentinel judges the call with the answer in it
			body = put(body, "tool_input", json.RawMessage(act.Args))
			if _, _, ok := toolOf(ev); ok {
				_, input, _ = harnessio.Real{}.Answer(sio.Answer{Event: ev.Kind, Input: act.Args})
			}
		}
	}
	code, out, errs := 0, "", ""
	if m.Hook == "PreToolUse" {
		defer func() {
			if code != 2 {
				b.Calls.starts(asked, places)
			}
		}()
	}
	for _, q := range places {
		q.Missed, q.Turns = missed, b.Turns
		c, o, e := RunAt(body, env, q)
		if code, out, errs = c, both(out, o), e; code == 2 {
			break // one that refuses is enough
		}
	}
	if code != 2 {
		out = both(input, out)
		if err == nil && !p.project() {
			out = both(out, b.step(ev))
		}
	}
	if m.Hook == "UserPromptSubmit" && p.Prompt != nil {
		if text, ok := p.Prompt(m.Session, m.Prompt); ok { // the prompt goes on: the transcript keeps it for C04 error 4
			out = strings.TrimSpace(out + "\n" + text)
		}
	}
	answer := httpForm(m.Hook, code, out, errs)
	if before != "" {
		return []byte(both(before, string(answer)))
	}
	return answer
}

// places gives the workspaces that the call ev is of: the SE projects that hold what it works in and what it writes, and p,
// the workspace of the session's folder, for all else. A session can work in several projects: in the folder above them it
// is in none.
func (b Bridge) places(ev sio.Event, env map[string]string, p Place) []Place {
	if b.Holder == nil || ev.Kind != "pre-tool" && ev.Kind != "post-tool" {
		return []Place{p}
	}
	ev.Kind = "pre-tool"
	a, ok := Action(ev)
	if !ok {
		return []Place{p}
	}
	where := sentinel.Where(a, env)
	if sentinel.Crowded(a, where) { // no look at any: the sentinel refuses it
		return []Place{p}
	}
	var out []Place
	var tops []string
	own := false
	last := "" // the repository that the call works in; the last one, when there are several
	defer func() {
		if b.Above != nil && last != "" && ev.Chat != "" {
			b.Above.Take(ev.Chat, last)
		}
	}()
	for _, abs := range where {
		if p.Top != "" && strings.HasPrefix(abs+"/", p.Top+"/") && p.project() { // no look at the disk
			own, last = true, p.Top
			continue
		}
		h, ok := b.Holder(abs)
		if ok && h.Top != "" {
			last = h.Top
		}
		if !ok || !h.SE || h.Top == p.Top {
			own = true
			continue
		}
		if slices.Contains(tops, h.Top) {
			continue
		}
		tops = append(tops, h.Top)
		switch q, ok := b.At(h.Top); {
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

// put gives the event body with another value for the key.
func put[T any](body []byte, key string, value T) []byte {
	m := map[string]any{}
	if json.Unmarshal(body, &m) != nil {
		return body
	}
	m[key] = value
	b, _ := json.Marshal(m)
	return b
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
		if event == "PostToolUseFailure" { // the adapter names every end of a call PostToolUse, and Claude Code takes only the name it asked with
			return bytes.Replace([]byte(out), []byte(`"hookEventName":"PostToolUse"`), []byte(`"hookEventName":"`+event+`"`), 1)
		}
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
