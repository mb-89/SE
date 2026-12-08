package app

import (
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/git"
	"se/internal/io/harness"
)

// world is a repository in memory; with se it is an SE project.
func world(t *testing.T, se bool) (sio.IO, *files.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Default})
	if se {
		if err := tree.Seed("se.toml", []byte("format = \"settings/1\"\n")); err != nil {
			t.Fatal(err)
		}
	}
	g := git.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("start", true); err != nil {
		t.Fatal(err)
	}
	return sio.IO{Files: tree, Git: g, Harness: harness.NewFake(nil),
		Clock: clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)), Env: map[string]string{}}, tree
}

func run(x sio.IO, stdin string, args ...string) (int, string, string) {
	var out, errs strings.Builder
	code := Run(args, strings.NewReader(stdin), &out, &errs, x)
	return code, out.String(), errs.String()
}

// Finding 8 of the wave 1 review (C29 error 1, C39 error 1): an unknown hook payload is allowed and logged in an
// SE project; in a foreign project nothing is written (C13).
func TestUnknownHookPayload(t *testing.T) {
	for _, se := range []bool{true, false} {
		x, tree := world(t, se)
		code, out, errs := run(x, `{"dialect": "unknown", "payload": {"x": 1}}`, "hook", "PreToolUse")
		log, err := tree.Read(".se/op.log")
		if code != 0 || out != "" || errs != "" || se && !strings.Contains(string(log), "unknown hook payload") ||
			!se && err == nil {
			t.Errorf("SE project %v: %d %q %q; op log %q", se, code, out, errs, log)
		}
	}
}

// Finding 9 of the wave 1 review (C29 use 6, C43 use 5): the findings after a tool call reach the agent as
// additional context.
func TestFindingsToTheAgent(t *testing.T) {
	x, tree := world(t, true)
	contracts := `{"contracts": {"C12": {"users": []}}}`
	_ = tree.Seed("ch6/contracts.json", []byte(contracts))
	ev := `{"session_id": "c1", "hook_event_name": "PostToolUse", "tool_name": "Write", ` +
		`"tool_input": {"file_path": "ch6/contracts.json", "content": "x"}}`
	code, out, _ := run(x, ev, "hook", "PostToolUse")
	if code != 0 || !strings.HasPrefix(out, `{"hookSpecificOutput":`) || !strings.Contains(out, `"additionalContext":"1 finding\n`) ||
		!strings.Contains(out, "des-004") {
		t.Fatalf("%d %q", code, out)
	}
}

// Finding 4 of the wave 2 review (C13, C39 use 7): a hook event works on the repository of the event's working
// folder, which may be a subfolder.
func TestHookInTheEventsFolder(t *testing.T) {
	x, _ := world(t, false) // the process's folder: a foreign project
	project, _ := world(t, true)
	var asked []string
	x.At = func(dir string) sio.IO {
		asked = append(asked, dir)
		return project
	}
	ev := `{"session_id": "c1", "cwd": "/w/repo/ch6", "hook_event_name": "PreToolUse", "tool_name": "Bash", ` +
		`"tool_input": {"command": "python x.py"}}`
	if code, _, errs := run(x, ev, "hook", "PreToolUse"); code != 0 || len(asked) != 1 || asked[0] != "/w/repo/ch6" {
		t.Fatalf("%d %q; asked %v", code, errs, asked)
	}
}
