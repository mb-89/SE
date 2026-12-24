package part

import (
	"fmt"
	"testing"
)

// The daemon knows where each session worked last, and forgets those that changed first.
func TestWhereEachSessionWorkedLast(t *testing.T) {
	w := &worked{}
	if got := w.Last("a"); got != "" {
		t.Errorf("a new session worked in %q", got)
	}
	w.Take("a", "/w/ant")
	w.Take("b", "/w/bee")
	w.Take("a", "/w/bee")
	if x, y := w.Last("a"), w.Last("b"); x != "/w/bee" || y != "/w/bee" {
		t.Errorf("%q and %q; want /w/bee", x, y)
	}
	for i := range workedMost {
		w.Take(fmt.Sprint("s", i), "/w/ant")
	}
	if w.Last("a") != "" || w.Last("s0") != "/w/ant" || len(w.tops) != workedMost {
		t.Errorf("%d sessions, a in %q, s0 in %q", len(w.tops), w.Last("a"), w.Last("s0"))
	}
}
