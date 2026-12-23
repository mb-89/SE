package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"se/internal/agent/bridgehead"
	"se/internal/agent/plugin"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/localdoor"
	"se/internal/io/programs"
	"se/internal/io/releases"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/testkit/cost"
	"se/internal/testkit/fakehub"
	"se/internal/testkit/real"
)

// R-2 (card, SE_REAL=1): with the real daemon, a PreToolUse by HTTP passes or is denied as guard/check says, a
// SessionStart through the built forwarder names SE and reaches session/events, and the forwarder runs under 5 ms,
// counted in instructions under Callgrind (DEC-U38). The daemon's own cost per call is TestRouteCost.
func TestRealCallCost(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real daemon and the built programs: SE_REAL=1")
	}
	r := newRealRig(t)
	if got := r.http(r.pre("git status")); got != `{}` {
		t.Errorf("git status by HTTP: %s; want {}", got)
	}
	if got := r.http(r.pre("git push --force origin main")); !strings.Contains(got, `"permissionDecision":"deny"`) ||
		!strings.Contains(got, "git.force-push") || !strings.Contains(got, "se push") {
		t.Errorf("a force push by HTTP: %s; want a deny with the remedy", got)
	}
	// #2943: from a folder of no SE project, the project of the target guards its settings; any other write passes.
	for file, want := range map[string]string{"se.yaml": "settings.files", "a.md": ""} {
		in, _ := json.Marshal(map[string]any{"session_id": "s-2", "cwd": t.TempDir(), "hook_event_name": "PreToolUse",
			"tool_name": "Write", "tool_input": map[string]any{"file_path": filepath.Join(r.proj, file), "content": "x"}})
		if got := r.http(in); (want == "") != (got == `{}`) || !strings.Contains(got, want) {
			t.Errorf("a write of %s from a foreign folder: %s; want a deny by %q, or {}", file, got, want)
		}
	}
	start := []byte(`{"session_id":"s-1","cwd":` + real.JSON(r.proj) + `,"hook_event_name":"SessionStart","source":"startup"}`)
	if code, out, errs := r.send(start); code != 0 || errs != "" || !strings.Contains(out, `"systemMessage":"SE `+releases.This) {
		t.Errorf("SessionStart: exit %d, stdout %q, stderr %q; want exit 0 and the notice that names SE", code, out, errs)
	}
	select {
	case e := <-r.got:
		if e != "start" {
			t.Errorf("the watcher got %q; want start", e)
		}
	case <-time.After(2 * time.Second): // hang safety: the write never came
		t.Errorf("the watcher of session/events got no write")
	}
	if code, out, errs := cost.AtMostCommand(t, "one forwarded PreToolUse", 5*time.Millisecond, r.cmd(r.pre("git status"))); code != 0 || out != "" || errs != "" {
		t.Errorf("git status through the forwarder: exit %d, stdout %q, stderr %q; want a silent pass", code, out, errs)
	}
}

