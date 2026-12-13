// Package app is SE's main function. `se` main (cmd/se) builds the real I/O modules and calls Run; a test hands in
// the fakes and calls Run in memory, so it meets the code at the command line without a spawned binary (E10).
// Run sends each command to the element that answers it and prints the answer in the C43 form (E4).
package app

import (
	"encoding/json"
	"errors"
	"fmt"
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

// commands give the element's function that answers each tool of the installed registry (C28; nil: not built
// yet). The registry (registry.go) says which tools there are and what each is for: the CLI, `se --list` and the
// `se mcp` tools come from it.
func commands() map[string]command {
	return map[string]command{
		"bench": func(x sio.IO, args []string, _ cli.Term) cli.Answer {
			return learn.Bench(x, args, foreign(x), benchUses())
		},
		"change": func(x sio.IO, args []string, _ cli.Term) cli.Answer { return state.Change(x, args, checks.Items) },
		"push":   func(x sio.IO, args []string, t cli.Term) cli.Answer { return land.Push(x, schema(), args, t) },
		"mcp":    mcp,
		"raid": func(x sio.IO, args []string, _ cli.Term) cli.Answer {
			return learn.Raid(x, args, foreign(x))
		},
		"trace":       func(x sio.IO, args []string, _ cli.Term) cli.Answer { return checks.Trace(x, args) },
		"version":     nil,
		"retro":       retro,
		"showcase":    showcase,
		"step":        func(x sio.IO, args []string, _ cli.Term) cli.Answer { return state.StepCmd(x, args) },
		"findings":    func(x sio.IO, args []string, _ cli.Term) cli.Answer { return checks.Findings(x, args) },
		"new":         func(x sio.IO, args []string, _ cli.Term) cli.Answer { return state.New(x, args) },
		"state":       func(x sio.IO, args []string, _ cli.Term) cli.Answer { return state.State(x, args, checks.Critical(x)) },
		"check":       func(x sio.IO, args []string, _ cli.Term) cli.Answer { return checks.Check(x, args) },
		"checkpoint":  func(x sio.IO, args []string, _ cli.Term) cli.Answer { return state.Checkpoint(x, args) },
		"config":      func(x sio.IO, args []string, _ cli.Term) cli.Answer { return state.Config(x, schema(), args) },
		"decide":      func(x sio.IO, args []string, _ cli.Term) cli.Answer { return guidance.Decide(x, args) },
		"correct":     func(x sio.IO, args []string, _ cli.Term) cli.Answer { return guidance.Correct(x, args) },
		"explain":     func(x sio.IO, _ []string, _ cli.Term) cli.Answer { return guidance.Explain(x) },
		"house-rules": func(x sio.IO, _ []string, t cli.Term) cli.Answer { return guidance.HouseRules(x, t) },
		"mode":        func(x sio.IO, _ []string, _ cli.Term) cli.Answer { return cli.Result(state.Mode(x)) },
		"test":        func(x sio.IO, args []string, t cli.Term) cli.Answer { return testsel.Test(x, args, t.Err) },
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
		{Name: "prose", Limit: 1, Run: func(x sio.IO) error { // the prose rules on a changed file (CR-13 #829)
			b, err := x.Files.Read(learn.BenchSample)
			checks.Prose(b)
			return err
		}},
		{Name: "trace", Limit: 2}, // the bench has no run of the trace check yet
	}
}

// foreign is "" in an SE project, else the se new that makes the place of the call one (C13, CR-9 K1).
func foreign(x sio.IO) string {
	if state.Mode(x) == "SE" {
		return ""
	}
	return state.NewRemedy(x.Git)
}

// schema is the key schema (C04): each element declares the settings it reads, with their defaults.
func schema() state.Schema {
	return state.NewSchema(checks.Settings(), delegate.Settings(), learn.Settings(), land.Settings(), testsel.Settings())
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
		"E2.gates":        state.GatesCall,
		"E3.step_context": guidance.StepContextCall,
		"E4.replaced":     replacedCall,
		"E5.delegate":     delegate.DelegateCall,
		"E7.results_for":  testsel.ResultsCall,
		"E7.io_stale":     testsel.IOStaleCall,
		"E7.os_suite":     testsel.OSSuiteCall,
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

// chatVar is the variable that names the agent's chat to the harness module's Caller (C39); --chat sets it.
const chatVar = "SE_CHAT"

// Run runs one `se` command and answers its exit code. It reports the findings the command met (C05) and, in an SE
// project, logs one line for the command (E4, C06), unless the command logged its line itself.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer, x sio.IO) int {
	x = withCalls(x)
	if x.Hub != nil { // the hub of HUB1.2: the elements open their ports on it; it closes when the command ends
		defer x.Hub.Close()
	}
	if len(args) > 1 && args[0] == "--chat" { // the agent's chat, as the door gives it (CR-13 #815)
		x.Env = maps.Clone(x.Env)
		if x.Env == nil {
			x.Env = map[string]string{}
		}
		x.Env[chatVar], args = args[1], args[2:]
	}
	cmd := strings.Join(args, " ")
	if i := slices.Index(args, "--chat"); i > 0 && i+1 < len(args) {
		rest := slices.Delete(slices.Clone(args), i, i+2)
		return cli.Refuse("--chat after the command", "se --chat "+args[i+1]+" "+strings.Join(rest, " ")).Write(cmd, stdout, stderr)
	}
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
	if help(args[0], false) { // help: the list, or with a command its usage
		args = append(args[1:min(2, len(args))], "--help")
		if len(args) == 1 {
			args = []string{"--list"}
		}
	}
	all, corrected := tools(x), ""
	run := commands()[args[0]]
	if args[0] == "--list" {
		run = func(x sio.IO, _ []string, _ cli.Term) cli.Answer { return list(x) }
	} else if !slices.Contains(all, args[0]) {
		model, _ := state.Model(x.Files) // a model it cannot read has no steps to name
		names := slices.Clone(all)
		for _, s := range model {
			names = append(names, s.ID)
		}
		if !slices.Contains(names, args[0]) {
			fixed, ok := caseFix(args[0], names)
			if !ok {
				near := cli.Closest(args[0], names)
				return cli.Refuse("unknown command "+args[0], "use "+strings.Join(near, " or ")).Write(cmd, stdout, stderr)
			}
			corrected = "se: corrected: " + args[0] + " -> " + fixed // C43, F33: letter case is a certain reading
			args = append([]string{fixed}, args[1:]...)
			cmd = strings.Join(args, " ")
		}
		run = commands()[args[0]]
		if i := slices.IndexFunc(model, func(s state.Step) bool { return s.ID == args[0] }); i >= 0 && !slices.Contains(all, args[0]) {
			s := model[i] // a step target (C42)
			run = func(x sio.IO, args []string, _ cli.Term) cli.Answer { return target(x, s, model, args) }
		}
	}
	if args[0] != "--list" && slices.ContainsFunc(args[1:], func(a string) bool { return help(a, true) }) {
		run = func(x sio.IO, _ []string, _ cli.Term) cli.Answer { return usage(x, args[0]) }
	}
	if run == nil { // a tool not built yet, or a project component with no code in se
		return cli.Stub().Write(cmd, stdout, stderr)
	}
	if len(args) > 1 && args[0] == "push" && args[1] == "release" { // its findings too are kept at the project's levels (Q9)
		x = land.NoChat(x)
	}
	if corrected != "" {
		fmt.Fprintln(stderr, corrected) // the correction is reported, and the command goes on (C43 use 9)
	}
	a := logged(x, run(x, args[1:], cli.Term{In: stdin, Out: stdout, Err: stderr}), "cli", cmd)
	return report(x, failed(a, "se "+args[0])).Write(cmd, stdout, stderr)
}

// caseFix gives the one name of names that is name in another letter case (C43: a tool corrects input only when
// one reading is certain); none, or more than one, is no correction.
func caseFix(name string, names []string) (string, bool) {
	var found []string
	for _, n := range names {
		if strings.EqualFold(n, name) && !slices.Contains(found, n) {
			found = append(found, n)
		}
	}
	if len(found) != 1 {
		return "", false
	}
	return found[0], true
}

// failed adds the warning of SE's own failure in the command what (C43 use 4, F10), which a push to dev
// reads (C18); the command that works again closes it.
func failed(a cli.Answer, what string) cli.Answer {
	switch a.Kind {
	case cli.Critical:
		return a.Report(api.Finding{Rule: checks.FailRule, Path: what, Severity: "warning", Cause: a.Note.Cause, Remedy: a.Note.Remedy})
	case cli.Done:
		return a.Report(api.Closed(checks.FailRule, what))
	}
	return a
}

// logged logs the line of the command cmd in an SE project, unless the command logged it itself, and adds the
// finding of the log (C06 error 1).
func logged(x sio.IO, a cli.Answer, source, cmd string) cli.Answer {
	if a.Logged || state.Mode(x) != "SE" {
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

// tools are the names of the tools of the registry, sorted.
func tools(x sio.IO) []string {
	all, _ := registry(x)
	names := make([]string, len(all))
	for i, c := range all {
		names[i] = c.Name
	}
	return names
}

// help says whether the word asks for help: "--help" or "-h", and "help" as the command. Alone it gives the list;
// after a command, its usage.
func help(word string, option bool) bool {
	return word == "--help" || word == "-h" || !option && word == "help"
}

// notBuilt says whether the installed tool c answers "not implemented" (C43 use 6).
func notBuilt(c component) bool {
	return !c.Project && commands()[c.Name] == nil
}

// purpose is what the tool is for: its help up to the usage ("check files: se check ..." gives "check files").
func purpose(c component) string {
	p, _, _ := strings.Cut(c.Help, ": se ")
	return p
}

// list is `se --list` (C28): how to call se, then the steps, generated from the process model (C42; E4 keeps no
// copy of the step graph), and the tools of the component registry, one line each, as a table; a project component
// and a tool not built yet are marked. A project manifest SE cannot read is a warning. `se help`, `se --help` and
// `se -h` answer it too.
func list(x sio.IO) cli.Answer {
	model, err := state.Model(x.Files)
	if cause, remedy, ok := api.AsRefusal(err); ok {
		return cli.Refuse(cause, remedy)
	} else if err != nil {
		return cli.Fail(err.Error(), "check process/model.toml")
	}
	all, skipped := registry(x)
	width := 0
	for _, s := range model {
		width = max(width, len(s.ID))
	}
	for _, c := range all {
		width = max(width, len(c.Name))
	}
	row := func(name, text string) string {
		return strings.TrimRight(fmt.Sprintf("  %-*s  %s", width, name, text), " ")
	}
	lines := []string{"usage: se <step>, or se <tool> [arguments]; se <tool> --help gives the tool's usage", "steps:"}
	for _, s := range model {
		text := s.Title()
		if len(s.Owns) > 0 {
			text = strings.TrimLeft(text+": writes "+strings.Join(s.Owns, ", "), ": ")
		}
		lines = append(lines, row(s.ID, text))
	}
	lines = append(lines, "tools:")
	for _, c := range all {
		text := purpose(c)
		if c.Project {
			text += " (project)"
		} else if notBuilt(c) {
			text += " (not built yet)"
		}
		lines = append(lines, row(c.Name, text))
	}
	a := cli.Result(strings.Join(lines, "\n"))
	for _, s := range skipped {
		a = a.Warn("component left out: "+s, "make it "+componentFormat+", or move it away")
	}
	return a
}

// usage is `se <name> --help`: the usage line of the tool or step name, then what it is for.
func usage(x sio.IO, name string) cli.Answer {
	all, _ := registry(x)
	if i := slices.IndexFunc(all, func(c component) bool { return c.Name == name }); i >= 0 {
		c := all[i]
		use := "se " + name
		if _, u, ok := strings.Cut(c.Help, ": se "); ok {
			use = "se " + u
		}
		what := purpose(c)
		if notBuilt(c) {
			what += " (not built yet)"
		}
		return cli.Result("usage: " + use + "\n" + what)
	}
	model, _ := state.Model(x.Files) // Run found name in the model
	i := slices.IndexFunc(model, func(s state.Step) bool { return s.ID == name })
	s := model[i]
	return cli.Result("usage: se " + name + "\nstep " + s.Label() + ": write " + strings.Join(s.Owns, ", ") + ", then se checkpoint --step " + name)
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
		if state.Mode(x) == "SE" {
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

// retro is `se retro` (C31) with learn.retro_every in force and the rules a person may switch off: the project's
// rules, not SE's own failures (se-...).
func retro(x sio.IO, _ []string, t cli.Term) cli.Answer {
	every, _ := state.Read(x, schema(), x.Harness.Caller(x.Env).Chat).Get("learn.retro_every")
	n, _ := every.Value.(int)
	var rules []string
	for k := range checks.Settings() {
		if id, ok := strings.CutPrefix(k, "rule."); ok && strings.HasSuffix(id, ".on") {
			if id = strings.TrimSuffix(id, ".on"); id != "all" && !strings.HasPrefix(id, "se-") {
				rules = append(rules, id)
			}
		}
	}
	slices.Sort(rules)
	harnesses := []string{"claude"} // the transcripts say whether Claude Code ran; only Copilot needs a probe
	if r, err := x.Programs.Run("copilot", []string{"--version"}, ""); err == nil && r.Exit == 0 {
		harnesses = install.Found(x.Programs)
	}
	return learn.Retro(x, harnesses, n, rules, t)
}

// answer sends a hook event to the element that answers it.
func answer(x sio.IO, ev sio.Event) cli.Answer {
	switch {
	case ev.Kind == "typed-command":
		return state.Typed(x, schema(), ev)
	case ev.Kind == "session-start":
		return state.Start(x, schema(), ev)
	case ev.Kind == "session-end":
		return state.End(x, ev)
	case ev.Kind == "pre-compact":
		return state.Handover(x) // before a compaction (F5, C39)
	case ev.Kind == "pre-tool":
		return checks.Guard(x, ev)
	case ev.Kind == "post-tool":
		return checks.After(x, ev, testsel.AfterChange)
	case ev.Kind == "agent-end" && state.Mode(x) == "SE":
		st, _ := state.ReadStatus(x)
		return learn.StepLog(x, ev, strings.Join(st.Open, ","))
	case state.Mode(x) != "SE":
		return cli.Result("") // outside an SE project the agent works as usual (UC6, CR-9 K1)
	}
	return cli.Stub()
}
