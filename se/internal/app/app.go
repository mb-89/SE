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
	"se/internal/install"
	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/io/releases"
	"se/internal/land"
	"se/internal/learn"
	retrospect "se/internal/learn/retro"
	"se/internal/module"
	"se/internal/resolve"
	"se/internal/state"
	"se/internal/testsel"
	side "se/internal/tools"
	"se/internal/vc"
)

type command func(x sio.IO, args []string, t cli.Term) cli.Answer

// commands give the function that answers each command that reads its words itself. The module.yaml of its element
// declares it, with its usage.
func commands() map[string]command {
	return map[string]command{
		"bench": func(x sio.IO, args []string, _ cli.Term) cli.Answer {
			return learn.Bench(x, args, foreign(x), benchUses(), liveAsk(x))
		},
		"change": func(x sio.IO, args []string, _ cli.Term) cli.Answer { return state.Change(x, args, checks.Items) },
		"raid": func(x sio.IO, args []string, _ cli.Term) cli.Answer {
			return learn.Raid(x, args, foreign(x), checks.RaidGate)
		},
		"pre-push": func(x sio.IO, args []string, t cli.Term) cli.Answer { return land.PrePush(x, schema(), args, t.In) },
		"update":   func(x sio.IO, args []string, t cli.Term) cli.Answer { return install.Update(x, args, t.Err) },
		"trace":    func(x sio.IO, args []string, _ cli.Term) cli.Answer { return checks.Trace(x, args) },
		"fits":     func(x sio.IO, args []string, _ cli.Term) cli.Answer { return checks.Fits(x, args) },
		"version":  func(x sio.IO, _ []string, _ cli.Term) cli.Answer { return version(x) },
		"showcase": showcase,
		"step":     stepDone,
		"findings": func(x sio.IO, args []string, _ cli.Term) cli.Answer { return checks.Findings(x, args) },
		"state":    func(x sio.IO, args []string, _ cli.Term) cli.Answer { return state.State(x, args, checks.Critical(x)) },
		"check":    func(x sio.IO, args []string, _ cli.Term) cli.Answer { return checks.Check(x, args) },
		"config":   func(x sio.IO, args []string, _ cli.Term) cli.Answer { return state.Config(x, schema(), args) },
		"mode":     func(x sio.IO, _ []string, _ cli.Term) cli.Answer { return cli.Result(state.Mode(x)) },
		"test":     func(x sio.IO, args []string, t cli.Term) cli.Answer { return testsel.Test(x, args, t.Err) },
	}
}

// own gives the commands to the command line, each on the modules x.
func own(x sio.IO) map[string]cli.Own {
	out := map[string]cli.Own{}
	for name, run := range commands() {
		out[name] = func(words []string, t cli.Term) cli.Answer { return ended(x, run, name, words, t, name == "step") }
	}
	return out
}

// ended runs one command with its words: it logs the line, asks for the step states again when the command may have ended
// a step, and reports the findings.
func ended(x sio.IO, run command, name string, words []string, t cli.Term, step bool) cli.Answer {
	a := logged(x, run(x, words, t), "cli", strings.Join(append([]string{name}, words...), " "))
	if a.Kind == cli.Done && step {
		derived(x)
	}
	return report(x, failed(a, "se "+name))
}

// internalStart is a start of the program by SE, by the harness or by an editor, never by a person: se -h does not list it.
type internalStart struct {
	purpose string
	run     command
}

// lspWords answers se lsp with words: the program itself serves the one with none (cmd/se/lsp.go).
func lspWords(sio.IO, []string, cli.Term) cli.Answer {
	return cli.Refuse(errid.CliUsage, "se lsp takes no arguments", "se lsp, started by the editor as a language server; se help lsp gives its settings")
}

