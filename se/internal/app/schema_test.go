package app

import "testing"

// The owner of the settings asks OldSetting once per key of every settings file, inside a call of the sentinel, which
// waits 1.5 s at most. So a question reads the table of the keys and does not build it.
func TestOldSettingReadsTheTableOnce(t *testing.T) {
	if !OldSetting("learn.retro_every") || OldSetting("no.such.key") {
		t.Error("OldSetting does not know the keys of the old elements")
	}
	if n := testing.AllocsPerRun(10, func() { OldSetting("learn.retro_every") }); n > 0 {
		t.Errorf("a question builds the table again: %.0f allocations; want none", n)
	}
}
