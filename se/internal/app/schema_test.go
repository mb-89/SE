package app

import "testing"

// The owner of the settings asks once per key of every settings file, inside a call of the sentinel, which waits 1.5 s
// at most. So a question reads the table of the keys and does not build it.
func TestOwnSettingsReadTheTableOnce(t *testing.T) {
	own := OwnSettings()
	if !own("learn.retro_every") || own("no.such.key") {
		t.Error("OwnSettings does not know the keys of the elements that read se.yaml themselves")
	}
	if n := testing.AllocsPerRun(10, func() { own("learn.retro_every") }); n > 0 {
		t.Errorf("a question builds the table again: %.0f allocations; want none", n)
	}
}
