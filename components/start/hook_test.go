package start_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"se/components/start"
)

// The greeting's hand-over to the session: the hook's JSON, the default agent, SE's root and kern's line (status_test.go holds the fixture).

func TestTheHookShowsThePersonTheReportAStopAboveItAndHandsTheRestToTheSession(t *testing.T) {
	var data map[string]any
	json.Unmarshal([]byte(start.HookOutput([]string{"SE 1.2.0 started", "Everything is current."},
		[]string{"se bootstrap: installing uv", "SE cannot start: no lib"}, "/bin/se", "/opt/se", "claude",
		func(string) string { return "" }, []string{"Retro due: 9 issues"})), &data)
	equal(t, data["systemMessage"], "SE cannot start: no lib\nSE 1.2.0 started\nEverything is current.")
	hook := data["hookSpecificOutput"].(map[string]any)
	equal(t, hook["hookEventName"], "SessionStart")
	if !strings.HasPrefix(hook["additionalContext"].(string), data["systemMessage"].(string)+"\n\nFor the session, not part of the report:\nse bootstrap: installing uv\nRetro due: 9 issues\n\n") {
		t.Fatal(hook["additionalContext"])
	}
}

func TestCopilotsHookOutputHandsTheSameGreetingAsItsOneField(t *testing.T) {
	// Copilot's sessionStart reads only additionalContext (scripts/hosts.sh).
	none := func(string) string { return "" }
	var claude, copilot map[string]any
	json.Unmarshal([]byte(start.HookOutput([]string{"SE 1.2.0 started: ..."}, nil, "/bin/se", "/opt/se", "claude", none, nil)), &claude)
	json.Unmarshal([]byte(start.HookOutput([]string{"SE 1.2.0 started: ..."}, nil, "/bin/se", "/opt/se", "copilot", none, nil)), &copilot)
	equal(t, copilot, map[string]any{"additionalContext": context_(claude)})
}

func TestTheHookOutputIsJSONAsPythonWritesIt(t *testing.T) {
	// ASCII only, Python's separators: the hook's JSON reads the same as before the port.
	out := start.HookOutput([]string{"SE 1.2.0 started — ü 🙂 \"q\" <&>"}, nil, "/bin/se", "/opt/se", "copilot", func(string) string { return "" }, nil)
	if !strings.HasPrefix(out, `{"additionalContext": "SE 1.2.0 started \u2014 \u00fc \ud83d\ude42 \"q\" <&>\n\n`) {
		t.Fatal(out)
	}
}

func TestTheHandOverAsksTheFirstMessageToOpenWithTheLiveReportAndNeverSaysItWasShown(t *testing.T) {
	// In a Claude Code cloud session hook output reaches only the model: the hand-over never claims
	// the person saw the report, and asks for it live after every start, restart and compaction.
	for _, host := range []string{"claude", "copilot"} {
		var data map[string]any
		json.Unmarshal([]byte(start.HookOutput([]string{"SE 1.2.0 started"}, nil, "/opt/bin/se-2.0.0", "/opt/se", host, func(string) string { return "" }, nil)), &data)
		text := context_(data)
		if strings.Contains(text, "already shown") || strings.Contains(text, "shown to the person") {
			t.Fatal(text)
		}
		if !strings.Contains(text, "open your first message after every start, restart and compaction with the live report: run `/opt/bin/se-2.0.0 start-status --se /opt/se --greeting`") ||
			!strings.Contains(text, "never this copy or a report of an earlier start") {
			t.Fatal(text)
		}
	}
}

func agentRoot(t *testing.T) string {
	root := filepath.Join(t.TempDir(), "se")
	write(t, filepath.Join(root, "agents", "se.md"), "# se\n")
	return root
}

func contexts(root string, env map[string]string) map[string]map[string]any {
	found := map[string]map[string]any{}
	for _, host := range []string{"claude", "copilot"} {
		var data map[string]any
		json.Unmarshal([]byte(start.HookOutput([]string{"SE 1.2.0 started: ..."}, []string{"n"}, "/bin/se", root, host, func(n string) string { return env[n] }, nil)), &data)
		found[host] = data
	}
	return found
}

func TestDefaultAgentSEEndsTheHandOverWithTheSentenceForBothHosts(t *testing.T) {
	root := agentRoot(t)
	// windows-parity: the sentence names the agent file with a slash, as the hand-over writes it
	sentence := "This session acts as the se agent unless it was started as another agent (--agent, an agent picker) or its first message names another agent file, also where a compaction summarized that message: read " + root + "/agents/se.md first and act as it defines."
	found := contexts(root, map[string]string{"SE_DEFAULT_AGENT": "se"})
	for host, data := range found {
		if text := context_(data); !strings.HasSuffix(text, "\n\n"+sentence) || strings.Count(text, sentence) != 1 {
			t.Fatal(host, text)
		}
	}
	if strings.Contains(found["claude"]["systemMessage"].(string), "acts as the se agent") {
		t.Fatal(found["claude"])
	}
}

