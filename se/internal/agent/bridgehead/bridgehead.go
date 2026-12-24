// Package bridgehead is the far side of the hook bridgehead (AB1.5, DEC-U84): it runs in the daemon, behind the
// local door's hook route. It turns one hook event into a hub message of the instance agent and the verdict into
// the hook's answer. Its filter table names the events it catches; any other event passes at once. When SE cannot
// answer, the call passes with no text: a stalled SE must never stall the agent (DEC-3b, C25). The route and the
// benchmark's replay (BM1.1) both call RunAt, so the replay measures the logic that ships.
package bridgehead

import (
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

// RunAt answers one hook event at the place p, its hub, files, notes, feed and guide: the exit code, standard output and standard error
// for the harness. The guide (AB1.4) adds the step context at a
// session start, and at a prompt whose step changed in that chat.
func RunAt(stdin []byte, env map[string]string, p Place) (int, string, string) {
	h, fs := p.Hub, p.Files
	ad := harness.Real{}
	ev, err := ad.Event(stdin)
	if err != nil { // no event SE reads: it passes (C29)
		return 0, "", ""
	}
	if p.Feed != nil && (ev.Kind == "session-start" || ev.Kind == "prompt") && project(fs) {
		_ = p.Feed.Refresh(h) // the band shows what it can; a failure never stalls the agent (C25)
	}
	if h == nil && ev.Kind == "prompt" {
		if !p.project() {
			return 0, "", ""
		}
		return ad.Answer(unfinished("UserPromptSubmit", noHub, stdin))
	}
	var back sio.Answer
	if ev.Kind == "prompt" || ev.Kind == "typed-command" && typed.Ours(ev.Name) { // the settings of the chat come first
		if back = p.work(ev, env); back.Block {
			return ad.Answer(back)
		}
	}
	if a, ok := typedAnswer(ev, p); ok { // AB6: typed commands, the agent's note, and the senders of a prompt
		if a.Block {
			a.Reason = strings.TrimSuffix(a.Reason+"\n"+back.Notice, "\n")
		} else {
			a = with(a, back)
		}
		if ev.Kind == "prompt" {
			a.Context = join(a.Context, guide(ev, h, p.Guide))
		}
		return ad.Answer(a)
	}
	if ev.Kind == "prompt" {
		if a := with(sio.Answer{Event: ev.Kind, Context: join("", guide(ev, h, p.Guide))}, back); a.Context != "" || a.Notice != "" {
			return ad.Answer(a)
		}
		return 0, "", ""
	}
	if s, ok := session(ev, env); ok {
		written := write(h, s)
		a := with(p.work(ev, env), identify(ev, env, fs))
		// No hub: the start still identifies (DEC-U84), and says that SE does not know the project yet.
		if h == nil && ev.Kind == "session-start" && p.project() {
			a = with(a, unfinished("SessionStart", noHub, stdin))
		}
		if written == nil {
			if lines, err := restate(ev, env, p); err == nil && len(lines) > 0 {
				a.Context = join(a.Context, lines)
			}
			a.Context = join(a.Context, guide(ev, h, p.Guide))
		}
		if ev.Kind == "session-start" && unmarked(fs) {
			r := settings.NoMark()
			line := "SE: " + r.Cause + "; remedy: " + r.Remedy
			a.Notice, a.Context = strings.TrimPrefix(a.Notice+"\n"+line, "\n"), strings.TrimPrefix(a.Context+"\n"+line, "\n")
		}
		if a.Context == "" && a.Notice == "" {
			return 0, "", ""
		}
		return ad.Answer(a)
	}
	if ev.Kind == "post-tool" {
		if a, ok := doors.Ended(ev); ok { // the sentinel looks at what the call left, also when that is no se.yaml any more; no answer: the next look finds it
			if v, err := check(h, a); err == nil && v.Cause != "" {
				r, what := refusal(ev, v), "refused"
				if v.Allow {
					what = "warning"
				}
				said := "[SE] " + what + " after the call: " + r.Reason + "; remedy: " + r.Remedy
				if v.Person == "" {
					return 0, said, ""
				}
				return ad.Answer(sio.Answer{Event: ev.Kind, Context: said, Notice: v.Person}) // the person sees this line
			}
		}
		return ad.Answer(p.work(ev, env))
	}
	if ev.Kind == "agent-end" && p.project() {
		return ad.Answer(p.Turns.ended(ev, h))
	}
	a, ok := Action(ev)
	if !ok {
		return 0, "", ""
	}
	if !p.project() { // the rules of SE judge no call of a foreign project (C13); an SE project it writes to guards itself
		if p.Foreign != nil {
			if v := p.Foreign(a); v != nil {
				return ad.Answer(refusal(ev, v))
			}
		}
		return 0, "", ""
	}
	if f, ok := fs.(sio.Files); ok {
		a.Text, a.Words = doors.Edit(f, ev)
		if p.Mark != nil {
			a.Act = doors.Mark(f, ev, p.Mark)
		}
	}
	out := sio.Answer{Event: ev.Kind}
	v, err := check(h, a)
	switch {
	case tooLong(err, a):
		return ad.Answer(unjudged(ev.Kind, "it is long, and the sentinel did not end it in time"))
	case err != nil && plain(h, a): // the sentinel answers, so it is this call that it cannot judge
		return ad.Answer(unjudged(ev.Kind, err.Error()))
	case err != nil: // no verdict: the call passes (DEC-U84), says so, and SE counts it
		out = unchecked(ev.Kind, err.Error(), p.Missed)
	case !v.Allow:
		return ad.Answer(refusal(ev, v))
	case v.Rule != "" && v.Cause != "": // a sentinel rule at warn (PS3.1): the call passes, the agent learns why
		out.Context = v.Reason
	}
	if l, ok := line.Of(a); ok { // each se of the line gets the chat ID, so that se knows the agent's call (C39 door)
		out.Input, _ = ad.Door(ev, line.WithChat(l, env, ev.Chat)) // Claude Code takes a rewrite
	}
	if out.Context == "" && out.Input == "" {
		return 0, "", ""
	}
	return ad.Answer(out)
}

// work gives the answer of the elements to the event (Place.Work).
func (p Place) work(ev sio.Event, env map[string]string) sio.Answer {
	if p.Work == nil {
		return sio.Answer{Event: ev.Kind}
	}
	return p.Work(ev, env)
}

// with gives the answer a with the lines of b after its own.
func with(a, b sio.Answer) sio.Answer {
	a.Notice = strings.Trim(a.Notice+"\n"+b.Notice, "\n")
	a.Context = strings.Trim(a.Context+"\n"+b.Context, "\n")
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
func unchecked(event, cause string, missed func()) sio.Answer {
	if missed != nil {
		missed()
	}
	return sio.Answer{Event: event, Notice: "SE did not check this tool call, and let it pass: " + cause,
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
func unjudged(event, cause string) sio.Answer {
	return sio.Answer{Event: event, Refuse: true, Reason: "SE cannot judge this call: " + cause + "; expected: a call that SE can read",
		Remedy: "write it in a simpler way: a shorter line, a script in a file that you run by its path, or fewer things in one call"}
}

// typedAnswer answers the events of AB6: a typed /se: command that does not need the agent, the agent's note on
// the next prompt, and a sender's call with a /se: line, which is refused before sentinel/check. false: none of them.
func typedAnswer(ev sio.Event, p Place) (sio.Answer, bool) {
	switch ev.Kind {
	case "typed-command":
		of := p.Tools
		if of == nil {
			of = resolve.Default
		}
		tools, err := of()
		if err != nil {
			return sio.Answer{Event: ev.Kind, Block: true, Reason: cli.RefusedLine(err)}, true
		}
		return typed.Hook{Tools: tools, Hub: p.Hub, Notes: p.Notes, Used: p.Used}.Typed(ev)
	case "prompt":
		return typed.Hook{Notes: p.Notes}.Prompt(ev)
	case "pre-tool":
		return typed.Sender(ev)
	}
	return sio.Answer{}, false
}

// unmarked says whether the client runs in an SE project whose se.yaml has no mark (sio.Unmarked).
func unmarked(fs start.Reader) bool {
	if fs == nil {
		return false
	}
	b, err := fs.Read(sio.ProjectFile)
	return err == nil && sio.MarkOf(b) == sio.Unmarked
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

// restate gives SE's state for the session start after a compaction or a resume (AB4.3 D1); none for any other
// event or source.
func restate(ev sio.Event, env map[string]string, place Place) ([]string, error) {
	src := source(ev)
	if ev.Kind != "session-start" || (src != "compact" && src != "resume") {
		return nil, nil
	}
	p, err := place.Hub.Port(Instance)
	if err != nil {
		return nil, err
	}
	return doors.Restate(p, src, env["SE_PACKAGE"], place.Clock)
}

// guide gives the step context of the event (AB1.4): at a session start, and at a prompt whose step changed in the
// chat. No hub port: none.
func guide(ev sio.Event, h sio.Hub, g *agent.Guide) []string {
	if ev.Kind != "session-start" && ev.Kind != "prompt" {
		return nil
	}
	p, err := h.Port(Instance)
	if err != nil {
		return nil
	}
	return g.Context(p, ev.Chat, ev.Kind, source(ev))
}

// join adds lines to the context, one per line.
func join(context string, lines []string) string {
	if len(lines) == 0 {
		return context
	}
	return strings.TrimPrefix(context+"\n"+strings.Join(lines, "\n"), "\n")
}

// noHub is why a hook got no answer of the hub: its workspace did not open yet.
const noHub = "the hub does not open this workspace"

// closed is the refusal when the hub does not open the workspace of the event.
func closed() error {
	return msg.Refuse(errid.AgentWorkspaceClosed, noHub,
		"the hub opens the workspace of each session", "run se status in the project; it starts or joins the hub")
}

// noVerdict is the refusal of an answer of sentinel/check that is not one verdict: it gave what.
func noVerdict(what string) error {
	return msg.Refuse(errid.AgentVerdictNone, CheckName+" gave "+what,
		CheckName+" gives one verdict", "run RUNME setup install, which starts a new hub")
}

// write writes the session message on session/events.
func write(h sio.Hub, s *msg.Session) error {
	if h == nil {
		return closed()
	}
	p, err := h.Port(Instance)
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
	if !errors.As(err, &r) {
		return err != nil && strings.Contains(err.Error(), "no responders") // the hub opens the workspace anew, as after a change of se.yaml
	}
	return r.ID == errid.HubUnanswered && strings.HasPrefix(r.Cause, "no responder") || r.ID == errid.HubModuleStopped
}

// check asks sentinel/check for the verdict of a.
func check(h sio.Hub, a *msg.Action) (*msg.Verdict, error) {
	if h == nil {
		return nil, closed()
	}
	p, err := h.Port(Instance)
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
	if len(ms) != 1 {
		return nil, noVerdict(strconv.Itoa(len(ms)) + " messages")
	}
	v, ok := ms[0].(*msg.Verdict)
	if !ok {
		return nil, noVerdict("a message that is no verdict")
	}
	return v, nil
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
