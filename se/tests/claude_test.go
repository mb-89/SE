//go:build !windows

package tests

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// An agent run ends at its answer: the result event stops the harness and its background job; the time is the
// time to the answer, the transcript what came until then.
func TestClaudeStopsAtAnswer(t *testing.T) {
	dir := t.TempDir()
	pidFile := filepath.Join(dir, "bg.pid")
	script := "#!/bin/sh\nsleep 30 &\necho $! > " + pidFile + "\n" +
		`echo '{"type":"assistant"}'` + "\n" + `echo '{"type":"result","is_error":false,"result":"DONE"}'` + "\n" +
		`echo '{"type":"after"}'` + "\nwait\n"
	fake := filepath.Join(dir, "claude")
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SE_CLAUDE", fake)
	start := time.Now()
	out, _, code, answered, err := claude(dir, []string{"PATH=/usr/bin:/bin"}, nil, "", time.Minute)
	if err != nil || code != 0 || finalText(out) != "DONE" || strings.Contains(out, "after") {
		t.Fatalf("%q %d %v", out, code, err)
	}
	if answered <= 0 || answered > 5*time.Second || time.Since(start) > 15*time.Second {
		t.Fatalf("answered %v, returned after %v", answered, time.Since(start))
	}
	b, _ := os.ReadFile(pidFile)
	pid, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	time.Sleep(100 * time.Millisecond)
	stat, _ := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat") // a zombie (Z) has ended
	if pid == 0 || syscall.Kill(pid, 0) == nil && !strings.Contains(string(stat), ") Z ") {
		t.Fatalf("the background job %d still runs", pid)
	}
}

// An agent run picks the SE agent when SE is installed in the scratch home, and only then.
func TestAgentArgs(t *testing.T) {
	home := t.TempDir()
	if a := agentArgs(home, "hi", "", 3, nil, false); strings.Contains(strings.Join(a, " "), "--agent") {
		t.Fatalf("no SE: %q", a)
	}
	_ = os.MkdirAll(filepath.Join(home, ".claude", "skills", "se", "agents"), 0o755)
	_ = os.WriteFile(filepath.Join(home, ".claude", "skills", "se", "agents", "se.md"), []byte("x"), 0o644)
	a := strings.Join(agentArgs(home, "hi", "", 3, []string{"Write", "Bash(se:*)"}, false), " ")
	if a != "--agent se:se -p hi --max-turns 3 --output-format stream-json --verbose --allowedTools Write,Bash(se:*)" {
		t.Fatalf("%q", a)
	}
	// CR-13 #835: an agent step that names a model passes it to the harness.
	if a := strings.Join(agentArgs(home, "hi", "sonnet", 3, nil, false), " "); a != "--agent se:se -p hi --model sonnet --max-turns 3 --output-format stream-json --verbose" {
		t.Fatalf("model: %q", a)
	}
	// The person's next message goes into the session of the step before it.
	if a := strings.Join(agentArgs(home, "yes", "", 3, nil, true), " "); a != "--agent se:se --continue -p yes --max-turns 3 --output-format stream-json --verbose" {
		t.Fatalf("goes on: %q", a)
	}
}
