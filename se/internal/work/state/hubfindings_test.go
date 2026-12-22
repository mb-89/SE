package state

import (
	"testing"

	sio "se/internal/io"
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

// A family where only the hub answered says nothing about the tree: the zero counts stay "?", and the finding that is
// there counts. With the checks' set known and empty, they are 0.
func TestCountsAreUnknownUntilTheTreeIsChecked(t *testing.T) {
	h := fakehub.New(t, instance)
	h.GivenMessages("findings/hub", &msg.Finding{Type: "finding", V: msg.Version("finding"), ID: "hub.port.taken",
		Rule: "hub.port.taken", Severity: "critical", Cause: "port 4222 is taken", Expectation: "the local door has its port",
		Remedy: "stop the other program on port 4222", Link: "se help hub.port.taken"})
	for _, want := range []any{"?", 0} {
		m, err := Writer{Port: h.Port()}.Write()
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range []string{"I", "W", "E"} {
			if m.Values[l] != want {
				t.Errorf("%s is %v; want %v", l, m.Values[l], want)
			}
		}
		if m.Values["C"] != 1 {
			t.Errorf("C is %v; want 1", m.Values["C"])
		}
		h.GivenMessages("findings/checks")
	}
	// a check of some files: the set is marked as a part, so the zeros are not known, and the mark is no finding
	h.GivenMessages("findings/checks", &msg.Finding{Type: "finding", V: msg.Version("finding"), ID: sio.NotCheckedRule,
		Rule: sio.NotCheckedRule, Severity: "info", Cause: "not checked: a check of the whole tree is missing",
		Expectation: "the whole tree", Remedy: "run se check --all", Link: "se help " + sio.NotCheckedRule})
	m, err := Writer{Port: h.Port()}.Write()
	if err != nil || m.Values["E"] != "?" || m.Values["I"] != "?" || m.Values["C"] != 1 {
		t.Errorf("a check of some files: %+v %v; want E and I ?, C 1", m, err)
	}
}
