package hook_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"se/components/hook"
	"se/components/template"
)

// The session hook's decisions, each against a world whose kern, programs and starts answer
// in-process; the launcher's one exec is tests/test_se_hook.py's entry-point test.

const (
	event = `{"session_id":"s1","hook_event_name":"PreToolUse","tool_name":"Bash"}`
	stop  = `{"session_id":"s1","hook_event_name":"Stop","cwd":"/w"}`
	// A stop's advice as json.dumps writes it, and what Copilot shows of it.
	advice = `{"systemMessage": "se Stop hook, advice only: \"x\" undelivered\nrun deliver now"}`
	said   = "se Stop hook, advice only: \"x\" undelivered\nrun deliver now\n"
)

var scripts = filepath.Join("..", "..", "scripts")

type kernCall struct {
	root, event, payload string
	stop                 bool
}

// fake is a machine: its environment, kern's answer and exit code, what each in-process check
// answers, and every call.
type fake struct {
	t       *testing.T
	env     map[string]string
	now     time.Time
	answer  string
	code    int
	kerned  []kernCall
	ran     []ran
	started []hook.Program
	beats   []string
	stdin   []string // the stdin file of each start, read as it starts
	// programs on the path, by name, and what each in-process check answers (by its last word)
	tools   map[string]bool
	answers map[string]string
	wrapped []string // each event handed to the session's own end: event, project, SE, payload
	refused []string // each payload the command layer judged
	after   func(time.Duration) <-chan time.Time
}

// ran is one in-process check the hook ran, `<se> gate` or `<se> stop-check`, and the payload it
// was handed.
type ran struct {
	Argv  []string
	Stdin []byte
}

func newFake(t *testing.T) *fake {
	return &fake{t: t, env: map[string]string{"PATH": "/usr/bin:/bin"}, now: time.Now(),
		tools: map[string]bool{"bash": true}, answers: map[string]string{
			"stop-check": `{"decision": "block", "reason": "from the fallback"}` + "\n"}}
}

func (f *fake) world() hook.World {
	return hook.World{
		Env: func(name string) (string, bool) { v, ok := f.env[name]; return v, ok },
		Pwd: "/pwd",
		Now: func() time.Time { return f.now },
		Kern: func(root, event string, payload []byte, stop bool) (string, int) {
			f.kerned = append(f.kerned, kernCall{root, event, string(payload), stop})
			return f.answer, f.code
		},
		Stop: func(se string, payload []byte, _ io.Writer) (string, int) { // recorded as a run of "<se> stop-check"
			f.ran = append(f.ran, ran{Argv: []string{se, "stop-check"}, Stdin: payload})
			return f.answers["stop-check"], 0
		},
		Start: func(p hook.Program) error {
			f.started = append(f.started, p)
			if p.StdinFile != "" {
				data, _ := os.ReadFile(p.StdinFile)
				f.stdin = append(f.stdin, string(data))
			}
			return nil
		},
		Look: func(name, path string) string {
			if f.tools[name] {
				return "/tools/" + name
			}
			return ""
		},
		Gate: func(se string, payload []byte) string { // recorded as a run of "<se> gate"
			f.ran = append(f.ran, ran{Argv: []string{se, "gate"}, Stdin: payload})
			return f.answers["gate"]
		},
		Beat: func(root string) string {
			f.beats = append(f.beats, root)
			return "Beat #5: <!-- se:beat 2026-11-23T08:30Z -->"
		},
		Wrapup: func(event, root, se string, payload []byte) {
			f.wrapped = append(f.wrapped, strings.Join([]string{event, root, se, string(payload)}, " | "))
		},
		// the real command layer, by the doors of the launcher's SE
		Refuse: func(se string, payload []byte) string {
			f.refused = append(f.refused, string(payload))
			return template.CommandLayer(se, payload)
		},
		After: f.after,
	}
}

type result struct {
	code           int
	stdout, stderr string
}

func (f *fake) hook(name, payload string, env ...string) result {
	f.t.Helper()
	saved := map[string]string{}
	for k, v := range f.env {
		saved[k] = v
	}
	defer func() { f.env = saved }()
	for _, kv := range env {
		k, v, _ := strings.Cut(kv, "=")
		f.env[k] = v
	}
	var out, errs bytes.Buffer
	code := hook.Serve(f.world(), hook.Request{Event: name, Scripts: scripts, Payload: []byte(payload)}, &out, &errs)
	return result{code, out.String(), errs.String()}
}

// runsOf are the stop checks (stop-check) or the gates (gate) the hook ran.
func (f *fake) runsOf(word string) []ran {
	var found []ran
	for _, p := range f.ran {
		if p.Argv[len(p.Argv)-1] == word {
			found = append(found, p)
		}
	}
	return found
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// install names an executable binary for root, as bootstrap.sh does at the session's start.
func install(t *testing.T, root string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "se-0.0.0")
	write(t, bin, "#!/bin/sh\n")
	os.Chmod(bin, 0o755)
	write(t, filepath.Join(root, ".se", ".runtime", "kern.path"), bin+"\n")
	return bin
}

func project(t *testing.T) string { return filepath.Join(t.TempDir(), "project") }

// escaped is path as it stands between a JSON string's quotes: a Windows path's backslashes doubled.
func escaped(path string) string {
	quoted, _ := json.Marshal(path)
	return string(quoted[1 : len(quoted)-1])
}

func equal(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %#v\nwant %#v", got, want)
	}
}

// stopCheck is the stop check the hook runs in its process, by the launcher's SE.
func stopCheck() []string {
	return []string{filepath.Dir(scripts), "stop-check"}
}

// kern

