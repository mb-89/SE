package app

import (
	"se/internal/testkit/fakehub"
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	"se/internal/io/clock"
)

// CK5.1 R2: `se release-run`, the command that Programs.Detach starts, merges the default branch into the release
// branch on the machine's hub and leaves the checkout as it was.
func TestReleaseRunMerges(t *testing.T) {
	x, tree := world(t, true)
	b, err := hub.OpenStatic(hub.NewStatic(clock.Real{}), x.Clock, "test", fakehub.Contracts(t), hub.Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	x.Hub = b
	_ = tree.Seed("draft.md", []byte("not committed\n"))
	code, out, errs := run(x, "", "release-run")
	if code != 0 || !strings.Contains(out, "merged main into release") {
		t.Fatalf("se release-run: %d %q %q", code, out, errs)
	}
	if l, err := x.VCS.Log("release"); err != nil || len(l) == 0 {
		t.Errorf("no release branch: %v", err)
	}
	if br, _ := x.VCS.Branch(); br != "main" {
		t.Errorf("the checkout is on %q", br)
	}
}
