package delegation

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"kern/v4/git"
	"kern/v4/git/gitfake"
)

// The part leases' writes by git push, against a bare repository of kern's git fake, which
// kern's contract tests hold to real git: no GitHub door takes part, as a cloud session's proxy
// refuses GitHub's Git Data API writes.

// leaseRepos is an Env whose checkout has an identity and no door, and the bare repository its
// lease pushes go to.
func leaseRepos(t *testing.T, now *time.Time) (Env, string) {
	t.Helper()
	t.Cleanup(git.Use(gitfake.New()))
	dir := t.TempDir()
	bare, checkout := filepath.Join(dir, "origin.git"), filepath.Join(dir, "checkout")
	ctx := context.Background()
	for _, args := range [][]string{{"init", "-q", "--bare", bare}, {"init", "-q", checkout},
		{"-C", checkout, "config", "user.name", "alice"}, {"-C", checkout, "config", "user.email", "alice@example.com"}} {
		if _, err := git.Run(ctx, dir, args...); err != nil {
			t.Fatal(err)
		}
	}
	var stdout, stderr bytes.Buffer
	return Env{Root: checkout, Stdout: &stdout, Stderr: &stderr, Getenv: func(string) string { return "" },
		Now: func() time.Time { return *now }}, bare
}

// leaseOn is the lease of part on the bare repository as `<sha> <committer date>`, "" where none
// stands.
func leaseOn(t *testing.T, bare, part string) string {
	t.Helper()
	out, err := git.Run(context.Background(), bare, "for-each-ref", "--format=%(objectname) %(committerdate:iso-strict)", leaseRef(part))
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(out)
}

// Requirement 1: a box takes, renews and ends a part lease by git push, each push expecting the
// lease as read, so a renewal or an end of a lease read before is refused.
func TestABoxTakesRenewsAndEndsAPartLeaseByGitPush(t *testing.T) {
	now := hubNow
	env, bare := leaseRepos(t, &now)
	ctx := context.Background()
	taken, pushed, err := env.pushLease(ctx, bare, "queue", "box-a", "")
	if err != nil || pushed.code != 0 {
		t.Fatalf("the take: %v %s", err, pushed.detail())
	}
	if got, want := leaseOn(t, bare, "queue"), taken+" "+now.UTC().Format(time.RFC3339); got != want {
		t.Fatalf("after the take the lease is %q, not %q", got, want)
	}
	now = now.Add(time.Hour)
	renewed, pushed, err := env.pushLease(ctx, bare, "queue", "box-a", taken)
	if err != nil || pushed.code != 0 || renewed == taken {
		t.Fatalf("the renewal: %s %v %s", renewed, err, pushed.detail())
	}
	if got, want := leaseOn(t, bare, "queue"), renewed+" "+now.UTC().Format(time.RFC3339); got != want {
		t.Fatalf("after the renewal the lease is %q, not %q", got, want)
	}
	now = now.Add(time.Hour)
	if _, pushed, _ := env.pushLease(ctx, bare, "queue", "box-a", taken); pushed.code == 0 || !strings.Contains(pushed.detail(), "stale info") {
		t.Fatalf("a renewal of the lease as first read passed: %d %s", pushed.code, pushed.detail())
	}
	if _, pushed, _ := env.pushLease(ctx, bare, "queue", "", taken); pushed.code == 0 {
		t.Fatal("an end of the lease as first read passed")
	}
	if !strings.HasPrefix(leaseOn(t, bare, "queue"), renewed+" ") {
		t.Fatalf("the refused pushes moved the lease: %q", leaseOn(t, bare, "queue"))
	}
	if _, pushed, err := env.pushLease(ctx, bare, "queue", "", renewed); err != nil || pushed.code != 0 {
		t.Fatalf("the end: %v %s", err, pushed.detail())
	}
	if got := leaseOn(t, bare, "queue"); got != "" {
		t.Fatalf("after the end the lease is %q", got)
	}
}

// Requirement 2: of two boxes that take one part at once, exactly one holds the lease and the
// other's push is refused (TestTwoBoxesRacingForOneLeaseLeaveExactlyOneHoldingIt names the holder).
func TestOfTwoBoxesTakingOnePartAtOnceExactlyOneHoldsTheLease(t *testing.T) {
	now := hubNow
	env, bare := leaseRepos(t, &now)
	boxes := []string{"box-a", "box-b"}
	shas, codes := make([]string, 2), make([]int, 2)
	var takers sync.WaitGroup
	for i, box := range boxes {
		takers.Add(1)
		go func() {
			defer takers.Done()
			sha, pushed, err := env.pushLease(context.Background(), bare, "queue", box, "")
			if err != nil {
				t.Error(err)
			}
			shas[i], codes[i] = sha, pushed.code
		}()
	}
	takers.Wait()
	if (codes[0] == 0) == (codes[1] == 0) {
		t.Fatalf("both or neither push held: exit codes %v", codes)
	}
	winner := 0
	if codes[1] == 0 {
		winner = 1
	}
	if got := leaseOn(t, bare, "queue"); !strings.HasPrefix(got, shas[winner]+" ") {
		t.Fatalf("the lease is %q, not %s's %s", got, boxes[winner], shas[winner])
	}
}
