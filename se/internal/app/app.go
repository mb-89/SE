// Package app is SE's main function. `se` main (cmd/se) builds the real I/O modules and calls Run; a test hands in
// the fakes and calls Run in memory, so it meets the code at the command line without a spawned binary (E10).
// Run sends each command to the element that answers it and prints the answer in the C43 form (E4).
package app

import (
	"encoding/json"
	"io"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/checks"
	"se/internal/cli"
	"se/internal/delegate"
	"se/internal/guidance"
	"se/internal/install"
	sio "se/internal/io"
	"se/internal/land"
	"se/internal/learn"
	"se/internal/state"
	"se/internal/testsel"
)

type command func(x sio.IO, args []string, stdin io.Reader) cli.Answer

// commands are the commands of the contracts (C28) and the element that answers each. nil: not built yet.
var commands = map[string]command{
	"bench": nil, "change": nil, "correct": nil,
	"explain": nil, "house-rules": nil, "mcp": nil,
	"raid": nil, "release": nil, "trace": nil, "upgrade": nil,
	"version":    nil,
	"retro":      func(x sio.IO, _ []string, _ io.Reader) cli.Answer { return learn.Retro(x, install.Found(x.Programs)) },
	"step":       func(x sio.IO, args []string, _ io.Reader) cli.Answer { return state.StepCmd(x, args) },
	"findings":   func(x sio.IO, args []string, _ io.Reader) cli.Answer { return checks.Findings(x, args) },
	"new":        func(x sio.IO, args []string, _ io.Reader) cli.Answer { return state.New(x, args) },
	"state":      func(x sio.IO, args []string, _ io.Reader) cli.Answer { return state.State(x, args, checks.Critical(x)) },
	"check":      func(x sio.IO, args []string, _ io.Reader) cli.Answer { return checks.Check(x, args) },
	"checkpoint": func(x sio.IO, args []string, _ io.Reader) cli.Answer { return state.Checkpoint(x, args) },
	"config":     func(x sio.IO, args []string, _ io.Reader) cli.Answer { return state.Config(x, schema(), args) },
	"decide":     func(x sio.IO, args []string, _ io.Reader) cli.Answer { return guidance.Decide(x, args) },
	"hook":       nil, // Run answers it in the harness form
	"install":    func(x sio.IO, args []string, _ io.Reader) cli.Answer { return install.Install(x, args) },
	"land":       func(x sio.IO, args []string, _ io.Reader) cli.Answer { return land.Land(x, schema(), args) },
	"mode":       func(x sio.IO, _ []string, _ io.Reader) cli.Answer { return cli.Result(state.Mode(x.Files)) },
	"test":       func(x sio.IO, args []string, _ io.Reader) cli.Answer { return testsel.Test(x, args) },
}

// schema is the key schema (C04): each element declares the settings it reads, with their defaults.
func schema() state.Schema {
	return state.NewSchema(checks.Settings(), delegate.Settings(), learn.Settings())
}

func init() {
	commands["--list"] = func(x sio.IO, _ []string, _ io.Reader) cli.Answer { return list(x) } // list reads commands
	api.Registry["E2.setting"] = func(x sio.IO, args json.RawMessage) (any, error) { return state.SettingCall(x, schema(), args) }
}

// Run runs one `se` command and answers its exit code.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer, x sio.IO) int {
	cmd := strings.Join(args, " ")
	if len(args) == 0 {
		return cli.Refuse("no command", "se --list").Write(cmd, stdout, stderr)
	}
	if args[0] == "hook" {
		a, kind := hook(x, cmd, stdin)
		return a.Hook(x.Harness, kind, cmd, stdout, stderr)
	}
	run, known := commands[args[0]]
	if !known {
		model, _ := state.Model(x.Files) // a model it cannot read has no steps to name
		names := tools()
		for _, s := range model {
			if s.ID == args[0] {
				return cli.Stub.Write(cmd, stdout, stderr) // a step target (C42): running a step is not built yet
			}
			names = append(names, s.ID)
		}
		near := cli.Closest(args[0], names)
		return cli.Refuse("unknown command "+args[0], "use "+strings.Join(near, " or ")).Write(cmd, stdout, stderr)
	}
	if run == nil {
		return cli.Stub.Write(cmd, stdout, stderr)
	}
	a := run(x, args[1:], stdin)
	code := a.Write(cmd, stdout, stderr)
	if state.Mode(x.Files) == "SE" {
		_ = learn.Log(x, "cli", "se "+cmd, results[a.Kind], a.Details...) // each command logs one line (E4, C06)
	}
	return code
}

// tools are the names of the commands, sorted.
func tools() []string {
	names := make([]string, 0, len(commands))
	for n := range commands {
		if n != "hook" && n != "--list" {
			names = append(names, n)
		}
	}
	slices.Sort(names)
	return names
}

// list is `se --list` (C28): the steps, generated from the process model (C42; E4 keeps no copy of the step
// graph), and the tools, one line each.
func list(x sio.IO) cli.Answer {
	model, err := state.Model(x.Files)
	if err != nil {
		return cli.Fail(err.Error(), "check process/model.toml")
	}
	lines := []string{"steps:"}
	for _, s := range model {
		lines = append(lines, "  "+s.ID+"  "+s.Name)
	}
	lines = append(lines, "tools:")
	for _, n := range tools() {
		lines = append(lines, "  "+n)
	}
	return cli.Result(strings.Join(lines, "\n"))
}

// results name the kind of an answer in the op log.
var results = map[cli.Kind]string{cli.Done: "ok", cli.Refusal: "refused", cli.Critical: "failed", cli.NotBuilt: "not built"}

// hook is `se hook <event>`: the harness sends a hook event on stdin (C39). It answers the event and its kind.
func hook(x sio.IO, cmd string, stdin io.Reader) (cli.Answer, string) {
	b, err := io.ReadAll(stdin)
	if err != nil {
		return cli.Fail("cannot read the hook event ("+err.Error()+")", "run the hook again"), ""
	}
	ev, err := x.Harness.Event(b)
	if err != nil {
		// A payload in no dialect SE reads is allowed and logged: a guard that blocks all work is worse (C29).
		if state.Mode(x.Files) == "SE" {
			_ = learn.Log(x, "hook", "se "+cmd, err.Error())
		}
		return cli.Result(""), ev.Kind
	}
	if ev.Cwd != "" && x.At != nil {
		x = x.At(ev.Cwd) // the event's folder may be a subfolder, or another repository (C13)
	}
	return answer(x, ev), ev.Kind
}

// answer sends a hook event to the element that answers it.
func answer(x sio.IO, ev sio.Event) cli.Answer {
	switch {
	case ev.Kind == "typed-command":
		return state.Typed(x, schema(), ev)
	case ev.Kind == "session-start":
		return state.Start(x, schema(), ev)
	case ev.Kind == "pre-tool":
		return checks.Guard(x, ev)
	case ev.Kind == "post-tool":
		return checks.After(x, ev)
	}
	return cli.Stub
}