func TestAnEventGoesToTheCoreOfTheProjectWithTheHostsJSON(t *testing.T) {
	f, p := newFake(t), project(t)
	install(t, p)
	f.env["CLAUDE_PROJECT_DIR"] = p
	equal(t, f.hook("PreToolUse", event), result{0, "", ""})
	equal(t, f.kerned, []kernCall{{p, "PreToolUse", event, false}})
}

func TestAnEventOutsideACheckoutGoesToTheCoreNamedByTheStart(t *testing.T) {
	f, p, se := newFake(t), project(t), t.TempDir()
	data, err := os.ReadFile(filepath.Join(scripts, "hosts.sh"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(se, "scripts", "hosts.sh"), string(data))
	install(t, se)
	write(t, filepath.Join(p, ".se", ".runtime", "kern.root"), se+"\n")
	f.env["CLAUDE_PROJECT_DIR"] = p
	var out, errs bytes.Buffer
	hook.Serve(f.world(), hook.Request{Event: "PostToolUse", Scripts: filepath.Join(se, "scripts"), Payload: []byte(event)}, &out, &errs)
	equal(t, f.kerned, []kernCall{{se, "PostToolUse", event, false}})

	f.env["SE_HOOK_CORE"] = "off"
	f.kerned = nil
	hook.Serve(f.world(), hook.Request{Event: "PostToolUse", Scripts: filepath.Join(se, "scripts"), Payload: []byte(event)}, &out, &errs)
	equal(t, len(f.kerned), 0)
}

func TestKernsAnswerIsTheHooksOutputAndItsExitCode(t *testing.T) {
	f, p := newFake(t), project(t)
	install(t, p)
	f.env["CLAUDE_PROJECT_DIR"] = p
	f.answer, f.code = `{"decision": "block"}`+"\n", 2
	equal(t, f.hook("PostToolUse", event), result{2, `{"decision": "block"}` + "\n", ""})
}

func TestWithoutABinaryNamedHereTheHookPassesSilently(t *testing.T) {
	f, p := newFake(t), project(t)
	f.env["CLAUDE_PROJECT_DIR"] = p
	equal(t, f.hook("PostToolUse", event), result{0, "", ""}) // no session start named a binary
	bin := install(t, p)
	os.Remove(bin) // named, still being fetched
	equal(t, f.hook("PostToolUse", event), result{0, "", ""})
	write(t, bin, "not executable")
	os.Chmod(bin, 0o644)
	equal(t, f.hook("PostToolUse", event), result{0, "", ""})
	equal(t, len(f.kerned), 0)
}

// Stop and SubagentStop (docs/fleet.md "Stop hook")

func TestAStopKernAnswersIsItsOutputAndRunsNoFallback(t *testing.T) {
	f, p := newFake(t), project(t)
	install(t, p)
	f.env["CLAUDE_PROJECT_DIR"] = p
	f.answer = `{"decision": "block", "reason": "from kern"}` + "\n"
	for _, name := range []string{"Stop", "SubagentStop"} {
		equal(t, f.hook(name, stop), result{0, `{"decision": "block", "reason": "from kern"}` + "\n", ""})
	}
	equal(t, f.kerned[0], kernCall{p, "Stop", stop, true})
	f.answer = "" // kern answered that the stop passes: nothing to say
	equal(t, f.hook("Stop", stop), result{0, "", ""})
	equal(t, len(f.ran), 0)
}

// A stop no command answers goes to the stop check in the hook's own process (components/delivery
// StopCheck), by the launcher's SE, with the hook's JSON; it starts no program.
func TestAStopNoCommandAnswersGoesToTheStopCheckInProcessWithTheHooksJSON(t *testing.T) {
	f, p := newFake(t), project(t)
	f.env["CLAUDE_PROJECT_DIR"] = p
	block := `{"decision": "block", "reason": "from the fallback"}` + "\n"
	equal(t, f.hook("Stop", stop), result{0, block, ""}) // no session start named a binary
	install(t, p)
	f.code = hook.Unanswered // kern: no command answered
	equal(t, f.hook("SubagentStop", stop), result{0, block, ""})
	checks := f.runsOf("stop-check")
	equal(t, len(checks), 2)
	for _, c := range checks {
		equal(t, c.Argv, stopCheck())
		equal(t, string(c.Stdin), stop)
	}
	equal(t, len(f.started), 0)
}

// Copilot's payloads (scripts/hosts.sh): camelCase, and its CLI hooks may set no project variable.

func TestACopilotEventWithoutAProjectVariableGoesToTheCwdsCoreInSnakeCase(t *testing.T) {
	f, p := newFake(t), project(t)
	install(t, p)
	given := `{"sessionId":"s1","timestamp":1,"cwd":"` + escaped(p) + `","toolName":"bash","toolArgs":"{}"}`
	equal(t, f.hook("PreToolUse", given), result{0, "", ""})
	handed := `{"session_id":"s1","timestamp":1,"cwd":"` + escaped(p) + `","tool_name":"bash","toolArgs":"{}"}`
	equal(t, f.kerned, []kernCall{{p, "PreToolUse", handed, false}})
}

func TestWithoutAProjectVariableOrACwdTheProjectIsTheWorkingDirectory(t *testing.T) {
	f := newFake(t)
	w := f.world()
	w.Pwd = project(t)
	install(t, w.Pwd)
	var out bytes.Buffer
	code := hook.Serve(w, hook.Request{Event: "PostToolUse", Scripts: scripts, Payload: []byte(`{"session_id":"s1"}`)}, &out, &out)
	equal(t, code, 0)
	equal(t, f.kerned[0].root, w.Pwd)
}

func TestCopilotsPascalCaseStopReachesStopCheckWithTheHostField(t *testing.T) {
	// .github/hooks/se.json registers `Stop`: Copilot then sends a Claude-shaped payload.
	f, p := newFake(t), project(t)
	given := `{"hook_event_name":"Stop","session_id":"s1","cwd":"` + escaped(p) + `","stop_hook_active":false}`
	equal(t, f.hook("Stop", given, "SE_HOOK_HOST=copilot"),
		result{0, `{"decision": "block", "reason": "from the fallback"}` + "\n", ""})
	equal(t, string(f.runsOf("stop-check")[0].Stdin), `{"se_host":"copilot",`+given[1:])
}

func TestACopilotAgentStopFallsBackToStopCheckInSnakeCase(t *testing.T) {
	f, p := newFake(t), project(t)
	given := `{"sessionId":"s1","timestamp":1,"cwd":"` + escaped(p) + `","transcriptPath":"/t","stopReason":"end_turn"}`
	equal(t, f.hook("Stop", given).stdout, `{"decision": "block", "reason": "from the fallback"}`+"\n")
	equal(t, string(f.runsOf("stop-check")[0].Stdin), `{"se_host":"copilot","session_id":"s1","timestamp":1,"cwd":"`+
		escaped(p)+`","transcript_path":"/t","stop_reason":"end_turn"}`)
}

// The Stop hook's advice under Copilot (docs/copilot.md "What a session costs"): stop-check's
// systemMessage becomes Copilot's hook warning, stderr with exit code 2; `\"`, `\\` and `\n` are
// unescaped, a `\uXXXX` stays as it is.
func TestUnderCopilotAStopsAdviceIsAHookWarningNeverOutput(t *testing.T) {
	for _, through := range []string{"kern", "fallback"} {
		f, p := newFake(t), project(t)
		given := `{"hook_event_name":"Stop","session_id":"s1","cwd":"` + escaped(p) + `"}`
		if through == "kern" {
			install(t, p)
			f.answer = advice + "\n"
		} else {
			f.answers["stop-check"] = advice + "\n"
		}
		equal(t, f.hook("Stop", given, "SE_HOOK_HOST=copilot"), result{2, "", said})
		handed := `{"se_host":"copilot",` + given[1:]
		if through == "kern" {
			equal(t, f.kerned[0].payload, handed)
		} else {
			equal(t, string(f.runsOf("stop-check")[0].Stdin), handed)
		}
	}
	text, ok := hook.Advice(`{"systemMessage": "a \u00fc\tc \\"}`)
	equal(t, ok, true)
	equal(t, text, "a \\"+"u00fc\tc \\") // a \uXXXX stays as it is
	_, ok = hook.Advice(`{"decision": "block"}`)
	equal(t, ok, false)
}

func TestUnderClaudeCodeAStopsAdviceStaysItsOutput(t *testing.T) {
	f, p := newFake(t), project(t)
	install(t, p)
	f.env["CLAUDE_PROJECT_DIR"] = p
	f.answer = advice + "\n"
	equal(t, f.hook("Stop", stop), result{0, advice + "\n", ""})
	equal(t, strings.Contains(f.kerned[0].payload, "se_host"), false)
}

func TestAnEmptyCopilotStopPayloadGetsTheHostFieldAlone(t *testing.T) {
	f, p := newFake(t), project(t)
	install(t, p)
	equal(t, f.hook("Stop", "{ }", "SE_HOOK_HOST=copilot", "CLAUDE_PROJECT_DIR="+p).code, 0)
	equal(t, f.kerned[0].payload, `{"se_host":"copilot" }`)
	equal(t, hook.WithHost("no object", "se_host"), "no object")
}

// A late checkout (docs/install.md "Cloud sessions").

func clone(t *testing.T, path string) string {
	write(t, filepath.Join(path, ".git", "HEAD"), "")
	write(t, filepath.Join(path, "se.toml"), "[project]\nversion = \"1.0.0\"\n")
	os.MkdirAll(filepath.Join(path, "src"), 0o755)
	return path
}

func late(f *fake, project, cwd string, env ...string) result {
	payload := `{"session_id":"s1","hook_event_name":"PostToolUse","cwd":"` + escaped(cwd) + `"}`
	return f.hook("PostToolUse", payload, append([]string{"CLAUDE_PROJECT_DIR=" + project}, env...)...)
}

func TestTheFirstHookInALateCheckoutStartsItsCoreOnceAndThenPostsToIt(t *testing.T) {
	f, p := newFake(t), project(t)
	install(t, p)
	checkout := clone(t, filepath.Join(t.TempDir(), "SE"))
	src := filepath.Join(checkout, "src")
	equal(t, late(f, p, src), result{0, "", ""})
	payload := `{"session_id":"s1","hook_event_name":"PostToolUse","cwd":"` + escaped(src) + `"}`
	equal(t, len(f.started), 1)
	equal(t, f.started[0].Argv, []string{"/tools/bash", scripts + "/bootstrap.sh", "--hook"})
	equal(t, f.started[0].Env, []string{"CLAUDE_PROJECT_DIR=" + checkout})
	equal(t, f.stdin, []string{payload})
	// The session's own core still takes the hook while the late one comes up; the claim, taken
	// anew only once ten minutes have passed, holds.
	claim := filepath.Join(checkout, ".se", ".runtime", "late-start.claim")
	fiveMinutesAgo := f.now.Add(-5 * time.Minute)
	os.Chtimes(claim, fiveMinutesAgo, fiveMinutesAgo)
	equal(t, late(f, p, checkout).code, 0)
	equal(t, len(f.started), 1)
	equal(t, f.kerned[0].root, p)
	// Once the late start named its binary, the hooks there post to the late checkout's core.
	install(t, checkout)
	late(f, p, src)
	equal(t, f.kerned[len(f.kerned)-1].root, checkout)
	equal(t, len(f.started), 1)
	st, _ := os.Stat(claim)
	equal(t, st.ModTime().Unix(), fiveMinutesAgo.Unix())
}

func TestNoLateStartInTheProjectOrACheckoutWithoutSE(t *testing.T) {
	f, p := newFake(t), project(t)
	write(t, filepath.Join(p, ".git", "HEAD"), "")
	write(t, filepath.Join(p, "se.toml"), "")
	other := filepath.Join(t.TempDir(), "other")
	write(t, filepath.Join(other, ".git", "HEAD"), "")
	for _, cwd := range []string{p, other, filepath.Dir(other)} {
		equal(t, late(f, p, cwd).code, 0)
	}
	// A start claims before it runs, so no claim is no start.
	for _, root := range []string{p, other} {
		if _, err := os.Stat(filepath.Join(root, ".se")); err == nil {
			t.Fatal(root)
		}
	}
	equal(t, len(f.started), 0)
}

func TestALateClaimOlderThanTenMinutesIsTakenAnew(t *testing.T) {
	f, p := newFake(t), project(t)
	checkout := clone(t, filepath.Join(t.TempDir(), "SE"))
	late(f, p, checkout)
	equal(t, len(f.started), 1)
	claim := filepath.Join(checkout, ".se", ".runtime", "late-start.claim")
	stale := f.now.Add(-11 * time.Minute)
	os.Chtimes(claim, stale, stale)
	late(f, p, checkout)
	equal(t, len(f.started), 2)
	st, _ := os.Stat(claim)
	if !st.ModTime().After(stale.Add(5 * time.Minute)) {
		t.Fatal(st.ModTime())
	}
}

func TestAWalkUpStopsAtTheFirstCheckout(t *testing.T) {
	root := t.TempDir()
	inner := clone(t, filepath.Join(root, "a"))
	equal(t, hook.Checkout(filepath.Join(inner, "src", "deep")), inner)
	write(t, filepath.Join(inner, "src", ".git"), "gitdir: x") // a linked worktree's file, no se.toml
	equal(t, hook.Checkout(filepath.Join(inner, "src", "deep")), "")
	equal(t, hook.Checkout("relative"), "")
	equal(t, hook.Checkout(""), "")
}

// SE_HOOK_CORE (docs/running.md "Machine-local `~/.se/local.toml`"): exactly `off`, in any case,
// keeps the hooks from the core; every other value, the empty string among them, acts as unset.

var offValues = []string{"off", "OFF", "Off"}

func TestAnEmptyHookCoreVariableActsAsUnset(t *testing.T) {
	for _, c := range []struct{ name, payload string }{{"PostToolUse", event}, {"Stop", stop}} {
		var seen []any
		for _, env := range [][]string{nil, {"SE_HOOK_CORE="}} {
			f, p := newFake(t), project(t)
			install(t, p)
			f.code = hook.Unanswered // a Stop falls back to stop-check too
			got := f.hook(c.name, c.payload, append(env, "CLAUDE_PROJECT_DIR="+p)...)
			if len(f.kerned) == 0 {
				t.Fatal("the core was not posted to")
			}
			seen = append(seen, []any{got, len(f.kerned), len(f.ran)})
		}
		equal(t, seen[0], seen[1])
	}
}

func TestHookCoreOffPostsToNoCoreAndPassesEveryEventButStop(t *testing.T) {
	for _, value := range offValues {
		f, p := newFake(t), project(t)
		install(t, p)
		for _, name := range []string{"PreToolUse", "PostToolUse", "UserPromptSubmit", "SessionEnd"} {
			equal(t, f.hook(name, event, "SE_HOOK_CORE="+value, "CLAUDE_PROJECT_DIR="+p), result{0, "", ""})
		}
		equal(t, len(f.kerned)+len(f.ran), 0)
	}
}

func TestHookCoreOffStillAnswersAStopWithStopCheck(t *testing.T) {
	for _, value := range offValues {
		f, p := newFake(t), project(t)
		install(t, p)
		for _, name := range []string{"Stop", "SubagentStop"} {
			equal(t, f.hook(name, stop, "SE_HOOK_CORE="+value, "CLAUDE_PROJECT_DIR="+p),
				result{0, `{"decision": "block", "reason": "from the fallback"}` + "\n", ""})
		}
		equal(t, len(f.runsOf("stop-check")), 2)
		equal(t, len(f.kerned), 0)
	}
}

func TestHookCoreOffUnderCopilotAStopsAdviceIsStillAHookWarning(t *testing.T) {
	f, p := newFake(t), project(t)
	install(t, p)
	f.answers["stop-check"] = advice + "\n"
	given := `{"hook_event_name":"Stop","session_id":"s1","cwd":"` + escaped(p) + `"}`
	equal(t, f.hook("Stop", given, "SE_HOOK_HOST=copilot", "SE_HOOK_CORE=off"), result{2, "", said})
	equal(t, len(f.kerned), 0)
}

func TestAnyOtherHookCoreValuePostsToTheCore(t *testing.T) {
	for _, value := range []string{"", " off", "off ", "0", "false", "on"} {
		f, p := newFake(t), project(t)
		install(t, p)
		equal(t, f.hook("PreToolUse", event, "SE_HOOK_CORE="+value, "CLAUDE_PROJECT_DIR="+p), result{0, "", ""})
		equal(t, f.kerned, []kernCall{{p, "PreToolUse", event, false}})
	}
}

func TestHookCoreOffStartsNoLateCheckoutAndClaimsNone(t *testing.T) {
	f, p := newFake(t), project(t)
	install(t, p)
	checkout := clone(t, filepath.Join(t.TempDir(), "SE"))
	equal(t, late(f, p, filepath.Join(checkout, "src"), "SE_HOOK_CORE=off"), result{0, "", ""})
	if _, err := os.Stat(filepath.Join(checkout, ".se", ".runtime", "late-start.claim")); err == nil {
		t.Fatal("claimed")
	}
	equal(t, len(f.started)+len(f.kerned), 0)
}

// The template gate's triggers (docs/templating.md "Templates")

func fileEvent(tool string, input map[string]any) string {
	data, _ := json.Marshal(map[string]any{"session_id": "s1", "hook_event_name": "PreToolUse", "tool_name": tool,
		"tool_input": input})
	return string(data)
}

func TestFileToolsRunNoGateWithoutTheStartsLineAndOnlyInTheProjectWithIt(t *testing.T) {
	f, p := newFake(t), project(t)
	install(t, p)
	f.env["CLAUDE_PROJECT_DIR"] = p
	inside, outside := filepath.Join(p, "book", "s.md"), filepath.Join(filepath.Dir(p), "else", "s.md")
	calls := []string{fileEvent("Write", map[string]any{"file_path": inside, "content": "x"}),
		fileEvent("Edit", map[string]any{"file_path": inside, "old_string": "a", "new_string": "b"}),
		fileEvent("MultiEdit", map[string]any{"file_path": inside, "edits": []any{}}),
		fileEvent("mcp__github__push_files", map[string]any{"owner": "o", "repo": "r", "files": []any{}}),
		fileEvent("mcp__github__create_or_update_file", map[string]any{"owner": "o", "repo": "r", "path": "s.md"})}
	for _, e := range calls { // no template claims a path: every call costs what it did
		equal(t, f.hook("PreToolUse", e), result{0, "", ""})
	}
	equal(t, len(f.runsOf("gate")), 0)
	equal(t, len(f.kerned), 5)
	line := filepath.Join(p, ".se", ".runtime", "templates-files")
	write(t, line, "claimed\nbook/*.md\n")
	for _, e := range calls {
		equal(t, f.hook("PreToolUse", e).code, 0)
	}
	equal(t, len(f.runsOf("gate")), 5)
	for _, e := range []string{fileEvent("Write", map[string]any{"file_path": outside, "content": "x"}),
		fileEvent("Read", map[string]any{"file_path": inside}), fileEvent("Write", map[string]any{"content": "x"}),
		fileEvent("mcp__github__get_file_contents", map[string]any{"owner": "o", "repo": "r", "path": "s.md"})} {
		f.hook("PreToolUse", e)
	}
	equal(t, len(f.runsOf("gate")), 5)
	write(t, line, "write\n") // the retired switch's line
	f.hook("PreToolUse", calls[0])
	equal(t, len(f.runsOf("gate")), 5)
	// The command layer has no switch and needs no trigger: the hook runs it first for every call,
	// and its refusal is the whole answer, no gate run and kern not told.
	kerned := len(f.kerned)
	writes := []string{fileEvent("Bash", map[string]any{"command": "cd /w && git push -u origin x"}),
		fileEvent("Bash", map[string]any{"command": "git commit -nm wip"}),
		fileEvent("bash", map[string]any{"command": "git merge --no-verify main"}),
		fileEvent("Bash", map[string]any{"command": "gh pr merge 5"}),
		fileEvent("mcp__github__update_pull_request_branch", map[string]any{"owner": "o", "repo": "r", "pullNumber": 5})}
	for _, e := range writes {
		if got := f.hook("PreToolUse", e, "SE_TEMPLATES_GATE=off"); !strings.Contains(got.stdout, `"permissionDecision": "deny"`) {
			t.Fatalf("%s: %#v", e, got)
		}
	}
	equal(t, len(f.runsOf("gate")), 5)
	equal(t, len(f.kerned), kerned)
	for _, e := range []string{fileEvent("Bash", map[string]any{"command": "git status"}),
		fileEvent("Bash", map[string]any{"command": "git log -3"}), fileEvent("Bash", map[string]any{"command": "echo pushed"}),
		fileEvent("Bash", map[string]any{"command": "gh pr view 5"}),
		fileEvent("mcp__github__create_pull_request", map[string]any{"owner": "o", "repo": "r", "body": "x"})} {
		f.hook("PreToolUse", e, "SE_TEMPLATES_GATE=off")
	}
	equal(t, len(f.runsOf("gate")), 5)
	equal(t, len(f.kerned), kerned+5)
}

// The doors block, each proven through the hook with the real command layer: a refused call
// answers its remedy at once, an allowed one passes on.
func TestEachDoorBlocksThroughTheHookAndLetsItsAllowedCallPass(t *testing.T) {
	f, p := newFake(t), project(t)
	install(t, p)
	f.env["CLAUDE_PROJECT_DIR"] = p
	beatDue(t, p, f.now.Add(-time.Minute)) // due, yet a refusal runs no beat
	shell := func(tool, command string) string { return fileEvent(tool, map[string]any{"command": command}) }
	cases := []struct{ door, refused, remedy, allowed string }{
		{"test", shell("Bash", "uv run pytest -q"), "work_tickets.py suite", shell("Bash", "uv run --no-project python scripts/work_tickets.py suite --worktree .")},
		{"test", shell("powershell", "cd components; go test ./hook/"), "work_tickets.py suite", shell("powershell", "cd components; go vet ./hook/")},
		{"git", shell("Bash", "git push origin HEAD"), "work_tickets.py push", shell("Bash", "git commit -m wip")},
		{"git", shell("Bash", "git stash"), "patch file", shell("Bash", "git diff > x.patch")},
		{"github", shell("Bash", "gh pr create -t x -b y"), "work_tickets.py deliver", shell("Bash", "gh pr view 5")},
		{"github", fileEvent("mcp__github__enable_pr_auto_merge", map[string]any{"pullNumber": 5}), "work_tickets.py integrate",
			fileEvent("mcp__github__pull_request_read", map[string]any{"pullNumber": 5})},
		{"shell", shell("powershell", `pwsh -NoProfile -Command "gh pr merge 5"`), "work_tickets.py integrate", shell("powershell", "pwsh -NoProfile -File build.ps1")},
		{"process", shell("Bash", `python -c "import subprocess; subprocess.run(['git', 'push'])"`), "the process door (scripts/process_door.py",
			shell("Bash", `python -c "import json; print(json.dumps(1))"`)},
	}
	for _, c := range cases {
		started := time.Now()
		got := f.hook("PreToolUse", c.refused)
		if !strings.Contains(got.stdout, `"permissionDecision": "deny"`) || !strings.Contains(got.stdout, c.remedy) || got.code != 0 {
			t.Errorf("%s door: %s: %#v", c.door, c.refused, got)
		}
		if took := time.Since(started); took > 2*time.Second {
			t.Errorf("%s door: the refusal took %s", c.door, took)
		}
		equal(t, len(f.beats)+len(f.kerned)+len(f.runsOf("gate")), 0)
	}
	f.answer = `{"kern": "answer"}` + "\n"
	for _, c := range cases {
		if got := f.hook("PreToolUse", c.allowed); got.stdout != `{"kern": "answer"}`+"\n" {
			t.Errorf("%s door: %s: %#v", c.door, c.allowed, got)
		}
	}
}

// The agent host batches a turn's calls in one payload, `toolCalls` of `{id, name, args}`: each
// call meets the doors as a single call does, and a refused call refuses the batch, wherever it
// stands in it. Read as one call the batch named no tool, and every refused command ran.
func TestTheDoorsJudgeEachCallOfTheAgentHostsBatch(t *testing.T) {
	f, p := newFake(t), project(t)
	install(t, p)
	f.env["CLAUDE_PROJECT_DIR"] = p
	batch := func(commands ...string) string {
		calls := []map[string]any{}
		for i, command := range commands {
			calls = append(calls, map[string]any{"id": fmt.Sprintf("call_%d", i), "name": "powershell",
				"args": map[string]any{"command": command, "description": "x", "initial_wait": 120}})
		}
		text, _ := json.Marshal(map[string]any{"sessionId": "s1", "cwd": p, "toolCalls": calls})
		return string(text)
	}
	for _, refused := range []string{
		batch(`uv run pytest -q -n 0 tests\test_go_door.py`),
		batch("git status", "cd components; go test ./delivery"),
	} {
		got := f.hook("PreToolUse", refused)
		if !strings.Contains(got.stdout, `"permissionDecision": "deny"`) || !strings.Contains(got.stdout, "work_tickets.py suite") || got.code != 0 {
			t.Errorf("%s: %#v", refused, got)
		}
	}
	f.answer = `{"kern": "answer"}` + "\n"
	if got := f.hook("PreToolUse", batch("git status", "go test ./delivery")); !strings.Contains(got.stdout, `"permissionDecision": "deny"`) || got.code != 0 {
		t.Errorf("a previous kern answer must not hide the refusal: %#v", got)
	}
	if got := f.hook("PreToolUse", batch("git status", "go vet ./hook/")); got.stdout != `{"kern": "answer"}`+"\n" {
		t.Errorf("allowed batch: %#v", got)
	}
	deny := `{"hookSpecificOutput": {"permissionDecision": "deny"}}` + "\n"
	f.answers["gate"] = deny
	if got := f.hook("PreToolUse", batch("git status", "gh pr view 5")); got.stdout != deny || len(f.runsOf("gate")) != 1 {
		t.Errorf("the template gate must judge the later split call: %#v", got)
	}

}

func TestMalformedAgentHostCallsAreRefused(t *testing.T) {
	f := newFake(t)
	for _, payload := range []string{
		`{"toolCalls":null}`, `{"toolCalls":[null]}`,
		`{"toolCalls":[{"name":"powershell","args":null}]}`,
		`{"toolCalls":[{"name":"powershell","args":"not json"}]}`,
	} {
		if got := f.hook("PreToolUse", payload); !strings.Contains(got.stdout, `"permissionDecision":"deny"`) {
			t.Errorf("%s: %#v", payload, got)
		}
	}
}

// The hook answers within its bound, whatever it waits on: an event not decided in time is
// answered with nothing, exit code 0, and a line on stderr.
func TestTheHookAnswersWithinItsBound(t *testing.T) {
	f, p := newFake(t), project(t)
	install(t, p)
	f.env["CLAUDE_PROJECT_DIR"] = p
	hung := make(chan struct{})
	defer close(hung)
	world := f.world()
	world.Kern = func(string, string, []byte, bool) (string, int) { <-hung; return "late", 2 }
	fired := make(chan time.Time, 1)
	var bounds []time.Duration
	world.After = func(d time.Duration) <-chan time.Time { bounds = append(bounds, d); fired <- time.Now(); return fired }
	for _, name := range []string{"PreToolUse", "PostToolUse"} {
		var out, errs bytes.Buffer
		code := hook.Serve(world, hook.Request{Event: name, Scripts: scripts, Payload: []byte(event)}, &out, &errs)
		equal(t, result{code, out.String(), errs.String()}, result{0, "", "se session-hook: " + name + " not decided within " + hook.Bound(name).String() + "; answered with nothing\n"})
	}
	equal(t, bounds, []time.Duration{hook.PreToolUseBound, hook.EventBound})
	// a refusal is decided before the bound is set
	refused := fileEvent("Bash", map[string]any{"command": "git push"})
	var out bytes.Buffer
	hook.Serve(world, hook.Request{Event: "PreToolUse", Scripts: scripts, Payload: []byte(refused)}, &out, io.Discard)
	if !strings.Contains(out.String(), `"deny"`) || len(bounds) != 2 {
		t.Fatalf("%q %v", out.String(), bounds)
	}
}

func TestAFileToolReachesTheGateOnlyForAPathAnOwnedGlobMatches(t *testing.T) {
	// SE's own glob, `.se/issues/*.md`, the work issue body file's; a project file no glob matches
	// costs what it did, and a path the gate must resolve first reaches it.
	f, p := newFake(t), project(t)
	install(t, p)
	f.env["CLAUDE_PROJECT_DIR"] = p
	line := filepath.Join(p, ".se", ".runtime", "templates-files")
	write(t, line, "claimed\r\n.se/issues/*.md\r\nbook/**/steps/*.md")
	owned := []string{fileEvent("Write", map[string]any{"file_path": filepath.Join(p, ".se", "issues", "plain-titles.md")}),
		fileEvent("Edit", map[string]any{"file_path": filepath.Join(p, ".se", "issues", "new.md")}),
		fileEvent("MultiEdit", map[string]any{"file_path": filepath.Join(p, "book", "m1", "steps", "s.md")}),
		fileEvent("Write", map[string]any{"file_path": filepath.Join(p, "src") + "/../.se/issues/x.md"}),
		fileEvent("Write", map[string]any{"file_path": p + `\.se\issues\win.md`})}
	for _, e := range owned {
		f.hook("PreToolUse", e)
	}
	equal(t, len(f.runsOf("gate")), 5)
	for _, e := range []string{fileEvent("Write", map[string]any{"file_path": filepath.Join(p, "notes.md")}),
		fileEvent("Edit", map[string]any{"file_path": filepath.Join(p, ".se", "work", "field-report.md")}),
		fileEvent("Write", map[string]any{"file_path": filepath.Join(p, ".se", "issues.md")})} {
		equal(t, f.hook("PreToolUse", e), result{0, "", ""})
	}
	equal(t, len(f.runsOf("gate")), 5)
	write(t, line, "claimed\n") // no glob: no file tool is judged
	f.hook("PreToolUse", owned[0])
	equal(t, len(f.runsOf("gate")), 5)
}

// The gate's answer is the hook's whole stdout; where it answers nothing, kern's answer to the
// same call stands; kern is told either way.
func TestTheGatesDenyIsTheWholeOutputAndKernStillGetsThePayload(t *testing.T) {
	f, p := newFake(t), project(t)
	install(t, p)
	f.env["CLAUDE_PROJECT_DIR"] = p
	f.answer = `{"kern": "answer"}` + "\n"
	deny := `{"hookSpecificOutput": {"permissionDecision": "deny"}}`
	f.answers["gate"] = deny + "\n"
	write := fileEvent("mcp__github__issue_write", map[string]any{"method": "create", "body": "thin"})
	equal(t, f.hook("PreToolUse", write), result{0, deny + "\n", ""})
	equal(t, f.kerned[0].payload, write)
	gate := f.runsOf("gate")[0] // in this process, by the templates of the launcher's SE
	equal(t, gate.Argv, []string{filepath.Dir(scripts), "gate"})
	equal(t, string(gate.Stdin), write)
	// the host's create_session goes to the session gate as well, whatever its server
	spawned := fileEvent("mcp__claude-code-remote__create_session", map[string]any{"prompt": "Work on the issue."})
	equal(t, f.hook("PreToolUse", spawned).stdout, deny+"\n")
	equal(t, f.hook("PreToolUse", spawned, "SE_TEMPLATES_GATE=off").stdout, `{"kern": "answer"}`+"\n")
	equal(t, len(f.runsOf("gate")), 2)
	f.answers["gate"] = "" // the gate passed: kern's answer stands, a guard's deny among them
	equal(t, f.hook("PreToolUse", write), result{0, `{"kern": "answer"}` + "\n", ""})
}

func TestTheHookRunsNoGateForAnotherCallNorWithTheSwitchOff(t *testing.T) {
	f, p := newFake(t), project(t)
	install(t, p)
	f.env["CLAUDE_PROJECT_DIR"] = p
	f.answer = `{"kern": "answer"}` + "\n"
	thin := fileEvent("mcp__github__issue_write", map[string]any{"method": "create", "body": "thin"})
	f.hook("PreToolUse", thin)
	equal(t, len(f.runsOf("gate")), 1)
	for _, c := range []struct {
		payload string
		env     []string
	}{{fileEvent("mcp__github__get_me", nil), nil}, {fileEvent("mcp__files__issue_write", nil), nil},
		{thin, []string{"SE_TEMPLATES_GATE=off"}}} {
		equal(t, f.hook("PreToolUse", c.payload, c.env...), result{0, `{"kern": "answer"}` + "\n", ""})
	}
	equal(t, len(f.runsOf("gate")), 1)
}

func TestTheHookGatesAGhShellCallAndNoOther(t *testing.T) {
	f, p := newFake(t), project(t)
	install(t, p)
	f.env["CLAUDE_PROJECT_DIR"] = p
	shell := func(command, tool, key string) string { return fileEvent(tool, map[string]any{key: command}) }
	for _, gh := range []string{shell("gh issue edit 7 --body-file m.md", "Bash", "command"), shell("gh pr view 5", "Bash", "command"),
		shell("cd x\ngh pr view 5", "powershell", "command"), shell("(gh api x)", "execute", "script")} {
		f.hook("PreToolUse", gh)
	}
	equal(t, len(f.runsOf("gate")), 4)
	for _, other := range []string{shell("echo through high enough ", "Bash", "command"), shell("ls -la", "Bash", "command"),
		shell("git status", "bash", "command"), shell("cat ./thigh", "Bash", "script"), shell("gh", "Bash", "input")} {
		f.hook("PreToolUse", other)
	}
	equal(t, len(f.runsOf("gate")), 4)
	// Copilot's toolArgs holds the input as a JSON string.
	f.hook("PreToolUse", `{"sessionId":"s1","toolName":"bash","toolArgs":"{\"command\":\"gh pr comment 5 -b x\"}"}`)
	equal(t, len(f.runsOf("gate")), 5)
}

func TestGuardedReadsEveryShapeOfAToolsName(t *testing.T) {
	l := hook.Lists
	for name, want := range map[string]bool{
		"mcp__github__issue_write": true, "mcp__plugin_x_github__issue_write": true, "github/issue_write": true,
		"github-mcp-server-issue_write": true, "mcp__GitHub__merge_pull_request": true, "mcp__files__issue_write": false,
		"issue_write": false, "mcp__github__get_me": false,
	} {
		equal(t, l.Guarded(hook.Call{Tool: name}, l.GateTools), want)
	}
	equal(t, l.Guarded(hook.Call{Tool: "mcp__srv__issue_write", Server: "github"}, l.GateTools), true)
	equal(t, l.Guarded(hook.Call{Tool: "mcp__github__issue_write", Server: "files"}, l.GateTools), false)
}

func TestABashPatternMatchesAsBashDoes(t *testing.T) {
	for _, c := range []struct {
		pattern, s string
		want       bool
	}{{"book/*.md", "book/a/b.md", true}, {"a?.md", "ab.md", true}, {"a?.md", "a.md", false},
		{"[ab].md", "b.md", true}, {"[!ab].md", "b.md", false}, {`\*.md`, "*.md", true}, {`\*.md`, "x.md", false},
		{"x.md", "x.mdx", false}, {"[a", "[a", true}} {
		equal(t, hook.BashMatch(c.pattern, c.s), c.want)
	}
}

func TestTheGateNeedsNoPython(t *testing.T) {
	f, p := newFake(t), project(t)
	f.env["CLAUDE_PROJECT_DIR"] = p
	f.tools = map[string]bool{}
	shell := fileEvent("Bash", map[string]any{"command": "gh issue edit 7 --body-file m.md"})
	f.answers["gate"] = `{"deny": 1}` + "\n"
	equal(t, f.hook("PreToolUse", shell), result{0, `{"deny": 1}` + "\n", ""})
	equal(t, len(f.ran), 1)
}

// The claim's heartbeat (docs/settings.md "Workers")

func beatDue(t *testing.T, root string, due time.Time) {
	write(t, filepath.Join(root, ".se", "work", "beat.yaml"), "# The claim's heartbeat\nissue: 5\n"+
		"repo: \"git.example/owner/repo\"\nbeat: 2026-11-23T08:30Z\ndue: "+itoa(due.Unix())+"\n")
}

func itoa(n int64) string { b, _ := json.Marshal(n); return string(b) }

func TestAToolCallRunsTheClaimsBeatOnceItIsDueAndBeforeReadsTheRecordAlone(t *testing.T) {
	f, p := newFake(t), project(t)
	install(t, p)
	f.env["CLAUDE_PROJECT_DIR"] = p
	f.tools = map[string]bool{} // the beat runs in this process: no uv, no Python
	claim := filepath.Join(p, ".se", "work", "beat.claim")
	beatDue(t, p, f.now.Add(3*time.Hour)) // younger than half the timeout: nothing run
	for _, name := range []string{"PreToolUse", "PostToolUse"} {
		equal(t, f.hook(name, event), result{0, "", ""})
	}
	equal(t, len(f.beats), 0)
	equal(t, len(f.kerned), 2)             // kern still told
	beatDue(t, p, f.now.Add(-time.Minute)) // due: one beat in this process, its line in beat.log
	f.hook("PreToolUse", event)
	equal(t, f.beats, []string{p})
	equal(t, len(f.started), 0)
	logged, err := os.ReadFile(filepath.Join(p, ".se", "work", "beat.log"))
	if err != nil {
		t.Fatal(err)
	}
	equal(t, string(logged), "Beat #5: <!-- se:beat 2026-11-23T08:30Z -->\n")
	if _, err := os.Stat(claim); err != nil {
		t.Fatal(err)
	}
	// While its claim stands, the next tool calls run no second beat; the beat removes the claim.
	f.hook("PreToolUse", event)
	equal(t, len(f.beats), 1)
	os.Remove(claim)
	f.hook("PreToolUse", event)
	equal(t, len(f.beats), 2)
	due, ok := hook.Due("due: 5\nbeat: x\ndue: 7\n")
	equal(t, []any{due, ok}, []any{int64(7), true})
}

// Every event but a Stop and a SubagentStop goes to the session's own end in-process
// (components/wrapup): a PostToolUse into its record, a SessionEnd to its cleanup, with the
// project and SE's checkout, the scripts folder's parent; with the core off too, as it posts to
// no core.
func TestEveryEventButAStopGoesToTheSessionsOwnEnd(t *testing.T) {
	f := newFake(t)
	project := t.TempDir()
	f.env["CLAUDE_PROJECT_DIR"] = project
	closed := `{"session_id":"s1","hook_event_name":"PostToolUse","tool_name":"mcp__github__issue_write","tool_input":{"method":"update","state":"closed","issue_number":12}}`
	ended := `{"session_id":"s1","hook_event_name":"SessionEnd"}`
	for _, e := range []struct{ name, payload string }{{"PostToolUse", closed}, {"Stop", stop}, {"SessionEnd", ended}} {
		if r := f.hook(e.name, e.payload); e.name != "Stop" && (r.code != 0 || r.stdout != "" || r.stderr != "") {
			t.Fatalf("%s: %+v", e.name, r)
		}
	}
	f.hook("SessionEnd", ended, "SE_HOOK_CORE=off")
	se := filepath.Dir(scripts)
	want := []string{"PostToolUse | " + project + " | " + se + " | " + closed,
		"SessionEnd | " + project + " | " + se + " | " + ended, "SessionEnd | " + project + " | " + se + " | " + ended}
	if !reflect.DeepEqual(f.wrapped, want) {
		t.Fatalf("handed %q, want %q", f.wrapped, want)
	}
}
