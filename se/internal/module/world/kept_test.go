package world

import (
	"testing"
	"time"
)

// A project whose folder does not answer holds no other: the guard of each starts after the look at its kept memory. A project is
// kept once, and one that was not is looked at again. The end waits for none that hangs.
func TestAFolderThatHangsHoldsNoOtherProject(t *testing.T) {
	k := &keptPlaces{}
	free, in := make(chan struct{}), make(chan struct{})
	defer close(free)
	go k.look("/w/hung", func() func() { close(in); <-free; return nil })
	<-in
	looks, stops := 0, 0
	done := make(chan struct{})
	go func() {
		defer close(done)
		k.look("/w/b", func() func() { looks++; return nil })
		for range 2 {
			k.look("/w/b", func() func() { looks++; return func() { stops++ } })
		}
		k.end()
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second): // a hang guard only
		t.Fatal("the project waits for another one, whose folder does not answer")
	}
	if looks != 2 || stops != 1 {
		t.Errorf("%d looks and %d stops; want 2 and 1", looks, stops)
	}
}
