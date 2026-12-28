package state

import (
	"slices"
	"testing"

	"se/internal/io/files"
	"se/internal/msg"
)

// A document that names an item that the step before does not have gets a word about it. What stands as code is no name, a
// folder with no such item says nothing, and the code of the tests is not read.
func TestStrangeNames(t *testing.T) {
	f := files.NewFake(files.Rules{})
	seed := func(p, text string) { _ = f.Seed(p, []byte(text)) }
	seed("ch1/v/v.md", "- V1: Fast.\n- V2: Cheap.\n")
	seed("ch2/s/s.md", "- S1: I pay (V1, V9).\n- S2: I look, for V2 and V09.\n`V7` is a name in code.\n```\nV8\n```\nSV4 and V5x are words.\n")
	seed("tests/t.py", "V6 = 1\n")
	from := []msg.HoldRef{{Prefix: "V", From: "ch1/v/"}, {Prefix: "W", From: "ch6/w/"}}
	got, err := Strange([]msg.Hold{{In: "ch2/s/", Names: from}, {In: "tests/", Names: from, Tests: "fail"}}, f)
	if want := []string{"ch2/s/ names V9, and ch1/v/ has V1, V2"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("got %q %v, want %q", got, err, want)
	}
}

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
	names := "# Need\n\n- R1: It pays. Check: do what UC9 and Q2 say.\n- R2: It parks. Check: \"B12\" is the place.\n- R3: It waits. Check: UC9 with 3 cars.\n"
	if got := NoExample(h, names); !slices.Equal(got, []Lack{{ID: "R1", Line: 3}}) {
		t.Errorf("the name of an item is no value: %v", got)
	}
	h.Items.Labels[0].Example = false
	if got := NoExample(h, text); got != nil {
		t.Errorf("with no mark: %v", got)
	}
}
