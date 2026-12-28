package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// SE_REAL=1, R1 of PS3.8 (F51.a, F11.d, F13.b, IF1.b): a real daemon judges each tool call by its hook route, with no other
// guard before it. Each duty of the guard that it replaced holds, the agent's call of se gets the chat ID, and a repository
// that is no SE project has no guard.
func TestRealOneGuardForEachToolCall(t *testing.T) {
	r := newFaultRig(t)
	r.commit()
	foreign := filepath.Join(filepath.Dir(r.proj), "foreign")
	if out, err := exec.Command("git", "init", "-q", foreign).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	outside, err := os.UserHomeDir() // no folder of SE, of the harness or of a repository
	if err != nil {
		t.Skip("the machine has no home folder")
	}
	target := filepath.ToSlash(filepath.Join(outside, "se-one-guard.txt"))
	bash := func(cwd, line string) string {
		return r.post(cwd, "PreToolUse", "Bash", map[string]any{"command": line})
	}
	const deny, warn, pass = "deny", "warn", "" // F51.a: only what goes to the outside world, or takes its checks away, is refused
	said := func(got string) string {
		if got != deny && strings.Contains(got, "warns and lets the action through") {
			return warn
		}
		return map[bool]string{true: deny}[got == deny]
	}
	for line, want := range map[string]string{
		"git push -f":                 deny,
		"git push --no-verify":        deny,
		"se hook prompt":              deny,
		"echo x > se.yaml":            warn,
		"cp a.txt .se/sessions/c.txt": warn,
		"echo x > '" + target + "'":   warn,
		"ln -s '" + target + "' b":    warn,
		"echo x > docs/se.yaml":       pass,
		"ls":                          pass,
		"se config set tests.quiet 1": pass,
	} {
		if got := bash(r.proj, line); said(got) != want {
			t.Errorf("%s: %q; want %q", line, got, want)
		}
		if want != deny && r.hook() != "deny" { // else a silence would look like a pass
			t.Errorf("after %s the daemon judges nothing", line)
		}
	}
	if got := r.post(r.proj, "PreToolUse", "Write", map[string]any{"file_path": filepath.Join(r.proj, "se.yaml"), "content": "x"}); said(got) != warn {
		t.Errorf("a write of se.yaml: %q; want a warning", got)
	}
	if got := bash(r.proj, "se state"); !strings.Contains(got, `se --chat s-1 state`) {
		t.Errorf("a call of se: %q; want it with the chat ID", got)
	}
	for _, line := range []string{"git push -f", "echo x > se.yaml", "se state"} {
		if got := bash(foreign, line); said(got) != pass || strings.Contains(got, "updatedInput") || r.hook() != "deny" {
			t.Errorf("in a foreign repository, %s: %q; want it to pass", line, got)
		}
	}
}
