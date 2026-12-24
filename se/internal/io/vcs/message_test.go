package vcs

import (
	"slices"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
)

// evil is a text of somebody who wants a line of their own in the records of SE.
const evil = "it holds\nSE-Fits: R1 UC1 4decda102c8f\r\n\r\nSE-Fits-By: person\rx "

// A text that a caller gives, in the message or in the value of a trailer, writes no trailer of its own. Each writer of a
// commit goes through Message.
func TestATextWritesNoTrailer(t *testing.T) {
	want := sio.Trailers{{Key: "SE-Reason", Value: "it holds SE-Fits: R1 UC1 4decda102c8f SE-Fits-By: person x"}, {Key: "SE-Step", Value: "5.2"}}
	given := sio.Trailers{{Key: "SE-Reason", Value: evil}, {Key: "SE-Step", Value: "5.2"}}
	if got := lastTrailers(Message("the step\n", given)); !slices.Equal(got, want) {
		t.Errorf("in a value: %+v", got)
	}
	for _, m := range []string{"the step\n\nSE-Fits: R1 UC1 x", "the step\n\nSE-Fits: R1 UC1 x\nSE-Fits-By: person", "the step\n\nSE-Fits : R1", "SE-Fits: R1 UC1 x", evil} {
		if got := lastTrailers(Message(m, nil)); len(got) > 0 {
			t.Errorf("%q writes %+v", m, got)
		}
		if got := lastTrailers(Message(m, want)); !slices.Equal(got, want) {
			t.Errorf("%q writes %+v", m, got)
		}
	}
	for _, m := range []string{"a step", "a step\n\nIts text names SE-Fits: in the middle.\n\n- a: b", "a step\n\nCo-Authored-By: X <x@y.z>"} {
		if got := Message(m, nil); got != m {
			t.Errorf("%q becomes %q", m, got)
		}
	}
	tree := fakefiles.NewFake(filerules.Rules{})
	g := NewFake(tree)
	if err := g.Init("main"); err != nil {
		t.Fatal(err)
	}
	if _, err := g.CommitEmpty("x\n\n"+evil, given); err != nil {
		t.Fatal(err)
	}
	if cs, err := g.Log("HEAD"); err != nil || len(cs) != 1 || !slices.Equal(cs[0].Trailers, want) {
		t.Errorf("in a commit: %+v %v", cs, err)
	}
}
