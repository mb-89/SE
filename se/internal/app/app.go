// Package app is SE's main function. `se` main (cmd/se) builds the real I/O modules and calls Run; a test hands in
// the fakes and calls Run in memory, so it meets the code at the command line without a spawned binary (E10).
// Run sends each command to the element that answers it and prints the answer in the C43 form (E4).
package app

import (
	"encoding/json"
	"errors"
	"io"
	"maps"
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

type command func(x sio.IO, args []string, t cli.Term) cli.Answer

// tool is one command of the registry (C28): what it is for, and the element's function that answers it (nil:
// not built yet). The CLI, `se --list` and the `se mcp` tools all come from this one table.
type tool struct {
	help string
	run  command
}

// commands are the commands of the contracts (C28) and the element that answers each.
func commands() map[string]tool {
	return map[string]tool{
		"bench": {"time SE's overhead per use against its limits (Q1)", func(x sio.IO, args []string, _ cli.Term) cli.Answer {
			return learn.Bench(x, args, state.Mode(x.Files) == "SE", benchUses())
		}},
		"change": {"record a change of the requirements", nil},
		"mcp":    {"serve these tools over MCP on stdin and stdout", mcp},
		"raid": {"add or close an entry of the RAID register docs/raid.md", func(x sio.IO, args []string, _ cli.Term) cli.Answer {
			return learn.Raid(x, args, state.Mode(x.Files) == "SE")
		}},
		"trace":       {"check the trace from requirements to tests", nil},
		"upgrade":     {"upgrade the installed SE", nil},
		"version":     {"show the version of SE and of its installed files", nil},
		"retro":       {"run a retro over the chats since the last retro", func(x sio.IO, _ []string, _ cli.Term) cli.Answer { return learn.Retro(x, install.Found(x.Programs)) }},
		"step":        {"mark a step done without its tool: se step done <id> --reason <why>", func(x sio.IO, args []string, _ cli.Term) cli.Answer { return state.StepCmd(x, args) }},
		"findings":    {"list the open findings: se findings --open", func(x sio.IO, args []string, _ cli.Term) cli.Answer { return checks.Findings(x, args) }},
		"new":         {"start a new SE project: se new <name>", func(x sio.IO, args []string, _ cli.Term) cli.Answer { return state.New(x, args) }},
		"state":       {"show the steps done, open and next", func(x sio.IO, args []string, _ cli.Term) cli.Answer { return state.State(x, args, checks.Critical(x)) }},
		"check":       {"check files: se check <path>, --changed or --all", func(x sio.IO, args []string, _ cli.Term) cli.Answer { return checks.Check(x, args) }},
		"checkpoint":  {"commit a step's output: se checkpoint --step <id>", func(x sio.IO, args []string, _ cli.Term) cli.Answer { return state.Checkpoint(x, args) }},
		"config":      {"show or set settings: se config show|set", func(x sio.IO, args []string, _ cli.Term) cli.Answer { return state.Config(x, schema(), args) }},
		"decide":      {"write a decision record: se decide <title> --option A --option B", func(x sio.IO, args []string, _ cli.Term) cli.Answer { return guidance.Decide(x, args) }},
		"correct":     {"keep the person's correction: se correct <words>", func(x sio.IO, args []string, _ cli.Term) cli.Answer { return guidance.Correct(x, args) }},
		"explain":     {"explain what guidance was loaded and why", func(x sio.IO, _ []string, _ cli.Term) cli.Answer { return guidance.Explain(x) }},
		"house-rules": {"add SE's line to AGENTS.md", func(x sio.IO, _ []string, t cli.Term) cli.Answer { return guidance.HouseRules(x, t) }},
		"hook":        {"answer a harness hook event on stdin", nil}, // Run answers it in the harness form
		"install":     {"install SE for the harnesses on this machine", func(x sio.IO, args []string, _ cli.Term) cli.Answer { return install.Install(x, args) }},
		"land":        {"land the work branch on the default branch", func(x sio.IO, args []string, _ cli.Term) cli.Answer { return land.Land(x, schema(), args) }},
		"release":     {"check the whole tree and tag a release", func(x sio.IO, args []string, t cli.Term) cli.Answer { return land.Release(x, schema(), args, t) }},
		"mode":        {"say whether this is an SE project", func(x sio.IO, _ []string, _ cli.Term) cli.Answer { return cli.Result(state.Mode(x.Files)) }},
		"test":        {"run the tests the changes affect", func(x sio.IO, args []string, _ cli.Term) cli.Answer { return testsel.Test(x, args) }},
		"--list":      {"list the steps and tools", func(x sio.IO, _ []string, _ cli.Term) cli.Answer { return list(x) }},
	}
}

// benchUses are the uses `se bench` times, with their limits (Q1).
func benchUses() []learn.Use {
	return []learn.Use{
		{Name: "hook", Limit: 0.2, Run: func(x sio.IO) error {
			ev, err := x.Harness.Event([]byte(`{"hook_event_name":"PreToolUse","session_id":"bench","tool_name":"Bash","tool_input":{"command":"git status"}}`))
			if err == nil {
				answer(x, ev) // the answer is timed, not used
			}
			return err
		}},
		{Name: "checkpoint", Limit: 1, Run: learn.BenchCommit},
		{Name: "Vale", Limit: 1, Run: func(x sio.IO) error {
			_, err := checks.Vale(x, learn.BenchSample)
			return err
		}},
		{Name: "trace", Limit: 2}, // the trace check is not built yet
	}
}

// schema is the key schema (C04): each element declares the settings it reads, with their defaults.
func schema() state.Schema {
	return state.NewSchema(checks.Settings(), delegate.Settings(), learn.Settings())
}

// calls are the calls the elements offer each other (package api), built here once for a run. A call that reads
// gives the findings it met; the call reports them, as a command does (C05).
func calls() sio.Calls {
	c := sio.Calls{
		"E2.setting": func(x sio.IO, args json.RawMessage) (any, error) {
			v, found, err := state.SettingCall(x, schema(), args)
			return v, errors.Join(err, checks.Apply(x, found))
		},
		"E2.step":         state.StepCall,
		"E3.step_context": guidance.StepContextCall,
		"E5.delegate":     delegate.DelegateCall,
		"E7.results_for":  testsel.ResultsCall,
		"E9.logged":       learn.LoggedCall,
		"E9.log": func(x sio.IO, args json.RawMessage) (any, error) {
			found, err := learn.LogCall(x, args)
			return nil, errors.Join(err, checks.Apply(x, found))
		},
	}
	maps.Copy(c, checks.Calls())
	return c
}

// Call runs the call name of an element with args, as another element calls it (the tests call it so).
func Call(x sio.IO, name string, args json.RawMessage) (any, error) {
	return api.Call(withCalls(x), name, args)
}

// withCalls gives x with the calls of the elements, when it has none.
func withCalls(x sio.IO) sio.IO {
	if x.Calls == nil {
		x.Calls = calls()
	}
	return x
}

// Run runs one `se` command and answers its exit code. It reports the findings the command met (C05) and, in an SE
// project, logs one line for the command (E4, C06), unless the command logged its line itself.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer, x sio.IO) int {
	x = withCalls(x)
	cmd := strings.Join(args, " ")
	if len(args) == 0 {
		return cli.Refuse("no command", "se --list").Write(cmd, stdout, stderr)
	}
	if args[0] == "hook" {
		a, kind, y := hook(x, cmd, stdin)
		if len(a.Details) > 0 {
			a = logged(y, a, "hook", cmd) // a hook logs a line when it has details to log
		}
		return report(y, failed(a, "se "+strings.Join(args[:min(2, len(args))], " "))).Hook(y.Harness, kind, cmd, stdout, stderr)
	}
	c, known := commands()[args[0]]
	if !known {
		model, _ := state.Model(x.Files) // a model it cannot read has no steps to name
		names := tools()
		for _, s := range model {
			if s.ID == args[0] {
				return cli.Stub().Write(cmd, stdout, stderr) // a step target (C42): running a step is not built yet
			}
			names = append(names, s.ID)
		}
		near := cli.Closest(args[0], names)
		return cli.Refuse("unknown command "+args[0], "use "+strings.Join(near, " or ")).Write(cmd, stdout, stderr)
	}
	if c.run == nil {
		return cli.Stub().Write(cmd, stdout, stderr)
	}
	a := logged(x, c.run(x, args[1:], cli.Term{In: stdin, Out: stdout}), "cli", cmd)
	return report(x, failed(a, "se "+args[0])).Write(cmd, stdout, stderr)
}

