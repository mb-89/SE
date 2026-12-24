// Package bridgehead is the far side of the hook bridgehead (AB1.5, DEC-U84): it runs in the daemon, behind the
// local door's hook route. It turns one hook event into a hub message of the instance agent and the verdict into
// the hook's answer. Its filter table names the events it catches; any other event passes at once. When SE cannot
// answer, the call passes with no text: a stalled SE must never stall the agent (DEC-3b, C25). The route and the
// benchmark's replay (BM1.1) both call Place.Answer, so the replay measures the logic that ships.
package bridgehead

import (
	"cmp"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"se/internal/agent"
	"se/internal/agent/doors"
	"se/internal/agent/start"
	"se/internal/agent/typed"
	"se/internal/cli"
	"se/internal/errid"
	"se/internal/io/clock"
	"se/internal/io/harness"
	sio "se/internal/io/port"
	"se/internal/io/releases"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/sentinel/line"
	"se/internal/settings"
)

// Instance is the element instance of the client in the wiring.
const Instance = agent.ModuleName

// Wait is how long a call waits for its answer (AB1 D2).
const Wait = 2 * time.Second

// EventsName is the value that the session messages go to.
const EventsName = "session/events"

// Answer gives the answer of the place to one hook event; env is the environment of its session. One that says nothing lets the
// event pass.
func (p Place) Answer(ev sio.Event, env map[string]string) sio.Answer {
	if p.Feed != nil && (ev.Kind == "session-start" || ev.Kind == "prompt") && project(p.Files) {
		_ = p.Feed.Refresh(p.Hub) // the band shows what it can; a failure never stalls the agent (C25)
	}
	switch ev.Kind {
	case "prompt":
		return p.prompt(ev, env)
	case "typed-command":
		return p.typed(ev, env)
	case "session-start", "pre-compact", "session-end":
		return p.session(ev, env)
	case "pre-tool":
		if a, no := typed.Sender(ev); no {
			return a
		}
		return p.judge(ev, env)
	case "post-tool":
		return p.ended(ev, env)
	}
	return sio.Answer{}
}

// prompt answers a prompt: the settings of the chat, what the agent has to know of the typed commands, and the step context when the step
// changed in the chat (AB1.4).
func (p Place) prompt(ev sio.Event, env map[string]string) sio.Answer {
	if p.Hub == nil && !p.project() {
		return sio.Answer{}
	}
	if p.Hub == nil {
		return unfinished("UserPromptSubmit", noHub, ev)
	}
	back := p.work(ev, env) // the settings of the chat come first
	if back.Block {
		return back
	}
	note, _ := typed.Hook{Notes: p.Notes}.Prompt(ev)
	return with(with(note, back), sio.Answer{Context: p.guide(ev)})
}

// typed answers a typed command of SE that does not need the agent (AB6); the settings of the chat come first.
func (p Place) typed(ev sio.Event, env map[string]string) sio.Answer {
	if !typed.Ours(ev.Name) {
		return sio.Answer{}
	}
	back := p.work(ev, env)
	if back.Block {
		return back
	}
	tools, err := p.tools()
	if err != nil {
		return sio.Answer{Event: ev.Kind, Block: true, Reason: cli.RefusedLine(err)}
	}
	a, ok := typed.Hook{Tools: tools, Hub: p.Hub, Notes: p.Notes, Used: p.Used}.Typed(ev)
	if ok {
		a.Reason = strings.TrimSuffix(a.Reason+"\n"+back.Notice, "\n")
	}
	return a
}

// ended answers a tool call that ran. The sentinel looks at what a call of a shell left, also when that is no se.yaml any more; no
// answer: the next look finds it.
func (p Place) ended(ev sio.Event, env map[string]string) sio.Answer {
	if a, ok := doors.Ended(ev); ok {
		if v, err := check(p.Hub, a); err == nil && v.Cause != "" {
			r, what := refusal(ev, v), "refused"
			if v.Allow {
				what = "warning"
			}
			return sio.Answer{Event: ev.Kind, Context: "[SE] " + what + " after the call: " + r.Reason + "; remedy: " + r.Remedy}
		}
	}
	return p.work(ev, env)
}

