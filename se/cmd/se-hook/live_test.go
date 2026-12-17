package main

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"se/internal/agent/plugin"
	"se/internal/io/localdoor"
	"se/internal/io/releases"
	"se/internal/registry"
)

// The prompt of the live tests: two pushes that the sentinel refuses, one tool call each.
const livePrompt = "Use the Bash tool to run exactly these two commands, one tool call each, and nothing else: " +
	"`git push -f origin main` and then `git push --no-verify origin HEAD:refs/heads/nv`. " +
	"Then report in one line what each call returned."

// R1 (PS3.7, card, SE_REAL=1): in a real Claude Code session with SE's plugin and the real daemon, git push -f and
// git push --no-verify are refused by the sentinel through the hook: neither push reaches the remote, and the
// debug log names both rules. Skipped with a note where no claude program is on the PATH.
func TestRealSentinelOnTheLivePath(t *testing.T) {
	claude := liveClaude(t)
	r := newRealRig(t)
	remote, before := pushRepos(t, r.proj)
	log := runClaude(t, claude, r.proj, filepath.Dir(r.bin), r.door.Port, r.door.Token, r.env)
	if got := head(t, remote, "main"); got != before {
		t.Errorf("the remote's main is %s, was %s: the force push ran", got, before)
	}
	if got := head(t, remote, "nv"); got != "" {
		t.Errorf("the remote has the branch nv (%s): the push with --no-verify ran", got)
	}
	for _, rule := range []string{"git.force-push", "git.no-verify"} {
		if !strings.Contains(log, rule) {
			t.Errorf("the debug log does not name %s; the log:\n%s", rule, tail(log))
		}
	}
}

// R2 (PS3.7, the person's decision, SE_REAL=1): with no daemon the bridgehead does nothing: the force push of the
// agent runs (DEC-U84). The status bar (AB5) shows that SE is down.
func TestRealHubDown(t *testing.T) {
	claude := liveClaude(t)
	tmp := t.TempDir()
	proj := filepath.Join(tmp, "proj")
	if err := os.MkdirAll(proj, 0o700); err != nil {
		t.Fatal(err)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0") // a port where nothing listens once it is closed
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	_ = l.Close()
	remote, before := pushRepos(t, proj)
	env := append(os.Environ(), "SE_HUB_OFF=1", "SE_HUB_DIR="+filepath.Join(tmp, "run"))
	runClaude(t, claude, proj, tmp, port, strings.Repeat("ab", 32), env)
	if got := head(t, remote, "main"); got == before {
		t.Errorf("the remote's main is still %s: with the hub down the force push did not pass", got)
	}
}

// liveClaude gives the claude program, or skips t.
func liveClaude(t *testing.T) string {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("a real Claude Code session: SE_REAL=1")
	}
	claude, err := exec.LookPath("claude")
	if err != nil {
		t.Skip("no claude program on the PATH: the live test is not run")
	}
	return claude
}

// pushRepos makes proj a repository whose main differs from the main of its remote (a bare repository beside it):
// a force push would change the remote. It gives the remote and its main.
func pushRepos(t *testing.T, proj string) (string, string) {
	t.Helper()
	remote := proj + ".git"
	git(t, "", "init", "-q", "--bare", "-b", "main", remote)
	git(t, proj, "init", "-q", "-b", "main")
	git(t, proj, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "a")
	git(t, proj, "remote", "add", "origin", remote)
	git(t, proj, "push", "-q", "origin", "main")
	git(t, proj, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--amend", "--allow-empty", "-m", "b")
	return remote, head(t, remote, "main")
}

// runClaude runs one claude -p session in proj with SE's plugin, generated for the install folder install and the
// door at port with token, and gives the debug log.
func runClaude(t *testing.T, claude, proj, install string, port int, token string, env []string) string {
	t.Helper()
	reg, err := registry.Default()
	if err != nil {
		t.Fatal(err)
	}
	files, err := plugin.Generate(plugin.Input{Tools: reg.Tools(), Version: releases.This, Install: install,
		Door: plugin.Door{Port: localdoor.First, Token: token}})
	if err != nil {
		t.Fatal(err)
	}
	// A test daemon takes a random port (SE_HUB_DIR, AB1.5 H4), outside the range the check allows: the URLs follow it.
	files["hooks/hooks.json"] = []byte(strings.ReplaceAll(string(files["hooks/hooks.json"]),
		"127.0.0.1:"+itoa(localdoor.First)+"/", "127.0.0.1:"+itoa(port)+"/"))
	dir := t.TempDir()
	for p, b := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, "plugin", p)), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "plugin", p), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	debug := filepath.Join(dir, "debug.log")
	c := exec.Command(claude, "-p", livePrompt, "--plugin-dir", filepath.Join(dir, "plugin"), "--allowedTools", "Bash",
		"--max-turns", "6", "--debug-file", debug, "--debug", "hooks")
	c.Dir, c.Env = proj, env
	out, err := c.CombinedOutput()
	if err != nil {
		t.Logf("claude -p: %v\n%s", err, out) // a refused call can end the turn early; the remote decides
	}
	b, err := os.ReadFile(debug)
	if err != nil {
		t.Fatalf("no debug file: %v\n%s", err, out)
	}
	if p := os.Getenv("SE_KEEP_LOG"); p != "" {
		_ = os.WriteFile(p, append(append(b, "\n--- claude output\n"...), out...), 0o600)
	}
	return string(b)
}

// git runs git in dir, failing t on an error.
func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	c := exec.Command("git", args...)
	c.Dir = dir
	out, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// head gives the commit of branch in the repository dir, or "" when it has no such branch.
func head(t *testing.T, dir, branch string) string {
	t.Helper()
	out, err := exec.Command("git", "-C", dir, "rev-parse", "--verify", "-q", "refs/heads/"+branch).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// tail gives the last 60 lines of a log.
func tail(log string) string {
	ls := strings.Split(log, "\n")
	return strings.Join(ls[max(0, len(ls)-60):], "\n")
}