func internalStarts() map[string]internalStart {
	return map[string]internalStart{
		"lsp":         {"show SE's findings in an editor; the editor starts it as a language server (se help lsp)", lspWords},
		"mcp":         {"serve the agent tools to the agent over MCP on stdin and stdout; the harness starts it", serveMCP},
		"release-run": {"merge the default branch into the release branch in the background; se release starts it", releaseRun},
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
	add(newName, "new", x, func(args map[string]any, t cli.Term) cli.Answer { return newProject(x, args, t) })
	add("push/package", "push", x, func(args map[string]any, _ cli.Term) cli.Answer {
		bump, _ := args["bump"].(string)
		return land.PushWork(x, schema(), bump)
	})
	add("retro/run", "retro", x, func(args map[string]any, t cli.Term) cli.Answer { return retro(x, args, t) })
	add("retro/decide", "retro answer", x, func(args map[string]any, _ cli.Term) cli.Answer { return retroAnswer(x, args) })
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
// of the built-in manifests come first, so that the defaults of the elements' code win where a key is in both (AB5.5).
func schema() state.Schema {
	return state.NewSchema(manifestSettings(), checks.Settings(), delegate.Settings(), learn.Settings(), land.Settings())
}

// OwnSettings gives the function that says whether key is a setting with a reader of se.yaml of its own: that of an
// element, and the project's ID prefixes, which se id writes there. It reads the schema once: a call of the sentinel
// waits for the answer on each key of each settings file.
func OwnSettings() func(key string) bool {
	s := schema()
	return func(key string) bool {
		_, ok := s[key]
		return ok || strings.HasPrefix(key, vc.PrefixKeys)
	}
}

// manifestSettings gives the parameters of the built-in manifests and the levels of their sentinel rules, with their
// defaults; none when they cannot load.
func manifestSettings() map[string]any {
	out := map[string]any{}
	ms, err := resolve.Load(resolve.Builtin())
	if err != nil {
		return out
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
		"E2.setting": func(x sio.IO, args json.RawMessage) (any, error) {
			v, found, err := state.SettingCall(x, schema(), args)
			return v, errors.Join(err, checks.Apply(x, found))
		},
		"E2.step":        state.StepCall,
		"E2.gates":       state.GatesCall,
		"E5.delegate":    delegate.DelegateCall,
		"E7.results_for": testsel.ResultsCall,
		"E7.io_stale":    testsel.IOStaleCall,
		"E7.seen":        testsel.SeenCall,
		"E7.holds":       testsel.HoldsCall,
		"E7.os_suite":    testsel.OSSuiteCall,
		"E9.logged":      learn.LoggedCall,
		"E9.log": func(x sio.IO, args json.RawMessage) (any, error) {
			found, err := learn.LogCall(x, args)
			return nil, errors.Join(err, checks.Apply(x, found))
		},
	}
	maps.Copy(c, checks.Calls())
	return c
}

// WithCalls gives x with the calls of the elements beside those that the program handed in.
func WithCalls(x sio.IO) sio.IO {
	if _, has := x.Calls["E2.step"]; !has {
		c := calls()
		maps.Copy(c, x.Calls)
		x.Calls = c
	}
	return x
}

// Run runs one `se` command and answers its exit code. It reports the findings the command met (C05) and, in an SE
// project, logs one line for the command (E4, C06), unless the command logged its line itself.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer, x sio.IO) int {
	x = WithCalls(x)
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
	if ps := below(x, args); len(ps) > 0 {
		return each(args, ps, stdin, stdout, stderr, x)
	}
	if args[0] == "hook" {
		a, kind, y := hook(x, cmd, stdin)
		return hooked(y, a, strings.Join(args[:min(2, len(args))], " ")).Hook(y.Harness, kind, cmd, stdout, stderr)
	}
	line, err := commandLine(x, args[0] == "tool" || cli.HelpWord(args[0]))
	if err != nil {
		return cli.Fail(errid.ResolveManifest, err.Error(), "repair the manifest the cause names (its module.yaml in the element folder)").Write(cmd, stdout, stderr)
	}
	line.Stdin = stdin // RG1.6: a reserved act asks y/N on the terminal; RG1.7: - reads long text
	if x.Programs != nil {
		line.Terminal = x.Programs.Terminal
	}
	if x.Files != nil {
		line.ReadFile = func(p string) ([]byte, error) { return x.Files.Read(x.Path(p)) }
		line.Path = func(p string) string {
			at := x.Path(strings.ReplaceAll(p, `\`, "/"))
			if in, err := x.Files.Rel(at); err == nil {
				return in
			}
			return at
		}
	}
	if code, ok := line.Run(args, stdout, stderr); ok { // a command of the manifests (RG1.2)
		return code
	}
	return other(x, args, stdin, stdout, stderr, line)
}

// manifests gives the manifests of the project of x: those of SE, and of the installed modules that its se.yaml names.
func manifests(x sio.IO) ([]*resolve.Manifest, error) {
	var project []byte
	if x.Files != nil && x.Modules != nil {
		project, _ = x.Files.Read(sio.ProjectFile) // none: SE's own
	}
	ms, _, err := resolve.OfProject(x.Modules, project)
	return ms, err
}

// ownTools are the tool files of the project (TF2), as the call toolfile.shell gives them.
type ownTools interface {
	Manifests() []*resolve.Manifest
	// Or runs a tool file, and other for each other tool.
	Or(other func(name string, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error)) func(name string, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error)
}

// commandLine gives the command line generated from the manifests built into se (RG1.2), with the requests that this
// process answers. The hub knows who answers the others. With files it has the commands of the project's tool files too
// (TF2): it reads each of them for that.
func commandLine(x sio.IO, files bool) (cli.Line, error) {
	ms, err := manifests(x)
	if err != nil {
		return cli.Line{}, err
	}
	reg, err := resolve.New(ms)
	if err != nil {
		return cli.Line{}, err
	}
	var project ownTools
	if tools := x.Calls["toolfile.shell"]; files && tools != nil {
		if got, err := tools(x, nil); err == nil && got != nil {
			project = got.(ownTools)
			if all, err := resolve.New(append(ms, project.Manifests()...)); err == nil {
				reg = all
			}
		}
	}
	l := cli.Line{Tools: reg, Hub: x.Hub, Clock: x.Clock, Here: here(x, "cli"), Own: own(x),
		Used: func(name string) { Used(x, "cli", name) }, Theirs: func() bool { return state.Theirs(x) }}
	if x.Harness != nil { // an agent's shell call is the agent's
		l.Caller = func() sio.Caller { return x.Harness.Caller(x.Env) }
	}
	if x.Copy != "" && x.CopyFiles != nil && x.Programs != nil { // se tool: the side tools of SE's copy (TL1.1)
		l.Side = side.Launcher{Copy: x.Copy, Files: x.CopyFiles, Programs: x.Programs}.Launch
	}
	if project != nil {
		l.Side = project.Or(l.Side)
	}
	return l, nil
}

// other runs what no manifest declares: an internal start, or a step target of the process model (C42). line is the
// command line of the manifests: an unknown name is corrected to, or suggested from, its commands.
func other(x sio.IO, args []string, stdin io.Reader, stdout, stderr io.Writer, line cli.Line) int {
	cmd, asks := strings.Join(args, " "), slices.ContainsFunc(args[1:], cli.HelpWord)
	t := cli.Term{In: stdin, Out: stdout, Err: stderr}
	if s := internalStarts()[args[0]]; s.run != nil {
		if asks {
			return cli.Result("usage: se "+args[0]+"\n"+s.purpose).Write(cmd, stdout, stderr)
		}
		return ended(x, s.run, args[0], args[1:], t, false).Write(cmd, stdout, stderr)
	}
	model, _ := state.Model(x.Files, x.VCS) // a model it cannot read has no steps to name
	var steps []string
	for _, s := range model {
		steps = append(steps, s.ID)
	}
	at := slices.Index(steps, args[0])
	if at < 0 { // letter case is a certain reading: it is reported, and the command goes on (C43 use 9, F33)
		names := append(line.Names(), steps...)
		fixed, ok := caseFix(args[0], names)
		if !ok && slices.Contains([]string{"remove", "uninstall", "setup"}, strings.ToLower(args[0])) { // the start file does that
			return cli.Refuse(errid.CliCommandUnknown, "se does not remove itself; what installed SE removes it", install.Removal(x)).Write(cmd, stdout, stderr)
		}
		if !ok {
			return cli.Refuse(errid.CliCommandUnknown, "unknown command "+args[0], "use "+strings.Join(cli.Closest(args[0], names), " or ")+
				"; se -h lists the commands").Write(cmd, stdout, stderr)
		}
		fmt.Fprintln(stderr, "se: corrected: "+args[0]+" -> "+fixed)
		args = append([]string{fixed}, args[1:]...)
		if at = slices.Index(steps, fixed); at < 0 {
			code, _ := line.Run(args, stdout, stderr)
			return code
		}
		cmd = strings.Join(args, " ")
	}
	s := model[at]
	if asks {
		return cli.Result("usage: se "+s.ID+"\nstep "+s.Label()+": write "+strings.Join(s.Owns, ", ")+", then se "+s.ID).Write(cmd, stdout, stderr)
	}
	run := func(x sio.IO, args []string, t cli.Term) cli.Answer { return target(x, s, model, args, t) }
	return ended(x, run, s.ID, args[1:], t, true).Write(cmd, stdout, stderr)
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

// Used writes into the op log that a command came in from source, which another part answers: its name alone, as its words may
// be private. What every command left there tells the overhaul which one nobody uses (F22.g).
func Used(x sio.IO, source, name string) {
	if state.Mode(x) != "SE" {
		return
	}
	found, _ := learn.Log(x, source, "se "+name, "asked")
	report(x, cli.Answer{Findings: found})
}

// Passed writes into the op log that n tool calls passed with no verdict of the guard, because of cause: the retro shows each time.
func Passed(x sio.IO, n int, cause string) {
	found, _ := learn.Log(x, "hook", "tool calls", retrospect.Unchecked, fmt.Sprint(n), cause)
	report(x, cli.Answer{Findings: found})
}

// report keeps and closes the findings the command met (C05); a failure is a warning.
func report(x sio.IO, a cli.Answer) cli.Answer {
	if err := checks.Apply(x, a.Findings); err != nil {
		a = a.Warn("findings not kept ("+err.Error()+")", "run the command again: se starts or joins the hub, which keeps the findings")
	}
	return a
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
		return state.Start(x, schema(), ev)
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
	x = WithCalls(x)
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

// PromptText gives what SE adds to a prompt that the person typed in the chat (agent/part.Commands): the answer of a
// /se-config command (Prompt), else the open looks (Suspects); false: nothing.
func PromptText(open func() sio.IO, chat, prompt string) (string, bool) {
	if text, ok := Prompt(open, chat, prompt); ok {
		return text, true
	}
	text := Suspects(open())
	return text, text != ""
}

// Suspects tells the agent the open looks with the person's prompt (chk-027): the person changed a text by hand, and asks
// for something else. "" for none.
func Suspects(x sio.IO) string {
	if state.Mode(x) != "SE" {
		return ""
	}
	return checks.LookText(WithCalls(x))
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
	x := WithCalls(open())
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
		return cli.Result(releases.This() + ", " + d)
	}
	return cli.Result(releases.This())
}
