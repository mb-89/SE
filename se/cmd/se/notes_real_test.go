package main

import (
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/io/files/ondisk"
	"se/internal/io/programs"
	"se/internal/testkit/real"
)

// F54.a, F54.b (SE_REAL=1): with the built programs and a real daemon, a note from the shell, a typed /se:note and the
// agent's se_note are each kept at once. No file of the project holds the text, Git's included, and the state folder
// of the hub does. N counts the notes, also after a kill -9 of the hub. The retro shows them. They are open until somebody says what
// became of them, and then the store has none.
func TestRealNoteIsKeptCountedAndRead(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the built programs and their daemon: SE_REAL=1")
	}
	if os.Getenv("SE_HUB_OFF") == "1" {
		t.Skip("a real hub: not with the hub off (SE_HUB_OFF=1)")
	}
	tmp := t.TempDir()
	home, proj, run, bin := filepath.Join(tmp, "home"), filepath.Join(tmp, "proj"), filepath.Join(tmp, "run"), filepath.Join(tmp, "bin")
	for _, d := range []string{home, proj, run, bin} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	se, hook := filepath.Join(bin, programs.Real{}.File("se")), filepath.Join(bin, programs.Real{}.File("se-hook"))
	for out, pkg := range map[string]string{se: "se/cmd/se", programs.HubBeside(se): "se/cmd/se-hub", hook: "se/cmd/se-hook"} {
		if b, err := exec.Command("go", "build", "-o", out, pkg).CombinedOutput(); err != nil {
			t.Fatalf("go build %s: %v\n%s", pkg, err, b)
		}
	}
	env := slices.DeleteFunc(os.Environ(), func(kv string) bool {
		k, _, _ := strings.Cut(kv, "=")
		return strings.HasPrefix(k, "XDG_") || strings.HasPrefix(k, "GIT_") || strings.HasPrefix(k, "SE_") || strings.HasPrefix(k, "CLAUDE")
	})
	env = append(env, "HOME="+home, "USERPROFILE="+home, "LOCALAPPDATA="+filepath.Join(home, "local"), hub.DirEnv+"="+run,
		"CLAUDE_CODE_ENTRYPOINT=remote")
	daemon := hub.Real{Dir: run, Doors: hub.Doors{Files: ondisk.Private, Process: programs.Process{}, Clock: clock.Real{}}}
	t.Cleanup(func() { // the daemon of this test only
		if st, err := daemon.Standing(); err == nil {
			real.StopHub(st.Pid)
		}
	})
	sh := func(in, name string, args ...string) string {
		c := exec.Command(name, args...)
		c.Dir, c.Env, c.Stdin = proj, env, strings.NewReader(in)
		out, _ := c.CombinedOutput()
		return string(out)
	}
	for p, s := range map[string]string{"se.yaml": "{}\n", "a.md": "# A\n"} {
		if err := os.WriteFile(filepath.Join(proj, p), []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.name", "t"}, {"config", "user.email", "t@example.com"},
		{"add", "-A"}, {"commit", "-qm", "start"}} {
		sh("", "git", args...)
	}
	noted := regexp.MustCompile(`noted n-[0-9a-f]{12}`)
	n := func(want string) {
		t.Helper()
		var got string
		for end := time.Now().Add(15 * time.Second); time.Now().Before(end); time.Sleep(200 * time.Millisecond) {
			if got = sh("", se, "status"); strings.Contains(got, "N "+want+" ") {
				return
			}
		}
		t.Errorf("se status %q; want N %s", got, want)
	}

	if out := sh("", se, "note", "the shell found quince"); !noted.MatchString(out) || strings.Contains(out, "quince") {
		t.Errorf("se note: %q; want noted and its id", out)
	}
	n("1")
	event, _ := json.Marshal(map[string]any{"session_id": "s-1", "cwd": proj, "hook_event_name": "UserPromptExpansion",
		"expansion_type": "slash_command", "command_name": "se:note", "command_args": "the person typed quince", "prompt": "/se:note the person typed quince"})
	if out := sh(string(event), hook, "--harness", "claude"); !noted.MatchString(out) {
		t.Errorf("/se:note: %q; want noted and its id", out)
	}
	calls := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}` + "\n" +
		`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n" +
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"se_note","arguments":{"text":"the agent saw quince"}}}` + "\n"
	env = append(env, "CLAUDE_CODE_SESSION_ID=s-1") // the harness names the session to the server that it starts
	if out := sh(calls, se, "mcp"); !noted.MatchString(out) {
		t.Errorf("se_note: %q; want noted and its id", out)
	}
	n("3")

	holds := func(dir string) (out []string) {
		_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				if b, _ := os.ReadFile(p); strings.Contains(string(b), "quince") {
					rel, _ := filepath.Rel(dir, p)
					out = append(out, filepath.ToSlash(rel))
				}
			}
			return nil
		})
		return out
	}
	if got := holds(proj); len(got) > 0 {
		t.Errorf("the project holds the text of a note: %v", got)
	}
	if got := holds(home); len(got) > 0 {
		t.Errorf("the home holds the text of a note: %v; a hub of its own folder keeps it there", got)
	}
	if got := holds(run); len(got) == 0 || slices.ContainsFunc(got, func(p string) bool { return !strings.Contains(p, "/KV_notes_") }) {
		t.Errorf("the hub's folder holds the text in %v; want the store of the notes alone", got)
	}

	st, err := daemon.Standing()
	if err != nil {
		t.Fatal(err)
	}
	if p, err := os.FindProcess(st.Pid); err != nil || p.Kill() != nil {
		t.Fatalf("no hub to kill: %v", err)
	}
	n("3")
	if out := sh("", se, "note", "after the kill, quince again"); !noted.MatchString(out) {
		t.Errorf("se note after the kill: %q", out)
	}
	n("4")

	retro := sh("", se, "retro")
	ids := regexp.MustCompile(`n-[0-9a-f]{12}`).FindAllString(retro, -1)
	slices.Sort(ids)
	if ids = slices.Compact(ids); len(ids) != 4 || strings.Contains(retro, "quince") {
		t.Errorf("se retro: %q; want the 4 notes named, without their text", retro)
	}
	report := holds(filepath.Join(proj, ".se", "retros", "retro-1"))
	if len(report) == 0 {
		t.Error("the report of the retro shows no note")
	}
	n("4") // they stay open until somebody says what became of them
	if out := sh("", se, "note", "done", strings.Join(ids, ","), "--why", "they were a test"); !strings.Contains(out, "4 notes are done; 0 stay open") {
		t.Errorf("se note done: %q", out)
	}
	n("0")
	if got := holds(run); len(got) > 0 {
		t.Errorf("once the notes are done, the store still holds %v", got)
	}
	if out := sh("", "git", "status", "--porcelain", "--untracked-files=all"); strings.Contains(out, "retros") {
		t.Errorf("Git sees the report: %s", out)
	}
}
