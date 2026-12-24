package index

import (
	"fmt"
	"testing"
	"time"

	"se/internal/items"
	"se/internal/testkit/cost"
)

// The wall time of the Items budgets, overhaul tier (SE_OVERHAUL=1). Each operation runs in turns with the
// reference task (internal/testkit/cost, Turns) and is judged over the repeats on the reference machine's scale.
// The normal tests count the same operations in instructions.

// T10: a cold index of 2,000 items within the Q2.next share of 13 s, a restart within 0.2 s.
func TestOverhaulTwoThousandItems(t *testing.T) {
	cost.Overhaul(t)
	const n = 2000
	cost.Turns(t, "cold index of 2,000 items", 13*time.Second, func() func() {
		w := twoThousand(t, n)
		return func() { w.start() }
	})
	cost.Turns(t, "restart of 2,000 items", 200*time.Millisecond, func() func() {
		w := twoThousand(t, n)
		w.start()
		return func() { w.start() }
	})
}

// T11 (Q21.a, Q21.c): a search, a link query and a hash query at 50,000 items, each within 100 ms.
func TestOverhaulQueriesAtFiftyThousand(t *testing.T) {
	cost.Overhaul(t)
	x := needleIndex()
	for _, q := range indexQueries(x) {
		cost.Turns(t, q.name+" at 50,000 items", 100*time.Millisecond, cost.Same(func() { q.ok() }))
	}
}

// K5: links both ways at 50,000 items, each within 100 ms (Q21).
func TestOverhaulLinksAtFiftyThousand(t *testing.T) {
	cost.Overhaul(t)
	const n, hub = 50000, 5000
	x := newIndex(linkEntries(n, hub)...)
	for _, q := range linkQueries(x, hub) {
		cost.Turns(t, q.name+" at 50,000 items", 100*time.Millisecond, cost.Same(func() { q.ok() }))
	}
}

// W7 (Q21.d): the work of one burst at 50,000 items within half of the time the window leaves.
func TestOverhaulBurstAtFiftyThousand(t *testing.T) {
	cost.Overhaul(t)
	w := newWorld(t)
	x := newIndex(fiftyThousand(50000)...)
	r := watchOn(t, w, x)
	turn := 0
	cost.Turns(t, "one burst at 50,000 items", (time.Second-items.Window)/2, func() func() {
		turn++
		r.edit("docs/R4242.md", item("R4242", "Requirement", fmt.Sprintf("The needle word is quokka %d.", turn)))
		r.waitArmed()
		return func() { r.clock.Advance(items.Window); r.nextBurst() }
	})
}