// failed adds the critical finding of SE's own failure in the command what (C43 use 4, F10), which the landing
// reads (C18); the command that works again closes it.
func failed(a cli.Answer, what string) cli.Answer {
	switch a.Kind {
	case cli.Critical:
		return a.Report(api.Finding{Rule: checks.FailRule, Path: what, Severity: "critical", Cause: a.Note.Cause, Remedy: a.Note.Remedy})
	case cli.Done:
		return a.Report(api.Closed(checks.FailRule, what))
	}
	return a
}

// logged logs the line of the command cmd in an SE project, unless the command logged it itself, and adds the
// finding of the log (C06 error 1).
func logged(x sio.IO, a cli.Answer, source, cmd string) cli.Answer {
	if a.Logged || state.Mode(x.Files) != "SE" {
		return a
	}
	found, _ := learn.Log(x, source, "se "+cmd, results()[a.Kind], a.Details...)
	a.Logged = true
	return a.Report(found...)
}

// report keeps and closes the findings the command met (C05); a failure is a warning.
func report(x sio.IO, a cli.Answer) cli.Answer {
	if err := checks.Apply(x, a.Findings); err != nil {
		a = a.Warn("findings not kept ("+err.Error()+")", "repair or remove .se/findings.json, then run the command again")
	}
	return a
}

