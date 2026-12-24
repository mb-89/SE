package work

import (
	"testing"

	"se/internal/msg"
	"se/internal/tally"
	"se/internal/testkit/hubkit"
	"se/internal/work/state"
)

// T4 (HUB1.9): a critical finding of the machine in findings/hub counts in the C slot of work/state, beside the
// findings of the modules.
func TestCCountHasHubFindings(t *testing.T) {
	h := hubkit.New(t, instance)
	h.Given("findings/sentinel", "finding/i2-w1.yaml")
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

// While a writer of findings has not written yet, nobody knows what it will find: the zero counts stay "?", and the
// finding that is there counts. Once each writer that writes at the start of a workspace wrote its set, they are 0.
func TestCountsAreUnknownUntilEachWriterWrote(t *testing.T) {
	h := hubkit.New(t, instance)
	h.GivenMessages("findings/hub", &msg.Finding{Type: "finding", V: msg.Version("finding"), ID: "hub.port.taken",
		Rule: "hub.port.taken", Severity: "critical", Cause: "port 4222 is taken", Expectation: "the local door has its port",
		Remedy: "stop the other program on port 4222", Link: "se help hub.port.taken"})
	writers := []string{"findings/sentinel", "findings/process", "findings/settings"}
	for i := range len(writers) + 1 {
		want := any("?")
		if i == len(writers) {
			want = 0
		}
		counts, err := tally.ReadCounts(h.Port())
		if err != nil {
			t.Fatal(err)
		}
		m, err := Writer{Port: h.Port(), Counts: counts}.Write()
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range []string{"I", "W", "E"} {
			if m.Values[l] != want {
				t.Errorf("after %v: %s is %v; want %v", writers[:i], l, m.Values[l], want)
			}
		}
		if m.Values["C"] != 1 {
			t.Errorf("C is %v; want 1", m.Values["C"])
		}
		if i < len(writers) {
			h.GivenMessages(writers[i])
		}
	}
}

// statesOf gives derived states: of holds each step's state, and open are the steps with changed files. It stands here, for a
// file that claims a contract case imports no package of an element.
func statesOf(of map[string]string, open ...string) *state.States {
	return &state.States{Of: of, Open: open, OutOfDate: open}
}
