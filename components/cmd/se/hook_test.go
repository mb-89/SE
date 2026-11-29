package main

import "testing"

// kern's own hook, run in this process: where no core runs it fails open, and a stop no command
// answers says so with the exit code the session hook falls back on.
func TestKernsHookRunsInProcessAndFailsOpenWithoutACore(t *testing.T) {
	root := t.TempDir()
	kern := kernHook("se")
	if out, code := kern(root, "PostToolUse", []byte(`{"session_id":"s1"}`), false); out != "" || code != 0 {
		t.Fatalf("PostToolUse without a core: %q %d", out, code)
	}
	if out, code := kern(root, "Stop", []byte(`{"session_id":"s1"}`), true); out != "" || code != 3 {
		t.Fatalf("Stop without a core: %q %d", out, code)
	}
}
