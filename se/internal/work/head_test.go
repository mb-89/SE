package work

import (
	"runtime/debug"
	"slices"
	"testing"

	"se/internal/testkit/cost"
)

// T3 (VC1.5, card): the minute check asks vc/read for the head, never for the log.
func TestMinuteCheckUsesHead(t *testing.T) {
	x := newBus(t, newRig(t))
	x.vcOps = nil
	x.m.moved()
	if !slices.Equal(x.vcOps, []string{"head"}) {
		t.Errorf("the minute check asked %v; want one head", x.vcOps)
	}
}

// T4 (VC1.5, card): the minute check costs the same for 10 and for 10 000 commits, within 5 % (DEC-U38).
func TestMinuteCheckCostFlat(t *testing.T) {
	counts := map[int]uint64{}
	for _, n := range []int{10, 10000} {
		r := newRig(t)
		for i := range n - 1 {
			if _, err := r.g.CommitAll("commit "+itoa(i), true); err != nil {
				t.Fatal(err)
			}
		}
		x := newBus(t, r)
		x.m.moved() // two asks warm the bus and the caches of the fakes
		x.m.moved()
		// The collector is off for the count: it would mark the fake's 10 000 commits, the test's memory, not the
		// check's work.
		op := func() {
			old := debug.SetGCPercent(-1)
			x.m.moved()
			debug.SetGCPercent(old)
		}
		// The smaller of two counts: one count varies by about 2 % with the state of the caches.
		counts[n] = min(cost.Instructions(t, "commits-"+itoa(n)+"-a", op), cost.Instructions(t, "commits-"+itoa(n)+"-b", op))
	}
	small, big := counts[10], counts[10000]
	if small == 0 || big == 0 {
		return // no count here: the subtests say why
	}
	if d := float64(big) / float64(small); d > 1.05 || d < 0.95 {
		t.Errorf("10 000 commits cost %d instructions, 10 cost %d: a ratio of %.2f; want within 5 %%", big, small, d)
	}
}

func itoa(i int) string {
	const digits = "0123456789"
	if i == 0 {
		return "0"
	}
	var b []byte
	for ; i > 0; i /= 10 {
		b = append([]byte{digits[i%10]}, b...)
	}
	return string(b)
}
