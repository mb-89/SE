package app

import (
	"strings"
	"testing"
)

// Findings 46, 47 and 59 of the prose review, ported by RG1.2: se -h and se --help answer the list of the commands
// of the manifests with exit 0, and no old command is in it; --help after an old command or a step gives its usage
// line; se help with no hub is refused; an unknown word is refused.
func TestHelp(t *testing.T) {
	x, _ := world(t, true)
	line, err := commandLine(x)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"--help", "-h"} {
		if code, out, errs := run(x, "", w); code != 0 || out != line.Usage() || errs != "" {
			t.Errorf("se %s: %d %q %q", w, code, out, errs)
		}
	}
	for _, c := range oldTools() {
		if strings.Contains(line.Usage(), c.purpose()) {
			t.Errorf("se -h lists the old command %s", c.Name)
		}
	}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"check", "-h"}, "usage: se check <file or folder> | <rule> [<file or folder>] | --changed | --all | --trace [<requirement>...] (what to look at again, and what each requirement stands at) | --cost (the time and the findings of each rule)\ncheck files\n"},
		{[]string{"config", "show", "--help"}, "usage: se config show [<key>] | set <key> <value> [--project --reason <why>] | reset <key>\n"},
		{[]string{"trace", "--help"}, "usage: se trace <id>\ntell what an item, a code file or a test rests on, and what a change of it touches\n"},
		{[]string{"version", "--help"}, "usage: se version\nshow the version of SE\n"},
		{[]string{"6.1", "--help"}, "usage: se 6.1\nstep 6.1 Interfaces: write ch6/contracts.json, then se 6.1\n"},
	} {
		if code, out, errs := run(x, "", c.args...); code != 0 || !strings.HasPrefix(out, c.want) || errs != "" {
			t.Errorf("se %s: %d %q %q", strings.Join(c.args, " "), code, out, errs)
		}
	}
	if code, out, errs := run(x, "", "help", "-h"); code != 0 || !strings.HasPrefix(out, "usage: se help [<question>]\n") || errs != "" {
		t.Errorf("se help -h: %d %q %q", code, out, errs)
	}
	if code, _, errs := run(x, "", "nosuch"); code != 2 || !strings.HasPrefix(errs, "se: refused: cli-006: unknown command nosuch; remedy: ") {
		t.Errorf("se nosuch: %d %q", code, errs)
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
