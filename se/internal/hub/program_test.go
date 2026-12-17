package hub

import (
	"errors"
	"testing"
)

// HUB1.10 P1: the daemon goes on while its program file is the one it started from; a replaced file stops it with
// ErrReplaced (the program then starts the new build); a removed file stops it with no error; with no stamp door it
// never stops for its program.
func TestTheDaemonFollowsItsProgram(t *testing.T) {
	stamp := "100 1"
	w := newProgramWatch(func() string { return stamp })
	if stop, err := w.check(); stop || err != nil {
		t.Fatalf("same program: stop %v, %v; want the daemon to go on", stop, err)
	}
	stamp = "120 2"
	if stop, err := w.check(); !stop || !errors.Is(err, ErrReplaced) {
		t.Errorf("replaced program: stop %v, %v; want a stop with ErrReplaced", stop, err)
	}
	stamp = ""
	if stop, err := w.check(); !stop || err != nil {
		t.Errorf("removed program: stop %v, %v; want a stop with no error", stop, err)
	}
	if stop, err := newProgramWatch(nil).check(); stop || err != nil {
		t.Errorf("no stamp door: stop %v, %v; want the daemon to go on", stop, err)
	}
	none := newProgramWatch(func() string { return "" }) // no file at the start: nothing to follow
	if stop, err := none.check(); stop || err != nil {
		t.Errorf("no program file at the start: stop %v, %v; want the daemon to go on", stop, err)
	}
}
