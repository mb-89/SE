// Package bridgehead is the far side of the hook bridgehead (AB1.5, DEC-U84): it runs in the daemon, behind the
// local door's hook route. It turns one hook event into a hub message of the instance agent and the verdict into
// the hook's answer. Its filter table names the events it catches; any other event passes at once. When SE cannot
// answer, the call passes with no text: a stalled SE must never stall the agent (DEC-3b, C25). The route and the
// benchmark's replay (BM1.1) both call Run, so the replay measures the logic that ships.
package bridgehead

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"se/internal/agent"
	"se/internal/agent/doors"
	"se/internal/agent/start"
	"se/internal/agent/typed"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/io/releases"
	"se/internal/msg"
	"se/internal/process/guards/line"
	"se/internal/resolve"
	"se/internal/settings"
)

// Instance is the element instance of the client in the wiring.
const Instance = agent.ModuleName

// The names the client uses.
const (
	EventsName = "session/events"
	GuardName  = doors.GuardName
)

// Run answers one hook event on h, with fs to read the files of the identity at a session start (AB1.3): the exit
// code, standard output and standard error for the harness.
func Run(stdin []byte, env map[string]string, h sio.Hub, fs start.Reader) (int, string, string) {
	return RunAt(stdin, env, Place{Hub: h, Files: fs})
}

// RunAt is Run at the place p: its hub, files, notes, feed and guide. The guide (AB1.4) adds the step context at a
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
	if a, ok := typedAnswer(ev, h, p.Notes); ok { // AB6: typed commands, the agent's note, and the senders of a prompt
		if ev.Kind == "prompt" {
			a.Context = join(a.Context, guide(ev, h, p.Guide))
		}
		return ad.Answer(a)
	}
	if ev.Kind == "prompt" {
		if lines := guide(ev, h, p.Guide); len(lines) > 0 {
			return ad.Answer(sio.Answer{Event: ev.Kind, Context: join("", lines)})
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
		if a, ok := doors.Ended(ev); ok { // the sentinel looks at what the call left, also when that is no se.yaml any more
			if v, err := check(h, a); err == nil && v.Cause != "" {
				r, what := refusal(ev, v), "refused"
				if v.Allow {
					what = "warning"
				}
				return 0, "[SE] " + what + " after the call: " + r.Reason + "; remedy: " + r.Remedy, ""
			}
			return 0, "", ""
		}
		return ad.Answer(p.work(ev, env))
	}
	a, ok := Action(ev)
	if !ok {
		return 0, "", ""
	}
	if !p.project() { // the rules of SE judge no call of a foreign project (C13); an SE project it writes to guards itself
		if p.Foreign != nil {
			if v := p.Foreign(a); v != nil && v.Allow {
				return ad.Answer(sio.Answer{Event: ev.Kind, Context: v.Reason})
			} else if v != nil {
				return ad.Answer(refusal(ev, v))
			}
		}
		return 0, "", ""
	}
	out := sio.Answer{Event: ev.Kind}
	if p.Asked != nil {
		p.Asked()
	}
	v, err := check(h, a)
	var big *msg.Refusal
	switch {
	case errors.As(err, new(sio.Silent)): // the check has the call and does not come back: that is no verdict to let it pass
		return ad.Answer(hung(ev.Kind, err.Error()))
	case errors.As(err, &big) && big.ID == errid.HubMessageSize: // no length of a call gets it past the rules
		return ad.Answer(sio.Answer{Event: ev.Kind, Refuse: true, Reason: "the call is too long for SE to read: " + big.Cause + "; expected: SE reads each call before it runs",
			Remedy: "make several calls of it, or write the text into files, one part at a time"})
	case err != nil: // no verdict: the call passes (DEC-U84), says so, and SE counts it
		out = unchecked(ev.Kind, err.Error(), p.Missed)
	case !v.Allow:
		return ad.Answer(refusal(ev, v))
	case v.Guard != "" && v.Cause != "": // a sentinel rule at warn (PS3.1): the call passes, the agent learns why
		out.Context = v.Reason
	}
	if a.Tool == "bash" { // each se of the line gets the chat ID, so that se knows the agent's call (C39 door)
		input, no := chatID(ad, ev, a.Args[0], env)
		if no != nil && err == nil { // with no verdict the call passes all the same
			return ad.Answer(*no)
		}
		out.Input = input
	}
	if out.Context == "" && out.Input == "" {
		return 0, "", ""
	}
	return ad.Answer(out)
}

// chatID gives the input of the agent's shell call ev with the chat ID in each se of its line cmd. A harness that cannot change a call gets no
// shell: an se with no chat ID would not know the settings of the chat.
func chatID(ad harness.Real, ev sio.Event, cmd string, env map[string]string) (input string, no *sio.Answer) {
	input, err := ad.Door(ev, line.WithChat(cmd, env, ev.Chat))
	if errors.Is(err, sio.ErrNoRewrite) {
		return "", &sio.Answer{Event: ev.Kind, Refuse: true, Reason: "this harness cannot give the chat ID to a shell call",
			Remedy: "run SE's commands through the tools of se mcp"}
	}
	return input, nil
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
	if v.Guard != "" {
		reason = v.Guard + ": " + reason
	}
	if v.Expectation != "" {
		reason += "; expected: " + v.Expectation
	}
	return sio.Answer{Event: ev.Kind, Refuse: true, Reason: reason, Remedy: v.Remedy}
}

// hung refuses a tool call whose check began and did not come back in a minute. The hub ends a check that hangs with its process, and a
// new one stands a moment later: so the same call, sent again, gets its verdict.
func hung(event, cause string) sio.Answer {
	return sio.Answer{Event: event, Refuse: true, Reason: "SE's check of this call hangs or was cut, so the call did not run: " + cause + "; expected: a verdict before each call",
		Remedy: "SE starts its check again by itself: wait some seconds and send the same call again; if that is refused so too, tell the person to run RUNME setup repair in a terminal"}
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

// typedAnswer answers the events of AB6: a typed /se: command that does not need the agent, the agent's note on
// the next prompt, and a sender's call with a /se: line, which is refused before guard/check. false: none of them.
func typedAnswer(ev sio.Event, h sio.Hub, notes typed.Notes) (sio.Answer, bool) {
	switch ev.Kind {
	case "typed-command":
		tools, err := resolve.Default()
		if err != nil {
			return sio.Answer{Event: ev.Kind, Block: true, Reason: cli.RefusedLine(err)}, true
		}
		return typed.Hook{Tools: tools, Hub: h, Notes: notes}.Typed(ev)
	case "prompt":
		return typed.Hook{Notes: notes}.Prompt(ev)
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
	id := start.Identify(releases.This, sio.Home(env)+"/.se", fs)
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

// noVerdict is the refusal of an answer of guard/check that is not one verdict: it gave what.
func noVerdict(what string) error {
	return msg.Refuse(errid.AgentVerdictNone, GuardName+" gave "+what,
		GuardName+" gives one verdict", "run RUNME setup install, which starts a new hub")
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

// check asks guard/check for the verdict of a.
func check(h sio.Hub, a *msg.Action) (*msg.Verdict, error) {
	if h == nil {
		return nil, closed()
	}
	p, err := h.Port(Instance)
	if err != nil {
		return nil, err
	}
	ms, err := p.Call(GuardName, a)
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
