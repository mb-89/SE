// Package bridgehead is the far side of the hook bridgehead (AB1.5, DEC-U84): it runs in the daemon, behind the
// local door's hook route. It turns one hook event into a hub message of the instance agent and the verdict into
// the hook's answer. Its filter table names the events it catches; any other event passes at once. When SE cannot
// answer, the call passes with no text: a stalled SE must never stall the agent (DEC-3b, C25).
package bridgehead

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"se/internal/agent"
	"se/internal/agent/doors"
	"se/internal/agent/start"
	"se/internal/agent/typed"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/harness"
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

// The names the client uses.
const (
	EventsName = "session/events"
	CheckName  = doors.CheckName
)

// Answer gives the answer of the place to one hook event; env is the environment of its session. One that says nothing lets
// the event pass.
func (p Place) Answer(ev sio.Event, env map[string]string) sio.Answer {
	if p.Feed != nil && (ev.Kind == "session-start" || ev.Kind == "prompt") && project(p.Files) {
		_ = p.Feed.Refresh(p.Hub) // the band shows what it can; a failure never stalls the agent (C25)
	}
	switch ev.Kind {
	case "prompt":
		if p.Hub == nil {
			if !p.project() {
				return sio.Answer{}
			}
			return unfinished("UserPromptSubmit", noHub, ev)
		}
		back := p.work(ev, env) // the settings of the chat come first
		if back.Block {
			return back
		}
		note, _ := typed.Hook{Notes: p.Notes}.Prompt(ev)
		return with(with(note, back), p.guide(ev))
	case "typed-command":
		return p.typed(ev, env)
	case "session-start", "pre-compact", "session-end":
		return p.session(ev, env)
	case "post-tool":
		if a, ok := doors.Ended(ev); ok { // the sentinel looks at what the call left, also when that is no se.yaml any more; no answer: the next look finds it
			if v, err := check(p.Hub, a); err == nil && v.Cause != "" {
				r, what := refusal(ev, v), "refused"
				if v.Allow {
					what = "warning"
				}
				return sio.Answer{Event: ev.Kind, Context: "[SE] " + what + " after the call: " + r.Reason + "; remedy: " + r.Remedy}
			}
		}
		return p.work(ev, env)
	case "pre-tool":
		if a, no := typed.Sender(ev); no {
			return a
		}
		return p.judge(ev, env)
	}
	return sio.Answer{}
}

// typed answers a typed command of SE that does not need the agent (AB6); the settings of the chat come first.
func (p Place) typed(ev sio.Event, env map[string]string) sio.Answer {
	var back sio.Answer
	if typed.Ours(ev.Name) {
		if back = p.work(ev, env); back.Block {
			return back
		}
	}
	of := p.Tools
	if of == nil {
		of = resolve.Default
	}
	tools, err := of()
	if err != nil {
		return sio.Answer{Event: ev.Kind, Block: true, Reason: cli.RefusedLine(err)}
	}
	a, ok := typed.Hook{Tools: tools, Hub: p.Hub, Notes: p.Notes, Used: p.Used}.Typed(ev)
	if ok {
		a.Reason = strings.TrimSuffix(a.Reason+"\n"+back.Notice, "\n")
	}
	return a
}

// session answers the start and the end of a session and a compaction: the message for session/events, the work of the elements,
// and at a start who SE is, its state and the step context (AB1.4).
func (p Place) session(ev sio.Event, env map[string]string) sio.Answer {
	s, _ := session(ev, env)
	written := write(p.Hub, s)
	a := with(p.work(ev, env), identify(ev, env, p.Files))
	if ev.Kind != "session-start" {
		return a
	}
	// No hub: the start still identifies (DEC-U84), and says that SE does not know the project yet.
	if p.Hub == nil && p.project() {
		a = with(a, unfinished("SessionStart", noHub, ev))
	}
	if written == nil {
		a = with(with(a, p.restate(ev, env)), p.guide(ev))
	}
	if p.Files != nil {
		if b, err := p.Files.Read(sio.ProjectFile); err == nil && sio.MarkOf(b) == sio.Unmarked {
			r := settings.NoMark()
			line := "SE: " + r.Cause + "; remedy: " + r.Remedy
			a = with(a, sio.Answer{Notice: line, Context: line})
		}
	}
	return a
}

