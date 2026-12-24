// Package typed runs a typed /se: command before the model (AB6, SP7). Commands that need the agent go through the
// agent; others don't. A command needs the agent, its judgement or its context, when its manifest says
// needs-agent: true (resolve.Command.NeedsAgent). Every other session command runs here: its request goes on the
// hub as the person, with the proof "typed command", and its answer blocks the prompt, so no model turn runs.
package typed

import (
	"errors"
	"slices"
	"strings"

	"se/internal/agent/agentname"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io/port"
	"se/internal/msg"
	"se/internal/resolve"
)

// instance is the hook client's instance in the wiring.
const instance = agentname.ModuleName

// prefix starts the name of each of SE's typed commands: the plugin se.
const prefix = "se:"

// Ours says whether the typed command with this name is one of SE's.
func Ours(name string) bool { return strings.HasPrefix(name, prefix) }

// Proof is the proof of a person that a typed command carries (DEC-U22).
const Proof = "typed command"

// addNote is the request of /se:note.
const addNote = "notes/add"

// Notes is the state folder door (statedir) that keeps the agent's note between two hook calls (T5).
type Notes interface {
	Read(name string) ([]byte, error)
	Write(name string, data []byte) error
	Delete(name string) error
}

// Hook answers the hook events of typed commands. Notes nil: the agent is not told.
type Hook struct {
	Tools *resolve.Registry
	Hub   sio.Hub
	Notes Notes
	Used  func(name string) // hears the name of each command that it sends, for the op log; nil: nobody
}

// Typed answers a typed-command event. false: the command goes to the agent unchanged (it needs the agent, or it is
// no command of SE).
func (h Hook) Typed(ev sio.Event) (sio.Answer, bool) {
	name, ok := strings.CutPrefix(ev.Name, prefix)
	if ev.Kind != "typed-command" || !ok || h.Tools == nil {
		return sio.Answer{}, false
	}
	words := append(strings.Fields(name), cli.Fields(ev.Args)...)
	line := cli.Line{Tools: h.Tools}
	found, ok := line.Find(words)
	if !ok {
		return h.group(ev, words)
	}
	t, _ := h.Tools.Get(found)
	rest := words[len(strings.Fields(found)):]
	switch {
	case !t.In(resolve.PlaceSession):
		return block(ev, cli.RefusedLine(msg.Refuse(errid.AgentCommandPlace, "/se:"+t.Name+" is no session command",
			"a command runs only in the places its manifest declares",
			"run se "+t.Name+" in the shell, or ask the agent"))), true
	case t.NeedsAgent:
		return sio.Answer{}, false
	case slices.ContainsFunc(rest, func(w string) bool { return w == "-h" || w == "--help" }):
		return block(ev, strings.TrimSuffix(cli.Help(t), "\n")), true
	}
	args, fixes, err := cli.ParseCorrected(t, rest)
	if err != nil {
		return block(ev, cli.RefusedLine(err)), true
	}
	if h.Used != nil {
		h.Used(t.Name)
	}
	text, warnings, err := h.call(t, args, ev.Chat)
	if err != nil {
		return block(ev, cli.RefusedLine(err)), true
	}
	var lines []string
	for _, f := range fixes {
		lines = append(lines, f.Line())
	}
	lines = append(lines, text)
	lines = append(lines, warnings...)
	if t.Request == addNote { // private: the agent learns that the person took a note, not its words (F54.b)
		ev.Args = ""
	}
	if err := h.note(ev, text, warnings); err != nil {
		lines = append(lines, "se: warning: the agent is not told of this command: "+err.Error())
	}
	a := block(ev, strings.Join(lines, "\n"))
	a.Context = strings.Join(warnings, "\n") // the warning reaches the agent as the hook's does (PS3.6 V4)
	return a, true
}

// Asks says whether the typed command name asks SE for something of a project: it is one of the session commands of tools
// (nil: SE's own) that SE answers itself.
func Asks(name string, tools func() (*resolve.Registry, error)) bool {
	name, ok := strings.CutPrefix(name, prefix)
	if !ok || name == "" {
		return false
	}
	if tools == nil {
		tools = resolve.Default
	}
	reg, err := tools()
	if err != nil {
		return false
	}
	t, ok := reg.Get(name)
	return !ok || t.In(resolve.PlaceSession) && !t.NeedsAgent
}

