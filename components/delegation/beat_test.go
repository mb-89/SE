package delegation

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// beatDoor answers the claimed issue #5's read with body and labels, and notes each body written.
type beatDoor struct {
	body    string
	labels  []string
	failing error
	reads   int
	written []string
}

func (d *beatDoor) Usable() error { return nil }
func (d *beatDoor) Call(_ context.Context, method, path string, body any, _ string) (any, error) {
	if d.failing != nil {
		return nil, d.failing
	}
	if path != "repos/owner/repo/issues/5" {
		return nil, errors.New("no such path " + path)
	}
	if method == "GET" {
		d.reads++
		labels := []any{}
		for _, l := range d.labels {
			labels = append(labels, O("name", l))
		}
		return O("number", 5, "state", "open", "body", d.body, "labels", labels), nil
	}
	d.written = append(d.written, Str(body.(*Obj).Get("body")))
	return O(), nil
}

var beatNow = time.Date(2026, 11, 23, 8, 30, 0, 0, time.UTC)

func beatBody(at *time.Time) string {
	beat := ""
	if at != nil {
		beat = beatLine(*at) + "\n"
	}
	return "<!-- se:fleet -->\n" + beat + "## Situation\n\nText.\n"
}

// beatRoot is a worktree whose intake recorded the claim of #5: its last beat and when the next is
// due.
func beatRoot(t *testing.T, last *time.Time, due time.Time) string {
	t.Helper()
	root := t.TempDir()
	beat := "none"
	if last != nil {
		beat = last.Format(beatFormat)
	}
	if err := writeBeatRecord(root, beatRecordOf{5, "git.example/owner/repo", beat, due}, ""); err != nil {
		t.Fatal(err)
	}
	return root
}

func beatRun(t *testing.T, root string, door Door, now time.Time) (int, string, string) {
	t.Helper()
	var out, errs bytes.Buffer
	code := Run(context.Background(), Env{Door: door, Now: func() time.Time { return now }, Stdout: &out, Stderr: &errs},
		"beat", []string{"--worktree", root})
	return code, out.String(), errs.String()
}

func beatRecordText(t *testing.T, root string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, ".se", "work", beatRecord))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// tests/test_work_ticket_issues.py's test_intake_records_the_claims_beat_and_beat_writes_none_before_half_the_timeout,
// its beat half (intake's record is TestIntake's): before the record's due nothing is read or
// written; after it one read, one write, the next due half the claim timeout later.
func TestBeatWritesNoneBeforeHalfTheTimeoutThenOneReadAndOneWrite(t *testing.T) {
	last := beatNow.Add(-time.Hour)
	root := beatRoot(t, &last, last.Add(6*time.Hour))
	door := &beatDoor{body: beatBody(&last), labels: []string{"work", InProgressLabel}}

	code, out, errs := beatRun(t, root, door, beatNow.Add(4*time.Hour+59*time.Minute))
	if code != 0 || out != "The beat of #5 is due at 2026-11-23T13:30Z: nothing read or written\n" || door.reads != 0 {
		t.Fatalf("an early beat exits %d, says %q%s, read %d times", code, out, errs, door.reads)
	}

	at := beatNow.Add(5 * time.Hour)
	code, out, errs = beatRun(t, root, door, at)
	if code != 0 || out != "Beat #5: <!-- se:beat 2026-11-23T13:30Z -->; the next is due at 2026-11-23T19:30Z\n" {
		t.Fatalf("the beat exits %d: %q%s", code, out, errs)
	}
	if door.reads != 1 || len(door.written) != 1 || door.written[0] != beatBody(&at) {
		t.Fatalf("the beat read %d times and wrote %q", door.reads, door.written)
	}
	if !strings.Contains(beatRecordText(t, root), "beat: 2026-11-23T13:30Z") {
		t.Fatalf("the record holds %q", beatRecordText(t, root))
	}
	if code, out, _ = beatRun(t, root, door, at); code != 0 || !strings.Contains(out, "nothing read or written") || len(door.written) != 1 {
		t.Fatalf("a second beat at once exits %d: %q, %d written", code, out, len(door.written))
	}
}

