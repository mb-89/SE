// Package tests runs the case tables in cases/ (7.2) on the case runner of se/tests/runner (AT1.1). See README.md
// for the case format and the modes.
//
//	go test ./tests/                    every ready case, in memory against the fakes; each must pass, or answer
//	                                    "not implemented" or "no responder" (skipped: not built yet)
//	SE_MODE=real go test ./tests/       the real-mode cases against the spawned binary, a temp folder and real git
//	SE_RED=1 go test ./tests/           every ready case must fail, and only for its red reason (DEC-U36)
//	SE_WRONG=1 go test ./tests/         each passing case is checked against wrong answers: its want must fail them;
//	                                    a want that still holds is "want cannot fail"
//	SE_SUITE=1 go test ./tests/         the release tier only: the judged tests and, with SE_MODE=real, the agent runs
//	SE_OVERHAUL=1 go test ./tests/      the overhaul tier only: the timed tests (real mode)
//	SE_CASES=C04,E2 go test ./tests/    only these case files
//	SE_WAVE=1 go test ./tests/          only the cases of waves up to 1 (7.3)
//
// Add -v to see the counts and the lists of skipped cases.
package tests

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/testkit/toolcall"
	"se/tests/cases/casegen"
	"se/tests/runner"
)

// The types and checks of the case runner (AT1.1), under the names this suite has used since iteration 1.
type (
	Case   = runner.Case
	Run    = runner.Run
	result = runner.Result
	state  = runner.State
	ref    = runner.Ref
)

var (
	check         = runner.Check
	changed       = runner.Changed
	newState      = runner.NewState
	realCase      = runner.RealCase
	tier          = runner.Tier
	tierRuns      = runner.TierRuns
	strs          = runner.Strs
	errRealOnly   = runner.ErrRealOnly
	errMemoryOnly = runner.ErrMemoryOnly
)

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// world is where a case runs: the fakes in memory (memory_test.go) or a temp folder with the spawned binary and
// real git (real_test.go). Both read the same tables.
type world interface {
	setup(c *Case, step string, v any) error // errRealOnly: the step has no fake
	run(t *testing.T, c *Case, r Run) result
	state() *state // the work tree, the refs, HEAD and the remotes, now
}

var (
	realMode = os.Getenv("SE_MODE") == "real"
	disk     = files.Real{Root: "."} // the tables and the recorded events, read through the files module
	events   *harness.Fake           // makes hook payloads from the recorded events, in both modes
)

func TestMain(m *testing.M) {
	rec, err := harness.Load(disk, "events/claude")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	events = harness.NewFake(rec)
	if realMode {
		os.Exit(realMain(m))
	}
	os.Exit(m.Run())
}

// caseDirs are the folders of the case tables: the tables of iteration 1, and the cases generated from the stories
// and the integration tests of iteration 2 (AT1.2, cases/casegen).
var caseDirs = []string{"cases", "cases/i2"}

// load reads the cases to run; a table that does not read, or a status other than ready or judged, fails the run.
func load(t *testing.T, m runner.Mode) []Case {
	var all []Case
	for _, d := range caseDirs {
		cases, errs := runner.Load(disk, d, m)
		for _, err := range errs {
			t.Error(err)
		}
		all = append(all, cases...)
	}
	return all
}

