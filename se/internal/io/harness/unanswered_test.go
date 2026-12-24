package harness

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"se/internal/io/localdoor"
)

// The records are Claude Code 2.1's own: a call whose HTTP hook found no daemon, and one whose hook timed out.
const (
	refused  = `{"parentUuid":"487d3d61-7adb-4950-b4b2-1a5c7b4e2b29","isSidechain":false,"attachment":{"type":"hook_non_blocking_error","hookName":"PreToolUse:Bash","toolUseID":"toolu_x1","hookEvent":"PreToolUse","stderr":"connect ECONNREFUSED 127.0.0.1:27999","stdout":"","exitCode":0},"type":"attachment","uuid":"07b15153-917a-4dd4-81b0-ef299e7e0a2f","timestamp":"2026-12-22T00:20:52.601Z","userType":"external","entrypoint":"sdk-cli","cwd":"/work/proj","sessionId":"2ebe4f1f-98de-4ca4-a4c5-7e2efa6ba483","version":"2.1.354"}`
	timedOut = `{"parentUuid":"d7daa052-4ba7-48db-9bcc-6681cea2e390","isSidechain":false,"attachment":{"type":"hook_cancelled","hookName":"PreToolUse:Bash","toolUseID":"toolu_x1","hookEvent":"PreToolUse","command":"http://127.0.0.1:27998/hook/claude","timedOut":true,"timeoutMs":2000},"type":"attachment","uuid":"2439b622-457f-4a89-91e1-4ee8fb7913ac","timestamp":"2026-12-22T00:28:49.945Z","userType":"external","entrypoint":"sdk-cli","cwd":"/work/proj","sessionId":"f4571100-97e1-40a6-a347-04d675ea2d30","version":"2.1.354"}`
)

// Unanswered counts the calls SE's door did not answer, from an offset on, and leaves an incomplete line for the
// next read; an edit whose end SE did not hear of gives its file. An answered call, another hook's error, another event and a text that quotes a record do not count.
func TestUnanswered(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.jsonl")
	edit := strings.NewReplacer("PreToolUse", "PostToolUse", "toolu_x1", "toolu_x2").Replace(refused)
	text := strings.Join([]string{
		`{"type":"assistant","message":{"content":[]}}`,
		refused,
		`{"type":"attachment","attachment":{"type":"hook_success","hookEvent":"PreToolUse","command":"http hook","exitCode":200}}`,
		strings.Replace(refused, "connect ECONNREFUSED 127.0.0.1:27999", "npm: not found", 1),
		strings.Replace(refused, "127.0.0.1:27999", "192.0.2.1:80", 1), // an HTTP hook of the person
		`{"type":"assistant","message":{"role":"assistant","content":[{"type":"text","text":"now"},{"type":"tool_use","id":"toolu_x2","name":"Edit","input":{"file_path":"/work/proj/a.md","old_string":"a","new_string":"b"}}]}}`,
		edit, edit, strings.Replace(edit, "toolu_x2", "toolu_x9", 1), // no line says what the last call did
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
	n, edited, next, err := Unanswered(p, 0)
	if n != 2 || !slices.Equal(edited, []string{"/work/proj/a.md"}) || next != int64(len(text)) || err != nil {
		t.Fatalf("%d, edited %q, next %d, %v; want 2, a.md once, next %d", n, edited, next, err, len(text))
	}
	// The hub that ends while it holds the call, or refuses it: the record then names no address, or gives the status.
	write(text)
	if n, edited, _, err := Unanswered(p, next); n != 0 || len(edited) != 0 || err != nil {
		t.Errorf("nothing new: %d, %q, %v; want none", n, edited, err)
	}
	for said, code := range map[string]string{"read ECONNRESET": "0", "write EPIPE": "0", "socket hang up": "0", "HTTP 413 from http://127.0.0.1:27999/hook/claude": "413"} {
		// the call stands before what is read now
		write(text + strings.NewReplacer("connect ECONNREFUSED 127.0.0.1:27999", said, `"exitCode":0`, `"exitCode":`+code).Replace(edit) + "\n")
		if _, edited, _, err := Unanswered(p, next); !slices.Equal(edited, []string{"/work/proj/a.md"}) || err != nil {
			t.Errorf("%s: edited %q, %v; want a.md", said, edited, err)
		}
	}
	write(text + strings.NewReplacer("connect ECONNREFUSED 127.0.0.1:27999", "read ECONNRESET", `"exitCode":0`, `"exitCode":1`).Replace(edit) + "\n")
	if _, edited, _, _ := Unanswered(p, next); len(edited) != 0 {
		t.Errorf("a program of the person that says so: edited %q; want none", edited)
	}
	word := strings.Replace(`{"type":"attachment","attachment":{"type":"hook_success","hookEvent":"PreToolUse","command":"http hook","exitCode":200,"stdout":"{\"systemMessage\":\"WORD\"}"}}`, "WORD", localdoor.Nobody, 1)
	write(text + word + "\n") // the hub said that nobody checked it
	if n, _, _, err := Unanswered(p, next); n != 1 || err != nil {
		t.Errorf("the word of the hub: %d, %v; want 1", n, err)
	}
	write(text + refused + "\n")
	if n, _, _, err := Unanswered(p, next); n != 1 || err != nil {
		t.Errorf("the next read: %d, %v; want 1", n, err)
	}
	if _, _, next, err := Unanswered(p+"x", 7); err == nil || next != 7 {
		t.Errorf("no file: next %d, %v; want 7 and an error", next, err)
	}
}

// The transcript of a long session has hundreds of megabytes. The count holds no more of it than a line.
func TestUnansweredHoldsNoTranscript(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.jsonl")
	line := `{"type":"user","message":{"content":"` + strings.Repeat("words ", 1<<14) + `"}}` + "\n"
	if err := os.WriteFile(p, []byte(strings.Repeat(line, 200)+refused+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var was, is runtime.MemStats
	runtime.ReadMemStats(&was)
	n, _, next, err := Unanswered(p, 0)
	runtime.ReadMemStats(&is)
	if mb := (is.TotalAlloc - was.TotalAlloc) >> 20; n != 1 || next < 16<<20 || err != nil || mb > 2 {
		t.Errorf("%d calls, next %d, %v, with %d MB; want 1 call, with 2 MB at most", n, next, err, mb)
	}
}