// session answers the start and the end of a session, and a compaction: it tells the hub, and gives the work of the elements. At a start it
// says too who SE is, its state and the step context (AB1.4).
func (p Place) session(ev sio.Event, env map[string]string) sio.Answer {
	s, _ := session(ev, env)
	h, err := port(p.Hub)
	if err == nil {
		err = h.Write(EventsName, s)
	}
	a := p.work(ev, env)
	if ev.Kind != "session-start" {
		return a
	}
	src := source(ev)
	if src != "compact" && !start.BarShows(ev.Dialect, env, p.Files) { // who SE is, where its status bar does not show it (AB1.3)
		id := start.Identify(releases.This(), sio.Home(env)+"/.se", p.Files)
		a = with(a, sio.Answer{Notice: id.Notice, Context: id.Context})
	}
	if p.Hub == nil && p.project() { // no hub: the start still says who SE is (DEC-U84), and that SE does not know the project yet
		a = with(a, unfinished("SessionStart", noHub, ev))
	}
	if err == nil {
		if src == "compact" || src == "resume" { // AB4.3 D1; an error gives no line
			state, _ := doors.Restate(h, src, env["SE_PACKAGE"], p.Clock)
			a = with(a, sio.Answer{Context: strings.Join(state, "\n")})
		}
		a = with(a, sio.Answer{Context: p.guide(ev)})
	}
	if p.Files != nil {
		if b, err := p.Files.Read(sio.ProjectFile); err == nil && sio.MarkOf(b) == sio.Unmarked { // an SE project whose se.yaml has no mark
			r := settings.NoMark()
			line := "SE: " + r.Cause + "; remedy: " + r.Remedy
			a = with(a, sio.Answer{Notice: line, Context: line})
		}
	}
	return a
}

// judge answers a tool call before it runs, with the verdict of the sentinel.
func (p Place) judge(ev sio.Event, env map[string]string) sio.Answer {
	a, _ := doors.Action(ev)
	if !p.project() { // the rules of SE judge no call of a foreign project (C13); an SE project it writes to guards itself
		if p.Foreign != nil {
			if v := p.Foreign(a); v != nil {
				return refusal(ev, v)
			}
		}
		return sio.Answer{}
	}
	doors.Edits(p.Files, ev, a, p.Mark)
	out := sio.Answer{Event: ev.Kind}
	v, err := check(p.Hub, a)
	switch {
	case tooLong(err, a):
		return unjudged("it is long, and the sentinel did not end it in time")
	case err != nil && plain(p.Hub, a): // the sentinel answers, so it is this call that it cannot judge
		return unjudged(err.Error())
	case err != nil: // no verdict: the call passes (DEC-U84), says so, and SE counts it
		out = unchecked(err.Error(), p.Missed)
	case !v.Allow:
		return refusal(ev, v)
	case v.Rule != "" && v.Cause != "": // a sentinel rule at warn (PS3.1): the call passes, the agent learns why
		out.Context = v.Reason
	}
	if l, ok := line.Of(a); ok { // each se of the line gets the chat ID, so that se knows the agent's call (C39 door)
		out.Input, _ = harness.Real{}.Door(ev, line.WithChat(l, env, ev.Chat)) // Claude Code takes a rewrite
	}
	return out
}

// tools gives the commands that a person can type at the place.
func (p Place) tools() (*resolve.Registry, error) {
	if p.Tools == nil {
		return resolve.Default()
	}
	return p.Tools()
}

// work gives the answer of the elements to the event (Place.Work).
func (p Place) work(ev sio.Event, env map[string]string) sio.Answer {
	if p.Work == nil {
		return sio.Answer{Event: ev.Kind}
	}
	return p.Work(ev, env)
}

// with gives one answer of two that let the call pass: what each of them says, once, the lines of b after those of a, and the input that one
// of them gives in place of the call's own.
func with(a, b sio.Answer) sio.Answer {
	once := func(x, y string) string {
		if x == y {
			return x
		}
		return strings.Trim(x+"\n"+y, "\n")
	}
	a.Notice, a.Context, a.Reason = once(a.Notice, b.Notice), once(a.Context, b.Context), once(a.Reason, b.Reason)
	a.Event, a.Input, a.Block = cmp.Or(a.Event, b.Event), cmp.Or(a.Input, b.Input), a.Block || b.Block
	return a
}

// refusal gives the answer of a verdict that refuses the call.
func refusal(ev sio.Event, v *msg.Verdict) sio.Answer {
	reason := v.Cause
	if v.Rule != "" {
		reason = v.Rule + ": " + reason
	}
	if v.Expectation != "" {
		reason += "; expected: " + v.Expectation
	}
	return sio.Answer{Event: ev.Kind, Refuse: true, Reason: reason, Remedy: v.Remedy}
}

// unchecked is the answer of a tool call that no rule looked at. The call passes: with a broken SE the agent must be
// able to repair it (the person, PS3.7 S11). The daemon runs, so the band does not show the fault: this text does, to
// the agent and to the person. A call that was not checked never looks like one that was. missed counts the call; nil:
// nobody counts.
func unchecked(cause string, missed func()) sio.Answer {
	if missed != nil {
		missed()
	}
	return sio.Answer{Event: "pre-tool", Notice: "SE did not check this tool call, and let it pass: " + cause,
		Context: "[SE] not checked: the sentinel gave no verdict on this call, so it passes with no check (" + cause +
			"). No rule of SE looked at it: see for yourself that it forces no push, writes nothing outside the project " +
			"and blesses nothing, and tell the person when it did."}
}

// longText is how many bytes make the text of a call a long one.
const longText = 1 << 10