// judge gives the verdict of the sentinel on a tool call.
func (p Place) judge(ev sio.Event, env map[string]string) sio.Answer {
	a, _ := Action(ev)
	if !p.project() { // the rules of SE judge no call of a foreign project (C13); an SE project it writes to guards itself
		if p.Foreign != nil {
			if v := p.Foreign(a); v != nil {
				return refusal(ev, v)
			}
		}
		return sio.Answer{}
	}
	if f, ok := p.Files.(sio.Files); ok {
		a.Text, a.Words = doors.Edit(f, ev)
		if p.Mark != nil {
			a.Act = doors.Mark(f, ev, p.Mark)
		}
	}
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

// work gives the answer of the elements to the event (Place.Work).
func (p Place) work(ev sio.Event, env map[string]string) sio.Answer {
	if p.Work == nil {
		return sio.Answer{Event: ev.Kind}
	}
	return p.Work(ev, env)
}

// with gives one answer of two that let the call pass: what each of them says, once, and the input that one of them gives in place
// of the call's own.
func with(a, b sio.Answer) sio.Answer {
	once := func(x, y string) string {
		if x == y {
			return x
		}
		return strings.Trim(x+"\n"+y, "\n")
	}
	a.Notice, a.Context, a.Reason = once(a.Notice, b.Notice), once(a.Context, b.Context), once(a.Reason, b.Reason)
	a.Event, a.Input, a.Block = cmp.Or(a.Event, b.Event), cmp.Or(b.Input, a.Input), a.Block || b.Block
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
func project(fs start.Reader) bool {
	return fs != nil && sio.IsProject(fs)
}

// identify gives the identity of SE for a session start (AB1.3): nothing where SE's status bar shows or after a
// compaction; else the notice for the person and the context for the agent.
func identify(ev sio.Event, env map[string]string, fs start.Reader) sio.Answer {
	a := sio.Answer{Event: ev.Kind}
	if ev.Kind != "session-start" || source(ev) == "compact" || start.BarShows(ev.Dialect, env, fs) {
		return a
	}
	id := start.Identify(releases.This(), sio.Home(env)+"/.se", fs)
	a.Notice, a.Context = id.Notice, id.Context
	return a
}

// source gives the source of a session start: startup, resume, clear or compact.
func source(ev sio.Event) string {
	var m struct {
		Source string `json:"source"`
	}
	_ = json.Unmarshal(ev.Raw, &m)
	return m.Source
}

// restate gives SE's state for the session start after a compaction or a resume (AB4.3 D1); none for any other source.
func (p Place) restate(ev sio.Event, env map[string]string) (a sio.Answer) {
	src := source(ev)
	if src != "compact" && src != "resume" {
		return a
	}
	if h, err := p.Hub.Port(Instance); err == nil {
		lines, _ := doors.Restate(h, src, env["SE_PACKAGE"], p.Clock)
		a.Context = strings.Join(lines, "\n")
	}
	return a
}

// guide gives the step context of the event (AB1.4): at a session start, and at a prompt whose step changed in the
// chat. No hub port: none.
func (p Place) guide(ev sio.Event) (a sio.Answer) {
	if h, err := p.Hub.Port(Instance); err == nil {
		a.Context = strings.Join(p.Guide.Context(h, ev.Chat, ev.Kind, source(ev)), "\n")
	}
	return a
}

// noHub is why a hook got no answer of the hub: its workspace did not open yet.
const noHub = "the hub does not open this workspace"

// port gives the port of the agent on h.
func port(h sio.Hub) (sio.HubPort, error) {
	if h == nil {
		return nil, msg.Refuse(errid.AgentWorkspaceClosed, noHub,
			"the hub opens the workspace of each session", "run se status in the project; it starts or joins the hub")
	}
	return h.Port(Instance)
}

// write writes the session message on session/events.
func write(h sio.Hub, s *msg.Session) error {
	p, err := port(h)
	if err != nil {
		return err
	}
	return p.Write(EventsName, s)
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
	ms, err := p.Call(CheckName, a)
	for end := c.Now().Add(judgeWait); starting(err) && c.Now().Before(end); ms, err = p.Call(CheckName, a) {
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
	return nil, msg.Refuse(errid.AgentVerdictNone, fmt.Sprintf("%s gave %d messages, and not one verdict", CheckName, len(ms)),
		CheckName+" gives one verdict", "run RUNME setup install, which starts a new hub")
}

// session gives the session message of a session event, or false (A3). The role and package come from env (A5).
func session(ev sio.Event, env map[string]string) (*msg.Session, bool) {
	var event string
	switch ev.Kind {
	case "session-start":
		event = "start"
		if src := source(ev); src == "resume" || src == "compact" {
			event = "resume"
		}
	case "pre-compact":
		event = "compaction"
	case "session-end":
		event = "end"
	default:
		return nil, false
	}
	role := "main"
	if env["SE_ROLE"] == "worker" {
		role = "worker"
	}
	return &msg.Session{Type: "session", V: 1, Event: event, Session: ev.Chat, Role: role,
		Package: env["SE_PACKAGE"], Harness: ev.Dialect}, true
}

// Action gives the action of a PreToolUse event, or false (A4): the door's (AB4.1).
func Action(ev sio.Event) (*msg.Action, bool) { return doors.Action(ev) }