func TestDefaultAgentThatNamesNoAgentGivesTheNoteAndNoSentence(t *testing.T) {
	// `worker` is no agent a session starts as; `se` without its agent file names none either.
	for _, value := range []string{"worker", "se"} {
		root := agentRoot(t)
		if value == "se" {
			root = filepath.Join(t.TempDir(), "se")
		}
		note := "SE: SE_DEFAULT_AGENT names no agent a session starts as: " + value
		found := contexts(root, map[string]string{"SE_DEFAULT_AGENT": value})
		for host, data := range found {
			text := context_(data)
			if !strings.HasPrefix(text, "SE 1.2.0 started: ...\n\nFor the session, not part of the report:\n"+note+"\nn\n") || strings.Contains(text, "acts as the se agent") {
				t.Fatal(value, host, text)
			}
		}
		equal(t, found["claude"]["systemMessage"], "SE 1.2.0 started: ...")
	}
}

func TestDefaultAgentUnsetOrEmptyLeavesTheOutputByteIdentical(t *testing.T) {
	root := agentRoot(t)
	for _, host := range []string{"claude", "copilot"} {
		unset := start.HookOutput([]string{"SE 1.2.0 started: ..."}, []string{"n"}, "/bin/se", root, host, func(string) string { return "" }, nil)
		empty := start.HookOutput([]string{"SE 1.2.0 started: ..."}, []string{"n"}, "/bin/se", root, host, func(string) string { return "" }, nil)
		if unset != empty || strings.Contains(unset, "acts as the se agent") || strings.Contains(unset, "SE_DEFAULT_AGENT") {
			t.Fatal(host, unset)
		}
	}
}

func TestTheHookContextNamesSEsRootForTheSessionOnly(t *testing.T) {
	// The session finds SE's scripts at the root the hook names, not by searching for the plugin.
	f := setup(t)
	data := f.hook()
	text := context_(data)
	if !strings.Contains(text, "\nSE root: "+f.se+"\n") || !strings.Contains(text, "`uv run --no-project python <se>/scripts/<name>.py`") ||
		strings.Contains(data["systemMessage"].(string), "SE root") {
		t.Fatal(text)
	}
}

// kern's state, as bootstrap.sh hands it over (docs/start.md "Kern").

// bareKern: the installed SE pins kern 0.2.0 by its go.mod (se.toml [components.kern]), its clone placed.
func bareKern(t *testing.T, se string) {
	data, _ := os.ReadFile(filepath.Join(se, "se.toml"))
	write(t, filepath.Join(se, "se.toml"), string(data)+"\n[components.kern]\ngo = true\n")
	write(t, filepath.Join(se, "go.mod"), "module se\n\nrequire kern v0.2.0\n")
	write(t, filepath.Join(se, ".se", "modules", "kern", "release.toml"), "version = \"0.2.0\"\ndownload = \"https://example.com/alice/kern/releases/download/v{version}\"\n")
}

// kernGreeting is the hook's lines for the session with bootstrap.sh's kern arguments, kern's
// status answering answer, the project inside a git checkout, so the core runs for it. kern is
// SE's one required component here: the report shows its row and, where it did not load, the stop.
func (f *fixture) kernGreeting(answer any, stops string, args ...string) []string {
	t := f.t
	t.Helper()
	bareKern(t, f.se)
	write(t, filepath.Join(f.project, ".git", "HEAD"), "")
	f.loaders.answer = func(string) any { return answer }
	data := f.hook(args...)
	shown := strings.Split(data["systemMessage"].(string), "\n")
	if len(filtered(shown, "kern 0.2.0:")) > 0 {
		t.Fatal("no daemon line in the report", shown)
	}
	stop := filtered(shown, start.Stop)
	if stops != "-" {
		if stops == "" && len(stop) != 0 || stops != "" && (len(stop) != 1 || !strings.HasPrefix(stop[0], start.Stop+": the required component kern did not load: "+stops)) {
			t.Fatalf("stops %q", stop)
		}
	}
	lines := strings.Split(context_(data), "\n")
	for i, line := range lines {
		if line == "For the session, not part of the report:" {
			return lines[i:]
		}
	}
	t.Fatal(lines)
	return nil
}

func TestTheGreetingNamesARunningKernUnderItsFirstLine(t *testing.T) {
	f := setup(t)
	lines := f.kernGreeting(map[string]any{"state": "running", "health": map[string]any{"pid": 42}}, "", "--kern-bin", "/k/kern-0.2.0")
	equal(t, lines[1], "kern 0.2.0: running")                            // no pid
	equal(t, f.loaders.asked, [][2]string{{"/k/kern-0.2.0", f.project}}) // asked once, for its line and its row
}

