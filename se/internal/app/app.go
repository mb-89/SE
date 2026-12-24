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
	"sync"
	"sync/atomic"
	"time"

	"se/internal/api"
	"se/internal/checks"
	"se/internal/checks/itemlist"
	"se/internal/checks/looks"
	proserules "se/internal/checks/prose"
	"se/internal/checks/store"
	"se/internal/cli"
	"se/internal/delegate"
	"se/internal/errid"
	"se/internal/gate"
	"se/internal/install"
	sio "se/internal/io"
	"se/internal/io/harness/chatwords"
	"se/internal/io/programs/quote"
	"se/internal/io/releases"
	"se/internal/land"
	"se/internal/learn"
	"se/internal/learn/oplog"
	"se/internal/learn/raid"
	retrospect "se/internal/learn/retro"
	"se/internal/module/host"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/resolve/spelling"
	"se/internal/settings"
	"se/internal/state"
	"se/internal/state/change"
	"se/internal/state/githook"
	"se/internal/state/session"
	side "se/internal/tools"
)

// Tests is what the command line asks of the tests. The program hands it in (testsel/part.Tests), so a change of the test runner does not
// reach this package.
type Tests interface {
	land.Tests
	// Test is se test.
	Test(x sio.IO, args []string, progress io.Writer) cli.Answer
	// Code is the hash of the files that a test can depend on.
	Code(x sio.IO) (string, error)
	// Command runs the test command of the project on the files as they are now, and answers why they are not green: nil for green.
	Command(x sio.IO, command string) (*cli.Note, error)
	// AllPass closes the findings that wait for a pass, for the test command of the project passed on the code with the hash code.
	AllPass(x sio.IO, code string) (*cli.Note, error)
	// Edits gives what the tests say to an edit, at once and for a daemon, and what a daemon does at the start of a session, so that the
	// first edit waits for nothing. What one edit read is kept for the next one.
	Edits() (after afterEdit, soon SoonAfterEdit, ahead func(x sio.IO))
}

type (
	afterEdit = func(x sio.IO, chat, p string) ([]store.Finding, string)
	// SoonAfterEdit does not wait long: late gets what comes after the answer.
	SoonAfterEdit = func(x sio.IO, p string, late func(found []store.Finding, line string)) ([]store.Finding, string)
)

type command func(x sio.IO, args []string, t cli.Term) cli.Answer

// commands give the function that answers each command that reads its words itself. The module.yaml of its element
// declares it, with its usage.
func commands(ts Tests) map[string]command {
	return map[string]command{
		"bench": func(x sio.IO, args []string, _ cli.Term) cli.Answer {
			return learn.Bench(x, args, foreign(x), benchUses(ts), liveAsk(x))
		},
		"change": func(x sio.IO, args []string, _ cli.Term) cli.Answer { return change.Run(x, args, itemlist.Items) },
		"raid": func(x sio.IO, args []string, _ cli.Term) cli.Answer {
			return raid.Raid(x, args, foreign(x), checks.RaidGate)
		},
		"pre-push": func(x sio.IO, args []string, t cli.Term) cli.Answer {
			return land.PrePush(x, schema(), args, t.In, githook.StartHooks, install.Verify)
		},
		"update":   func(x sio.IO, args []string, t cli.Term) cli.Answer { return install.Update(x, args, t.Err) },
		"trace":    func(x sio.IO, args []string, _ cli.Term) cli.Answer { return itemlist.Trace(x, args) },
		"fits":     func(x sio.IO, args []string, _ cli.Term) cli.Answer { return looks.Fits(x, args) },
		"version":  func(x sio.IO, _ []string, _ cli.Term) cli.Answer { return version(x) },
		"showcase": showcase,
		"step":     stepDone,
		"findings": func(x sio.IO, args []string, _ cli.Term) cli.Answer { return checks.Findings(x, args) },
		"state": func(x sio.IO, args []string, _ cli.Term) cli.Answer {
			return session.State(x, args, store.Critical(x))
		},
		"check": func(x sio.IO, args []string, _ cli.Term) cli.Answer { return checks.Check(x, args) },
		"mode":  func(x sio.IO, _ []string, _ cli.Term) cli.Answer { return cli.Result(state.Mode(x)) },
		"test":  func(x sio.IO, args []string, t cli.Term) cli.Answer { return ts.Test(x, args, t.Err) },
	}
}

