package harness

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The records are Claude Code 2.1's own: a call whose HTTP hook found no daemon, and one whose hook timed out.
const (
	refused  = `{"parentUuid":"487d3d61-7adb-4950-b4b2-1a5c7b4e2b29","isSidechain":false,"attachment":{"type":"hook_non_blocking_error","hookName":"PreToolUse:Bash","toolUseID":"toolu_x1","hookEvent":"PreToolUse","stderr":"connect ECONNREFUSED 127.0.0.1:27999","stdout":"","exitCode":0},"type":"attachment","uuid":"07b15153-917a-4dd4-81b0-ef299e7e0a2f","timestamp":"2026-12-22T00:20:52.601Z","userType":"external","entrypoint":"sdk-cli","cwd":"/work/proj","sessionId":"2ebe4f1f-98de-4ca4-a4c5-7e2efa6ba483","version":"2.1.354"}`
	timedOut = `{"parentUuid":"d7daa052-4ba7-48db-9bcc-6681cea2e390","isSidechain":false,"attachment":{"type":"hook_cancelled","hookName":"PreToolUse:Bash","toolUseID":"toolu_x1","hookEvent":"PreToolUse","command":"http://127.0.0.1:27998/hook/claude","timedOut":true,"timeoutMs":2000},"type":"attachment","uuid":"2439b622-457f-4a89-91e1-4ee8fb7913ac","timestamp":"2026-12-22T00:28:49.945Z","userType":"external","entrypoint":"sdk-cli","cwd":"/work/proj","sessionId":"f4571100-97e1-40a6-a347-04d675ea2d30","version":"2.1.354"}`
)

// Unanswered counts the calls SE's door did not answer, from an offset on, and leaves an incomplete line for the
// next read. An answered call, another hook's error, another event and a text that quotes a record do not count.
func TestUnanswered(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.jsonl")
	text := strings.Join([]string{
		`{"type":"assistant","message":{"content":[]}}`,
		refused,
		`{"type":"attachment","attachment":{"type":"hook_success","hookEvent":"PreToolUse","command":"http hook","exitCode":200}}`,
		strings.Replace(refused, "connect ECONNREFUSED 127.0.0.1:27999", "npm: not found", 1),
		strings.Replace(refused, `"hookEvent":"PreToolUse"`, `"hookEvent":"PostToolUse"`, 1),
		strings.Replace(timedOut, `"timedOut":true`, `"timedOut":false`, 1),
		strings.Replace(timedOut, "/hook/claude", "/mine", 1),
		`{"type":"user","message":{"content":"{\"attachment\":{\"type\":\"hook_non_blocking_error\"}}"}}`,
		timedOut,
	}, "\n") + "\n"
	write := func(s string) {
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(text + refused[:40])
	n, next, err := Unanswered(p, 0)
	if n != 2 || next != int64(len(text)) || err != nil {
		t.Fatalf("%d, next %d, %v; want 2, next %d", n, next, err, len(text))
	}
	write(text + refused + "\n")
	if n, _, err := Unanswered(p, next); n != 1 || err != nil {
		t.Errorf("the next read: %d, %v; want 1", n, err)
	}
	if _, next, err := Unanswered(p+"x", 7); err == nil || next != 7 {
		t.Errorf("no file: next %d, %v; want 7 and an error", next, err)
	}
}
