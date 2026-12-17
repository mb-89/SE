package hub

import "testing"

// HUB1.13 W1: a watch delivers a put whose revision is above the one the key had when the watch began; the value
// there before the watch, a delete and an older revision are not delivered.
func TestWatchDeliversOnlyNewerPuts(t *testing.T) {
	for _, c := range []struct {
		what      string
		start     uint64
		rev       uint64
		put, want bool
	}{
		{"the value before the watch", 7, 7, true, false},
		{"a write right after the watch began", 7, 8, true, true},
		{"a later write", 7, 12, true, true},
		{"a delete", 7, 9, false, false},
		{"a key with no value at the start", 0, 1, true, true},
	} {
		if got := fresh(c.start, c.rev, c.put); got != c.want {
			t.Errorf("%s: fresh(%d, %d, %v) = %v; want %v", c.what, c.start, c.rev, c.put, got, c.want)
		}
	}
}
