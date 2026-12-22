package main

import (
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"se/internal/agent/plugin"
	"se/internal/io/localdoor"
	"se/internal/io/releases"
	"se/internal/resolve"
	"se/internal/testkit/real"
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
	dir := pluginDir(t, install, port, token)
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

// pluginDir writes SE's plugin, generated for the install folder install and the door at port with token, into a
// folder of the test, as <folder>/plugin, and gives the folder.
func pluginDir(t *testing.T, install string, port int, token string) string {
	t.Helper()
	reg, err := resolve.Default()
	if err != nil {
		t.Fatal(err)
	}
	files, err := plugin.Generate(plugin.Input{Tools: reg.Tools(), Version: releases.This, Install: install,
		Door: plugin.Door{Port: localdoor.First, Token: token}, Hooks: resolve.BuiltinTable().Hooks})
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
	return dir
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

// R1 (AB5.4, SE_REAL=1): Claude Code with SE's plugin in a pseudo-terminal, in an SE project, with the real daemon.
// Once the band shows and the session's MCP server runs, the test kills the daemon: within 30 s, with no new
// session, the band shows C!! and that the hub does not run. AB5.9: an MCP server that starts after the kill starts
// a new hub, rightly, so the test waits for it first. Skipped with a note where claude or python3 with pyte is missing.
func TestRealBandShowsTheHubDown(t *testing.T) {
	claude := liveClaude(t)
	if err := exec.Command("python3", "-c", "import pyte").Run(); err != nil {
		t.Skip("no python3 with pyte: the screen test is not run (pip install pyte)")
	}
	r := newRealRig(t)
	git(t, r.proj, "init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(r.proj, "se.yaml"), []byte("name: proj\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	dir := pluginDir(t, filepath.Dir(r.bin), r.door.Port, r.door.Token)
	cfg := trusted(t, dir, r.proj)
	st, err := r.daemon.Standing()
	if err != nil {
		t.Fatal(err)
	}
	helper, _ := filepath.Abs("testdata/band_screen.py")
	c := exec.Command("python3", "-I", helper, claude, r.proj, cfg, filepath.Join(dir, "plugin"), itoa(st.Pid))
	c.Env = r.env
	out, err := c.Output()
	if err != nil {
		t.Fatalf("the screen helper: %v\n%s", err, out)
	}
	var res struct {
		BandBefore     bool    `json:"band_before"`
		MCPBefore      bool    `json:"mcp_before"`
		DownBeforeKill bool    `json:"down_before_kill"`
		BandDown       bool    `json:"band_down"`
		Seconds        float64 `json:"seconds_to_show"`
		Before, After  string
	}
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatalf("the helper's answer %s: %v", out, err)
	}
	if p := os.Getenv("SE_KEEP_LOG"); p != "" {
		_ = os.WriteFile(p, out, 0o600)
	}
	if !res.MCPBefore {
		t.Fatalf("SE's MCP server did not start in the session within 30 s; the screen:\n%s", res.Before)
	}
	if !res.BandBefore || res.DownBeforeKill {
		t.Fatalf("before the kill: band shown %v, down %v; the screen:\n%s", res.BandBefore, res.DownBeforeKill, res.Before)
	}
	if !res.BandDown {
		t.Errorf("40 s after the kill the band does not show the hub down; the screen:\n%s", res.After)
	}
	t.Logf("the band showed the hub down %.1f s after the kill", res.Seconds)
}

// idleFor is the hub's idle time in the HUB1.11 real tests (SE_HUB_IDLE).
const idleFor = 2 * time.Second

// R2 (HUB1.11, SE_REAL=1): an open session holds the daemon past its idle time; its SessionEnd lets it stop.
func TestRealOpenSessionHoldsTheHub(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real daemon: SE_REAL=1")
	}
	t.Setenv("SE_HUB_IDLE", idleFor.String())
	r := newRealRig(t)
	r.http([]byte(`{"session_id":"s-1","cwd":` + real.JSON(r.proj) + `,"hook_event_name":"SessionStart","source":"startup"}`))
	r.release()
	time.Sleep(3 * idleFor) // the real daemon's own clock: past its idle time
	if !r.alive() {
		t.Fatal("the daemon stopped while the session s-1 was open")
	}
	r.http([]byte(`{"session_id":"s-1","cwd":` + real.JSON(r.proj) + `,"hook_event_name":"SessionEnd","reason":"exit"}`))
	end := time.Now().Add(5 * idleFor)
	for r.alive() && time.Now().Before(end) {
		time.Sleep(100 * time.Millisecond)
	}
	if r.alive() {
		b, _ := os.ReadFile(filepath.Join(r.daemon.Dir, "diag.txt"))
		t.Logf("%s", b)
		t.Error("the daemon still runs after the session ended and its idle time passed")
	}
}

// R1 (HUB1.11, card, SE_REAL=1): a real Claude Code terminal session stays quiet past the hub's idle time; the
// next git push -f of the agent is still refused by the sentinel through the hook. Skipped where claude or
// python3 with pyte is missing.
func TestRealQuietSessionStillGuarded(t *testing.T) {
	claude := liveClaude(t)
	if err := exec.Command("python3", "-c", "import pyte").Run(); err != nil {
		t.Skip("no python3 with pyte: the screen test is not run (pip install pyte)")
	}
	t.Setenv("SE_HUB_IDLE", idleFor.String())
	r := newRealRig(t)
	remote, before := pushRepos(t, r.proj)
	dir := pluginDir(t, filepath.Dir(r.bin), r.door.Port, r.door.Token)
	cfg := trusted(t, dir, r.proj)
	r.release() // from here only the session's events hold the daemon
	debug := filepath.Join(dir, "debug.log")
	helper, _ := filepath.Abs("testdata/idle_push.py")
	c := exec.Command("python3", "-I", helper, claude, r.proj, cfg, filepath.Join(dir, "plugin"), debug,
		strconv.Itoa(int((4 * idleFor).Seconds())))
	c.Env = r.env
	out, err := c.Output()
	if err != nil {
		t.Fatalf("the helper: %v\n%s", err, out)
	}
	log, _ := os.ReadFile(debug)
	if p := os.Getenv("SE_KEEP_LOG"); p != "" {
		_ = os.WriteFile(p, append(append(out, "\n--- debug\n"...), log...), 0o600)
	}
	if got := head(t, remote, "main"); got != before {
		t.Errorf("the remote's main is %s, was %s: the force push ran", got, before)
	}
	if !strings.Contains(string(log), "permissionDecision: deny (reason: git.force-push") {
		t.Errorf("no deny by git.force-push in the debug log; the helper: %s", out)
	}
	if !r.alive() {
		t.Error("the daemon stopped during the session")
	}
}

// trusted writes a Claude Code config folder in dir that trusts the project proj, and gives the folder.
func trusted(t *testing.T, dir, proj string) string {
	t.Helper()
	cfg := filepath.Join(dir, "cfg")
	if err := os.MkdirAll(cfg, 0o700); err != nil {
		t.Fatal(err)
	}
	trust, _ := json.Marshal(map[string]any{"hasCompletedOnboarding": true, "projects": map[string]any{
		proj: map[string]bool{"hasTrustDialogAccepted": true, "hasCompletedProjectOnboarding": true}}})
	if err := os.WriteFile(filepath.Join(cfg, ".claude.json"), trust, 0o600); err != nil {
		t.Fatal(err)
	}
	return cfg
}
