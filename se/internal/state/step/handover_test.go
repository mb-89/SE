package step

import (
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/state"
)

// HND1: a handover file is docs/handover.md, HANDOVER.md or handover.md in any folder, in any case; SE's local note
// in .se/ is none, as it is never committed.
func TestIsHandoverFile(t *testing.T) {
	for p, want := range map[string]bool{"docs/handover.md": true, "HANDOVER.md": true, "handover.md": true,
		"a/b/Handover.md": true, ".se/handover.md": false, "docs/handover.txt": false, "handovers.md": false} {
		if got := state.IsHandoverFile(p); got != want {
			t.Errorf("%s: %v, want %v", p, got, want)
		}
	}
}

// C42 use 2: the gates are the steps with gate = true, in model order.
func TestGates(t *testing.T) {
	model := []state.Step{{ID: "G1", Gate: true}, {ID: "S1"}, {ID: "G2", Gate: true}}
	if got := state.Gates(model); !slices.Equal(got, []string{"G1", "G2"}) {
		t.Fatalf("%v", got)
	}
	if got := state.Gates(nil); got == nil || len(got) != 0 {
		t.Fatalf("no gates: %#v", got)
	}
}

// DEC-U82 (VC2.3): a step commits and never pushes, a gate step neither: the gate's bless pushes (vc.PushGate).
// se state then says "not pushed". se step done of a gate pushes nothing either.
func TestStepsNeverPush(t *testing.T) {
	x, tree, g := project(t, "work")
	_ = tree.Seed(stepsFile, []byte("package model\n\nuses: {\n\tS1: #Step & {owns: [\"s/\"]}\n\tG1: #Step & {kind: \"gate\", owns: [\"g/\"]}\n}\n"))
	if _, err := g.CommitAll("model", false); err != nil {
		t.Fatal(err)
	}
	bare := g.InitBare("/remote.git")
	if err := g.AddRemote("origin", "/remote.git"); err != nil {
		t.Fatal(err)
	}
	for _, s := range []struct{ id, path string }{{"S1", "s/a.md"}, {"G1", "g/a.md"}} {
		_ = tree.Seed(s.path, []byte("a\n"))
		if a := CommitStep(x, s.id); a.Kind != cli.Done || strings.Contains(a.Result, "pushed") || len(a.Warnings) != 0 || len(bare.Refs) != 0 {
			t.Fatalf("%s: %+v %v", s.id, a, bare.Refs)
		}
	}
	if a := StepCmd(x, []string{"done", "G1", "--reason", "squashed"}); a.Kind != cli.Done || len(bare.Refs) != 0 {
		t.Fatalf("step done G1: %+v %v", a, bare.Refs)
	}
	if st, _ := state.ReadStatus(x); !strings.HasPrefix(st.Local, "not pushed") {
		t.Fatalf("not pushed, yet %q", st.Local)
	}
}
