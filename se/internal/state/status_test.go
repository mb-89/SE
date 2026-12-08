package state

import (
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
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

// Finding 12 of the wave 2 review (C42): a step is done when its checkpoint commit holds an owned path; se step
// done marks a step whose output is committed, not only on the disk.
func TestDoneNeedsTheOutputInTheCommit(t *testing.T) {
	x, tree, g := project(t, "work")
	for _, id := range []string{"kickoff", "6.2"} {
		if _, err := g.CommitEmpty("step "+id, sio.Trailers{{Key: "SE-Step", Value: id}}); err != nil {
			t.Fatal(err)
		}
	}
	if st, _ := ReadStatus(x); len(st.Done) > 0 {
		t.Fatalf("done with no output: %v", st.Done)
	}
	_ = tree.Seed("ch6/goals.md", []byte("# Goals\n")) // not committed
	if a := StepCmd(x, []string{"done", "kickoff", "--reason", "squashed"}); a.Kind != cli.Refusal {
		t.Fatalf("uncommitted output: %+v", a)
	}
	_ = tree.Seed("ch6/designs/e1.md", []byte("# E1\n"))
	if _, err := g.CommitAll("output", false); err != nil {
		t.Fatal(err)
	}
	if a := StepCmd(x, []string{"done", "kickoff", "--reason", "squashed"}); a.Kind != cli.Done {
		t.Fatalf("committed output: %+v", a)
	}
	if _, err := g.CommitEmpty("step 6.2 again", sio.Trailers{{Key: "SE-Step", Value: "6.2"}}); err != nil {
		t.Fatal(err)
	}
	if st, _ := ReadStatus(x); !slices.Equal(st.Done, []string{"kickoff", "6.2"}) {
		t.Fatalf("done: %v", st.Done)
	}
}
