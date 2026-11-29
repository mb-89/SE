//go:build !windows

package start

import "testing"

// On Linux and macOS the background check leads a session of its own, as before the port.
func TestTheDetachedStartOnLinuxAndMacOSIsANewSession(t *testing.T) {
	if attr := detachedAttr(); attr == nil || !attr.Setsid {
		t.Fatalf("attr %+v", attr)
	}
}