// R-1 (card, SE_REAL=1): Claude Code loads SE's generated plugin hooks and reports no SE entry as invalid, skipped
// or ignored. Skipped with a note where no claude program is on the PATH.
func TestRealClaudeAcceptsHooks(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real harness: SE_REAL=1")
	}
	claude, err := exec.LookPath("claude")
	if err != nil {
		t.Skip("no claude program on the PATH: R-1 not run")
	}
	reg, err := resolve.Default()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	out, err := plugin.Generate(plugin.Input{Tools: reg.Tools(), Version: releases.This, Install: dir,
		Door: plugin.Door{Port: localdoor.First, Token: strings.Repeat("ab", 32)}, Hooks: resolve.BuiltinTable().Hooks})
	if err != nil {
		t.Fatal(err)
	}
	for p, b := range out {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, "plugin", p)), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "plugin", p), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	debug := filepath.Join(dir, "debug.log")
	c := exec.Command(claude, "-p", "Reply with the word ok.", "--plugin-dir", filepath.Join(dir, "plugin"),
		"--debug-file", debug, "--debug", "hooks,plugins")
	c.Dir = dir
	if b, err := c.CombinedOutput(); err != nil {
		t.Fatalf("claude -p: %v\n%s", err, b)
	}
	log, err := os.ReadFile(debug)
	if err != nil {
		t.Fatalf("no debug file: %v", err)
	}
	if p := os.Getenv("SE_KEEP_LOG"); p != "" {
		_ = os.WriteFile(p, log, 0o600)
	}
	for _, l := range strings.Split(string(log), "\n") {
		low := strings.ToLower(l)
		ours := strings.Contains(l, "plugin se ") || strings.Contains(l, "plugin se@") || strings.Contains(l, "plugin: se") ||
			strings.Contains(l, filepath.Join(dir, "plugin"))
		if ours && (strings.Contains(low, "invalid") || strings.Contains(low, "skipping") || strings.Contains(low, "ignored")) {
			t.Errorf("claude's debug output on SE's plugin: %s", l)
		}
	}
	if !strings.Contains(string(log), "HTTP hook POST") { // no daemon listens: the post fails and the call passes
		t.Errorf("no HTTP hook of SE ran; the debug output:\n%s", log)
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

// realRig is the built se and se-hook with a real daemon in a runtime folder of the test (SE_HUB_DIR): its door
// takes a random port and writes hook.json there. The daemon starts the sentinel as the responder of guard/check
// (PS3.7); the test process holds a watcher of session/events.
type realRig struct {
	t         *testing.T
	bin, proj string
	exe       string
	env       []string
	door      localdoor.Config
	got       chan string
	daemon    hub.Real // the daemon's machine: its standing file names its pid
	client    *hub.Bus // the test's own connection: a workspace client, which holds the hub up
}

// release closes the test's own connection, so that only the harness's events hold the daemon up (HUB1.11).
func (r *realRig) release() { r.client.Close() }

// alive says whether the daemon of the rig still runs: its standing file is there.
func (r *realRig) alive() bool {
	_, err := r.daemon.Standing()
	return err == nil
}

func newRealRig(t *testing.T) *realRig {
	t.Helper()
	if os.Getenv("SE_HUB_OFF") == "1" {
		t.Skip("a real hub: not with the hub off (SE_HUB_OFF=1)")
	}
	tmp := t.TempDir()
	bin, run, proj := filepath.Join(tmp, "bin"), filepath.Join(tmp, "run"), filepath.Join(tmp, "proj")
	for _, d := range []string{bin, run, proj} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if git, err := exec.LookPath("git"); err == nil { // a sealed run has no git: there se.yaml alone makes the project
		if out, err := exec.Command(git, "init", "-q", "-b", "main", proj).CombinedOutput(); err != nil {
			t.Fatalf("git init: %v\n%s", err, out)
		}
	} else if err := os.Mkdir(filepath.Join(proj, ".git"), 0o700); err != nil { // a write from outside finds the repository by it
		t.Fatal(err)
	}
	proj = vcs.Top(proj)                                                                                            // the workspace is of the path that Git gives: Windows has a short form (RUNNER~1) too
	if err := os.WriteFile(filepath.Join(proj, "se.yaml"), []byte("project:\n  name: proj\n"), 0o600); err != nil { // an SE project
		t.Fatal(err)
	}
	exe := ""
	if strings.HasSuffix(os.Args[0], ".exe") {
		exe = ".exe"
	}
	for _, p := range []string{"se", "se-hook"} {
		out, err := exec.Command("go", "build", "-o", filepath.Join(bin, p+exe), "se/cmd/"+p).CombinedOutput()
		if err != nil {
			t.Fatalf("go build %s: %v\n%s", p, err, out)
		}
	}
	// a config folder of its own: where the developer's holds SE's plugin, the status bar shows and the start says nothing
	env := append(os.Environ(), hub.DirEnv+"="+run, "CLAUDE_CODE_ENTRYPOINT=remote", "CLAUDE_CONFIG_DIR="+filepath.Join(tmp, "claude"))
	se := filepath.Join(bin, "se"+exe)
	m := hub.Real{Dir: run, Exe: se, Args: []string{"hub"}, Env: env,
		Doors: hub.Doors{Files: files.Private, Process: programs.Process{}, Clock: clock.Real{}, Runs: programs.StampOf(se)}}
	b, err := hub.Open(m, clock.Real{}, hub.Workspace(proj), fakehub.Contracts(t), hub.Options{})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() {
		b.Close()
		if st, err := m.Standing(); err == nil {
			real.StopHub(st.Pid)
		}
	})
	got := make(chan string, 4)
	learn, err := b.Port("learn")
	if err != nil {
		t.Fatal(err)
	}
	stop, err := learn.Watch(bridgehead.EventsName, func(v sio.Value) {
		for _, m := range v.Messages {
			got <- m.(*msg.Session).Event
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	var c localdoor.Config
	end := time.Now().Add(5 * time.Second) // the daemon writes hook.json once its door listens
	for {
		bs, err := os.ReadFile(filepath.Join(run, "hook.json"))
		if c, err = localdoor.Decode(bs); err == nil || time.Now().After(end) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if c.Port == 0 {
		t.Fatal("the daemon wrote no hook.json in its runtime folder")
	}
	return &realRig{t: t, bin: bin, proj: proj, exe: exe, env: env, door: c, got: got, daemon: m, client: b}
}

// http posts the event in to the daemon's door as Claude Code's HTTP hook does, with the time that the plugin gives the
// event, and gives the answer.
func (r *realRig) http(in []byte) string {
	req, _ := http.NewRequest(http.MethodPost, "http://127.0.0.1:"+itoa(r.door.Port)+"/hook/claude", bytes.NewReader(in))
	req.Header.Set("Authorization", "Bearer "+r.door.Token)
	req.Header.Set("Content-Type", "application/json")
	res, err := (&http.Client{Timeout: localdoor.Wait(localdoor.Event(in)), Transport: &http.Transport{Proxy: nil}}).Do(req)
	if err != nil {
		r.t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 {
		r.t.Fatalf("HTTP %d: %s", res.StatusCode, b)
	}
	return string(b)
}

// cmd gives the se-hook program with the event in on standard input.
func (r *realRig) cmd(in []byte) *exec.Cmd {
	c := exec.Command(filepath.Join(r.bin, "se-hook"+r.exe), "--harness", "claude")
	c.Dir, c.Env, c.Stdin = r.proj, r.env, bytes.NewReader(in)
	return c
}

// send runs se-hook once with the event in and gives its exit code and output.
func (r *realRig) send(in []byte) (int, string, string) {
	c := r.cmd(in)
	var out, errs bytes.Buffer
	c.Stdout, c.Stderr = &out, &errs
	err := c.Run()
	code := 0
	if e, ok := err.(*exec.ExitError); ok {
		code = e.ExitCode()
	} else if err != nil {
		r.t.Fatal(err)
	}
	return code, out.String(), errs.String()
}

// pre gives the PreToolUse event of a shell call of line in the rig's project.
func (r *realRig) pre(line string) []byte {
	in, _ := json.Marshal(map[string]any{"session_id": "s-1", "cwd": r.proj, "hook_event_name": "PreToolUse",
		"tool_name": "Bash", "tool_input": map[string]any{"command": line}})
	return in
}
