package agent_test

import (
	"slices"
	"strings"
	"testing"

	"se/internal/agent"
	"se/internal/msg"
	"se/internal/testkit/fakehub"
)

// steps gives steps/resolved with the steps 6.1 and 4.1, each with its step model and the texts of its notes.
func steps() []msg.Message {
	step := func(id, skill, rule, tool, row string) *msg.Step {
		return &msg.Step{Type: "step", V: msg.Version("step"), ID: id, Kind: "step",
			Name: "Name of " + id, Parameters: map[string]any{}, Owns: []string{"ch" + id + "/"},
			Holds:    []msg.Hold{{In: "ch" + id + "/", Sections: []msg.Named{{Name: "Head " + id, Says: "what " + id + " says"}}}},
			Guidance: []string{skill, rule}, Tools: []string{tool},
			Templates: map[string]string{},
			Model: map[string][]string{"suppliers": {row + " supplier"}, "process": {"1. " + row + " first.", "2. " +
				row + " second."}, "why": {row + " why"}},
			Texts: map[string]string{skill: "Text of " + skill + ".\nIts second line.\n", rule: "Text of " + rule + ".\n",
				tool: "Text of " + tool + ".\n"}}
	}
	return []msg.Message{step("6.1", "interfaces", "chk-029", "iface check", "six"),
		step("4.1", "flows", "lead", "flow tool", "four")}
}

// at gives a hub whose work/state names the step and whose steps/resolved holds 6.1 and 4.1.
func at(t *testing.T, step string) *fakehub.Hub {
	h := fakehub.New(t, agent.ModuleName)
	given(h, step)
	h.GivenMessages(agent.StepsName, steps()...)
	return h
}

// given makes work/state name the step; "" for none.
func given(h *fakehub.Hub, step string) {
	v := map[string]any{"Q": 0}
	if step != "" {
		v["step"] = step
	}
	h.GivenMessages(agent.StateName, &msg.State{Type: "state", V: 1, Kind: "status", Values: v})
}

// IF1.c: the step context holds every note text and model row of its step, and no note name or row of another step.
func TestStepContextOnlyItsStep(t *testing.T) {
	step, lines, err := agent.StepContext(at(t, "6.1").Port())
	if err != nil || step != "6.1" {
		t.Fatalf("step %q, err %v", step, err)
	}
	want := []string{"SE step context: step 6.1", "6.1 Name of 6.1: write ch6.1/, then se 6.1",
		`  ch6.1/ must have a heading "Head 6.1": what 6.1 says`, "How 6.1 is done:", "suppliers: six supplier",
		"process: 1. six first.; 2. six second.", "why: six why", "Guidance for this step:", "interfaces:",
		"Text of interfaces.", "Its second line.", "chk-029:", "Text of chk-029.", "Tools for this step: iface check",
		"iface check:", "Text of iface check."}
	if !slices.Equal(lines, want) {
		t.Errorf("lines\n%q\nwant\n%q", lines, want)
	}
	all := strings.Join(lines, "\n")
	for _, other := range []string{"flows", "lead", "flow tool", "four"} {
		if strings.Contains(all, other) {
			t.Errorf("the block of 6.1 holds %q of 4.1", other)
		}
	}
}

// No step in work, no steps/resolved, or the step not in it: no lines and no error.
func TestStepContextNoStep(t *testing.T) {
	cases := map[string]*fakehub.Hub{"no step": at(t, ""), "step not in steps/resolved": at(t, "9.9")}
	h := fakehub.New(t, agent.ModuleName)
	given(h, "6.1")
	cases["no steps/resolved"] = h
	cases["no work/state"] = fakehub.New(t, agent.ModuleName)
	for name, h := range cases {
		if _, lines, err := agent.StepContext(h.Port()); err != nil || len(lines) != 0 {
			t.Errorf("%s: lines %q, err %v; want none", name, lines, err)
		}
	}
}

// A session start gives the block; a prompt at the same step gives nothing; a prompt after the step changed gives
// the new block; each chat has its own memory; another event gives nothing.
func TestGuideOnStepChange(t *testing.T) {
	h := at(t, "6.1")
	g := &agent.Guide{}
	first := func(lines []string) string {
		if len(lines) == 0 {
			return ""
		}
		return lines[0]
	}
	if got := first(g.Context(h.Port(), "c1", "session-start", "startup")); got != "SE step context: step 6.1" {
		t.Errorf("start: %q", got)
	}
	if got := g.Context(h.Port(), "c1", "prompt", ""); got != nil {
		t.Errorf("prompt at the same step: %q; want nothing", got)
	}
	if got := first(g.Context(h.Port(), "c2", "prompt", "")); got != "SE step context: step 6.1" {
		t.Errorf("first prompt of chat c2: %q", got)
	}
	given(h, "4.1")
	if got := first(g.Context(h.Port(), "c1", "prompt", "")); got != "SE step context: step 4.1" {
		t.Errorf("prompt after the change: %q", got)
	}
	if got := g.Context(h.Port(), "c1", "prompt", ""); got != nil {
		t.Errorf("second prompt at 4.1: %q; want nothing", got)
	}
	if got := first(g.Context(h.Port(), "c1", "session-start", "compact")); got != "SE step context: step 4.1" {
		t.Errorf("start after a compaction: %q; want the block again", got)
	}
	if got := g.Context(h.Port(), "c1", "pre-tool", ""); got != nil {
		t.Errorf("pre-tool: %q; want nothing", got)
	}
	var none *agent.Guide
	if got := first(none.Context(h.Port(), "c3", "session-start", "startup")); got != "SE step context: step 4.1" {
		t.Errorf("nil guide, start: %q", got)
	}
	if got := none.Context(h.Port(), "c3", "prompt", ""); got != nil {
		t.Errorf("nil guide, prompt: %q; want nothing", got)
	}
}
