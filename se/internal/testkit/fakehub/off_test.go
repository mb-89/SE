package fakehub

import (
	"testing"

	"se/internal/hub"
)

// S17: with the hub off, the fake hub routes on a static router, and its own tests (F1 to F9) pass on it.
func TestFakeHubOff(t *testing.T) {
	t.Setenv(hub.OffEnv, "1")
	if got := New(t, "checks").Routing(); got != "static" {
		t.Fatalf("the fake hub with %s=1 routes on %q, want static", hub.OffEnv, got)
	}
	for name, f := range map[string]func(*testing.T){
		"F1": TestDefaultNotProvided, "F2": TestGivenIsRead, "F3": TestScriptAnsweredInOrder,
		"F4": TestUnscriptedCallFails, "F5": TestCallOutOfOrderFails, "F5b": TestAskDiffersFails,
		"F6": TestMissingCallFails, "F7": TestLogAppend, "F8": TestAskDrivesTheResponder, "F9": TestScriptJSONAndHub,
	} {
		t.Run(name, f)
	}
	t.Setenv(hub.OffEnv, "")
	if got := New(t, "checks").Routing(); got != "hub" {
		t.Errorf("the fake hub with the hub on routes on %q, want hub", got)
	}
}
