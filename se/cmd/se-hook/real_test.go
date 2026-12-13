package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/msg"
)

// R1 (SE_REAL=1, the card's budget): the built se-hook program answers a PreToolUse through a real hub in under
// 50 ms per call, its own start included. The test process holds the guard/check responder; se-hook joins the hub
// that the test started with the built se program.
func TestRealHookTime(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real hub and the built programs: SE_REAL=1")
	}
	const budget, n = 50 * time.Millisecond, 20
	tmp := t.TempDir()
	bin, run, proj := filepath.Join(tmp, "bin"), filepath.Join(tmp, "run"), filepath.Join(tmp, "proj")
	for _, d := range []string{bin, run, proj} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	exe := "" // ".exe" where programs carry it, as the test binary does
	if strings.HasSuffix(os.Args[0], ".exe") {
		exe = ".exe"
	}
	for _, p := range []string{"se", "se-hook"} {
		out, err := exec.Command("go", "build", "-o", filepath.Join(bin, p+exe), "se/cmd/"+p).CombinedOutput()
		if err != nil {
			t.Fatalf("go build %s: %v\n%s", p, err, out)
		}
	}
	env := append(os.Environ(), hub.DirEnv+"="+run)
	m := hub.Real{Dir: run, Exe: filepath.Join(bin, "se"+exe), Args: []string{"hub"}, Env: env}
	b, err := hub.Open(m, clock.Real{}, hub.Workspace(proj), hub.Embedded(), hub.Options{})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() {
		b.Close()
		if st, err := m.Standing(); err == nil {
			if p, err := os.FindProcess(st.Pid); err == nil {
				_ = p.Kill()
			}
		}
	})
	p, err := b.Port("process")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Answer(guardName, func(ask msg.Message) ([]msg.Message, error) {
		a := ask.(*msg.Action)
		if strings.Contains(strings.Join(a.Args, " "), "--force") {
			return []msg.Message{&msg.Verdict{Cause: "a force push", Expectation: "no force push", Remedy: "push a branch", Reason: "history"}}, nil
		}
		return []msg.Message{allow()}, nil
	}); err != nil {
		t.Fatal(err)
	}
	got := make(chan string, 4)
	learn, err := b.Port("learn") // a reader of session/events
	if err != nil {
		t.Fatal(err)
	}
	stop, err := learn.Watch(eventsName, func(v sio.Value) {
		for _, m := range v.Messages {
			got <- m.(*msg.Session).Event
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	send := func(in []byte) (int, string, string, time.Duration) {
		c := exec.Command(filepath.Join(bin, "se-hook"+exe))
		c.Dir, c.Env, c.Stdin = proj, env, bytes.NewReader(in)
		var out, errs bytes.Buffer
		c.Stdout, c.Stderr = &out, &errs
		t0 := time.Now()
		err := c.Run()
		took := time.Since(t0)
		code := 0
		if e, ok := err.(*exec.ExitError); ok {
			code = e.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		return code, out.String(), errs.String(), took
	}
	call := func(line string) (int, string, string, time.Duration) {
		in, _ := json.Marshal(map[string]any{"session_id": "s-1", "cwd": proj, "hook_event_name": "PreToolUse",
			"tool_name": "Bash", "tool_input": map[string]any{"command": line}})
		return send(in)
	}
	if code, out, errs, _ := send([]byte(`{"session_id":"s-1","hook_event_name":"SessionStart","source":"startup"}`)); code != 0 || out != "" || errs != "" {
		t.Errorf("SessionStart: exit %d, stdout %q, stderr %q; want a silent write", code, out, errs)
	}
	select {
	case e := <-got:
		if e != "start" {
			t.Errorf("the watcher got %q; want start", e)
		}
	case <-time.After(2 * time.Second):
		t.Errorf("the watcher of session/events got no write of the ended se-hook")
	}
	call("git status") // the first call warms the file cache
	var total time.Duration
	for range n {
		code, out, errs, took := call("git status")
		if code != 0 || out != "" || errs != "" {
			t.Fatalf("git status: exit %d, stdout %q, stderr %q; want a silent pass", code, out, errs)
		}
		total += took
	}
	per := total / n
	t.Logf("se-hook with a real hub: %v per call (budget %v)", per, budget)
	if per > budget {
		t.Errorf("a call took %v; want at most %v", per, budget)
	}
	if code, _, errs, _ := call("git push --force origin main"); code != 2 || !strings.Contains(errs, "push a branch") {
		t.Errorf("a refused call: exit %d, stderr %q; want exit 2 with the remedy", code, errs)
	}
}
