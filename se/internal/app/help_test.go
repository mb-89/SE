package app

import (
	"strings"
	"testing"
)

// Findings 46, 47 and 59 of the prose review, ported by RG1.2: se -h and se --help answer the list of the commands
// of the manifests with exit 0, and no old command is in it; --help after an old command or a step gives its usage
// line; se help is the help command of the manifests, not built yet; an unknown word is refused.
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
		{[]string{"check", "-h"}, "usage: se check <path> | --changed | --all | --trace [<requirement>...]\ncheck files\n"},
		{[]string{"config", "show", "--help"}, "usage: se config show [<key>] | set <key> <value> [--project --reason <why>] | reset <key>\n"},
		{[]string{"trace", "--help"}, "usage: se trace <id>\ncheck the trace from requirements to tests\n"},
		{[]string{"version", "--help"}, "usage: se version\nshow the version of SE and of its installed files (not built yet)\n"},
		{[]string{"6.1", "--help"}, "usage: se 6.1\nstep 6.1 Interfaces: write ch6/contracts.json, then se 6.1\n"},
	} {
		if code, out, errs := run(x, "", c.args...); code != 0 || !strings.HasPrefix(out, c.want) || errs != "" {
			t.Errorf("se %s: %d %q %q", strings.Join(c.args, " "), code, out, errs)
		}
	}
	if code, out, errs := run(x, "", "help"); code != 3 || !strings.HasPrefix(out, "usage: se help [<question>]\n") ||
		!strings.Contains(errs, "not built yet") {
		t.Errorf("se help: %d %q %q", code, out, errs)
	}
	if code, _, errs := run(x, "", "nosuch"); code != 2 || !strings.HasPrefix(errs, "se: refused: unknown command nosuch; remedy: ") {
		t.Errorf("se nosuch: %d %q", code, errs)
	}
	x.Hub = nil // status reads the hub; this world has none
	if code, _, errs := run(x, "", "STATUS"); code != 2 || !strings.HasPrefix(errs, "se: corrected: STATUS -> status\n") {
		t.Errorf("se STATUS: %d %q", code, errs) // status reads the hub; the world in memory has none
	}
}
