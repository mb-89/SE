// Command se-hook is the hook client of AB1.2 (AB1 D2): the harness starts it once per hook event. It turns the
// event into a hub message of the instance agent and the verdict into the hook's answer. When SE cannot answer, the
// call passes and the client prints a critical finding: a stalled SE must never stall the agent (DEC-3b, C25).
package main

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"se/internal/agent/start"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/git"
	"se/internal/io/harness"
	"se/internal/io/releases"
	"se/internal/msg"
)

// instance is the element instance of the client in wiring.yaml.
const instance = "agent"

// wait is how long a call waits for its answer (AB1 D2).
const wait = 2 * time.Second

// The names the client uses.
const (
	eventsName = "session/events"
	guardName  = "guard/check"
)

func main() {
	in, _ := io.ReadAll(os.Stdin) // an unreadable input passes
	env := map[string]string{}
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	dir, err := os.Getwd()
	if err != nil {
		dir = "."
	}
	top := git.Top(dir)
	h := seHub(env, top)
	code, out, errs := run(in, env, h, disk(env, top))
	h.Close()
	os.Stdout.WriteString(out)
	os.Stderr.WriteString(errs)
	os.Exit(code)
}

// home gives the person's home folder under env.
func home(env map[string]string) string {
	if h := env["HOME"]; h != "" {
		return h
	}
	return env["USERPROFILE"]
}

// disk is the files port of the repository at top, with the home folder and the installed SE (~/.se), as se has
// it (cmd/se). The client only reads through it.
func disk(env map[string]string, top string) sio.Files {
	h := home(env)
	return files.Real{Root: top, Rules: files.Rules{Owners: files.Default(), Temp: os.TempDir(), Install: h + "/.se", Home: h},
		Clock: clock.Real{}}
}

// seHub is the hub of the project at top, as se opens it (cmd/se), with the call wait of D2. The daemon is the se
// program beside se-hook: the client starts no hub program of its own (A8). With SE_HUB_OFF=1 it routes in this
// process (HUB1.3).
func seHub(env map[string]string, top string) *hub.Lazy {
	return hub.NewLazy(func() (*hub.Bus, error) {
		o := hub.Options{Wait: wait}
		if hub.Off(env) {
			return hub.OpenSE(nil, clock.Real{}, env, top, hub.Embedded(), o)
		}
		m, err := hub.ForSE(env, runtime.GOOS)
		if err != nil {
			return nil, err
		}
		m.Exe = filepath.Join(filepath.Dir(m.Exe), "se")
		if runtime.GOOS == "windows" {
			m.Exe += ".exe"
		}
		if _, err := os.Stat(m.Exe); err != nil {
			return nil, errors.New("no se program beside se-hook at " + m.Exe + " to start the hub")
		}
		return hub.OpenSE(m, clock.Real{}, env, top, hub.Embedded(), o)
	})
}

// run answers one hook event on h, with the files port fs: the exit code, standard output and standard error for
// the harness.
func run(stdin []byte, env map[string]string, h sio.Hub, fs sio.Files) (int, string, string) {
	ad := harness.Real{}
	ev, err := ad.Event(stdin)
	if err != nil { // no event SE reads: it passes (C29)
		return 0, "", ""
	}
	if s, ok := session(ev, env); ok {
		a := identify(ev, env, fs)
		if err := write(h, s); err != nil {
			f := failed(ev, "session/events not written: "+err.Error())
			a.Context = strings.TrimPrefix(a.Context+"\n"+f.Context, "\n")
		}
		if a.Context == "" && a.Notice == "" {
			return 0, "", ""
		}
		return ad.Answer(a)
	}
	a, ok := action(ev)
	if !ok {
		return 0, "", ""
	}
	v, err := check(h, a)
	if err != nil {
		return ad.Answer(failed(ev, "no guard verdict: "+err.Error()))
	}
	if v.Allow {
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

// identify gives the identity of SE for a session start (AB1.3): nothing where SE's status bar shows or after a
// compaction; else the notice for the person and the context for the agent.
func identify(ev sio.Event, env map[string]string, fs sio.Files) sio.Answer {
	a := sio.Answer{Event: ev.Kind}
	var m struct {
		Source string `json:"source"`
	}
	_ = json.Unmarshal(ev.Raw, &m)
	if ev.Kind != "session-start" || m.Source == "compact" || start.BarShows(ev.Dialect, env, fs) {
		return a
	}
	id := start.Identify(releases.This, home(env)+"/.se", fs)
	a.Notice, a.Context = id.Notice, id.Context
	return a
}

// write writes the session message on session/events.
func write(h sio.Hub, s *msg.Session) error {
	p, err := h.Port(instance)
	if err != nil {
		return err
	}
	return p.Write(eventsName, s)
}

// check asks guard/check for the verdict of a.
func check(h sio.Hub, a *msg.Action) (*msg.Verdict, error) {
	p, err := h.Port(instance)
	if err != nil {
		return nil, err
	}
	ms, err := p.Call(guardName, a)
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
	return &msg.Session{Stamp: msg.Stamp{Type: "session", V: 1}, Event: event, Session: ev.Chat, Role: role,
		Package: env["SE_PACKAGE"], Harness: ev.Dialect}, true
}

// shells maps a shell tool of Claude Code to the shell of the action (SH1.1's finding).
func shells() map[string]string { return map[string]string{"Bash": "bash", "PowerShell": "pwsh"} }

// action gives the action of a PreToolUse event, or false (A4).
func action(ev sio.Event) (*msg.Action, bool) {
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
	a := &msg.Action{Stamp: msg.Stamp{Type: "action", V: 1}, Actor: "agent", Via: "hook", Tool: ev.Name,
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
