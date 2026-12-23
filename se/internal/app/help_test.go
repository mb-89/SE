package app

import (
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	"se/internal/resolve"
)

// F8.g, IF4.b: each name that se answers is a command of a module.yaml with an element behind it, or one of the two starts
// that no person types. No name runs that no list shows.
func TestEveryCommandIsDeclared(t *testing.T) {
	x, _ := world(t, true)
	line, err := commandLine(x, false)
	if err != nil {
		t.Fatal(err)
	}
	for name := range line.Own {
		if c, ok := line.Tools.Get(name); !ok || !c.In(resolve.PlaceShell) {
			t.Errorf("se %s runs and no module.yaml declares it for the shell", name)
		}
		if internalStarts()[name].run != nil {
			t.Errorf("se %s is a command and an internal start", name)
		}
	}
	for _, c := range line.Tools.In(resolve.PlaceShell) {
		own := line.Own[c.Name] != nil
		if c.Words != "" && !own {
			t.Errorf("se %s takes its words as they are, and nothing answers it", c.Name)
		}
		if own && (c.Request != "" || len(c.Inputs) > 0) {
			t.Errorf("se %s reads its words itself, and its module.yaml gives it a request or inputs", c.Name)
		}
	}
	if got := slices.Sorted(maps.Keys(internalStarts())); !slices.Equal(got, []string{"lsp", "mcp", "release-run"}) {
		t.Errorf("the starts that se -h does not list: %v; a command for a person belongs in a module.yaml", got)
	}
}

// F8.g: se -h lists every command, and se <command> -h, a step and an internal start give their usage. A name of iteration 1
// that SE replaced is as unknown as any other word.
func TestHelp(t *testing.T) {
	x, _ := world(t, true)
	line, err := commandLine(x, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"--help", "-h"} {
		if code, out, errs := run(x, "", w); code != 0 || out != line.Usage() || errs != "" {
			t.Errorf("se %s: %d %q %q", w, code, out, errs)
		}
	}
	for _, name := range strings.Fields("bench change check config findings fits mode raid showcase state step test trace version") {
		if !regexp.MustCompile(`(?m)^  ` + name + `  +\w`).MatchString(line.Usage()) {
			t.Errorf("se -h does not list %s", name)
		}
	}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"check", "-h"}, "usage: se check <file or folder> | <rule> [<file or folder>] | --changed | --all | --trace [<requirement>...] | --cost\ncheck files\n"},
		{[]string{"config", "show", "--help"}, "usage: se config show [<key>] | set <key> <value> [--project --reason <why>] | reset <key>\n"},
		{[]string{"trace", "--help"}, "usage: se trace <id>\ntell what an item, a code file or a test rests on, and what a change of it touches\n"},
		{[]string{"version", "--help"}, "usage: se version\nshow the version of SE\n"},
		{[]string{"mcp", "--help"}, "usage: se mcp\nserve the agent tools"},
		{[]string{"6.1", "--help"}, "usage: se 6.1\nstep 6.1 Interfaces: write ch6/contracts.json, then se 6.1\n"},
	} {
		if code, out, errs := run(x, "", c.args...); code != 0 || !strings.HasPrefix(out, c.want) || errs != "" {
			t.Errorf("se %s: %d %q %q", strings.Join(c.args, " "), code, out, errs)
		}
	}
	for _, name := range []string{"correct", "explain", "house-rules"} {
		if code, _, errs := run(x, "", name, "a", "b"); code != 2 || !strings.HasPrefix(errs, "se: refused: cli-006: unknown command "+name+"; remedy: use ") {
			t.Errorf("se %s: %d %q", name, code, errs)
		}
	}
	if code, out, errs := run(x, "", "help", "-h"); code != 0 || !strings.HasPrefix(out, "usage: se help [<question>]\n") || errs != "" {
		t.Errorf("se help -h: %d %q %q", code, out, errs)
	}
	if code, _, errs := run(x, "", "nosuch"); code != 2 || !strings.HasPrefix(errs, "se: refused: cli-006: unknown command nosuch; remedy: ") {
		t.Errorf("se nosuch: %d %q", code, errs)
	}
	for _, name := range []string{"remove", "uninstall", "setup"} { // Story 6: the start file does that, and there is no se uninstall
		if code, _, errs := run(x, "", name); code != 2 || !strings.Contains(errs, "what installed SE removes it") || !strings.Contains(errs, "RUNME.cmd setup remove") {
			t.Errorf("se %s: %d %q", name, code, errs)
		}
	}
	x.Hub = nil // help and status read the hub; this world has none
	if code, _, errs := run(x, "", "help"); code != 2 || !strings.Contains(errs, "no hub in this run") {
		t.Errorf("se help: %d %q", code, errs)
	}
	if code, _, errs := run(x, "", "STATUS"); code != 2 || !strings.HasPrefix(errs, "se: corrected: STATUS -> status\n") {
		t.Errorf("se STATUS: %d %q", code, errs) // status reads the hub; the world in memory has none
	}
}

// EX1.1 at the command line: se help answers a question from the help entries, and with no question lists the commands.
func TestHelpAnswersInTheShell(t *testing.T) {
	x, _ := world(t, true)
	daemon(t, x)
	for q, want := range map[string]string{
		"":                     "cockpit: open the cockpit",
		"chk-002":              "Every link names an existing item",
		"what is a guardrail?": "A guardrail is a check that SE runs on your work",
		"guard.files.outside":  "A write outside the repository is refused",
		"zebra":                "no help entry for",
		"N01":                  "status bar (term)", // as the status bar writes a count
		"W??":                  "status bar (term)",
		"shape":                "shape step (term)",
		"red step":             "the tests, before the code",
		"uninstall":            "RUNME setup remove",
	} {
		if code, out, errs := run(x, "", append([]string{"help"}, strings.Fields(q)...)...); code != 0 || !strings.Contains(out, want) || errs != "" && !strings.HasPrefix(errs, "se: progress: help") { // a busy machine takes over a second
			t.Errorf("se help %s: %d %q %q; want %q", q, code, out, errs, want)
		}
	}
}

// The agent's tool se_help, which /se:help uses, gives the same answer as the shell.
func TestHelpAnswersTheAgent(t *testing.T) {
	x := hubWorld(t)
	daemon(t, x)
	text, isErr := callTool(t, x, "se_help", `{"question": "chk-002"}`)
	if isErr || !strings.Contains(text, "Every link names an existing item") || !strings.Contains(text, "se help chk-002") {
		t.Errorf("se_help: %v %q", isErr, text)
	}
}