// doors gives each command, by its name or by its request, the doors of x that the manifest of its module names.
func doors(x sio.IO) func(command string, told func(error)) sio.IO {
	of := sync.OnceValue(func() map[string]*resolve.Manifest { // at the one command that runs
		of := map[string]*resolve.Manifest{}
		ms, _ := manifests(x) // none: no command runs at all (commandLine)
		for _, m := range ms {
			for _, c := range m.Commands {
				of[c.Name], of[c.Request] = m, m
			}
		}
		return of
	})
	return func(command string, told func(error)) sio.IO {
		m := of()[command]
		if m == nil {
			return x
		}
		return gate.Through(x, gate.Of(m.Element, m.IO, told))
	}
}

// spoken gives the answer of run with a warning for each door that was refused: the code of a module may take a refusal for "nothing
// is there", and the answer would look right.
func spoken(run func(told func(error)) cli.Answer) cli.Answer {
	var mu sync.Mutex
	var no []*msg.Refusal
	a := run(func(err error) {
		mu.Lock()
		defer mu.Unlock()
		if r := (*msg.Refusal)(nil); errors.As(err, &r) && !slices.ContainsFunc(no, func(o *msg.Refusal) bool { return o.Cause == r.Cause }) {
			no = append(no, r)
		}
	})
	mu.Lock()
	defer mu.Unlock()
	for _, r := range no {
		if !strings.Contains(a.Note.Cause, r.Cause) {
			a = a.Warn(r.ID.String()+": "+r.Cause, r.Remedy)
		}
	}
	return a
}

