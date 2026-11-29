package start

import "testing"

// The background check's detached start on Windows hides its console instead of having none
// (Detached).
func TestTheWindowsDetachedStartHidesItsConsoleInsteadOfHavingNone(t *testing.T) {
	const newProcessGroup, noWindow, detachedProcess = 0x00000200, 0x08000000, 0x00000008
	if detachedFlags&noWindow == 0 || detachedFlags&newProcessGroup == 0 || detachedFlags&detachedProcess != 0 {
		t.Fatalf("flags %#x", detachedFlags)
	}
}
