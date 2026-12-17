package programs

import "testing"

// HUB1.10: the stamp of the running program's file is its size and change time; the daemon compares it each tick.
func TestStampOfTheRunningProgram(t *testing.T) {
	s := Process{}.Stamp()
	if s == "" || s != (Process{}).Stamp() {
		t.Errorf("stamp %q, then %q; want the same text, not empty", s, Process{}.Stamp())
	}
}
