package main

import (
	"testing"
	"time"

	"se/internal/testkit/cost"
)

// The wall time of the se-hook budget, overhaul tier (SE_OVERHAUL=1): each operation runs in turns with the
// reference task (internal/testkit/cost, Turns), judged over the repeats on the reference machine's scale. The
// normal tests count the same operations in instructions.

// R1: the built se-hook program answers a PreToolUse through a real hub within 50 ms, its own start included.
func TestOverhaulRealHookTime(t *testing.T) {
	cost.Overhaul(t) // the overhaul measures the real system: the built programs and a real hub
	r := newRealRig(t)
	r.call("git status") // the first call warms the file cache
	cost.Turns(t, "se-hook with a real hub", 50*time.Millisecond, cost.Same(func() {
		if code, out, errs := r.call("git status"); code != 0 || out != "" || errs != "" {
			t.Fatalf("git status: exit %d, stdout %q, stderr %q; want a silent pass", code, out, errs)
		}
	}))
}