func TestCases(t *testing.T) {
	m := runner.ModeFromEnv()
	l := runner.NewTally()
	var judged []judgedResult
	cases := load(t, m)
	open, err := casegen.Open(files.Real{Root: "../.."})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { // the cases that run side by side are done only now
		for _, line := range l.Report(m, len(cases)) {
			t.Log(line)
		}
		if m.Suite {
			writeJudged(t, judged)
		}
	})
	for _, c := range cases {
		t.Run(c.ID, func(t *testing.T) {
			if !m.Real && !m.Suite { // each case has a world of its own in memory; the real ones share a machine
				t.Parallel()
			}
			var run Run
			if err := json.Unmarshal(c.Run, &run); err != nil && c.Todo == "" {
				l.Broken(c.ID, "run: "+err.Error())
				t.Fatalf("run: %v", err)
			}
			if list, why := runner.Skip(m, &c, run); list != "" {
				l.Skipped(c.ID, list)
				t.Skip(why)
			}
			if c.Status == "judged" {
				if err := rubricOK(c); err != nil {
					l.Broken(c.ID, "judged test: "+err.Error())
					t.Fatalf("judged test: %v", err)
				}
			}
			var w world
			if m.Real {
				w = newReal(t)
			} else {
				w = newMemory(t)
			}
			c.Extra = map[string]string{}
			for _, st := range c.Setup {
				for k, v := range st {
					err := w.setup(&c, k, v)
					if errors.Is(err, errRealOnly) { // a case that runs in one mode only must say so (CR-13 #836)
						l.Broken(c.ID, "setup: "+err.Error()+"; mark the case real_only")
						t.Fatalf("setup needs the real world: %v; mark the case real_only", err)
					}
					if errors.Is(err, errMemoryOnly) {
						l.Skipped(c.ID, "memory only")
						t.Skipf("%v", err)
					}
					if err != nil {
						l.Broken(c.ID, "setup: "+err.Error())
						t.Fatalf("setup (wrong reason): %v", err) // a setup that fails is never the right red
					}
				}
			}
			before := w.state()
			var start time.Time
			if m.Real { // only real mode measures time (the want "within" of the overhaul tier); memory reads no clock
				start = time.Now()
			}
			r := w.run(t, &c, run)
			if m.Real && r.Elapsed == 0 { // a run of steps times its last step
				r.Elapsed = time.Since(start)
			}
			after := w.state()
			if c.Status == "judged" {
				e := gradeCase(t, c, run, r, before, after)
				judged = append(judged, e)
				if !e.Passed {
					l.Add(c.ID, runner.Verdict{Outcome: runner.Fail})
					t.Errorf("judged %s: %d of %d criteria pass, rule %v; %s", c.ID, e.Count, len(c.Rubric), c.Pass, e.Error)
				} else {
					l.Add(c.ID, runner.Verdict{Outcome: runner.Pass})
				}
				return
			}
			v := runner.Judge(m, c, before, after, r)
			if v.Outcome == runner.NotYet && casegen.Due(open, c.ID, c.Source) {
				v = runner.Verdict{Outcome: runner.Fail, Fails: []string{fmt.Sprintf("every package it needs is merged, and it is not built "+
					"yet (%s): write its run in %s, or add the package that is still missing to its needs in %s",
					strings.TrimSpace(r.Stderr+errText(r.Err)), casegen.TablesDir, casegen.Integration)}}
			}
			l.Add(c.ID, v)
			switch v.Outcome {
			case runner.EarlyPass:
				t.Errorf("passes before the build: the case checks nothing the stand-in lacks")
			case runner.WrongRed:
				t.Errorf("red for the wrong reason: exit %d, stderr %q, err %v; fails: %v", r.Exit, r.Stderr, r.Err, v.Fails)
			case runner.NotYet:
				t.Skipf("not built yet: %s", strings.TrimSpace(r.Stderr+errText(r.Err)))
			case runner.Fail:
				t.Errorf("%s (%s)\n  %s", c.ID, c.Source, strings.Join(v.Fails, "\n  "))
				if os.Getenv("SE_DEBUG") != "" {
					t.Logf("stdout %q stderr %q", r.Stdout, r.Stderr)
				}
			}
			for _, why := range v.CannotFail {
				t.Errorf("want cannot fail: %s", why)
			}
		})
	}
}

