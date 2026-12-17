// Package hookclient is the logic of the hook client of AB1.2 (AB1 D2): it turns one hook event into a hub message
// of the instance agent and the verdict into the hook's answer. When SE cannot answer, the call passes and the
// client prints a critical finding: a stalled SE must never stall the agent (DEC-3b, C25). The program se-hook
// and the benchmark's replay (BM1.1) both call Run, so the replay measures the client that ships.
package hookclient

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"se/internal/agent/doors"
	"se/internal/agent/start"
	"se/internal/agent/statusbar"
	"se/internal/agent/typed"
	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/io/releases"
	"se/internal/msg"
	"se/internal/registry"
	"se/internal/settings"
)

// Instance is the element instance of the client in wiring.yaml.
const Instance = "agent"

// Wait is how long a call waits for its answer (AB1 D2).
const Wait = 2 * time.Second

// The names the client uses.
const (
	EventsName = "session/events"
	GuardName  = "guard/check"
)

// Run answers one hook event on h, with fs to read the files of the identity at a session start (AB1.3): the exit
// code, standard output and standard error for the harness.
func Run(stdin []byte, env map[string]string, h sio.Hub, fs start.Reader) (int, string, string) {
	return RunWith(stdin, env, h, fs, nil, nil)
}

// RunWith is Run with notes, the state folder door of the agent's note (AB6 T5), and feed, the files port of the
// status band's feed (AB5). nil: the agent is not told, and no feed is written.
func RunWith(stdin []byte, env map[string]string, h sio.Hub, fs start.Reader, notes typed.Notes, feed statusbar.Files) (int, string, string) {
	ad := harness.Real{}
	ev, err := ad.Event(stdin)
	if err != nil { // no event SE reads: it passes (C29)
		return 0, "", ""
	}
	if feed != nil && (ev.Kind == "session-start" || ev.Kind == "prompt") && project(fs) {
		_ = statusbar.Refresh(h, feed) // the band shows what it can; a failure never stalls the agent (C25)
	}
	if a, ok := typedAnswer(ev, h, notes); ok { // AB6: typed commands, the agent's note, and the senders of a prompt
		return ad.Answer(a)
	}
	if s, ok := session(ev, env); ok {
		a := identify(ev, env, fs)
		if err := write(h, s); err != nil {
			f := failed(ev, "session/events not written: "+err.Error())
			a.Context = strings.TrimPrefix(a.Context+"\n"+f.Context, "\n")
		} else if lines, err := restate(ev, env, h); err != nil {
			f := failed(ev, "state not restated: "+err.Error())
			a.Context = strings.TrimPrefix(a.Context+"\n"+f.Context, "\n")
		} else if len(lines) > 0 {
			a.Context = strings.TrimPrefix(a.Context+"\n"+strings.Join(lines, "\n"), "\n")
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
	if err != nil {
		return ad.Answer(failed(ev, "no guard verdict: "+err.Error()))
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

// typedAnswer answers the events of AB6: a typed /se: command that does not need the agent, the agent's note on
// the next prompt, and a sender's call with a /se: line, which is refused before guard/check. false: none of them.
func typedAnswer(ev sio.Event, h sio.Hub, notes typed.Notes) (sio.Answer, bool) {
	switch ev.Kind {
	case "typed-command":
		tools, err := registry.Default()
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
	var m struct {
		Source string `json:"source"`
	}
	_ = json.Unmarshal(ev.Raw, &m)
	if ev.Kind != "session-start" || m.Source == "compact" || start.BarShows(ev.Dialect, env, fs) {
		return a
	}
	id := start.Identify(releases.This, Home(env)+"/.se", fs)
	a.Notice, a.Context = id.Notice, id.Context
	return a
}

// restate gives SE's state for the session start after a compaction or a resume (AB4.3 D1); none for any other
// event or source.
func restate(ev sio.Event, env map[string]string, h sio.Hub) ([]string, error) {
	var m struct {
		Source string `json:"source"`
	}
	_ = json.Unmarshal(ev.Raw, &m)
	if ev.Kind != "session-start" || (m.Source != "compact" && m.Source != "resume") {
		return nil, nil
	}
	p, err := h.Port(Instance)
	if err != nil {
		return nil, err
	}
	return doors.Restate(p, m.Source, env["SE_PACKAGE"])
}

// write writes the session message on session/events.
func write(h sio.Hub, s *msg.Session) error {
	p, err := h.Port(Instance)
	if err != nil {
		return err
	}
	return p.Write(EventsName, s)
}

// check asks guard/check for the verdict of a.
func check(h sio.Hub, a *msg.Action) (*msg.Verdict, error) {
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

// failed is the answer when SE cannot answer: the call passes with a critical finding and its remedy (A6).
func failed(ev sio.Event, cause string) sio.Answer {
	return sio.Answer{Event: ev.Kind, Context: "critical: SE did not answer this " + ev.Kind + " event (" + cause +
		"); the call passes unguarded; remedy: run `se` once in the project to start the hub, and check that SE's " +
		"elements run (RUNME setup repair)"}
}

// session gives the session message of a session event, or false (A3). The role and package come from env (A5).
func session(ev sio.Event, env map[string]string) (*msg.Session, bool) {
	var event string
	switch ev.Kind {
	case "session-start":
		var m struct {
			Source string `json:"source"`
		}
		_ = json.Unmarshal(ev.Raw, &m)
		event = "start"
		if m.Source == "resume" || m.Source == "compact" {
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

// shells maps a shell tool of Claude Code to the shell of the action (SH1.1's finding).
func shells() map[string]string { return map[string]string{"Bash": "bash", "PowerShell": "pwsh"} }

// Action gives the action of a PreToolUse event, or false (A4).
func Action(ev sio.Event) (*msg.Action, bool) {
	if ev.Kind != "pre-tool" {
		return nil, false
	}
	var in struct {
		Command  string `json:"command"`
		File     string `json:"file_path"`
		Path     string `json:"path"`
		Notebook string `json:"notebook_path"`
	}
	_ = json.Unmarshal([]byte(ev.Args), &in)
	a := &msg.Action{Type: "action", V: 1, Actor: "agent", Via: "hook", Tool: ev.Name,
		Args: []string{}, Paths: []string{}}
	if sh, ok := shells()[ev.Name]; ok {
		a.Tool, a.Args = sh, []string{in.Command}
	}
	for _, p := range []string{in.File, in.Path, in.Notebook} {
		if p != "" {
			a.Paths = append(a.Paths, p)
		}
	}
	return a, true
}