// tooLong says whether the sentinel took the action a and gave no answer in time, and a has a long text. Its text then is the cause, and
// the call must not pass: else an agent could write one that no rule sees. The sentinel judges one call after the other, so a second
// question would only wait behind this one. For a short text it is no cause: a slow disk is no fault of the call.
func tooLong(err error, a *msg.Action) bool {
	var r *msg.Refusal
	return errors.As(err, &r) && r.ID == errid.HubUnanswered && !starting(err) && len(strings.Join(a.Args, " ")) >= longText
}

// plain says whether the sentinel gives a verdict on a call that does nothing, from the folder of the action a. When it does, and not on a
// itself, a is the cause: such a call must not pass. When it does not, SE is broken or away, and unchecked holds.
func plain(h sio.Hub, a *msg.Action) bool {
	_, err := check(h, &msg.Action{Type: "action", V: 1, Actor: a.Actor, Via: a.Via, Tool: "bash", Args: []string{"true"}, Paths: []string{}, Cwd: a.Cwd, Session: a.Session})
	return err == nil
}

// unjudged is the answer of a tool call that the sentinel cannot judge while it judges others: a refusal.
func unjudged(cause string) sio.Answer {
	return sio.Answer{Event: "pre-tool", Refuse: true, Reason: "SE cannot judge this call: " + cause + "; expected: a call that SE can read",
		Remedy: "write it in a simpler way: a shorter line, a script in a file that you run by its path, or fewer things in one call"}
}

// project says whether the client runs in an SE project: se.yaml in the repository's root marks it. Only there the
// sentinel judges a call, and the band's feed is written; SE keeps no file in a foreign project, so the band shows ??
// there.
func project(fs sio.Files) bool {
	return fs != nil && sio.IsProject(fs)
}

// source gives the source of a session start: startup, resume, clear or compact.
func source(ev sio.Event) string {
	var m struct {
		Source string `json:"source"`
	}
	_ = json.Unmarshal(ev.Raw, &m)
	return m.Source
}

// guide gives the step context of the event (AB1.4): at a session start, and at a prompt whose step changed in the
// chat. No hub port: none.
func (p Place) guide(ev sio.Event) string {
	h, err := port(p.Hub)
	if err != nil {
		return ""
	}
	return strings.Join(p.Guide.Context(h, ev.Chat, ev.Kind, source(ev)), "\n")
}

// noHub is why a hook got no answer of the hub: its workspace did not open yet.
const noHub = "the hub does not open this workspace"

// port opens the port of the client on the hub; it is refused when the hub does not open the workspace of the event.
func port(h sio.Hub) (sio.HubPort, error) {
	if h == nil {
		return nil, msg.Refuse(errid.AgentWorkspaceClosed, noHub,
			"the hub opens the workspace of each session", "run se status in the project; it starts or joins the hub")
	}
	return h.Port(Instance)
}

// How long a tool call waits for a sentinel that starts, and how often it asks: well under the wait of the hook.
const (
	judgeWait  = 1500 * time.Millisecond
	judgeEvery = 50 * time.Millisecond
)

// starting says whether nobody answers the request yet, or the sentinel ended with it: the next one has not seen it. An answer that
// comes late is another matter: it is not asked again.
func starting(err error) bool {
	var r *msg.Refusal
	return errors.As(err, &r) && (r.ID == errid.HubUnanswered && strings.HasPrefix(r.Cause, "no responder") || r.ID == errid.HubModuleStopped)
}

// check asks sentinel/check for the verdict of a.
func check(h sio.Hub, a *msg.Action) (*msg.Verdict, error) {
	p, err := port(h)
	if err != nil {
		return nil, err
	}
	// The part that answers starts a moment after the workspace opens, or after se new made it a project: a call of that moment
	// waits for it and does not go unchecked. No responder means that nobody has the request, so to ask again is safe.
	c := clock.Real{}
	ms, err := p.Call(doors.CheckName, a)
	for end := c.Now().Add(judgeWait); starting(err) && c.Now().Before(end); ms, err = p.Call(doors.CheckName, a) {
		<-c.After(judgeEvery)
	}
	if err != nil {
		return nil, err
	}
	if len(ms) == 1 {
		if v, ok := ms[0].(*msg.Verdict); ok {
			return v, nil
		}
	}
	return nil, msg.Refuse(errid.AgentVerdictNone, doors.CheckName+" gave "+strconv.Itoa(len(ms))+" messages that are not one verdict",
		doors.CheckName+" gives one verdict", "run RUNME setup install, which starts a new hub")
}

// session gives the session message of a session event, or false (A3). The role and package come from env (A5).
func session(ev sio.Event, env map[string]string) (*msg.Session, bool) {
	event, ok := map[string]string{"session-start": "start", "pre-compact": "compaction", "session-end": "end"}[ev.Kind]
	if !ok {
		return nil, false
	}
	if src := source(ev); event == "start" && (src == "resume" || src == "compact") {
		event = "resume"
	}
	role := "main"
	if env["SE_ROLE"] == "worker" {
		role = "worker"
	}
	return &msg.Session{Type: "session", V: 1, Event: event, Session: ev.Chat, Role: role,
		Package: env["SE_PACKAGE"], Harness: ev.Dialect}, true
}
