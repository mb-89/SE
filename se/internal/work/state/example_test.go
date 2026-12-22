package state

import (
	"slices"
	"testing"

	"se/internal/msg"
)

// An example is concrete: a number, a name in code or in quotes, or a file. Words about the check alone are none, and a
// requirement with no check has none. Only a label that the model marks owes one.
func TestNoExample(t *testing.T) {
	h := msg.Hold{In: "docs/need.md", Items: &msg.HoldItems{Prefix: "R", Labels: []msg.Named{{Name: "Check", Says: "x", Example: true}}}}
	text := "# Need\n\n- R1: It holds 200 bar. Check: look whether it holds.\n- R2: It adds. Check: `add 2 3` prints 5.\n" +
		"- R3: It greets. Check: type \"Kim\" and see \"Hello Kim\".\n- R4: It reads. Check: open notes.txt and see its text.\n- R5: It holds 7 things.\n"
	want := []Lack{{ID: "R1", Line: 3}, {ID: "R5", Line: 7}}
	if got := NoExample(h, text); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	h.Items.Labels[0].Example = false
	if got := NoExample(h, text); got != nil {
		t.Errorf("with no mark: %v", got)
	}
}
