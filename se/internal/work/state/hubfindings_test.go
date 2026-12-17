package state

import (
	"testing"

	"se/internal/msg"
	"se/internal/testkit/fakehub"
)

// T4 (HUB1.9): a critical finding of the machine in findings/hub counts in the C slot of work/state, beside the
// findings of the modules.
func TestCCountHasHubFindings(t *testing.T) {
	h := fakehub.New(t, instance)
	h.Given("findings/checks", "finding/i2-w1.yaml")
	h.GivenMessages("findings/hub", &msg.Finding{Type: "finding", V: msg.Version("finding"), ID: "hub.port.taken",
		Rule: "hub.port.taken", Severity: "critical", Cause: "the port 27190 of SE's local door is taken",
		Expectation: "SE's daemon listens on the port of hook.json", Remedy: "RUNME setup install --new-port",
		Link: "se help hub.port.taken"})
	s := write(t, h, Writer{Project: "brake-test-rig"})
	got := values(t, s)
	if got["C"] != 1.0 || got["I"] != 2.0 || got["W"] != 1.0 {
		t.Errorf("C %v, I %v, W %v; want 1, 2, 1: the hub's finding beside those of checks", got["C"], got["I"], got["W"])
	}
}
