package delegation

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"
)

var hubNow = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

// runIssues runs one issues command against the hub: its exit code, stdout and stderr.
func runIssues(t *testing.T, hub *fakeHub, command string, words ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	env := Env{SE: "../..", Door: hub, Stdout: &stdout, Stderr: &stderr, Getenv: func(string) string { return "" },
		Now: func() time.Time { return hubNow }}
	code := Run(context.Background(), env, command, append(words, "--worktree", t.TempDir(), "--repo", "alice/se"))
	return code, stdout.String(), stderr.String()
}

func TestAPartIsALabelWithItsDescriptionAddedOnceAndListed(t *testing.T) {
	hub := newFakeHub(func() time.Time { return hubNow })
	code, out, errs := runIssues(t, hub, "part add", "queue", "--says", "the work queue and its commands")
	if code != 0 || !strings.Contains(out, "Added part queue") || hub.labels["part:queue"] != "the work queue and its commands" {
		t.Fatalf("part add: %d %q %q, labels %v", code, out, errs, hub.labels)
	}
	if code, _, errs := runIssues(t, hub, "part add", "queue", "--says", "again"); code != 1 || !strings.Contains(errs, "has the part queue already") {
		t.Fatalf("a second add: %d %q", code, errs)
	}
	for _, bad := range []string{"Queue", "two words", "x--y"} {
		if code, _, errs := runIssues(t, hub, "part add", bad, "--says", "x"); code != 1 || !strings.Contains(errs, "is no part name") {
			t.Fatalf("part add %q: %d %q", bad, code, errs)
		}
	}
	if code, _, errs := runIssues(t, hub, "part add", "long", "--says", strings.Repeat("x", 101)); code != 1 || !strings.Contains(errs, "at most 100") {
		t.Fatalf("a long description: %d %q", code, errs)
	}
	code, out, _ = runIssues(t, hub, "part list")
	if code != 0 || out != "queue: the work queue and its commands\n" {
		t.Fatalf("part list: %d %q", code, out)
	}
}
