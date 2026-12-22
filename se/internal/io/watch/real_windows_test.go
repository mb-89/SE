package watch

import (
	"os"
	"testing"
)

// With no .git and no .se folder a mark has no place: Mark gives an error, and the reader then asks Git what changed. It
// sends nothing itself, for the channel closes when the root goes.
func TestRealMarkWithNoPlace(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real watcher runs with SE_REAL=1")
	}
	d := openAt(t, t.TempDir())
	if err := d.Mark(1); err == nil {
		t.Error("Mark with no folder for its file: no error")
	}
	if got := drain(d); len(got) > 0 {
		t.Errorf("Mark sent %d changes; want none", len(got))
	}
}
