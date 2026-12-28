package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/testkit/ownsteps"
)

// SE_REAL=1: se check right after an edit of se.yaml by hand goes by the new setting, each time.
func TestRealACheckSeesTheSettingOfNow(t *testing.T) {
	r := newFaultRig(t)
	put := func(p, text string) {
		t.Helper()
		f := filepath.Join(r.proj, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(f), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	level := func(l string) {
		put("se.yaml", "project:\n  name: proj\ncomponents: {se: {config: {checks: {rule.chk-001.level: "+l+"}}}}\n")
	}
	put(ownsteps.Path, ownsteps.CUE)
	put("docs/need.md", "# Need\n\n## Checks\n\n- R1: It holds the pressure. Check: look whether the rig holds the pressure.\n")
	level("warning")
	r.commit()
	r.run("check", "--all")
	for i := range 6 {
		l, want := "off", false
		if i%2 == 1 {
			l, want = "warning", true
		}
		level(l)
		if got := r.run("check", "docs/need.md"); strings.Contains(got, "R1 has no example") != want {
			t.Errorf("edit %d, chk-001 is %s: %q", i, l, got)
		}
	}
}

// PS1.4 (SE_REAL=1): a person takes the process of their own out while the daemon runs. Then se next proposes a step of the
// chapters, se <step> tells what a step of chapter 1 needs, and each step behind gate-1 says that it waits for it.
func TestRealTheChaptersAreTheProcess(t *testing.T) {
	r := newFaultRig(t)
	own := filepath.Join(r.proj, filepath.FromSlash(ownsteps.Path))
	if err := errors.Join(os.MkdirAll(filepath.Dir(own), 0o700), os.WriteFile(own, []byte(ownsteps.CUE), 0o600)); err != nil {
		t.Fatal(err)
	}
	r.commit()
	if got := r.run("next"); !strings.Contains(got, "need") {
		t.Fatalf("se next of a project with its own process: %q; want the step need", got)
	}
	if err := os.Remove(own); err != nil {
		t.Fatal(err)
	}
	r.until("se next proposes the kickoff of chapter 1", 10*time.Second, func() bool { return strings.HasPrefix(r.run("next"), "next: 1.0") })
	for step, input := range map[string]string{"1.1": "ch1/kickoff/", "1.10": "ch1/pitch/"} {
		if got := r.run(step); !strings.HasPrefix(got, step+" ") || !strings.Contains(got, input) {
			t.Errorf("se %s: %q; want the step with its input %s", step, got, input)
		}
	}
	for _, step := range []string{"2.0", "5.1", "6.1", "7.1"} {
		if got := r.run(step); !strings.Contains(got, "gate-1 has not passed") || !strings.Contains(got, step+" waits") {
			t.Errorf("se %s: %q; want that it waits for gate-1", step, got)
		}
	}
}

// SE_REAL=1: a change of a setting from a shell of a session has the agent on record, also where the hook of SE is not installed, so that
// no variable names a chat. Each mark of the harness is enough. A wall stays as it is, and a note is taken. In a terminal of their own, that of an
// editor too, it is the person.
//
// serves: F64.a, F51.a
func TestRealAShellOfASessionIsTheAgents(t *testing.T) {
	if _, err := exec.LookPath("setsid"); err != nil {
		t.Skip("no program setsid here")
	}
	r := newFaultRig(t)
	r.commit()
	for _, k := range []string{"CLAUDECODE", "CLAUDE_CODE_SESSION_ID", "CLAUDE_CODE_CHILD_SESSION", "TERM_PROGRAM", "TERMINAL_EMULATOR", "SE_CHAT"} {
		r.env = append(r.env, k+"=")
	}
	plain := r.env
	r.run("next") // the hub runs, started by nobody's command below
	run := func(by string, args ...string) string {
		if by == "agent" {
			return r.run(args...)
		}
		said, sh := filepath.Join(r.proj, "..", "said"), filepath.Join(r.proj, "..", "own.sh")
		_ = os.Remove(said)
		if err := os.WriteFile(sh, []byte("sleep 1\n'"+r.se+"' \"$@\" > '"+said+".tmp' 2>&1\nmv '"+said+".tmp' '"+said+"'\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		c := exec.Command("setsid", append([]string{"-f", "sh", sh}, args...)...) // no program of a session stands above it then
		c.Dir, c.Env = r.proj, r.env
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("setsid: %v %s", err, out)
		}
		r.until("the command has its answer", 20*time.Second, func() bool { _, err := os.Stat(said); return err == nil })
		b, _ := os.ReadFile(said)
		return string(b)
	}
	for i, c := range []struct {
		by  string
		env []string
	}{
		{"agent", []string{"CLAUDECODE=1"}},
		{"agent", []string{"CLAUDE_CODE_SESSION_ID=s-1"}},
		{"agent", []string{"CLAUDECODE=1", "CLAUDE_CODE_SESSION_ID=s-1", "CLAUDE_CODE_CHILD_SESSION=1"}},
		{"person", nil},
		{"person", []string{"CLAUDECODE=1", "TERM_PROGRAM=vscode"}},
	} {
		r.env = append(slices.Clone(plain), c.env...)
		place := []string{"2.1 = stories/", "2.1 = tales/"}[i%2]
		out := run(c.by, "cfg", "set", "process.outputs", place, "--project", "--why", "a test")
		b, _ := os.ReadFile(filepath.Join(r.proj, "se.yaml"))
		if !strings.Contains(string(b), "by: "+c.by) || !strings.Contains(string(b), place) {
			t.Errorf("%v: %s\nse.yaml: %s\nwant by: %s", c.env, out, b, c.by)
		}
		if out := run(c.by, "note", fmt.Sprintf("a note %d", i)); !strings.Contains(out, "noted ") {
			t.Errorf("%v: a note: %s", c.env, out)
		}
		if c.by == "person" {
			continue
		}
		out = r.run("cfg", "set", "guard.git.force-push", "off", "--project", "--why", "a test")
		if b, _ := os.ReadFile(filepath.Join(r.proj, "se.yaml")); strings.Contains(string(b), "guard.git.force-push") || !strings.Contains(out, "refused") {
			t.Errorf("%v: a wall: %s\nse.yaml: %s", c.env, out, b)
		}
	}
}