// tests/test_work_ticket_issues.py's test_beat_retries_a_failed_write_later_and_stops_once_the_claim_is_released:
// a failed read is due again 15 minutes later with its reason recorded, the hook's claim removed;
// once the claim is released, no beat is written and the record goes.
func TestBeatRetriesAFailedWriteLaterAndStopsOnceTheClaimIsReleased(t *testing.T) {
	root := beatRoot(t, nil, beatNow)
	claim := filepath.Join(root, ".se", "work", beatClaim)
	if err := os.WriteFile(claim, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	door := &beatDoor{body: beatBody(nil), labels: []string{"work", InProgressLabel}, failing: errors.New("gh issue view failed: HTTP 502")}

	code, _, errs := beatRun(t, root, door, beatNow)
	if code != 1 || !strings.Contains(errs, "error: The beat of #5 failed: gh issue view failed: HTTP 502; the next is due 0 h 15 min later") {
		t.Fatalf("a failed beat exits %d: %s", code, errs)
	}
	record := beatRecordText(t, root)
	if !strings.Contains(record, "due: "+itoa(int(beatNow.Add(15*time.Minute).Unix()))) || !strings.Contains(record, `error: "gh issue view failed: HTTP 502"`) {
		t.Fatalf("the record after a failure holds %q", record)
	}
	if _, err := os.Stat(claim); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the hook's claim stays: %v", err)
	}

	door.failing, door.labels = nil, []string{"work"} // the person released the claim
	code, out, errs := beatRun(t, root, door, beatNow.Add(15*time.Minute))
	if code != 0 || !strings.Contains(out, "#5 is no longer claimed") || len(door.written) != 0 {
		t.Fatalf("a released claim's beat exits %d: %q%s, wrote %q", code, out, errs, door.written)
	}
	if _, err := os.Stat(filepath.Join(root, ".se", "work", beatRecord)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the record of a released claim stays: %v", err)
	}
}

// Without a record there is nothing to beat; a record that does not read is refused, naming it.
func TestBeatWithoutARecordSaysSoAndAMalformedOneIsRefused(t *testing.T) {
	root := t.TempDir()
	if code, out, _ := beatRun(t, root, &beatDoor{}, beatNow); code != 0 || out != "No claim to beat: intake recorded no work issue in progress in this worktree\n" {
		t.Fatalf("beat without a record exits %d: %q", code, out)
	}
	if err := writeRecord(root, beatRecord, "issue: five\n"); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := beatRun(t, root, &beatDoor{}, beatNow); code != 1 || !strings.Contains(errs, "Cannot read the beat record ") || !strings.Contains(errs, "run intake again") {
		t.Fatalf("a malformed record exits %d: %s", code, errs)
	}
}

// tests/test_work_ticket_issues.py's test_intake_records_the_claims_beat_and_beat_writes_none_before_half_the_timeout,
// its intake half: intake records the claimed issue's beat, the next due half the claim timeout
// after its beat line (at once where it has none), and removes the record of an issue nobody claims.
func TestIntakeRecordsTheClaimsBeatDueHalfTheTimeoutAfterItsLine(t *testing.T) {
	root := t.TempDir()
	env := Env{Root: root, Now: func() time.Time { return beatNow }}
	last := beatNow.Add(-time.Hour)
	issue := Issue{Repo: "git.example/owner/repo", Number: 5, Body: beatBody(&last), Labels: []string{"work", InProgressLabel}}
	if err := recordClaim(env, issue); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(beatRecordText(t, root), "\n"), "\n")[2:]
	want := []string{"issue: 5", `repo: "git.example/owner/repo"`, "beat: 2026-11-23T07:30Z", "due: " + itoa(int(last.Add(6*time.Hour).Unix()))}
	if strings.Join(lines, "|") != strings.Join(want, "|") {
		t.Fatalf("intake recorded %q, want %q", lines, want)
	}
	issue.Body = beatBody(nil)
	if err := recordClaim(env, issue); err != nil || !strings.Contains(beatRecordText(t, root), "due: "+itoa(int(beatNow.Unix()))) {
		t.Fatalf("a claim without a beat line is not due at once (%v): %q", err, beatRecordText(t, root))
	}
	issue.Labels = []string{"work"}
	if err := recordClaim(env, issue); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, ".se", "work", beatRecord)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the record of an unclaimed issue stays: %v", err)
	}
}
