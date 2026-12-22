package module

import (
	"testing"
	"time"

	"se/internal/io/clock"
)

// The callers go one after the other; one whose turn lasts too long holds nobody any more.
func TestATurnThatNeverEndsHoldsNobody(t *testing.T) {
	c := clock.NewFake(time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC))
	var turns Turn
	take := func() (got chan func()) {
		got = make(chan func(), 1)
		go func() { got <- turns.Take(c, time.Minute) }()
		return got
	}
	waits := func(what string, got chan func()) {
		t.Helper()
		select {
		case <-got:
			t.Fatalf("%s has its turn; want it to wait", what)
		case <-time.After(50 * time.Millisecond):
		}
	}
	first := <-take()
	second := take()
	waits("the second", second)
	first()
	end := <-second // it now hangs
	third := take()
	waits("the third", third)
	c.Advance(time.Minute)
	(<-third)()
	(<-take())() // at once: the third has ended, and the second counts no more
	end()
}
