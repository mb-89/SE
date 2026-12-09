package learn

import (
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
)

// C11, F21: when the agent ends, one line per step in .se/step.log: the step, its start and end, the shell commands
// and the tokens (input plus output) of the transcript since the last line; none when nothing new happened.
func TestStepLog(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Default()})
	h := harness.NewFake(nil)
	x := sio.IO{Files: tree, Harness: h}
	use := func(ts, cmd, usage string) string {
		return `{"type":"assistant","timestamp":"` + ts + `","message":{"role":"assistant"` + usage +
			`,"content":[{"type":"tool_use","name":"Bash","input":{"command":"` + cmd + `"}}]}}`
	}
	h.Chats["c1"] = []string{
		use("2026-12-08T10:01:00Z", "go vet ./...", `,"usage":{"input_tokens":1200,"output_tokens":34}`),
		`not JSON`,
		`{"type":"user","timestamp":"2026-12-08T10:01:30Z","message":{"role":"user","content":"go on"}}`,
		use("2026-12-08T10:02:00Z", "go build ./...", ""),
	}
	if a := StepLog(x, sio.Event{Chat: "c1"}, "6.1"); a.Kind != cli.Done || a.Result != "" {
		t.Fatalf("%+v", a)
	}
	want := "# format: step-log/1\n6.1\t2026-12-08T10:01:00Z\t2026-12-08T10:02:00Z\tgo vet ./...; go build ./...\ttokens 1234\n"
	if b, _ := tree.Read(stepLogPath); string(b) != want {
		t.Fatalf("got %q", b)
	}
	StepLog(x, sio.Event{Chat: "c1"}, "6.1") // nothing new
	h.Chats["c1"] = append(h.Chats["c1"], use("2026-12-08T10:05:00Z", "git status", ""))
	StepLog(x, sio.Event{Chat: "c1"}, "")
	b, _ := tree.Read(stepLogPath)
	if !strings.HasSuffix(string(b), "\n-\t2026-12-08T10:05:00Z\t2026-12-08T10:05:00Z\tgit status\n") || strings.Count(string(b), "\n") != 3 {
		t.Fatalf("got %q", b)
	}
	if a := StepLog(x, sio.Event{Chat: "none"}, ""); a.Kind != cli.Done || len(a.Warnings) != 1 {
		t.Fatalf("no transcript: %+v", a)
	}
}

// C31 use 1: the retro's "most time" is the step with the most time in the step log since the last retro.
func TestMostTime(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Default()})
	x := sio.IO{Files: tree}
	if got := mostTime(x, time.Time{}); got != "most time: no step logged" {
		t.Errorf("no log: %q", got)
	}
	_ = tree.Seed(stepLogPath, []byte("# format: step-log/1\n"+
		"6.1\t2026-12-08T10:00:00Z\t2026-12-08T10:03:00Z\tgo vet\n"+
		"-\t2026-12-08T10:03:00Z\t2026-12-08T10:04:00Z\tls\ttokens 5\n"+
		"6.1\t2026-12-08T10:04:00Z\t2026-12-08T10:05:00Z\t\n"))
	if got := mostTime(x, time.Time{}); got != "most time: 6.1 (80 %)" {
		t.Errorf("got %q", got)
	}
}