// chatFiles builds what `/se-config set` leaves for each setting of a chat step: the chat file and one op-log
// line per setting with the file's hash (C04, C06). A test sets a chat setting this way, never by writing the chat
// file: C04 flags a chat file that se config did not log. When E2 and E9 fix the formats, this follows them.
func chatFiles(chat string, set map[string]any, now time.Time) (chatFile, chatText, logLine string) {
	keys := make([]string, 0, len(set))
	for k := range set {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var text, log strings.Builder
	chatFile = ".se/sessions/" + chat + ".yaml"
	for _, k := range keys {
		v := set[k]
		fmt.Fprintf(&text, "%s: %v\n", k, v)
		h := sha256.Sum256([]byte(text.String()))
		fmt.Fprintf(&log, "%s\tprompt\t/se-config set %s %v\tok\t%s sha256=%s\n",
			now.UTC().Format(time.RFC3339), k, v, chatFile, hex.EncodeToString(h[:]))
	}
	return chatFile, text.String(), log.String()
}

// The chat step starts the chat as the harness does: it sends the session start event (session_id = the chat id) to
// `se hook SessionStart`. A shell call of the agent carries its chat only through the shell door (CR-11 K3, C29,
// C39): a run "by": "agent" first sends the command to the door (the PreToolUse event), then runs the command the
// door gives back (agentCmd). A call without the chat ID is the person's.

// sessionStart gives the args and stdin of the session start of the chat; cwd is the folder the world runs in.
func sessionStart(chat, cwd string) ([]string, string, error) {
	b, err := events.Make("SessionStart", map[string]any{"session_id": chat, "hook_event_name": "SessionStart",
		"source": "startup", "cwd": cwd})
	return []string{"hook", "SessionStart"}, string(b), err
}

// transcriptStep reads a transcript step: the chat and the lines of its transcript.
func transcriptStep(v any) (chat string, lines []string) {
	m, _ := v.(map[string]any)
	ls, _ := m["lines"].([]any)
	for _, l := range ls {
		lines = append(lines, fmt.Sprint(l))
	}
	return fmt.Sprint(m["chat"]), lines
}

// toolCall sends the PreToolUse event to the sentinel, as SE's daemon does for the harness.
func toolCall(t *testing.T, x sio.IO, event string) result {
	code, out, errs, _ := toolcall.Hook(t, x, event)
	return result{Exit: code, Stdout: out, Stderr: errs}
}

// doorEvent is the door's event for a shell call of the agent: the command, in the chat of the case.
func doorEvent(c *Case, cmd string) Run {
	e := map[string]any{"hook_event_name": "PreToolUse", "tool_name": "Bash", "tool_input": map[string]any{"command": cmd},
		"tool_use_id": "toolu_runner"}
	if c.Chat != "" {
		e["session_id"] = c.Chat
	}
	b, _ := json.Marshal(e)
	return Run{Hook: "PreToolUse", Event: b}
}

// rewritten reads the door's answer: the command it gives back (Claude Code: hookSpecificOutput.updatedInput.command),
// or the command as it was when the door does not rewrite it. deny: the door refused the call (a deny decision).
func rewritten(stdout, cmd string) (out string, deny bool) {
	var a struct {
		Decision string `json:"decision"`
		Hook     struct {
			Decision string `json:"permissionDecision"`
			Updated  struct {
				Command string `json:"command"`
			} `json:"updatedInput"`
		} `json:"hookSpecificOutput"`
	}
	if json.Unmarshal([]byte(strings.TrimSpace(stdout)), &a) != nil {
		return cmd, false
	}
	if a.Hook.Decision == "deny" || a.Decision == "block" {
		return cmd, true
	}
	if a.Hook.Updated.Command != "" {
		return a.Hook.Updated.Command, false
	}
	return cmd, false
}

// shellVars splits a command line into the variables it sets before the program (`export K=V; ` or `K=V `) and the
// rest. The door no longer sets variables (CR-13 #815); a case's own command line still may.
func shellVars(line string) (map[string]string, string) {
	vars := map[string]string{}
	for {
		line = strings.TrimSpace(line)
		head, rest, _ := strings.Cut(line, ";")
		w := splitArgs(head)
		if len(w) == 2 && w[0] == "export" && strings.Contains(w[1], "=") {
			k, v, _ := strings.Cut(w[1], "=")
			vars[k] = v
			line = rest
			continue
		}
		w = splitArgs(line)
		if len(w) > 0 && strings.Contains(w[0], "=") && !strings.HasPrefix(w[0], "=") {
			k, v, _ := strings.Cut(w[0], "=")
			vars[k] = v
			line = strings.TrimSpace(strings.TrimPrefix(line, strings.SplitN(line, " ", 2)[0]))
			continue
		}
		return vars, line
	}
}

// agentCmd runs a command of the agent as the harness does: the door's event first (send), then, unless the door
// refused or is not built, the command it gives back, with the variables the rewrite sets (exec).
func agentCmd(c *Case, cmd string, send func(Run) result, exec func(cmd string, vars map[string]string) result) result {
	d := send(doorEvent(c, cmd))
	if d.NotImplemented() || d.Exit != 0 {
		return d
	}
	line, deny := rewritten(d.Stdout, cmd)
	if deny {
		return d
	}
	vars, rest := shellVars(line)
	// CR-13 #815: the door gives the chat as se's own argument (`se --chat <id> ...`); se reads it itself, and an
	// element's call inside that se call (an api step "by agent") gets it as the chat variable
	if w := splitArgs(rest); len(w) >= 3 && w[0] == "se" && w[1] == "--chat" {
		vars["SE_CHAT"] = w[2]
	}
	return exec(rest, vars)
}

// stepExit checks the exit of a step before the last: the step's own exit, else 0 (lookback-1 #24).
func stepExit(i int, s Run, r result) string {
	want := 0
	if s.Exit != nil {
		want = *s.Exit
	}
	if r.Exit != want && !r.NotImplemented() {
		return fmt.Sprintf("step %d exit %d, want %d (stderr %q)", i+1, r.Exit, want, strings.TrimSpace(r.Stderr))
	}
	return ""
}

// chatStep reads a chat step: {"chat": "c1"} or {"chat": {"id": "c1", "set": {"key": value}}}.
func chatStep(v any) (string, map[string]any) {
	if m, ok := v.(map[string]any); ok {
		set, _ := m["set"].(map[string]any)
		return fmt.Sprint(m["id"]), set
	}
	return fmt.Sprint(v), nil
}

// hookStdin builds the payload of a prompt or hook run from the recorded event of that kind (the case's fields
// over it). cwd is the folder the world runs in; {root} in the event stands for it, {tmp} for the temp folder. A
// prompt is typed in the chat.
func hookStdin(t *testing.T, c *Case, r Run, cwd string) (args []string, stdin string) {
	var name string
	fields := map[string]any{}
	if r.Prompt != "" {
		n, a, _ := strings.Cut(strings.TrimPrefix(r.Prompt, "/"), " ")
		name, args = "UserPromptExpansion", []string{"hook", "prompt"}
		fields = map[string]any{"session_id": c.Chat, "prompt": r.Prompt, "command_name": n, "command_args": a}
	} else {
		name, args = r.Hook, []string{"hook", r.Hook}
		root, _ := json.Marshal(cwd)
		event := strings.ReplaceAll(string(r.Event), "{root}", strings.Trim(string(root), `"`))
		tmp, _ := json.Marshal(map[bool]string{false: "/fake/tmp", true: os.TempDir()}[realMode]) // the temp folder (C36)
		event = strings.ReplaceAll(event, "{tmp}", strings.Trim(string(tmp), `"`))
		if err := json.Unmarshal([]byte(event), &fields); err != nil {
			t.Fatalf("run.event: %v", err)
		}
	}
	if _, ok := fields["cwd"]; !ok {
		fields["cwd"] = cwd
	}
	b, err := events.Make(name, fields)
	if err != nil {
		t.Fatal(err)
	}
	return args, string(b)
}

// splitArgs splits a command line on spaces, keeping "double" and 'single' quoted parts together.
func splitArgs(s string) []string {
	var out []string
	var cur strings.Builder
	var q rune
	in := false
	for _, ch := range s {
		switch {
		case q != 0 && ch == q:
			q = 0
		case q == 0 && (ch == '"' || ch == '\''):
			q, in = ch, true
		case q == 0 && ch == ' ':
			if in || cur.Len() > 0 {
				out = append(out, cur.String())
			}
			cur.Reset()
			in = false
		default:
			cur.WriteRune(ch)
			in = true
		}
	}
	if in || cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

// program splits a run.cmd into its program, se or RUNME (C21: `RUNME setup` runs E1's own program), and its
// arguments.
func program(t *testing.T, cmd string) (string, []string) {
	a := splitArgs(cmd)
	if len(a) == 0 || (a[0] != "se" && a[0] != "RUNME") {
		t.Fatalf("run.cmd must start with se or RUNME: %q", cmd)
	}
	return a[0], a[1:]
}

// fakeStep reads a fake setup step: {"fake": "claude"}, or {"fake": {"name": "claude", "version": "1.9.0 (Claude
// Code)"}}: the harness program answers --version with that text.
func fakeStep(v any) (name, version string) {
	if m, ok := v.(map[string]any); ok {
		if s, ok := m["version"].(string); ok {
			version = s
		}
		return fmt.Sprint(m["name"]), version
	}
	return fmt.Sprint(v), ""
}

// osStep reads an os setup step: the name of the operating system the OS door's fake plays (linux or windows), and
// the package operations it is told to fail ("install git", "remove git") (C44 fake). "fail" is a list, or a map
// from the operation to the output the package manager gives when it fails (osFailOutput).
func osStep(v any) (name string, fail []string) {
	if s, ok := v.(string); ok {
		return s, nil
	}
	m, _ := v.(map[string]any)
	if fm, ok := m["fail"].(map[string]any); ok {
		for op := range fm {
			fail = append(fail, op)
		}
		sort.Strings(fail)
		return fmt.Sprint(m["name"]), fail
	}
	return fmt.Sprint(m["name"]), strs(m["fail"])
}

// osFailOutput reads the output each failing package operation of an os step gives: {"fail": {"install git":
// "E: Unable to locate package git\n..."}} (C44 fake, C21.e2: SE reports its first meaningful line).
func osFailOutput(v any) map[string]string {
	m, _ := v.(map[string]any)
	fm, _ := m["fail"].(map[string]any)
	out := map[string]string{}
	for op, text := range fm {
		out[op] = fmt.Sprint(text)
	}
	return out
}

// osTakes reads the fake seconds each package operation of an os step takes on the fake clock (C44 fake, C43.u8):
// {"os": {"name": "linux", "takes": {"install git": 130}}}.
func osTakes(v any) map[string]any {
	m, _ := v.(map[string]any)
	t, _ := m["takes"].(map[string]any)
	return t
}

// osMachine reads the rest of an os step (C44 fake): the packages already installed, with their versions, and
// "manager": "none" for a machine with no system package manager.
func osMachine(v any) (installed map[string]any, manager string) {
	m, _ := v.(map[string]any)
	installed, _ = m["installed"].(map[string]any)
	if s, ok := m["manager"].(string); ok {
		manager = s
	}
	return installed, manager
}

// fileStep reads a file edit of the steps: its path (with {install} and {home} replaced) and its text.
func fileStep(f map[string]any, install, home string) (p, text string) {
	p = strings.NewReplacer("{install}", install, "{home}", home).Replace(fmt.Sprint(f["path"]))
	return p, fmt.Sprint(f["text"])
}

// deletes says whether a file step removes its file ("text": null).
func deletes(f map[string]any) bool {
	t, ok := f["text"]
	return ok && t == nil
}

// C6.v: the timed run of an agent is of the release tier: a run during work skips it, and lists it.
func TestQ2AgentCaseIsSuiteOnly(t *testing.T) {
	for _, c := range load(t, runner.Mode{Wave: -1}) {
		if c.ID != "Q2.vd" {
			continue
		}
		var r Run
		if err := json.Unmarshal(c.Run, &r); err != nil {
			t.Fatal(err)
		}
		if tier := runner.Tier(&c, r); tier != "release" || runner.TierRuns(tier, false, false) || !runner.RealCase(&c, r) {
			t.Errorf("tier %s", tier)
		}
		return
	}
	t.Error("no case Q2.vd")
}
