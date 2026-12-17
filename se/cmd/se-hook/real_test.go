package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"se/internal/testkit/fakehub"
	"strings"
	"testing"
	"time"

	"se/internal/agent/hookclient"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/io/releases"
	"se/internal/msg"
	"se/internal/testkit/cost"
)

// R1 (SE_REAL=1, the card's budget): the built se-hook program answers a PreToolUse through a real hub at a cost
// of at most 50 ms per call, its own start included, counted in instructions under Cachegrind (the hub is another
// process and is not counted). The test process holds the guard/check responder; se-hook joins the hub that the
// test started with the built se program. The wall time is in overhaul_test.go.
func TestRealHookTime(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real hub and the built programs: SE_REAL=1")
	}
	const budget, n = 50 * time.Millisecond, 20
	r := newRealRig(t)
	// The rig's session is no terminal (AB1.3): the start names SE in the first message.
	if code, out, errs := r.send([]byte(`{"session_id":"s-1","hook_event_name":"SessionStart","source":"startup"}`)); code != 0 || errs != "" ||
		!strings.Contains(out, `"systemMessage":"SE `+releases.This) {
		t.Errorf("SessionStart: exit %d, stdout %q, stderr %q; want exit 0 and the notice that names SE", code, out, errs)
	}
	select {
	case e := <-r.got:
		if e != "start" {
			t.Errorf("the watcher got %q; want start", e)
		}
	case <-time.After(2 * time.Second): // hang safety: the write never came
		t.Errorf("the watcher of session/events got no write of the ended se-hook")
	}
	for range n {
		if code, out, errs := r.call("git status"); code != 0 || out != "" || errs != "" {
			t.Fatalf("git status: exit %d, stdout %q, stderr %q; want a silent pass", code, out, errs)
		}
	}
	if code, out, errs := cost.AtMostCommand(t, "one PreToolUse", budget, r.cmd(r.pre("git status"))); code != 0 || out != "" || errs != "" {
		t.Errorf("git status under Cachegrind: exit %d, stdout %q, stderr %q; want a silent pass", code, out, errs)
	}
	if code, _, errs := r.call("git push --force origin main"); code != 2 || !strings.Contains(errs, "push a branch") {
		t.Errorf("a refused call: exit %d, stderr %q; want exit 2 with the remedy", code, errs)
	}
}

// realRig is the built se and se-hook with a real hub, a guard/check responder that refuses a force push, and a
// watcher of session/events.
type realRig struct {
	t         *testing.T
	bin, proj string
	exe       string
	env       []string
	got       chan string
}

func newRealRig(t *testing.T) *realRig {
	t.Helper()
	if os.Getenv("SE_HUB_OFF") == "1" { // the built se-hook then uses a bus in its own process, never this hub
		t.Skip("a real hub: not with the hub off (SE_HUB_OFF=1)")
	}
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
	env := append(os.Environ(), hub.DirEnv+"="+run, "CLAUDE_CODE_ENTRYPOINT=remote")
	m := hub.Real{Dir: run, Exe: filepath.Join(bin, "se"+exe), Args: []string{"hub"}, Env: env,
		Doors: hub.Doors{Files: files.Private, Process: programs.Process{}, Clock: clock.Real{}}}
	b, err := hub.Open(m, clock.Real{}, hub.Workspace(proj), fakehub.Contracts(t), hub.Options{})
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
	if _, err := p.Answer(hookclient.GuardName, func(ask msg.Message) ([]msg.Message, error) {
		a := ask.(*msg.Action)
		if strings.Contains(strings.Join(a.Args, " "), "--force") {
			return []msg.Message{&msg.Verdict{Cause: "a force push", Expectation: "no force push", Remedy: "push a branch", Reason: "history"}}, nil
		}
		return []msg.Message{&msg.Verdict{Allow: true, Reason: "no guard objects"}}, nil
	}); err != nil {
		t.Fatal(err)
	}
	got := make(chan string, 4)
	learn, err := b.Port("learn") // a reader of session/events
	if err != nil {
		t.Fatal(err)
	}
	stop, err := learn.Watch(hookclient.EventsName, func(v sio.Value) {
		for _, m := range v.Messages {
			got <- m.(*msg.Session).Event
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	return &realRig{t: t, bin: bin, proj: proj, exe: exe, env: env, got: got}
}

// cmd gives the se-hook program with the event in on standard input.
func (r *realRig) cmd(in []byte) *exec.Cmd {
	c := exec.Command(filepath.Join(r.bin, "se-hook"+r.exe))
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

// pre gives the PreToolUse event of a shell call of line.
func (r *realRig) pre(line string) []byte {
	in, _ := json.Marshal(map[string]any{"session_id": "s-1", "cwd": r.proj, "hook_event_name": "PreToolUse",
		"tool_name": "Bash", "tool_input": map[string]any{"command": line}})
	return in
}

// call sends the PreToolUse of a shell call of line.
func (r *realRig) call(line string) (int, string, string) { return r.send(r.pre(line)) }
