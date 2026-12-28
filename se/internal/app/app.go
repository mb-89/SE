// Package app is SE's main function. `se` main (cmd/se) builds the real I/O modules and calls Run; a test hands in
// the fakes and calls Run in memory, so it meets the code at the command line without a spawned binary (E10).
// Run sends each command to the element that answers it and prints the answer in the C43 form (E4).
package app

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"se/internal/api"
	"se/internal/checks"
	"se/internal/cli"
	"se/internal/delegate"
	"se/internal/errid"
	"se/internal/guard"
	"se/internal/guidance"
	"se/internal/install"
	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/land"
	"se/internal/learn"
	"se/internal/module"
	"se/internal/process"
	"se/internal/resolve"
	"se/internal/state"
	"se/internal/testsel"
	side "se/internal/tools"
	"se/internal/vc"
)

type command func(x sio.IO, args []string, t cli.Term) cli.Answer

// commands give the element's function that answers each old command of iteration 1 (old.go).
// The command line of the manifests (RG1.2) comes first. se mcp serves the agent tools of the manifests (RG1.3).
func commands() map[string]command {
	return map[string]command{
		"bench": func(x sio.IO, args []string, _ cli.Term) cli.Answer {
			return learn.Bench(x, args, foreign(x), benchUses())
		},
		"change": func(x sio.IO, args []string, _ cli.Term) cli.Answer { return state.Change(x, args, checks.Items) },
		"lsp": func(sio.IO, []string, cli.Term) cli.Answer { // the program itself serves it, with no word after it (cmd/se/lsp.go)
			return cli.Refuse(errid.CliUsage, "se lsp takes no arguments", "se lsp, started by the editor as a language server; se help lsp gives its settings")
		},
		"mcp":         serveMCP,
		"release-run": releaseRun,
		"raid": func(x sio.IO, args []string, _ cli.Term) cli.Answer {
			return learn.Raid(x, args, foreign(x))
		},
		"update":   func(x sio.IO, args []string, t cli.Term) cli.Answer { return install.Update(x, args, t.Err) },
		"trace":    func(x sio.IO, args []string, _ cli.Term) cli.Answer { return checks.Trace(x, args) },
		"fits":     func(x sio.IO, args []string, _ cli.Term) cli.Answer { return checks.Fits(x, args) },
		"version":  func(x sio.IO, _ []string, _ cli.Term) cli.Answer { return version(x) },
		"showcase": showcase,
		"step":     func(x sio.IO, args []string, t cli.Term) cli.Answer { return placesWarned(x, stepDone(x, args, t)) },
		"findings": func(x sio.IO, args []string, _ cli.Term) cli.Answer { return checks.Findings(x, args) },
		"state": func(x sio.IO, args []string, _ cli.Term) cli.Answer {
			return placesWarned(x, state.State(x, args, checks.Critical(x)))
		},
		"check":   func(x sio.IO, args []string, _ cli.Term) cli.Answer { return checks.Check(x, args) },
		"config":  func(x sio.IO, args []string, _ cli.Term) cli.Answer { return state.Config(x, schema(), args) },
		"correct": func(x sio.IO, args []string, _ cli.Term) cli.Answer { return guidance.Correct(x, args) },
		"explain": func(x sio.IO, args []string, _ cli.Term) cli.Answer { return guidance.Explain(x, args...) },
		"mode":    func(x sio.IO, _ []string, _ cli.Term) cli.Answer { return cli.Result(state.Mode(x)) },
		"test":    func(x sio.IO, args []string, t cli.Term) cli.Answer { return testsel.Test(x, args, t.Err) },
	}
}

// here gives the requests that the process of the caller answers itself (cli.Here): each acts on the folder, the chat
// and the terminal of the one who asks. source names the way they came in for the op log.
func here(x sio.IO, source string) map[string]cli.Here {
	out := map[string]cli.Here{}
	add := func(request, name string, x sio.IO, run func(args map[string]any, t cli.Term) cli.Answer) {
		out[request] = func(args map[string]any, t cli.Term) cli.Answer {
			return report(x, failed(logged(x, run(args, t), source, name), "se "+name))
		}
	}
	add(newName, "new", x, func(args map[string]any, _ cli.Term) cli.Answer { return newProject(x, args) })
	add("push/package", "push", x, func(args map[string]any, _ cli.Term) cli.Answer {
		into, _ := args["into"].(string)
		return land.PushWork(x, schema(), into)
	})
	add("retro/run", "retro", x, func(args map[string]any, t cli.Term) cli.Answer { return retro(x, args, t) })
	y := land.NoChat(x) // the findings of a release are kept at the project's levels too (Q9)
	add("release/start", "release", y, func(_ map[string]any, t cli.Term) cli.Answer { return land.Release(y, schema(), t) })
	return out
}

