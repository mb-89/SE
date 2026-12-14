package main

import (
	"testing"
	"time"

	"se/internal/testkit/cost"
)

// The wall time of the se-hook budget, overhaul tier (SE_OVERHAUL=1): each operation runs in turns with the
// reference task (internal/testkit/cost, Turns), judged over the repeats on the reference machine's scale. The
// normal tests count the same operations in instructions.

// T8: a PreToolUse round trip through the client and the bus within half of 50 ms.
func TestOverhaulUnderTheBudget(t *testing.T) {
	cost.Overhaul(t)
	h := allowingBus(t)
	ev := pre("Bash", map[string]any{"command": "git status"})
	cost.Turns(t, "a PreToolUse through the client", 25*time.Millisecond, cost.Same(func() { run(ev, withBar(nil), h, barWorld()) }))
}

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
