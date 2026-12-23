package work

import (
	"strings"
	"testing"

	"se/internal/testkit/request"
	"se/internal/work/state"
)

// A change request that waits for a gate is silent until the gate opens. Then it is named with the earliest step to start
// at, and it stays named while nobody wrote it in: also when the gate passed, or is gone.
// serves: F37.b
func TestAWaitingChangeIsNamedAtItsGate(t *testing.T) {
	r := newRig(t)
	r.steps = []state.Step{{ID: "3.1", Owns: []string{"3.1.md"}}, {ID: "3.2", Inputs: []string{"3.1"}, Owns: []string{"3.2.md"}},
		{ID: "gate-3", Inputs: []string{"3.2"}, Owns: []string{"gate-3.md"}, Gate: true}, {ID: "4.1", Inputs: []string{"gate-3"}, Owns: []string{"4.1.md"}}}
	x := newBus(t, r)
	request := func(id, enters, when string) {
		c := state.Request{ID: id, Enters: enters, When: when, State: "open", Idea: "an idea"}
		if err := r.tree.Seed(c.Path(), request.Text(c)); err != nil {
			t.Fatal(err)
		}
	}
	request("CR-1", "3.2", "gate-3")
	request("CR-2", "3.1", "gate-3")
	request("CR-3", "3.1", "")
	request("CR-4", "3.1", state.Now)
	_ = r.tree.Seed("docs/changes/CR-5.md", []byte("---\nid: CR-5\nwhen: gate-3\nstate: open\n---\n\nof another tool\n"))
	x.resolved()
	x.start()
	says := func(when, want string) {
		t.Helper()
		if err := x.m.Refresh(true); err != nil {
			t.Fatal(err)
		}
		line := ""
		for l := range strings.Lines(x.ask()) {
			if strings.HasPrefix(l, "waits for ") {
				line = strings.TrimSpace(l)
			}
		}
		if line != want {
			t.Errorf("%s:\n got %q\nwant %q", when, line, want)
		}
	}
	const both = "waits for gate-3: CR-2 (enters at 3.1), CR-1 (enters at 3.2); write them in now, from 3.1 on: say so in docs/changes/CR-2.md, as when: now"
	r.checkpoint("3.1", "# 3.1\n")
	says("before the gate", "")
	r.checkpoint("3.2", "# 3.2\n")
	says("the gate is open", both)
	r.checkpoint("gate-3", "# passed\n")
	says("the gate passed", both)
	request("CR-2", "3.1", state.Now)
	says("one is in", "waits for gate-3: CR-1 (enters at 3.2); write it in now, from 3.2 on: say so in docs/changes/CR-1.md, as when: now")
	request("CR-1", "3.2", "gate-0")
	says("a gate that is gone holds nothing back", "waits for gate-0: CR-1 (enters at 3.2); write it in now, from 3.2 on: say so in docs/changes/CR-1.md, as when: now")
	if err := r.tree.Seed(".flow/flow.html", []byte("<html>")); err != nil {
		t.Fatal(err)
	}
	says("in a project of the flow", "waits for gate-0: CR-1 (enters at 3.2); write it in now, from 3.2 on: say so in docs/changes/CR-1.md, as when: now")
}
