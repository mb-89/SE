// Package app is SE's main function. `se` main (cmd/se) builds the real I/O modules and calls Run; a test hands in
// the fakes and calls Run in memory, so it meets the code at the command line without a spawned binary (E10).
// Run sends each command to the element that answers it and prints the answer in the C43 form (E4).
package app

import (
	"io"
	"slices"
	"strings"
	"unicode"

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
	"--list": nil, "bench": nil, "change": nil, "correct": nil,
	"explain": nil, "findings": nil, "house-rules": nil, "mcp": nil, "new": nil,
	"raid": nil, "release": nil, "retro": nil, "state": nil, "step": nil, "trace": nil, "upgrade": nil,
	"version":    nil,
	"check":      func(x sio.IO, args []string, _ io.Reader) cli.Answer { return checks.Check(x, args) },
	"checkpoint": func(x sio.IO, args []string, _ io.Reader) cli.Answer { return state.Checkpoint(x, args) },
	"config":     func(x sio.IO, args []string, _ io.Reader) cli.Answer { return state.Config(x, args) },
	"decide":     func(x sio.IO, args []string, _ io.Reader) cli.Answer { return guidance.Decide(x, args) },
	"hook":       hook,
	"install":    func(x sio.IO, args []string, _ io.Reader) cli.Answer { return install.Install(x, args) },
	"land":       func(x sio.IO, args []string, _ io.Reader) cli.Answer { return land.Land(x, args) },
	"mode":       func(x sio.IO, _ []string, _ io.Reader) cli.Answer { return cli.Result(state.Mode(x.Files)) },
	"test":       func(x sio.IO, args []string, _ io.Reader) cli.Answer { return testsel.Test(x, args) },
}

// The key schema (C04): each element declares the settings it reads, with their defaults.
func init() {
	for _, s := range []map[string]any{checks.Settings, delegate.Settings, learn.Settings} {
		state.Declare(s)
	}
}

// Run runs one `se` command and answers its exit code.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer, x sio.IO) int {
	cmd := strings.Join(args, " ")
	if len(args) == 0 {
		return cli.Refuse("no command", "se --list").Write(cmd, stdout, stderr)
	}
	run, known := commands[args[0]]
	switch {
	case !known && strings.IndexFunc(args[0], unicode.IsDigit) == 0:
		return cli.Stub.Write(cmd, stdout, stderr) // a step of the process model (C42): not built yet
	case !known:
		names := make([]string, 0, len(commands))
		for n := range commands {
			names = append(names, n)
		}
		slices.Sort(names)
		near := cli.Closest(args[0], names)
		return cli.Refuse("unknown command "+args[0], "use "+strings.Join(near, " or ")).Write(cmd, stdout, stderr)
	case run == nil:
		return cli.Stub.Write(cmd, stdout, stderr)
	}
	a := run(x, args[1:], stdin)
	if args[0] == "hook" {
		return a.Hook(x.Harness, cmd, stdout, stderr)
	}
	return a.Write(cmd, stdout, stderr)
}

// hook is `se hook <event>`: the harness sends a hook event on stdin (C39).
func hook(x sio.IO, _ []string, stdin io.Reader) cli.Answer {
	b, err := io.ReadAll(stdin)
	if err != nil {
		return cli.Fail("cannot read the hook event ("+err.Error()+")", "run the hook again")
	}
	ev, err := x.Harness.Event(b)
	switch {
	case err != nil:
		return cli.Stub
	case ev.Kind == "typed-command":
		return state.Typed(x, ev)
	case ev.Kind == "session-start":
		return state.Start(x)
	case ev.Kind == "pre-tool":
		return checks.Guard(x, ev)
	case ev.Kind == "post-tool":
		return checks.After(x, ev)
	}
	return cli.Stub
}
