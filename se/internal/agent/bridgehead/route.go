package bridgehead

import (
	"bytes"
	"encoding/json"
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
// session/events; the prompt events go to the typed commands (AB6); a tool call that ended goes to the checks (Work).
func filters() map[string]bool {
	return map[string]bool{"PreToolUse": true, "PostToolUse": true, "PostToolUseFailure": true, "SessionStart": true, "PreCompact": true, "SessionEnd": true,
		"UserPromptSubmit": true, "UserPromptExpansion": true}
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
}

// post is what the route reads of each event itself, also of one that SE has no kind for.
type post struct {
	Hook    string `json:"hook_event_name"`
	Cwd     string `json:"cwd"`
	Session string `json:"session_id"`
	Agent   string `json:"agent_id"`
	Tool    string `json:"tool_name"`
	Command string `json:"command_name"`
	Record  string `json:"transcript_path"`
}

// answerWait is how long a hook waits for the route: a little less than the harness waits for the answer
// (localdoor.Wait, AB1.5 H14), so that it always gets one that says what happened. The work goes on after it.
func answerWait(event string) time.Duration { return localdoor.Wait(event) - 200*time.Millisecond }

// Route answers one hook post of the harness (route): {} when SE has nothing to say, and to a harness that it does not read; that is
// each one but Claude Code. A tool call whose answer does not come, because something in
// the daemon is stuck or breaks, passes, and its answer says that nobody checked it. Such a call counts once, also when
// the late route ends with no verdict after the answer.
func (b Bridge) Route(harness string, body []byte, header func(key string) string) []byte {
	if harness != "claude" {
		return []byte(`{}`)
	}
	var m post
	broken := json.Unmarshal(body, &m)
	if m.Hook == "" && len(body) > 0 {
		return httpForm("PreToolUse", unjudged("the call cannot be read: it is no JSON that names its event, or it is nested too deep"))
	}
	if broken != nil {
		return []byte(`{}`)
	}
	ev, _ := harnessio.Real{}.Event(body) // of the kind unknown when SE does not read it (C29)
	var late <-chan time.Time
	if b.Clock != nil {
		late = b.Clock.After(answerWait(m.Hook))
	}
	type result struct {
		answer sio.Answer
		broke  error
	}
	got := make(chan result, 1)
	missed := sync.OnceFunc(func() {
		b.Missed.add(1)
		if b.Missed != nil { // no answer waits for the line, and none breaks with it
			b.Missed.scans.Go(func() { _ = host.Caught(func() { b.passed(m.Cwd) }) })
		}
	})
	go func() {
		var r result
		r.broke = host.Caught(func() { r.answer = b.route(m, ev, header, missed) })
		got <- r
	}()
	cause := "no answer within " + answerWait(m.Hook).String()
	select {
	case r := <-got:
		if r.broke == nil {
			return httpForm(m.Hook, b.withLate(m, r.answer))
		}
		cause = r.broke.Error()
		still := ev
		still.Name, still.Args = "Bash", `{"command":"true"}`
		if m.Hook == "PreToolUse" && host.Caught(func() { b.route(m, still, header, func() {}) }) == nil {
			return httpForm(m.Hook, unjudged(cause)) // SE judges a call that does nothing, so this one is the cause
		}
	case <-late:
	}
	if m.Hook == "PreToolUse" {
		return httpForm(m.Hook, unchecked(cause, func() { go missed() })) // the answer does not wait for the count
	}
	return httpForm(m.Hook, unfinished(m, cause))
}

// withLate gives the answer a to the event m with what Late has for its chat. Only an answer that the agent reads takes
// it: one to a call that goes on, or to a prompt. The answer is on its way then, so it is not lost with one that came too late. At a
// prompt no subagent works in the foreground, so the agent of the session hears what is left of theirs.
func (b Bridge) withLate(m post, a sio.Answer) sio.Answer {
	if b.Late == nil || m.Session == "" || a.Block || a.Refuse ||
		!slices.Contains([]string{"PreToolUse", "PostToolUse", "UserPromptSubmit", "SessionStart"}, m.Hook) {
		return a
	}
	return with(sio.Answer{Context: b.Late(m.Session, m.Agent, m.Hook == "UserPromptSubmit")}, a)
}

// passed keeps in the log of its project that a tool call in the folder cwd passed with no verdict.
func (b Bridge) passed(cwd string) {
	if cwd == "" {
		return
	}
	if p, ok := b.At(cwd); ok && p.project() && p.Passed != nil {
		p.Passed(1, "the sentinel gave no verdict in time")
	}
}

// scan counts the calls of the transcript of m that got no answer, and gives the checks each file that such an edit wrote.
func (b Bridge) scan(m post, env map[string]string, p Place) {
	b.Missed.scan(m.Record, m.Hook, func(n int) {
		if p.Passed != nil {
			p.Passed(n, "SE did not run, or its parts did not")
		}
	}, func(file string) {
		if p.Work == nil {
			return
		}
		args, _ := json.Marshal(map[string]string{"file_path": file})
		ev := sio.Event{Kind: "post-tool", Dialect: "claude", Name: "Edit", Args: string(args), Chat: m.Session, Cwd: m.Cwd, Raw: []byte(`{}`)}
		for _, q := range b.places(ev, env, p) {
			q.work(ev, env)
		}
	})
}

// unfinished is the answer of a hook whose work did not end in time, or broke. Silence would look like an edit with no
// finding, like a session that SE knows, like a typed command of SE that the agent has to do, and like a prompt with
// nothing to tell. At any other event nobody misses the work: no answer.
func unfinished(m post, cause string) sio.Answer {
	a := sio.Answer{Notice: "SE did not finish its work for the hook " + m.Hook + ": " + cause}
	switch m.Hook {
	case "PostToolUse":
		if !slices.Contains([]string{"Write", "Edit", "MultiEdit"}, m.Tool) {
			return sio.Answer{} // no check follows the end of another tool
		}
		a.Context = "[SE] not checked yet: SE did not finish the check of this edit (" + cause + "), so that it names no " +
			"finding does not mean that there is none; remedy: later, run se check on the file"
	case "SessionStart":
		a.Context = "[SE] SE did not finish the start of this session (" + cause + "); remedy: run se status, which names the next step"
	case "PreCompact":
	case "UserPromptSubmit":
		a.Context = "[SE] SE did not finish its work for this prompt (" + cause + "): a new step or an open look can be missing here; remedy: run se status, which names the step and what is open"
	case "UserPromptExpansion":
		if !typed.Ours(m.Command) {
			return sio.Answer{}
		}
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

// route answers the hook event m: nothing unless the filter table catches the event and SE answers. ev is the event as SE reads
// it. missed counts the call as one with no verdict.
func (b Bridge) route(m post, ev sio.Event, header func(key string) string, missed func()) sio.Answer {
	if b.Session != nil && m.Session != "" { // HUB1.11: an open session holds the hub
		b.Session(m.Session, m.Hook != "SessionEnd")
	}
	if !Caught(m.Hook) {
		return sio.Answer{}
	}
	if b.Seen != nil && m.Cwd != "" {
		go b.Seen(m.Hook, m.Cwd)
	}
	p, ok := b.At(m.Cwd)
	if m.Hook == "SessionStart" || m.Hook == "UserPromptExpansion" && typed.Ours(m.Command) {
		// At waits as long as a prompt can. These two have more time, and their answer comes from the hub.
		for tries := openTries; ok && p.Hub == nil && tries > 0; tries-- {
			p, ok = b.At(m.Cwd)
		}
	}
	if !ok {
		return sio.Answer{}
	}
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
		b.scan(m, env, p)
	}
	if ev.Kind == "unknown" {
		return sio.Answer{}
	}
	q, ev, asks := b.typedAbove(ev, p)
	if asks != nil {
		return *asks
	}
	tops, act := b.acts(ev, env)
	places := b.places(ev, env, q)
	for _, top := range tops { // the projects for which the call runs se judge it too
		if q, ok := b.At(filepath.FromSlash(top)); ok && !slices.ContainsFunc(places, func(o Place) bool { return o.Top != "" && o.Top == q.Top }) {
			places = append(places, q)
		}
	}
	var out sio.Answer
	if _, _, ok := toolOf(ev); ok && act.Args != ev.Args { // the input of a tool of SE, with its project
		out.Input = act.Args
	}
	for _, q := range places { // the sentinel judges the call with the answer in it
		q.Missed = missed
		a := Answer(act, env, q)
		if a.Refuse {
			return a // one that refuses is enough
		}
		out = with(out, a)
	}
	if !p.project() {
		out = with(out, b.step(ev))
	}
	if m.Hook == "UserPromptSubmit" && p.Prompt != nil {
		if text, ok := p.Prompt(m.Session, ev.Args); ok { // the prompt goes on: the transcript keeps it for C04 error 4
			out.Context = both(out.Context, text)
		}
	}
	return out
}

// places gives the workspaces that the call ev is of: the SE projects that hold what it works in and what it writes, and p,
// the workspace of the session's folder, for all else. A session can work in several projects: in the folder above them it
// is in none.
func (b Bridge) places(ev sio.Event, env map[string]string, p Place) []Place {
	if b.Holder == nil || ev.Kind != "pre-tool" && ev.Kind != "post-tool" {
		return []Place{p}
	}
	ev.Kind = "pre-tool"
	a, ok := doors.Action(ev)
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

// set gives the variable name of env the value, in place of one that differs by its case: Windows writes Path.
func set(env map[string]string, name, value string) {
	maps.DeleteFunc(env, func(k, _ string) bool { return strings.EqualFold(k, name) })
	env[name] = value
}

// httpForm gives the answer a to the hook event in the form of an HTTP hook: a refusal is a deny on PreToolUse and a block on any
// other event. It is the form of a command hook (harness.Real.Answer), with the exit code in words.
func httpForm(event string, a sio.Answer) []byte {
	out, spec := map[string]any{}, map[string]any{"hookEventName": event}
	reason := strings.TrimSpace(strings.TrimSuffix(a.Reason+"; remedy: "+a.Remedy, "; remedy: "))
	switch {
	case a.Block || a.Refuse && event != "PreToolUse":
		out["decision"], out["reason"] = "block", reason
	case a.Refuse:
		spec["permissionDecision"], spec["permissionDecisionReason"] = "deny", reason
	default:
		if a.Notice != "" {
			out["systemMessage"] = a.Notice
		}
		if text := strings.TrimSpace(a.Context); text != "" {
			spec["additionalContext"] = text
		}
		if a.Input != "" && event == "PreToolUse" {
			spec["updatedInput"] = json.RawMessage(a.Input)
		}
	}
	if len(spec) > 1 {
		out["hookSpecificOutput"] = spec
	}
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	_ = e.Encode(out)
	return bytes.TrimSpace(b.Bytes())
}
