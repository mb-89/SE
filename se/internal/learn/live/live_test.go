package live

import (
	"embed"
	"strings"
	"testing"
	"time"
)

// The streams come from real headless runs of Claude Code with SE's plugin, cut to what the judges read. In place of the model
// a stand-in on the machine answered, so no run cost anything.
//
//go:embed testdata
var recorded embed.FS

func stream(t *testing.T, name string) string {
	t.Helper()
	b, err := recorded.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

var want = Wanted{Version: "9.8.7", Never: []string{"SE does not answer yet", "retro due"}, Server: "plugin:se:se", HelpTool: "se_help"}

func without(s, part string) string {
	var out []string
	for l := range strings.Lines(s) {
		if !strings.Contains(l, part) {
			out = append(out, l)
		}
	}
	return strings.Join(out, "")
}

// A clean start: the server is there, its tool answers, each hook answers within a second, and the start names SE of now.
// serves: IF1.a, IF1.b
func TestStartPasses(t *testing.T) {
	got := Start(stream(t, "start.jsonl"), want)
	if got.Result != Pass || got.Cause != "" || !strings.HasPrefix(got.Measured, "slowest hook 0.") || got.Limit != "each hook answers within 1 s" {
		t.Errorf("%+v", got)
	}
	// The server may still be starting: the answer of its tool is the proof.
	if got := Start(strings.Replace(stream(t, "start.jsonl"), `"status": "connected"`, `"status": "pending"`, 1), want); got.Result != Pass {
		t.Errorf("pending: %+v", got)
	}
}

// serves: IF1.a, IF1.b
func TestStartFails(t *testing.T) {
	good := stream(t, "start.jsonl")
	change := func(from, to string) string {
		if !strings.Contains(good, from) {
			t.Fatalf("the stream has no %q", from)
		}
		return strings.Replace(good, from, to, 1)
	}
	for name, c := range map[string]struct{ stream, cause string }{
		"the server does not start":  {change(`"status": "connected"`, `"status": "failed"`), "the server plugin:se:se is failed"},
		"no server":                  {change("plugin:se:se", "plugin:other:x"), "the server plugin:se:se is missing"},
		"no answer of the tool":      {without(good, `"tool_use_id": "toolu_02"`), "the tool se_help gave no answer"},
		"an error of the tool":       {change(`"tool_use_id": "toolu_02"`, `"is_error": true, "tool_use_id": "toolu_02"`), "the tool se_help gave no answer"},
		"a hook with no answer":      {without(good, `"output": "{}"`), "the hook UserPromptSubmit gave no answer"},
		"a hook that failed":         {change(`"outcome": "success"`, `"outcome": "error"`), "the hook SessionStart:startup failed: "},
		"no hook":                    {without(good, `"hook_id"`), "no hook ran"},
		"another version":            {strings.ReplaceAll(good, "SE 9.8.7,", "SE 7.3.0,"), "the start does not name SE 9.8.7"},
		"an old retro":               {change("SE step context: step need", "Retro due: run se retro"), `the start says "retro due"`},
		"SE's hub was not up (real)": {stream(t, "start-no-answer.jsonl"), `the start says "SE does not answer yet"`},
		"and its hook waited (real)": {stream(t, "start-no-answer.jsonl"), "the hook SessionStart:startup took 4.08 s"},
	} {
		if got := Start(c.stream, want); got.Result != Fail || !strings.Contains(got.Cause, c.cause) {
			t.Errorf("%s: %+v; want %s", name, got, c.cause)
		}
	}
}

// A hook that takes 1.2 s fails, and the line names it.
// serves: IF1.b
func TestASlowHookFails(t *testing.T) {
	const s = `{"type":"system","subtype":"hook_started","hook_id":"x","hook_name":"PreToolUse:Bash","hook_event":"PreToolUse","written_at":"2026-01-01T00:00:00.000Z"}
{"type":"system","subtype":"hook_response","hook_id":"x","hook_name":"PreToolUse:Bash","hook_event":"PreToolUse","outcome":"success","written_at":"2026-01-01T00:00:01.200Z"}
`
	if got := Start(s+stream(t, "start.jsonl"), want); got.Result != Fail || got.Cause != "the hook PreToolUse:Bash took 1.20 s" || got.Measured != "slowest hook 1.20 s (PreToolUse:Bash)" {
		t.Errorf("%+v", got)
	}
}

// What stops a test from running is never a pass, and no failure of SE.
func TestWhatDidNotRun(t *testing.T) {
	const noLogin = `{"type":"result","subtype":"success","is_error":true,"result":"Not logged in\n Please run /login","duration_api_ms":0}` + "\n"
	for cause, got := range map[string]Test{
		"the harness wrote no event":                                Start("error: unknown option --include-hook-events\n", want),
		"the model did not answer: Not logged in Please run /login": Start(noLogin, want),
		"the run did not come to its end":                           Landing(`{"type":"system","subtype":"init"}`, time.Minute, Landed{}),
		"the harness names no times of its hooks":                   Start(strings.ReplaceAll(stream(t, "start.jsonl"), "written_at", "at"), want),
		"the harness names no time of the model":                    Landing(strings.ReplaceAll(stream(t, "start.jsonl"), "duration_api_ms", "x"), time.Minute, Landed{}),
		"claude is not here":                                        Skipped(StartName, "claude is not here"),
	} {
		if got.Result != NotRun || got.Cause != cause {
			t.Errorf("%+v; want not run: %s", got, cause)
		}
	}
}

// ran is the stream of a run whose model took so many seconds.
func ran(seconds string) string {
	return `{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t","name":"Edit"}]}}
{"type":"result","subtype":"success","is_error":false,"result":"Pushed.","duration_api_ms":` + seconds + "000}\n"
}

// serves: Q2
func TestLandingPasses(t *testing.T) {
	got := Landing(ran("60"), 5*time.Minute+30*time.Second, Landed{Pushed: true, Value: true})
	if got.Result != Pass || got.Measured != "4 min 30 s counted (5 min 30 s in all, 1 min 0 s of it the model)" {
		t.Errorf("%+v", got)
	}
}

// serves: Q2
func TestLandingOverTheLimitFails(t *testing.T) {
	if got := Landing(ran("10"), 5*time.Minute+11*time.Second, Landed{Pushed: true, Value: true}); got.Result != Fail || got.Cause != "it took longer than 5 min without the time of the model" {
		t.Errorf("%+v", got)
	}
}

// serves: Q2
func TestLandingNotOnMainFails(t *testing.T) {
	for cause, l := range map[string]Landed{"the change is not on the default branch: Pushed.": {}, "the default branch does not have the new value": {Pushed: true}} {
		if got := Landing(ran("10"), time.Minute, l); got.Result != Fail || got.Cause != cause {
			t.Errorf("%+v; want %s", got, cause)
		}
	}
}
