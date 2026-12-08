package state

import (
	"strings"
	"testing"
)

// C03 use 1: runs of steps next to each other in one chapter are shown as ranges; a repeatable step is never
// proposed and never blocks the order.
func TestStatusLines(t *testing.T) {
	var model []Step
	for _, id := range strings.Fields("4.1 4.2 4.3 4.4 5.1 5.2 6.1 notes 6.2") {
		s := Step{ID: id, Name: "S" + id}
		if id == "notes" {
			s.Repeatable = true
		}
		if id == "6.2" {
			s.Inputs = []string{"notes", "6.1"}
		}
		model = append(model, s)
	}
	st := Status{Model: model, Done: strings.Fields("4.1 4.2 4.3 4.4 5.1 5.2 6.1")}
	done := map[string]bool{}
	for _, id := range st.Done {
		done[id] = true
	}
	st.next(done)
	if got := st.Lines()[0]; got != "done: 4.1-4.4, 5.1-5.2, 6.1; next: 6.2 S6.2" {
		t.Fatalf("got %q", got)
	}
	st.Done = append(st.Done, "6.2")
	done["6.2"] = true
	st.next(done)
	if got := st.Lines()[0]; got != "done: 4.1-4.4, 5.1-5.2, 6.1, 6.2; next: done (no step is ready)" {
		t.Fatalf("got %q", got)
	}
}
