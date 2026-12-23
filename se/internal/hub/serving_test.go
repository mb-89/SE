package hub

import "testing"

// HUB1.10: a new build stands only when each of its programs served, also the one that judges the calls.
func TestABuildServesWhenEachProgramDoes(t *testing.T) {
	n := 0
	s := serving{left: map[string]bool{"modules": true, "sentinel": true}, done: func() { n++ }}
	for i, x := range []struct {
		name string
		want int
	}{{"modules", 0}, {"modules", 0}, {"other", 0}, {"sentinel", 1}, {"sentinel", 1}} {
		if s.up(x.name); n != x.want {
			t.Errorf("%d: after %s: done %d times, want %d", i, x.name, n, x.want)
		}
	}
}
