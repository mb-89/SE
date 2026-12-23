package process

import (
	"slices"
	"testing"
	"testing/fstest"

	"se/internal/io/files"
	"se/internal/msg"
	"se/internal/msg/kit"
	wstate "se/internal/work/state"
)

// The contract tests of steps/resolved for its writer (contracts.md, process).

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

// C2: Writes example "CR-4 at chapter 3": an open change request stands at the step that it enters, in the order of the
// requests. A closed one, one of another format and one of a step that is gone stand nowhere.
func TestWritesExampleCR4AtChapter3(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners{files.Root: "test"}})
	seed := func(p, text string) {
		if err := tree.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	seed("process/steps.cue", "package model\n\nuses: {\n\t\"3.1\": #Step & {name: \"Needs\", owns: [\"docs/requirements/\"], renamed_from: [\"3.0\"]}\n\t\"3.2\": #Step & {name: \"Design\", inputs: [\"3.1\"], owns: [\"docs/design/\"]}\n}\n")
	request := func(id, enters, state string) {
		seed(wstate.RequestPath(id), string(wstate.Request{ID: id, Enters: enters, State: state, Idea: "an idea"}.Text()))
	}
	request("CR-11", "3.1", "open")
	request("CR-4", "3.0", "open")
	request("CR-5", "3.2", "closed")
	request("CR-6", "9.9", "open")
	seed("docs/changes/CR-7.md", "---\nid: CR-7\nchapter: 3.2\nstate: open\n---\n\nof another tool\n")
	seed("docs/changes/README.md", "# Changes\n")
	steps, fs := ProjectSteps(tree, nil)
	if len(fs) > 0 || len(steps) != 2 {
		t.Fatal(steps, fs)
	}
	within(t, steps)
	if !slices.Equal(steps[0].Changes, []string{"CR-4", "CR-11"}) || steps[1].Changes != nil {
		t.Errorf("3.1 has %v, 3.2 has %v", steps[0].Changes, steps[1].Changes)
	}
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

// AB1.4 (IF1.c): Steps gives each step its step model and the text of each of its notes, tool notes too, so a
// session gets the texts and never a file to read. A use with no step model has none.
func TestStepCarriesModelAndTexts(t *testing.T) {
	m, fs := Load(fstest.MapFS{"ch4.cue": {Data: []byte(modeled)}})
	if len(fs) > 0 {
		t.Fatal(fs)
	}
	r, fs := Resolve(m, fstest.MapFS{
		"guidance/flows.md": {Data: []byte(note("flows", "skill", "", "Type each flow."))},
		"guidance/lead.md":  {Data: []byte(note("lead", "rule", "", "Lead with the point."))},
		"guidance/list.md":  {Data: []byte(note("iface list", "tool", "", "Lists the interfaces."))},
	})
	if len(fs) > 0 {
		t.Fatal(fs)
	}
	steps := r.Steps(nil)
	within(t, steps)
	by := map[string]msg.Step{}
	for _, s := range steps {
		by[s.ID] = s
	}
	s := by["4.1"]
	if !slices.Equal(s.Model["process"], []string{"1. Black box.", "2. Open the box."}) ||
		!slices.Equal(s.Model["skip"], []string{"Skip 4.1 when the system is one element."}) || len(s.Model) != 8 {
		t.Errorf("4.1 model = %v", s.Model)
	}
	want := map[string]string{"flows": "Type each flow.\n", "lead": "Lead with the point.\n",
		"iface list": "Lists the interfaces.\n"}
	if len(s.Texts) != len(want) {
		t.Errorf("4.1 texts = %q, want %q", s.Texts, want)
	}
	for k, v := range want {
		if s.Texts[k] != v {
			t.Errorf("4.1 text of %s = %q, want %q", k, s.Texts[k], v)
		}
	}
	if by["4.0"].Model != nil {
		t.Errorf("4.0 model = %v, want none", by["4.0"].Model)
	}
}
