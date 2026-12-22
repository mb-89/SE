package work

import (
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/work/state"
)

// renamed is a rig whose step 3.1 is checkpointed, then renamed to 3.1b with renamed_from: [3.1].
func renamed(t *testing.T) *bus {
	t.Helper()
	r := newRig(t)
	r.checkpoint("3.1", "# 3.1\n")
	r.steps[0].ID, r.steps[0].RenamedFrom = "3.1b", []string{"3.1"}
	r.steps[1].Inputs = []string{"3.1b"}
	x := newBus(t, r)
	x.resolved()
	x.start()
	return x
}

// T1 (PS1.5, card): a step renamed with renamed_from keeps the state of its old checkpoint.
func TestRenamedStepKeepsItsState(t *testing.T) {
	x := renamed(t)
	if got := x.status(); got["3.1b"] != state.Green {
		t.Errorf("steps %v; want 3.1b green from the checkpoint of 3.1", got)
	}
}

// T2 (PS1.5, card): What next does not name the old trailer as broken.
func TestRenamedTrailerNotBroken(t *testing.T) {
	x := renamed(t)
	got := x.ask()
	if strings.HasPrefix(got, "broken: ") || strings.Contains(got, "3.1 ") {
		t.Errorf("next: %q; want no broken trailer of 3.1", got)
	}
}

// T3 (PS1.5): a reader of a repeatable step that is not green is not blocked by it.
func TestRepeatableDoesNotBlock(t *testing.T) {
	r := newRig(t)
	r.steps[0].Repeatable = true // 3.1, never checkpointed
	r.checkpoint("3.2", "# 3.2\n")
	x := newBus(t, r)
	x.resolved()
	x.start()
	if got := x.status(); got["3.2"] != state.Green {
		t.Errorf("steps %v; want 3.2 green: a repeatable input blocks no reader", got)
	}
}

// AB5.7 T3, HND1: se next adds "handover: .se/handover.md" when the local handover note is newer than the last
// checkpoint: written at that checkpoint or after it (its head: line names a commit no checkpoint follows), or with
// no head: line. A checkpoint after the note drops the line. A committed docs/handover.md is no longer read.
func TestHandoverInNext(t *testing.T) {
	r := newRig(t)
	r.checkpoint("3.1", "# 3.1\n")
	x := newBus(t, r)
	x.resolved()
	x.start()
	if got := x.ask(); strings.Contains(got, "handover") {
		t.Fatalf("no note: %q", got)
	}
	_ = r.tree.Seed("docs/handover.md", []byte("---\nformat: handover/1\n---\n\nNext: 3.2.\n"))
	if _, err := r.g.Commit("handover", nil, []string{"docs/handover.md"}); err != nil {
		t.Fatal(err)
	}
	if got := x.ask(); strings.Contains(got, "handover") {
		t.Fatalf("a committed docs/handover.md: %q; want no handover line", got)
	}
	head, _ := r.g.Head("HEAD")
	_ = r.tree.Seed(HandoverPath, []byte("---\nformat: handover/1\nhead: "+head.ID+"\n---\n\nNext: 3.2.\n"))
	if got := x.ask(); !strings.HasSuffix(got, "\nhandover: .se/handover.md") {
		t.Errorf("a note written after the checkpoint: %q; want the handover line", got)
	}
	r.checkpoint("3.2", "# 3.2\n")
	if got := x.ask(); strings.Contains(got, "handover") {
		t.Errorf("a checkpoint after the note: %q; want no handover line", got)
	}
	base, _ := r.g.Head("HEAD")
	r.g.Clock = clock.NewFake(time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)) // later than the commits so far
	if _, err := r.g.CommitEmpty("later", nil); err != nil {
		t.Fatal(err)
	}
	head, _ = r.g.Head("HEAD")
	_ = r.tree.Seed(HandoverPath, []byte("---\nformat: handover/1\nhead: "+head.ID+"\n---\n\nNext: 3.2.\n"))
	merge := func(name string, at time.Time) { // a branch from before the note, with a checkpoint of the time at
		t.Helper()
		_, err := r.g.CommitEmpty("beside "+name, nil)
		now := r.g.Clock
		r.g.Clock = clock.NewFake(at)
		for _, do := range []func() error{
			func() error { return r.g.Checkout(base.ID) },
			func() error { return r.g.CheckoutNew(name) },
			func() error {
				_, err := r.g.CommitEmpty("step 3.2", sio.Trailers{{Key: "SE-Step", Value: "3.2"}})
				return err
			},
			func() error { return r.g.Checkout("main") },
			func() error { r.g.Clock = now; _, _, err := r.g.Merge(name, "merge", nil); return err },
		} {
			if err == nil {
				err = do()
			}
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	merge("old", time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC))
	if got := x.ask(); !strings.HasSuffix(got, "\nhandover: .se/handover.md") {
		t.Errorf("a merge of a checkpoint that is older than the note: %q; want the handover line", got)
	}
	merge("new", time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC))
	if got := x.ask(); strings.Contains(got, "handover") {
		t.Errorf("a merge of a checkpoint that is newer than the note: %q; want no handover line", got)
	}
	_ = r.tree.Seed(HandoverPath, []byte("---\nformat: handover/1\n---\n\nNext: 3.3.\n"))
	if got := x.ask(); !strings.HasSuffix(got, "\nhandover: .se/handover.md") {
		t.Errorf("a note with no head: %q; want the handover line", got)
	}
}