// tools are the names of the commands, sorted.
func tools() []string {
	names := []string{}
	for n := range commands() {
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
	if cause, remedy, ok := api.AsRefusal(err); ok {
		return cli.Refuse(cause, remedy)
	} else if err != nil {
		return cli.Fail(err.Error(), "check process/model.toml")
	}
	lines := []string{"steps:"}
	for _, s := range model {
		lines = append(lines, "  "+s.ID+"  "+s.Name)
	}
	lines = append(lines, "tools:")
	all := commands()
	for _, n := range tools() {
		lines = append(lines, "  "+n+"  "+all[n].help)
	}
	return cli.Result(strings.Join(lines, "\n"))
}

// results name the kind of an answer in the op log.
func results() map[cli.Kind]string {
	return map[cli.Kind]string{cli.Done: "ok", cli.Refusal: "refused", cli.Critical: "failed", cli.NotBuilt: "not built"}
}

// hook is `se hook <event>`: the harness sends a hook event on stdin (C39). It answers the event, its kind, and
// the modules of the event's repository.
func hook(x sio.IO, cmd string, stdin io.Reader) (cli.Answer, string, sio.IO) {
	b, err := io.ReadAll(stdin)
	if err != nil {
		return cli.Fail("cannot read the hook event ("+err.Error()+")", "run the hook again"), "", x
	}
	ev, err := x.Harness.Event(b)
	if err != nil {
		// A payload in no dialect SE reads is allowed and logged: a guard that blocks all work is worse (C29).
		a := cli.Result("")
		if state.Mode(x.Files) == "SE" {
			found, _ := learn.Log(x, "hook", "se "+cmd, err.Error())
			a = a.Report(found...)
		}
		return a, ev.Kind, x
	}
	if ev.Cwd != "" && x.At != nil {
		y := x.At(ev.Cwd) // the event's folder may be a subfolder, or another repository (C13)
		y.Calls = x.Calls
		x = y
	}
	if ev.Cwd != "" {
		x.Dir = ev.Cwd // a relative path of the event is the event's folder's (C29)
	}
	return answer(x, ev), ev.Kind, x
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
	return cli.Stub()
}