// own gives the commands to the command line, each on the doors of x that its module names.
func own(x sio.IO, ts Tests) map[string]cli.Own {
	out, handed := map[string]cli.Own{}, doors(x)
	for name, run := range commands(ts) {
		run := func(_ sio.IO, words []string, t cli.Term) cli.Answer {
			return spoken(func(told func(error)) cli.Answer { return run(handed(name, told), words, t) })
		}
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

func internalStarts(ts Tests) map[string]internalStart {
	return map[string]internalStart{
		"lsp": {"show SE's findings in an editor; the editor starts it as a language server (se help lsp)", lspWords},
		"mcp": {"serve the agent tools to the agent over MCP on stdin and stdout; the harness starts it", func(x sio.IO, args []string, t cli.Term) cli.Answer { return serveMCP(x, ts, args, t) }},
	}
}

// here gives the requests that the process of the caller answers itself (cli.Here): each acts on the folder, the chat
// and the terminal of the one who asks. source names the way they came in for the op log.
func here(x sio.IO, ts Tests, source string) map[string]cli.Here {
	out, handed := map[string]cli.Here{}, doors(x)
	add := func(request, name string, x sio.IO, run func(x sio.IO, args map[string]any, t cli.Term) cli.Answer) {
		out[request] = func(args map[string]any, t cli.Term) cli.Answer {
			a := spoken(func(told func(error)) cli.Answer { return run(handed(request, told), args, t) })
			return report(x, failed(logged(x, a, source, name), "se "+name))
		}
	}
	add(newName, "new", x, func(x sio.IO, args map[string]any, t cli.Term) cli.Answer { return newProject(x, args, t) })
	add("push/package", "push", x, func(x sio.IO, args map[string]any, _ cli.Term) cli.Answer {
		bump, _ := args["bump"].(string)
		return land.Land{Tests: ts}.PushWork(x, schema(), bump, install.Verify)
	})
	add("retro/run", "retro", x, func(x sio.IO, args map[string]any, t cli.Term) cli.Answer { return retro(x, ts, args, t) })
	add("retro/decide", "retro answer", x, func(x sio.IO, args map[string]any, _ cli.Term) cli.Answer { return retroAnswer(x, args) })
	y := land.NoChat(x) // the findings of a release are kept at the project's levels too (Q9)
	add("release/start", "release", y, func(x sio.IO, _ map[string]any, t cli.Term) cli.Answer {
		return land.Land{Tests: ts}.Release(land.NoChat(x), schema(), t, install.Verify)
	})
	return out
}

// benchUses are the uses `se bench` times, with their limits (Q1).
func benchUses(ts Tests) []learn.Use {
	return []learn.Use{
		{Name: "hook", Limit: 0.2, Run: func(x sio.IO) error {
			ev, err := x.Harness.Event([]byte(`{"hook_event_name":"PostToolUse","session_id":"bench","tool_name":"Bash","tool_input":{"command":"git status"}}`))
			if err == nil {
				after, _, _ := ts.Edits()
				answer(x, ev, after, nil) // the answer is timed, not used
			}
			return err
		}},
		{Name: "checkpoint", Limit: 1, Run: learn.BenchCommit},
		{Name: "prose", Limit: 1, Run: func(x sio.IO) error { // the prose rules on a changed file (CR-13 #829)
			b, err := x.Files.Read(learn.BenchSample)
			proserules.Find(b)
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

// schema is the key schema (C04): the settings that the built-in manifests declare, and the level of each rule, with their defaults.
func schema() state.Schema { return state.NewSchema(manifestSettings(), store.Settings()) }

// manifestSettings gives the parameters of the built-in manifests with their defaults; none when they cannot load.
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
	}
	return out
}

// calls are the calls the elements offer each other (package api), built here once for a run, but those of the tests, which the program
// hands in with its I/O modules (testsel/part.Calls). A call that reads
// gives the findings it met; the call reports them, as a command does (C05).
func calls() sio.Calls {
	c := sio.Calls{
		"E2.setting": func(x sio.IO, args json.RawMessage) (any, error) {
			return state.SettingCall(x, schema(), args)
		},
		"E5.delegate": delegate.DelegateCall,
		"E9.log": func(x sio.IO, args json.RawMessage) (any, error) {
			found, err := oplog.LogCall(x, args)
			return nil, errors.Join(err, store.Apply(x, found))
		},
	}
	maps.Copy(c, store.Calls())
	return c
}

// WithCalls gives x with the calls of the elements beside those that the program handed in.
func WithCalls(x sio.IO) sio.IO {
	if _, has := x.Calls["E5.delegate"]; !has {
		c := calls()
		maps.Copy(c, x.Calls)
		x.Calls = c
	}
	return x
}

// Run runs one `se` command and answers its exit code. It reports the findings the command met (C05) and, in an SE
// project, logs one line for the command (E4, C06), unless the command logged its line itself.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer, x sio.IO, ts Tests) int {
	x = WithCalls(x)
	if x.Hub != nil { // the hub of HUB1.2: the elements open their ports on it; it closes when the command ends
		defer x.Hub.Close()
	}
	for i := 0; i+1 < len(args) && (args[i] == "--chat" || args[i] == cli.InOption); i += 2 {
		if args[i] == "--chat" { // the agent's chat, as the door gives it (CR-13 #815)
			x.Env = chatwords.WithChat(x.Env, args[i+1])
		}
	}
	in, args := cli.Options(args)
	cmd := strings.Join(args, " ")
	if i := slices.Index(args, "--chat"); i > 0 && i+1 < len(args) {
		rest := slices.Delete(slices.Clone(args), i, i+2)
		return cli.Refuse(errid.CliUsage, "--chat after the command", "se --chat "+quote.Word(args[i+1])+" "+quote.Words(rest)).Write(cmd, stdout, stderr)
	}
	if len(args) == 0 {
		return cli.Refuse(errid.CliUsage, "no command", "se -h lists the commands").Write(cmd, stdout, stderr)
	}
	if ps, alone, why, asks := below(x, in, args); asks != nil {
		return asks.Write(cmd, stdout, stderr)
	} else if len(ps) > 0 {
		if alone { // the caller sees which project it is
			fmt.Fprintln(stderr, "se: in "+strings.TrimSuffix(ps[0].project.Name+": "+why, ": "))
		}
		return each(ps, stdin, stdout, stderr, x, ts, alone)
	}
	if IsGitHook(args) {
		return gitHook(x, args[2:], stdin, stderr)
	}
	if args[0] == "hook" {
		a, kind, y := hook(x, ts, cmd, stdin)
		return hooked(y, a, strings.Join(args[:min(2, len(args))], " ")).Hook(y.Harness, kind, cmd, stdout, stderr)
	}
	line, err := commandLine(x, ts, args[0] == "tool" || cli.HelpWord(args[0]))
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
	return other(x, ts, args, stdin, stdout, stderr, line)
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
func commandLine(x sio.IO, ts Tests, files bool) (cli.Line, error) {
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
	l := cli.Line{Tools: reg, Hub: x.Hub, Clock: x.Clock, Here: here(x, ts, "cli"), Own: own(x, ts),
		Used: func(name string) { Used(x, "cli", name) }, Theirs: func() bool { return state.Theirs(x) }, Begun: func() (bool, string) { return checks.Begun(x) }}
	if x.Harness != nil { // an agent's shell call is the agent's
		l.Caller = func() sio.Caller { return state.Caller(x) }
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
func other(x sio.IO, ts Tests, args []string, stdin io.Reader, stdout, stderr io.Writer, line cli.Line) int {
	cmd, asks := strings.Join(args, " "), slices.ContainsFunc(args[1:], cli.HelpWord)
	t := cli.Term{In: stdin, Out: stdout, Err: stderr}
	if s := internalStarts(ts)[args[0]]; s.run != nil {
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
			says, way := "se does not remove itself; what installed SE removes it", install.Removal(x)
			if strings.EqualFold(args[0], "setup") {
				says, way = "se has no setup of its own: RUNME.cmd, which installed SE, has it", strings.Replace(way, "setup remove", "setup -h", 1)
			}
			return cli.Refuse(errid.CliCommandUnknown, says, way).Write(cmd, stdout, stderr)
		}
		if !ok {
			return cli.Refuse(errid.CliCommandUnknown, "unknown command "+args[0], "use "+strings.Join(spelling.Closest(args[0], names), " or ")+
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
	run := func(x sio.IO, args []string, t cli.Term) cli.Answer { return target(x, ts, s, model, args, t) }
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
		return a.Report(api.Finding{Rule: store.FailRule, Path: what, Severity: "warning", Cause: a.Note.Cause, Remedy: a.Note.Remedy})
	case cli.Done:
		return a.Report(api.Closed(store.FailRule, what))
	}
	return a
}

// logged logs the line of the command cmd in an SE project, unless the command logged it itself, and adds the
// finding of the log (C06 error 1).
func logged(x sio.IO, a cli.Answer, source, cmd string) cli.Answer {
	if a.Logged || state.Mode(x) != "SE" {
		return a
	}
	found, _ := oplog.Log(x, source, "se "+cmd, results()[a.Kind], a.Details...)
	a.Logged = true
	return a.Report(found...)
}

// Used writes into the op log that a command came in from source, which another part answers: its name alone, as its words may
// be private. What every command left there tells the overhaul which one nobody uses (F22.g).
func Used(x sio.IO, source, name string) {
	if state.Mode(x) != "SE" {
		return
	}
	found, _ := oplog.Log(x, source, "se "+name, "asked")
	report(x, cli.Answer{Findings: found})
}

// Passed writes into the op log that n tool calls passed with no verdict of the sentinel, because of cause: the retro shows each time.
func Passed(x sio.IO, n int, cause string) {
	found, _ := oplog.Log(x, "hook", "tool calls", retrospect.Unchecked, fmt.Sprint(n), cause)
	report(x, cli.Answer{Findings: found})
}

// report keeps and closes the findings the command met (C05); a failure is a warning.
func report(x sio.IO, a cli.Answer) cli.Answer {
	if err := store.Apply(x, a.Findings); err != nil {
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
func hook(x sio.IO, ts Tests, cmd string, stdin io.Reader) (cli.Answer, string, sio.IO) {
	b, err := io.ReadAll(stdin)
	if err != nil {
		return cli.Fail(errid.AppHook, "cannot read the hook event ("+err.Error()+")", "run the hook again"), "", x
	}
	ev, err := x.Harness.Event(b)
	if err != nil {
		// A payload in no dialect SE reads is allowed and logged: a rule that blocks all work is worse (C29).
		a := cli.Result("")
		if state.Mode(x) == "SE" {
			found, _ := oplog.Log(x, "hook", "se "+cmd, err.Error())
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
	a := spoken(func(told func(error)) cli.Answer { // the module agent answers a hook event
		x.Refused = told
		after, _, _ := ts.Edits()
		return answer(gate.For("agent", x), ev, after, nil)
	})
	if ev.Kind == "session-start" {
		a.Result = strings.Trim(a.Result+"\n"+new(Desk).restored(x, ev).Notice, "\n")
	}
	return a, ev.Kind, x
}

// answer sends a hook event to the element that answers it; tests says what the tests say to an edit.
func answer(x sio.IO, ev sio.Event, tests afterEdit, said *checks.Said) cli.Answer {
	switch ev.Kind {
	case "session-start":
		a := session.Start(x, schema(), ev, install.Verify, install.TestedOn())
		if line := setHooks(x, ev.Chat); line != "" {
			a.Result = strings.TrimPrefix(a.Result+"\n"+line, "\n")
		}
		return a
	case "session-end":
		return session.End(x, ev)
	case "pre-compact":
		return session.Handover(x) // before a compaction (F5, C39)
	case "post-tool":
		return checks.After(x, ev, said, tests)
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
	Soon  SoonAfterEdit  // what the tests say to an edit (Tests.Edits); an event of another kind needs none
	Ahead func(x sio.IO) // what the tests do at the start of a session, in the background (Tests.Edits)
	turn  host.Turn
	noted atomic.Bool // this daemon wrote the handover for the next start
	late  later
	said  checks.Said // what each chat heard of the findings
	back  sync.Map    // the chats whose settings are there, or were restored
}

// restored brings back the settings of a chat before its first prompt or typed command here, for the start of its session can end with no
// answer. A change of a setting waits for that: it would make the file that the others are then not written to.
func (d *Desk) restored(x sio.IO, ev sio.Event) sio.Answer {
	out := sio.Answer{Event: ev.Kind}
	if _, ok := d.back.Load(ev.Chat); ok || ev.Kind == "session-start" && session.Source(ev) != "resume" { // the machine may have started again since the last turn
		return out
	}
	lost, err := session.Restored(x, ev.Chat, settings.Replay)
	switch {
	case err == nil:
		d.back.Store(ev.Chat, true)
		out.Notice = lost
	case strings.HasPrefix(ev.Name, "se:cfg"):
		out.Block, out.Reason = true, cli.RefusedLine(msg.Refuse(errid.StateWrite, "the settings that you typed before in this chat are not back yet: "+err.Error(),
			"the settings of a chat outlast a restart", "type the command again"))
	default:
		out.Notice = "SE: the settings that you typed before in this chat are not back yet (" + err.Error() + "); SE tries again at your next prompt"
	}
	return out
}

// later keeps what SE found after its answer to an edit, until an answer to the same agent takes it.
type later struct {
	mu sync.Mutex
	by map[string]map[lateOf]func() string // by the chat; each gives its text when it is told
}

// lateOf is the edit that a late text is of: the agent of the chat, "" for the one of the session, and the file. The last word on a file counts.
type lateOf struct{ agent, path string }

// edited gives what the tests say to the change of the file p (Desk.Soon); what comes late waits for Late.
func (d *Desk) edited(x sio.IO, chat, agent, p string) ([]store.Finding, string) {
	return d.Soon(x, p, func(found []store.Finding, line string) {
		tell := checks.Late(x, chat, p, found, line)
		d.late.mu.Lock()
		defer d.late.mu.Unlock()
		if d.late.by == nil {
			d.late.by = map[string]map[lateOf]func() string{}
		}
		if d.late.by[chat] == nil {
			d.late.by[chat] = map[lateOf]func() string{}
		}
		d.late.by[chat][lateOf{agent, p}] = tell
	})
}

// Late gives what SE found for the agent of the chat after its answers to the edits, and forgets it: the caller tells it. all takes that of
// each other agent of the chat too: a subagent that has ended hears nothing more. "" for nothing.
func (d *Desk) Late(chat, agent string, all bool) string {
	d.late.mu.Lock()
	var tell []func() string
	of := d.late.by[chat]
	for _, k := range slices.SortedFunc(maps.Keys(of), func(a, b lateOf) int {
		return cmp.Or(strings.Compare(a.path, b.path), strings.Compare(a.agent, b.agent))
	}) {
		if all || k.agent == agent {
			tell = append(tell, of[k])
			delete(of, k)
		}
	}
	if len(of) == 0 {
		delete(d.late.by, chat)
	}
	d.late.mu.Unlock()
	var out []string
	for _, f := range tell { // it asks the hub, so nobody waits for it
		out = append(out, f())
	}
	return strings.Join(out, "\n")
}

// deskTurn is how long an event waits for the one before it: longer than the hook of that one, so that a program that
// never ends costs one hook.
const deskTurn = 12 * time.Second

// Answer answers ev on the modules x of its project. The harness takes a text for the agent only at the start of a
// session and after a tool call; at the other events the warnings go to the person.
func (d *Desk) Answer(x sio.IO, ev sio.Event) sio.Answer {
	x = WithCalls(x)
	if ev.Kind == "post-tool" {
		who := struct {
			Agent string `json:"agent_id"` // of a subagent; "" for the agent of the session
		}{}
		_ = json.Unmarshal(ev.Raw, &who)
		edited := func(x sio.IO, chat, p string) ([]store.Finding, string) { return d.edited(x, chat, who.Agent, p) }
		return hooked(x, checks.After(x, ev, &d.said, edited), "hook "+ev.Kind).Event(ev.Kind)
	}
	if ev.Kind == "prompt" || ev.Kind == "typed-command" {
		return d.restored(x, ev)
	}
	defer d.turn.Take(x.Clock, deskTurn)()
	if ev.Kind == "session-start" {
		d.said.Forget(ev.Chat)
		if src := session.Source(ev); !d.noted.Swap(false) && (src == "compact" || src == "clear") {
			// No daemon ran when the context went: the project is as it was then, so the handover is too.
			hooked(x, session.Handover(x), "hook pre-compact")
		}
		out := hooked(x, answer(x, ev, nil, &d.said), "hook "+ev.Kind).Event(ev.Kind)
		d.Ahead(x)
		for _, line := range []string{session.SizeNote(x), d.restored(x, ev).Notice} { // for the person, and the agent knows it too
			out.Notice, out.Context = strings.Trim(out.Notice+"\n"+line, "\n"), strings.Trim(out.Context+"\n"+line, "\n")
		}
		return out
	}
	if ev.Kind == "session-end" && ev.Args != "clear" {
		return sio.Answer{Event: ev.Kind} // the agent's context goes with the session
	}
	a := hooked(x, answer(x, ev, nil, &d.said), "hook "+ev.Kind)
	d.noted.Store(a.Kind == cli.Done)
	a.Result = ""
	out := a.Event(ev.Kind)
	out.Notice, out.Context = strings.Trim(out.Notice+"\n"+out.Context, "\n"), ""
	return out
}

// PromptText gives what SE adds to a prompt that the person typed in the chat (agent/part.Commands): where the settings command of
// before went, else the open looks (Suspects); false: nothing.
func PromptText(open func() sio.IO, _, prompt string) (string, bool) {
	name, _, _ := strings.Cut(prompt, " ")
	for _, g := range cli.Gone() {
		if name == "/se-"+g.Name {
			return name + " is gone; " + g.Do, true
		}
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
	return looks.LookText(WithCalls(x))
}

// version is `se version`: the release, and the day of the commit that the installed SE is of (install.Date).
func version(x sio.IO) cli.Answer {
	if d := install.Date(x); d != "" {
		return cli.Result(releases.This() + ", " + d)
	}
	return cli.Result(releases.This())
}
