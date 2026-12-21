package process

import (
	"slices"
	"testing"
	"testing/fstest"

	"se/internal/msg"
	"se/internal/msg/kit"
)

// The contract tests of steps/resolved for its writer (contracts.md, process). Skipped: example "CR-4 at chapter 3":
// the state out of date and the change requests belong to the Work queue (WQ1.1) and the change requests.

const stepFixture = "step/step-6.3-in-work.yaml"

// within checks every message against the invariant #Steps: one step per id, each meeting #Step.
func within(t *testing.T, steps []msg.Step) {
	t.Helper()
	seen := map[string]bool{}
	for i := range steps {
		s := &steps[i]
		if seen[s.ID] {
			t.Errorf("two steps with the id %s", s.ID)
		}
		seen[s.ID] = true
		if _, err := msg.Encode(s); err != nil {
			t.Errorf("%s: %v", s.ID, err)
		}
	}
}

// C1: Writes example "step 6.3 in work": the value holds a message that meets then and the invariant.
func TestWritesExampleStep63InWork(t *testing.T) {
	m, fs := Load(fstest.MapFS{"steps.cue": {Data: []byte(`package model

uses: "6.3": #Step & {name: "Design summary", tags: {contracts: true}}
`)}})
	if len(fs) > 0 {
		t.Fatal(fs)
	}
	r, fs := Resolve(m, fstest.MapFS{
		"guidance/contracts/first.md": {Data: []byte(note("contracts first", "rule", "", "Write the contracts first."))},
		"guidance/contracts/tool.md":  {Data: []byte(note("contracts63", "tool", "", "contracts63"))},
	})
	if len(fs) > 0 {
		t.Fatal(fs)
	}
	steps := r.Steps(nil)
	within(t, steps)
	if len(steps) != 1 {
		t.Fatalf("steps = %+v", steps)
	}
	s := steps[0]
	// then: "6.3": {kind: "step", guidance: ["contracts first"], tools: ["contracts63"]}; a step has no state (WQ1.1)
	if s.ID != "6.3" || s.Kind != "step" || s.State != "" || s.DefHash == "" || len(s.Guidance) != 1 ||
		s.Guidance[0] != "contracts first" || len(s.Tools) != 1 || s.Tools[0] != "contracts63" {
		t.Errorf("6.3 = %+v", s)
	}
	kit.Sends(t, &s, stepFixture)
}

// C3: Writes the default: with only the inputs of the default (no process), the value is empty (#Empty).
func TestWritesTheDefaultSteps(t *testing.T) {
	m, fs := Load(fstest.MapFS{})
	if len(fs) > 0 {
		t.Fatal(fs)
	}
	r, fs := Resolve(m, fstest.MapFS{})
	if len(fs) > 0 {
		t.Fatal(fs)
	}
	if steps := r.Steps(nil); len(steps) != 0 {
		t.Errorf("steps = %+v, want none", steps)
	}
}

// C4: Writes within the invariant: every step of the installed process carries its definition and no state; a gate
// carries its gate state.
func TestWritesWithinTheInvariantSteps(t *testing.T) {
	r, fs := InstalledGuidance(Full)
	if len(fs) > 0 {
		t.Fatal(fs)
	}
	steps := r.Steps(nil)
	if len(steps) != len(r.Uses()) || len(steps) == 0 {
		t.Fatalf("steps = %d, uses = %d", len(steps), len(r.Uses()))
	}
	within(t, steps)
	for i, u := range r.Uses() {
		s := steps[i]
		if (s.State != "") != (u.Kind == "gate") || s.DefHash != u.DefHash || !slices.Equal(s.Owns, u.Owns) || !slices.Equal(s.Inputs, u.Inputs) {
			t.Errorf("%s = %+v, want no state and the use's inputs, owns and def_hash", s.ID, s)
		}
	}
	g, fs := Load(fstest.MapFS{"g.cue": {Data: []byte("package model\n\nuses: \"gate-6\": #Step & {kind: \"gate\"}\n")}})
	if len(fs) > 0 {
		t.Fatal(fs)
	}
	gr, _ := Resolve(g, fstest.MapFS{})
	within(t, gr.Steps(nil))
	within(t, gr.Steps(map[string]string{"gate-6": "open"}))
	if s := gr.Steps(map[string]string{"gate-6": "open"}); s[0].State != "open" {
		t.Errorf("gate-6 state = %q, want open", s[0].State)
	}
}