func TestTheGreetingNamesKernStartingOrFailedWithTheCause(t *testing.T) {
	// A kern that does not answer running stops the start, naming it and the cause (docs/boot.md
	// "Required components"); the session's line says the same as before.
	for _, c := range []struct {
		args       []string
		answer     any
		line, stop string
	}{
		{[]string{"--kern-bin", "/k"}, map[string]any{"state": "starting"}, "kern 0.2.0: starting", "/k the core is starting; see "},
		{[]string{"--kern-failed", "kern start: boom", "--kern-bin", "/k"}, map[string]any{"state": "running"}, "kern 0.2.0: failed: kern start: boom", "kern start: boom"},
		{[]string{"--kern-bin", "/k"}, map[string]any{"state": "not running"}, "kern 0.2.0: failed: not running after its start; see ", "/k the core is not running; see "},
		{[]string{"--kern-bin", "/k"}, nil, "kern 0.2.0: failed: its status does not answer; see ", "/k its status does not answer; see "},
	} {
		f := setup(t)
		lines := f.kernGreeting(c.answer, c.stop, c.args...)
		if !strings.HasPrefix(lines[1], c.line) {
			t.Fatal(c.line, lines)
		}
		if strings.Contains(c.line, "see ") && !strings.HasSuffix(lines[1], filepath.Join(f.project, ".se", ".runtime", "core.log")) {
			t.Fatal(lines[1])
		}
	}
}

func TestTheGreetingNamesACoreThatEndedAtItsStartWithTheFirstLinesItSaid(t *testing.T) {
	// kern's status names what a core that ended at its start said (its died file); the greeting
	// says failed with it, not starting: the core se-v0.1.0 shipped refused main's wiring so.
	f := setup(t)
	said := "kern serve: index: the catalog is broken:\n  wiring line 58: instance retro-due: no component retro-due is registered"
	lines := f.kernGreeting(map[string]any{"state": "not running", "health": map[string]any{}, "died": said}, "-", "--kern-bin", "/k")
	equal(t, lines[1:5], []string{"kern 0.2.0: failed: the core ended at its start; it said:",
		"  kern serve: index: the catalog is broken:",
		"    wiring line 58: instance retro-due: no component retro-due is registered",
		"  (all of it in " + filepath.Join(f.project, ".se", ".runtime", "core.log") + ")"})
}

func TestUnderCopilotAFailedKernSaysSERunsWithoutIt(t *testing.T) {
	// Copilot's sessions work with no core, through SE's scripts and gh, and the greeting says so;
	// Claude Code's greeting stays as it is.
	for _, host := range []string{"copilot", "claude"} {
		f := setup(t)
		bareKern(t, f.se)
		lines := strings.Split(context_(f.hook("--host", host, "--kern-failed", "no se 0.3.0 release, and no go to build it")), "\n")
		at := -1
		for i, line := range lines {
			if line == "SE runs without kern: every step goes through SE's scripts and gh." {
				at = i
			}
		}
		if (at >= 0) != (host == "copilot") || at >= 0 && !strings.HasPrefix(lines[at-1], "kern 0.2.0: failed: ") {
			t.Fatal(host, lines)
		}
	}
}

func TestWithoutWordOfKernTheGreetingNamesNone(t *testing.T) {
	f := setup(t)
	lines := f.kernGreeting(nil, "-")
	if len(filtered(lines, "kern")) > 0 || len(f.loaders.asked) > 0 {
		t.Fatal(lines, f.loaders.asked)
	}
}

func TestTheGreetingNamesTheApplicationsOwnBinaryWhereItBuildsOne(t *testing.T) {
	// Where se.toml names a [binary] release, the line is the application's own binary, not the
	// bare kern: SE's is se (components/release.toml), kern's core plus SE's Go components.
	f := setup(t)
	write(t, filepath.Join(f.se, "se.toml"), "[project]\nversion = \"5.0.0\"\n[binary]\nrelease = \"components/release.toml\"\n")
	write(t, filepath.Join(f.se, "components", "release.toml"), "version = \"0.1.0\"\ndownload = \"https://example.com/alice/SE/releases/download/se-v{version}\"\nbinary = \"se\"\npackage = \"./cmd/se\"\n")
	lines := f.kernGreeting(map[string]any{"state": "running", "health": map[string]any{"pid": 7}}, "-", "--kern-bin", "/k/se-0.1.0")
	equal(t, lines[1], "se 0.1.0: running")
}

// SE's required components (docs/boot.md "Required components"): kern, obs and obs-html, loaded
// from SE's root wherever the session starts, each row the version that answered.
