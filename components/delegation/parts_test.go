package delegation

import (
	"bytes"
	"context"
	"os"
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

// fileOn files one work issue on the hub through a gate that checks nothing.
func fileOn(t *testing.T, hub *fakeHub, title string, words ...string) (int, string, string) {
	t.Helper()
	base := t.TempDir()
	body := base + "/body.md"
	if err := os.WriteFile(body, []byte("## Goal\n\nIt is "+title+".\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	env := Env{SE: "../..", Door: hub, Gate: &fakeGate{}, Stdout: &stdout, Stderr: &stderr, Getenv: func(string) string { return "" },
		Now: func() time.Time { return hubNow }}
	code := Run(context.Background(), env, "file", append([]string{"--worktree", base, "--repo", "alice/se", "--title", title, "--body-file", body}, words...))
	return code, stdout.String(), stderr.String()
}

func commentsOn(hub *fakeHub) int {
	n := 0
	for _, i := range hub.issues {
		n += len(i.comments)
	}
	return n
}

// Requirement 1: every new feature is its own issue, never attached to another on its part.
func TestTwoFeaturesOnOnePartAreTwoIssuesWithNoAttachComment(t *testing.T) {
	hub := newFakeHub(func() time.Time { return hubNow })
	hub.labels["part:queue"] = "the work queue"
	for _, title := range []string{"queue-pull", "queue-sweep"} {
		if code, out, errs := fileOn(t, hub, title, "--part", "queue"); code != 0 || !strings.HasPrefix(out, "Filed work issue") {
			t.Fatalf("file %s: %d %q %q", title, code, out, errs)
		}
	}
	if len(hub.issues) != 2 || commentsOn(hub) != 0 {
		t.Fatalf("filed %d issues with %d comments, want 2 and none", len(hub.issues), commentsOn(hub))
	}
	for _, i := range hub.issues {
		if !i.has("part:queue") || i.has(FixLabel) || !i.has("ready") {
			t.Fatalf("#%d is labelled %v", i.number, i.labels)
		}
	}
}

// Requirement 10 of the comment: --part is required and names an existing part; --fix labels a fix.
func TestFilingRefusesAMissingOrUnknownPartAndLabelsAFix(t *testing.T) {
	hub := newFakeHub(func() time.Time { return hubNow })
	hub.labels["part:queue"] = "the work queue"
	if code, _, errs := fileOn(t, hub, "no-part"); code != 1 || !strings.Contains(errs, "give --part <name>") ||
		!strings.Contains(errs, `work_tickets.py part list --worktree <checkout> [--repo <repo>]`) ||
		!strings.Contains(errs, `work_tickets.py part add <name> --says "<what it is>" --worktree <checkout> [--repo <repo>]`) {
		t.Fatalf("without --part: %d %q", code, errs)
	}
	if code, _, errs := fileOn(t, hub, "odd-part", "--part", "nonesuch"); code != 1 || !strings.Contains(errs, "has no part nonesuch (its parts: queue)") {
		t.Fatalf("an unknown part: %d %q", code, errs)
	}
	if code, _, errs := fileOn(t, hub, "two-parts", "--part", "queue", "--label", "part:other"); code != 1 || !strings.Contains(errs, "names a part; give it as --part") {
		t.Fatalf("a second part: %d %q", code, errs)
	}
	if len(hub.issues) != 0 {
		t.Fatalf("a refused filing filed %d issues", len(hub.issues))
	}
	if code, _, errs := fileOn(t, hub, "queue-crash", "--part", "queue", "--fix"); code != 0 {
		t.Fatalf("a fix: %d %q", code, errs)
	}
	for _, i := range hub.issues {
		if !i.has("part:queue") || !i.has(FixLabel) {
			t.Fatalf("the fix is labelled %v", i.labels)
		}
	}
}

// Requirement 2: --blocked-by makes the native link, and the body names no blocker.
func TestBlockedByMakesTheNativeLinkAndNoBodyText(t *testing.T) {
	hub := newFakeHub(func() time.Time { return hubNow })
	hub.issue(1, "queue-pull", "queue", 0)
	if code, out, errs := fileOn(t, hub, "queue-sweep", "--part", "queue", "--blocked-by", "1"); code != 0 {
		t.Fatalf("file: %d %q %q", code, out, errs)
	}
	filed := hub.issues[2]
	if filed == nil || len(filed.blockers) != 1 || filed.blockers[0] != 1 {
		t.Fatalf("filed %v", filed)
	}
	if strings.Contains(filed.body, "#1") || strings.Contains(filed.body, "Blocked by") || !filed.has("ready") {
		t.Fatalf("the body or labels name the blocker: %q %v", filed.body, filed.labels)
	}
}

// Requirement 15: the work template has no Blocked by, and a body that brings one is refused,
// naming --blocked-by, as the native link is the one record of a blocker.
func TestAWorkBodyWithABlockedBySectionIsRefusedNamingTheNativeLink(t *testing.T) {
	hub := newFakeHub(func() time.Time { return hubNow })
	hub.labels["part:queue"] = "the work queue"
	base := t.TempDir()
	body := base + "/body.md"
	if err := os.WriteFile(body, []byte("## Goal\n\nIt works.\n\n## Blocked by\n\n#1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	env := Env{SE: "../..", Door: hub, Gate: &fakeGate{}, Stdout: &stdout, Stderr: &stderr, Getenv: func(string) string { return "" }}
	code := Run(context.Background(), env, "file", []string{"--worktree", base, "--repo", "alice/se", "--title", "old-shape", "--body-file", body, "--part", "queue"})
	if code != 1 || !strings.Contains(stderr.String(), "give --blocked-by <n> for each blocker") || len(hub.issues) != 0 {
		t.Fatalf("file: %d %q, %d issues", code, stderr.String(), len(hub.issues))
	}
	work, err := os.ReadFile("../../templates/work.md")
	if err != nil || strings.Contains(string(work), "blocked_by") || strings.Contains(string(work), "## Blocked by") {
		t.Fatalf("the work template still holds its Blocked by (%v)", err)
	}
}