// benchUses are the uses `se bench` times, with their limits (Q1).
func benchUses() []learn.Use {
	return []learn.Use{
		{Name: "hook", Limit: 0.2, Run: func(x sio.IO) error {
			ev, err := x.Harness.Event([]byte(`{"hook_event_name":"PostToolUse","session_id":"bench","tool_name":"Bash","tool_input":{"command":"git status"}}`))
			if err == nil {
				answer(x, ev, new(testsel.Kept)) // the answer is timed, not used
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
	return state.NewRemedy(x.VCS)
}

// schema is the key schema (C04): each element declares the settings it reads, with their defaults. The parameters
// of the built-in manifests come first, so that the old elements' own defaults win where a key is in both (AB5.5).
func schema() state.Schema { return schemaOf(nil) }

// schemaOf is schema for a caller that has the built-in manifests ms already; nil: it reads them.
func schemaOf(ms []*resolve.Manifest) state.Schema {
	return state.NewSchema(manifestSettings(ms), checks.Settings(), delegate.Settings(), learn.Settings(), land.Settings())
}

// OldSettings gives the function that says whether key is a setting with a reader of se.yaml of its own: the old
// elements, and the project's ID prefixes, which se id writes there. It reads the schema once: a call of the sentinel
// waits for the answer on each key of each settings file.
func OldSettings() func(key string) bool {
	s := schema()
	return func(key string) bool {
		_, ok := s[key]
		return ok || strings.HasPrefix(key, vc.PrefixKeys)
	}
}

// manifestSettings gives the parameters of the built-in manifests and the levels of their sentinel rules, with their
// defaults; none when they cannot load.
func manifestSettings(ms []*resolve.Manifest) map[string]any {
	out := map[string]any{}
	if ms == nil {
		var err error
		if ms, err = resolve.Load(resolve.Builtin()); err != nil {
			return out
		}
	}
	for _, m := range ms {
		for _, p := range m.Parameters {
			out[p.Key] = p.Default()
		}
		for _, r := range m.Sentinel {
			out["guard."+r.Name] = cmp.Or(r.Level, resolve.LevelBlock)
		}
	}
	return out
}

// calls are the calls the elements offer each other (package api), built here once for a run. A call that reads
// gives the findings it met; the call reports them, as a command does (C05).
func calls() sio.Calls {
	c := sio.Calls{
		"E2.target": func(x sio.IO, _ json.RawMessage) (any, error) { return state.Target(x, "") },
		"E2.setting": func(x sio.IO, args json.RawMessage) (any, error) {
			v, found, err := state.SettingCall(x, schema(), args)
			return v, errors.Join(err, checks.Apply(x, found))
		},
		"E2.step":         state.StepCall,
		"E2.gates":        state.GatesCall,
		"E3.step_context": guidance.StepContextCall,
		"E5.delegate":     delegate.DelegateCall,
		"E7.results_for":  testsel.ResultsCall,
		"E7.io_stale":     testsel.IOStaleCall,
		"E7.seen":         testsel.SeenCall,
		"E7.holds":        testsel.HoldsCall,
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

// Run runs one `se` command and answers its exit code. It reports the findings the command met (C05) and, in an SE
// project, logs one line for the command (E4, C06), unless the command logged its line itself.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer, x sio.IO) int {
	x = withCalls(x)
	if x.Hub != nil { // the hub of HUB1.2: the elements open their ports on it; it closes when the command ends
		defer x.Hub.Close()
	}
	if len(args) > 1 && args[0] == "--chat" { // the agent's chat, as the door gives it (CR-13 #815)
		x.Env, args = harness.WithChat(x.Env, args[1]), args[2:]
	}
	cmd := strings.Join(args, " ")
	if i := slices.Index(args, "--chat"); i > 0 && i+1 < len(args) {
		rest := slices.Delete(slices.Clone(args), i, i+2)
		return cli.Refuse(errid.CliUsage, "--chat after the command", "se --chat "+args[i+1]+" "+strings.Join(rest, " ")).Write(cmd, stdout, stderr)
	}
	if len(args) == 0 {
		return cli.Refuse(errid.CliUsage, "no command", "se -h lists the commands").Write(cmd, stdout, stderr)
	}
	if ps, asks := below(x, args); asks != nil {
		return asks.Write(cmd, stdout, stderr)
	} else if len(ps) > 0 {
		return each(ps, stdin, stdout, stderr, x)
	}
	if len(args) > 1 && args[0] == "hook" && guard.GitHooks()[args[1]] != "" {
		return gitHook(x, args[2:], stderr)
	}
	if args[0] == "hook" {
		a, kind, y := hook(x, cmd, stdin)
		return hooked(y, a, strings.Join(args[:min(2, len(args))], " ")).Hook(y.Harness, kind, cmd, stdout, stderr)
	}
	line, err := commandLine(x)
	if err != nil {
		return cli.Fail(errid.ResolveManifest, err.Error(), "repair the manifest the cause names (its module.yaml in the element folder)").Write(cmd, stdout, stderr)
	}
	line.Stdin = stdin // RG1.6: a reserved act asks y/N on the terminal; RG1.7: - reads long text
	if x.Programs != nil {
		line.Terminal = x.Programs.Terminal
	}
	if x.Files != nil {
		line.ReadFile = func(p string) ([]byte, error) { return x.Files.Read(x.Path(p)) }
	}
	if code, ok := line.Run(args, stdout, stderr); ok { // a command of the manifests (RG1.2)
		return code
	}
	return old(x, args, stdin, stdout, stderr, line)
}

// commandLine gives the command line generated from the manifests built into se (RG1.2), with the requests that this
// process answers. The hub knows who answers the others.
func commandLine(x sio.IO) (cli.Line, error) {
	reg, err := resolve.Default()
	if err != nil {
		return cli.Line{}, err
	}
	l := cli.Line{Tools: reg, Hub: x.Hub, Clock: x.Clock, Here: here(x, "cli"),
		Theirs: func() bool { return state.Theirs(x) }}
	if x.Harness != nil { // an agent's shell call is the agent's
		l.Caller = func() sio.Caller { return state.Caller(x) }
	}
	if x.Copy != "" && x.CopyFiles != nil && x.Programs != nil { // se tool: the side tools of SE's copy (TL1.1)
		l.Side = side.Launcher{Copy: x.Copy, Files: x.CopyFiles, Programs: x.Programs}.Launch
	}
	return l, nil
}

// old runs an old command of iteration 1 (old.go), or a step target of the process model (C42). line is the
// command line of the manifests: an unknown name is corrected to, or suggested from, its commands.
func old(x sio.IO, args []string, stdin io.Reader, stdout, stderr io.Writer, line cli.Line) int {
	x = withCalls(x)
	cmd := strings.Join(args, " ")
	all, corrected := tools(), ""
	run := commands()[args[0]]
	if !slices.Contains(all, args[0]) {
		model, unread := state.Model(x.Files, x.VCS) // a model it cannot read has no steps to name
		names := slices.Clone(all)
		for _, s := range model {
			names = append(names, s.ID)
		}
		if !slices.Contains(names, args[0]) {
			var shell []string
			if line.Tools != nil {
				shell = line.Names()
			}
			if fixed, ok := caseFix(args[0], shell); ok { // a command of the manifests in another letter case
				fmt.Fprintln(stderr, "se: corrected: "+args[0]+" -> "+fixed)
				code, _ := line.Run(append([]string{fixed}, args[1:]...), stdout, stderr)
				return code
			}
			fixed, ok := caseFix(args[0], names)
			if id, cause, remedy, is := api.AsRefusal(unread); !ok && is { // the name may be a step of it
				return cli.Refuse(id, cause, remedy).Write(cmd, stdout, stderr)
			}
			if !ok {
				near := cli.Closest(args[0], append(shell, names...))
				return cli.Refuse(errid.CliCommandUnknown, "unknown command "+args[0], "use "+strings.Join(near, " or ")+"; se -h lists the commands").Write(cmd, stdout, stderr)
			}
			corrected = "se: corrected: " + args[0] + " -> " + fixed // C43, F33: letter case is a certain reading
			args = append([]string{fixed}, args[1:]...)
			cmd = strings.Join(args, " ")
		}
		run = commands()[args[0]]
		if i := slices.IndexFunc(model, func(s state.Step) bool { return s.ID == args[0] }); i >= 0 && !slices.Contains(all, args[0]) {
			s := model[i] // a step target (C42)
			run = func(x sio.IO, args []string, t cli.Term) cli.Answer {
				return placesWarned(x, target(x, s, model, args, t))
			}
		}
	}
	if slices.ContainsFunc(args[1:], cli.HelpWord) {
		run = func(x sio.IO, _ []string, _ cli.Term) cli.Answer { return usage(x, args[0]) }
	}
	if corrected != "" {
		fmt.Fprintln(stderr, corrected) // the correction is reported, and the command goes on (C43 use 9)
	}
	a := logged(x, run(x, args[1:], cli.Term{In: stdin, Out: stdout, Err: stderr}), "cli", cmd)
	if a.Kind == cli.Done && (args[0] == "step" || !slices.Contains(all, args[0])) { // a step may have ended
		derived(x)
	}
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
		a = a.Warn("findings not kept ("+err.Error()+")", "run the command again: se starts or joins the hub, which keeps the findings")
	}
	return a
}

// tools are the names of the old commands, sorted.
func tools() []string {
	var names []string
	for _, c := range oldTools() {
		names = append(names, c.Name)
	}
	return names
}

// usage is `se <name> --help` of an old command or a step: the usage line of name, then what it is for.
func usage(x sio.IO, name string) cli.Answer {
	all := oldTools()
	if i := slices.IndexFunc(all, func(c oldTool) bool { return c.Name == name }); i >= 0 {
		c := all[i]
		use := "se " + name
		if _, u, ok := strings.Cut(c.Help, ": se "); ok {
			use = "se " + u
		}
		return cli.Result("usage: " + use + "\n" + c.purpose())
	}
	model, _ := state.Model(x.Files, x.VCS) // old found name in the model
	i := slices.IndexFunc(model, func(s state.Step) bool { return s.ID == name })
	s := model[i]
	do := s.Do()
	do[0] = "step " + do[0]
	return cli.Result("usage: se " + name + "\n" + strings.Join(append(do, state.Way(x, s)...), "\n"))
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
		return cli.Fail(errid.AppHook, "cannot read the hook event ("+err.Error()+")", "run the hook again"), "", x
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
	return answer(x, ev, new(testsel.Kept)), ev.Kind, x
}

// answer sends a hook event to the element that answers it; kept is what the edits before it left for the tests.
func answer(x sio.IO, ev sio.Event, kept *testsel.Kept) cli.Answer {
	switch ev.Kind {
	case "typed-command":
		return state.Typed(x, schema(), ev)
	case "session-start":
		a := state.Start(x, schema(), ev)
		if line := setHooks(x, ev.Chat); line != "" {
			a.Result = strings.TrimPrefix(a.Result+"\n"+line, "\n")
		}
		if v := x.Harness.Version(x.Env, ev.Chat, ev.Transcript); harness.Unmarked(v) && state.Mode(x) == "SE" {
			a = a.Warn("Claude Code "+v+" does not mark what an agent starts: SE judges the words of its git commands only, and a script passes for the person", "update Claude Code (claude update)")
		}
		return a
	case "session-end":
		return state.End(x, ev)
	case "pre-compact":
		return state.Handover(x) // before a compaction (F5, C39)
	case "post-tool":
		return checks.After(x, ev, kept.AfterChange)
	}
	return cli.Result("") // an event with no work for SE: a session keeps the hook rows of the plugin it started with
}

// hooked logs the line of the hook cmd when its answer has details to log, and keeps its findings.
func hooked(x sio.IO, a cli.Answer, cmd string) cli.Answer {
	if len(a.Details) > 0 {
		a = logged(x, a, "hook", cmd)
	}
	return report(x, failed(a, "se "+cmd))
}

// Desk answers the hook events of one project in the daemon, as `se hook` does in a process of its own: a session that
// started before the project's plugin was renewed still calls that. The start after a clear reads the handover that the
// end before it writes, so these events go one after the other. A start whose end takes too long writes its own.
type Desk struct {
	turn  module.Turn
	noted atomic.Bool // this daemon wrote the handover for the next start
	kept  testsel.Kept
}

// deskTurn is how long an event waits for the one before it: longer than the hook of that one, so that a program that
// never ends costs one hook.
const deskTurn = 12 * time.Second

// Answer answers ev on the modules x of its project. The harness takes a text for the agent only at the start of a
// session and after a tool call; at the other events the warnings go to the person.
func (d *Desk) Answer(x sio.IO, ev sio.Event) sio.Answer {
	x = withCalls(x)
	if ev.Kind == "post-tool" {
		return hooked(x, answer(x, ev, &d.kept), "hook "+ev.Kind).Event(ev.Kind)
	}
	defer d.turn.Take(x.Clock, deskTurn)()
	if ev.Kind == "session-start" {
		if src := state.Source(ev); !d.noted.Swap(false) && (src == "compact" || src == "clear") {
			// No daemon ran when the context went: the project is as it was then, so the handover is too.
			hooked(x, state.Handover(x), "hook pre-compact")
		}
		out := hooked(x, answer(x, ev, &d.kept), "hook "+ev.Kind).Event(ev.Kind)
		if line := state.SizeNote(x); line != "" { // for the person, and the agent knows it too
			out.Notice, out.Context = strings.TrimPrefix(out.Notice+"\n"+line, "\n"), strings.TrimPrefix(out.Context+"\n"+line, "\n")
		}
		return out
	}
	if ev.Kind == "session-end" && ev.Args != "clear" {
		return sio.Answer{Event: ev.Kind} // the agent's context goes with the session
	}
	a := hooked(x, answer(x, ev, &d.kept), "hook "+ev.Kind)
	d.noted.Store(a.Kind == cli.Done)
	a.Result = ""
	out := a.Event(ev.Kind)
	out.Notice, out.Context = strings.Trim(out.Notice+"\n"+out.Context, "\n"), ""
	return out
}

// Suspects tells the agent the open looks with the person's prompt (chk-027): the person changed a text by hand, and asks
// for something else. "" for none.
func Suspects(x sio.IO) string {
	if state.Mode(x) != "SE" {
		return ""
	}
	return checks.LookText(withCalls(x))
}

// Prompt applies the prompt that the person typed in the chat when it is a /se-config command (C33), and gives the
// answer's text; false: any other prompt. The harness knows no command of that name, so the line comes as a prompt.
// open gives the modules of the chat's repository; most prompts need none. A commit runs the hooks of the
// project, which take as long as they take: after PromptWait the text says that the command still runs.
func Prompt(open func() sio.IO, chat, prompt string) (string, bool) {
	args, ok := state.TypedLine(prompt)
	if !ok {
		return "", false
	}
	x := withCalls(open())
	done := make(chan string, 1)
	go func() {
		a := report(x, state.Typed(x, schema(), sio.Event{Kind: "typed-command", Name: "se-config", Args: args, Chat: chat}))
		var out strings.Builder
		a.Write("/se-config "+args, &out, &out)
		done <- strings.TrimSpace(out.String())
	}()
	select {
	case text := <-done:
		return text, true
	case <-x.Clock.After(PromptWait):
		return "/se-config " + args + " still runs: a commit waits for the hooks of the project; type /se-config show to see " +
			"whether the setting is made", true
	}
}

// PromptWait is how long a prompt waits for its /se-config command: under the 2 s timeout of the hook row, after which
// the harness shows nothing.
const PromptWait = 1500 * time.Millisecond

// version is `se version`: the release, and the day of the commit that the installed SE is of (install.Date).
func version(x sio.IO) cli.Answer {
	if d := install.Date(x); d != "" {
		return cli.Result(state.Version + ", " + d)
	}
	return cli.Result(state.Version)
}

// placesWarned adds to the answer a what is wrong with the places that the project sets for the outputs of its steps.
func placesWarned(x sio.IO, a cli.Answer) cli.Answer {
	if x.Files == nil || state.Mode(x) != "SE" {
		return a
	}
	for _, w := range process.PlaceFaults(x.Files, x.VCS) {
		if a.Kind == cli.Refusal { // it prints no warnings, and this one can be the cause
			a.Note.Cause += "; " + w.Path + ": " + w.Cause
			a.Note.Remedy += "; " + w.Remedy
			continue
		}
		a = a.Warn(w.Path+": "+w.Cause, w.Remedy)
	}
	return a
}
