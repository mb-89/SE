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
	"time"

	"se/internal/agent"
	"se/internal/agent/doors"
	"se/internal/agent/start"
	"se/internal/agent/statusbar"
	"se/internal/agent/typed"
	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/io/releases"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/settings"
)

// Instance is the element instance of the client in the wiring.
const Instance = agent.ModuleName

// Wait is how long a call waits for its answer (AB1 D2).
const Wait = 2 * time.Second

// The names the client uses.
const (
	EventsName = "session/events"
	GuardName  = doors.GuardName
)

// Run answers one hook event on h, with fs to read the files of the identity at a session start (AB1.3): the exit
// code, standard output and standard error for the harness.
func Run(stdin []byte, env map[string]string, h sio.Hub, fs start.Reader) (int, string, string) {
	return RunWith(stdin, env, h, fs, nil, nil)
}

// RunWith is Run with notes, the state folder door of the agent's note (AB6 T5), and feed, the files port of the
// status band's feed (AB5). nil: the agent is not told, and no feed is written.
func RunWith(stdin []byte, env map[string]string, h sio.Hub, fs start.Reader, notes typed.Notes, feed *statusbar.Writer) (int, string, string) {
	return RunAt(stdin, env, Place{Hub: h, Files: fs, Notes: notes, Feed: feed})
}

// RunAt is Run in the place pl: its hub, files, notes, feed and guide. The guide (AB1.4) adds the step context at a
// session start, and at a prompt whose step changed in that chat.
func RunAt(stdin []byte, env map[string]string, pl Place) (int, string, string) {
	h, fs, notes, feed := pl.Hub, pl.Files, pl.Notes, pl.Feed
	ad := harness.Real{}
	ev, err := ad.Event(stdin)
	if err != nil { // no event SE reads: it passes (C29)
		return 0, "", ""
	}
	if feed != nil && (ev.Kind == "session-start" || ev.Kind == "prompt") && project(fs) {
		_ = feed.Refresh(h) // the band shows what it can; a failure never stalls the agent (C25)
	}
	if a, ok := typedAnswer(ev, h, notes); ok { // AB6: typed commands, the agent's note, and the senders of a prompt
		if ev.Kind == "prompt" {
			a.Context = join(a.Context, guide(ev, h, pl.Guide))
		}
		return ad.Answer(a)
	}
	if ev.Kind == "prompt" {
		if lines := guide(ev, h, pl.Guide); len(lines) > 0 {
			return ad.Answer(sio.Answer{Event: ev.Kind, Context: join("", lines)})
		}
		return 0, "", ""
	}
	if s, ok := session(ev, env); ok {
		a := identify(ev, env, fs)
		// No hub: the start still identifies, and adds nothing else (DEC-U84).
		if write(h, s) == nil {
			if lines, err := restate(ev, env, h); err == nil && len(lines) > 0 {
				a.Context = join(a.Context, lines)
			}
			a.Context = join(a.Context, guide(ev, h, pl.Guide))
		}
		if a.Context == "" && a.Notice == "" {
			return 0, "", ""
		}
		return ad.Answer(a)
	}
	a, ok := Action(ev)
	if !ok {
		return 0, "", ""
	}
	v, err := check(h, a)
	if err != nil { // no verdict: the call passes (DEC-U84), and says so
		return ad.Answer(unchecked(ev.Kind, err.Error()))
	}
	if v.Allow {
		if v.Guard != "" && v.Cause != "" { // a sentinel rule at warn (PS3.1): the call passes, the agent learns why
			return ad.Answer(sio.Answer{Event: ev.Kind, Context: v.Reason})
		}
		return 0, "", ""
	}
	reason := v.Cause
	if v.Guard != "" {
		reason = v.Guard + ": " + reason
	}
	if v.Expectation != "" {
		reason += "; expected: " + v.Expectation
	}
	return ad.Answer(sio.Answer{Event: ev.Kind, Refuse: true, Reason: reason, Remedy: v.Remedy})
}

// unchecked is the answer of a tool call that no rule looked at. The call passes: with a broken SE the agent must be
// able to repair it (the person, PS3.7 S11). The daemon runs, so the band does not show the fault: this text does, to
// the agent and to the person. A call that was not checked never looks like one that was.
func unchecked(event, cause string) sio.Answer {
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
			return sio.Answer{Event: ev.Kind, Block: true, Reason: "se: refused: " + err.Error()}, true
		}
		return typed.Hook{Tools: tools, Hub: h, Notes: notes}.Typed(ev)
	case "prompt":
		return typed.Hook{Notes: notes}.Prompt(ev)
	case "pre-tool":
		return typed.Sender(ev)
	}
	return sio.Answer{}, false
}

// project says whether the client runs in an SE project: se.yaml in the repository's root (DEC-U13). The band's
// feed is written only there; SE keeps no file in a foreign project, so the band shows ?? there.
func project(fs start.Reader) bool {
	if fs == nil {
		return false
	}
	_, err := fs.Read(settings.ProjectFile)
	return err == nil
}

// Home gives the person's home folder under env.
func Home(env map[string]string) string {
	if h := env["HOME"]; h != "" {
		return h
	}
	return env["USERPROFILE"]
}

// identify gives the identity of SE for a session start (AB1.3): nothing where SE's status bar shows or after a
// compaction; else the notice for the person and the context for the agent.
func identify(ev sio.Event, env map[string]string, fs start.Reader) sio.Answer {
	a := sio.Answer{Event: ev.Kind}
	if ev.Kind != "session-start" || source(ev) == "compact" || start.BarShows(ev.Dialect, env, fs) {
		return a
	}
	id := start.Identify(releases.This, Home(env)+"/.se", fs)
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
func restate(ev sio.Event, env map[string]string, h sio.Hub) ([]string, error) {
	src := source(ev)
	if ev.Kind != "session-start" || (src != "compact" && src != "resume") {
		return nil, nil
	}
	p, err := h.Port(Instance)
	if err != nil {
		return nil, err
	}
	return doors.Restate(p, src, env["SE_PACKAGE"])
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

// write writes the session message on session/events.
func write(h sio.Hub, s *msg.Session) error {
	if h == nil {
		return errors.New("the hub does not open this workspace")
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
		return nil, errors.New("the hub does not open this workspace")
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
		return nil, errors.New("guard/check gave " + strconv.Itoa(len(ms)) + " messages, want one verdict")
	}
	v, ok := ms[0].(*msg.Verdict)
	if !ok {
		return nil, errors.New("guard/check gave no verdict")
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
