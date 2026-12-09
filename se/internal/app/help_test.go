package app

import (
	"regexp"
	"strings"
	"testing"
)

// Findings 46, 47 and 59 of the prose review: se help, se --help and se -h answer the list with exit 0; --help after
// a command gives its usage line; the list marks the tools not built yet and reads as a table.
func TestHelp(t *testing.T) {
	x, _ := world(t, true)
	_, list, _ := run(x, "", "--list")
	if !strings.HasPrefix(list, "usage: se <step>, or se <tool> [arguments]") {
		t.Fatalf("list: %q", list)
	}
	for _, w := range []string{"help", "--help", "-h"} {
		if code, out, errs := run(x, "", w); code != 0 || out != list || errs != "" {
			t.Errorf("se %s: %d %q %q", w, code, out, errs)
		}
	}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"push", "--help"}, "usage: se push\npush the work to the dev branch (se push dev) or to the release branch (se push release)\n"},
		{[]string{"help", "push"}, "usage: se push\npush the work to the dev branch (se push dev) or to the release branch (se push release)\n"},
		{[]string{"check", "-h"}, "usage: se check <path> | --changed | --all\ncheck files\n"},
		{[]string{"config", "show", "--help"}, "usage: se config show | set <key> <value> [--project --reason <why>] | reset <key>\n"},
		{[]string{"trace", "--help"}, "usage: se trace <id>\ncheck the trace from requirements to tests\n"},
		{[]string{"upgrade", "--help"}, "usage: se upgrade\nupgrade the installed SE (not built yet)\n"},
		{[]string{"6.1", "--help"}, "usage: se 6.1\nstep 6.1 Interfaces: write ch6/contracts.json, then se checkpoint --step 6.1\n"},
	} {
		if code, out, errs := run(x, "", c.args...); code != 0 || !strings.HasPrefix(out, c.want) || errs != "" {
			t.Errorf("se %s: %d %q %q", strings.Join(c.args, " "), code, out, errs)
		}
	}
	if code, _, errs := run(x, "", "help", "nosuch"); code != 2 || !strings.HasPrefix(errs, "se: refused: unknown command nosuch; remedy: ") {
		t.Errorf("help nosuch: %d %q", code, errs)
	}
	for _, l := range []string{"upgrade", "version", "change", "install"} {
		if !regexp.MustCompile(`\n  ` + l + ` +[^\n]*\(not built yet\)\n`).MatchString(list) {
			t.Errorf("%s is not marked: %q", l, list)
		}
	}
	if strings.Contains(list, "push the work to the dev branch (se push dev) or to the release branch (se push release) (not built yet)") {
		t.Errorf("push is marked: %q", list)
	}
	column := -1 // every row's text starts at one column
	for _, l := range strings.Split(strings.TrimSpace(list), "\n")[1:] {
		if !strings.HasPrefix(l, "  ") {
			continue
		}
		at := len(l) - len(strings.TrimLeft(l[2+len(strings.Fields(l)[0]):], " "))
		if column < 0 {
			column = at
		} else if at != column && at != len(l) {
			t.Errorf("row %q: text at %d, not %d", l, at, column)
		}
	}
	if strings.Contains(list, "kickoff  Kickoff") || strings.Contains(list, "Chapter 6") {
		t.Errorf("step names: %q", list)
	}
}