// group answers a typed name that starts the names of session commands, like /se:cfg alone; any other name goes to
// the agent.
func (h Hook) group(ev sio.Event, words []string) (sio.Answer, bool) {
	var names []string
	for _, t := range h.Tools.In(resolve.PlaceSession) {
		if len(words) > 0 && strings.HasPrefix(t.Name, words[0]+" ") {
			names = append(names, "/se:"+t.Name)
		}
	}
	if len(names) == 0 {
		return sio.Answer{}, false
	}
	return block(ev, cli.RefusedLine(msg.Refuse(errid.AgentCommandGroup, "/se:"+words[0]+" needs a command",
		"one of "+strings.Join(names, ", "), "type one of them; add -h for its usage"))), true
}

// call sends the tool's request as the person and gives the answer as the shell shows it, and the warning lines of
// the verdicts that allow with a cause (cli.Warning).
func (h Hook) call(t resolve.Tool, args map[string]any, session string) (string, []string, error) {
	if h.Hub == nil {
		return "", nil, msg.Refuse(errid.HubNone, "no hub in this hook call", "/se:"+t.Name+" asks the hub of the machine",
			"run se once in the project to start the hub, then type the command again")
	}
	p, err := h.Hub.Port(instance)
	if err != nil {
		return "", nil, err
	}
	ms, err := p.Call(t.Request, &msg.Request{Type: "request", V: msg.Version("request"),
		Kind: t.Request, Args: args, Actor: "person", Proof: Proof, Session: session})
	if err != nil {
		return "", nil, err
	}
	var out, warnings []string
	shown, more := cli.Fold(ms)
	for _, m := range shown {
		if v, ok := m.(*msg.Verdict); ok && cli.Warning(v) != "" {
			warnings = append(warnings, cli.Warning(v))
			continue
		}
		if s := cli.Show(m); s != "" {
			out = append(out, s)
		}
	}
	if len(ms) == 0 { // a list with nothing in it, as in the shell
		return "none", warnings, nil
	}
	if len(out) == 0 {
		return "done", warnings, nil
	}
	if more != "" {
		out = append(out, more)
	}
	return strings.Join(out, "\n"), warnings, nil
}

// block is the answer that shows text to the person and stops the prompt (T4).
func block(ev sio.Event, text string) sio.Answer {
	return sio.Answer{Event: ev.Kind, Block: true, Reason: text}
}

// noteName gives the state file of the session's note; "" for no session.
func noteName(session string) string {
	if session == "" || strings.ContainsAny(session, `/\:`) || session == "." || session == ".." {
		return ""
	}
	return "typed-" + session + ".txt"
}

// note adds one line to the session's note for the agent (T5).
func (h Hook) note(ev sio.Event, text string, warnings []string) error {
	n := noteName(ev.Chat)
	if h.Notes == nil || n == "" {
		return nil
	}
	old, err := h.Notes.Read(n)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return err
	}
	first, _, _ := strings.Cut(text, "\n")
	typed := strings.TrimSpace("/" + ev.Name + " " + ev.Args)
	entry := "- the person typed " + typed + ": " + first + "\n"
	for _, w := range warnings {
		entry += "  " + w + "\n"
	}
	return h.Notes.Write(n, append(old, []byte(entry)...))
}

// Prompt gives the agent's note of a prompt event as context and removes it, so the agent is told once. false: no
// note.
func (h Hook) Prompt(ev sio.Event) (sio.Answer, bool) {
	n := noteName(ev.Chat)
	if ev.Kind != "prompt" || h.Notes == nil || n == "" {
		return sio.Answer{}, false
	}
	b, err := h.Notes.Read(n)
	if err != nil || len(b) == 0 {
		return sio.Answer{}, false
	}
	if err := h.Notes.Delete(n); err != nil {
		return sio.Answer{}, false // told again next time rather than twice now
	}
	return sio.Answer{Event: ev.Kind, Context: "SE ran these typed commands of the person since your last turn " +
		"(no model turn ran for them):\n" + string(b)}, true
}
