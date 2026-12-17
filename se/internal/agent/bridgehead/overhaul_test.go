package bridgehead

import (
	"testing"
	"time"

	"se/internal/testkit/cost"
)

// The wall time of the hook client budget, overhaul tier (SE_OVERHAUL=1): each operation runs in turns with the
// reference task (internal/testkit/cost, Turns), judged over the repeats on the reference machine's scale. The
// normal tests count the same operations in instructions.

// T8: a PreToolUse round trip through the client and the bus within half of 50 ms.
func TestOverhaulUnderTheBudget(t *testing.T) {
	cost.Overhaul(t)
	h := allowingBus(t)
	ev := pre("Bash", map[string]any{"command": "git status"})
	cost.Turns(t, "a PreToolUse through the client", 25*time.Millisecond, cost.Same(func() { Run(ev, withBar(nil), h, barWorld()) }))
}
