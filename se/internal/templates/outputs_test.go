package templates

import (
	"se/internal/testkit/fivesteps"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/process"
	"se/internal/testkit/fakehub"
)

const missingFixture = "finding/an-output-of-step-6.3-is-missing.yaml"

func installed(t *testing.T) []process.Use {
	t.Helper()
	m, found := process.Load(fstest.MapFS{"p.cue": {Data: []byte(fivesteps.CUE)}})
	if len(found) > 0 {
		t.Fatalf("the process gives findings: %v", found)
	}
	return m.Uses()
}

func outputIDs(fs []msg.Finding) []string {
	var out []string
	for _, f := range fs {
		out = append(out, f.ID)
	}
	return out
}

// processValue gives findings/process as a reader gets it.
func processValue(t *testing.T, h *fakehub.Hub) ([]*msg.Finding, bool) {
	t.Helper()
	v := h.Read(ProcessFindings)
	var out []*msg.Finding
	for _, m := range v.Messages {
		f, ok := m.(*msg.Finding)
		if !ok {
			t.Fatalf("findings/process holds a %T", m)
		}
		out = append(out, f)
	}
	return out, v.Provided
}

// K-11: contract findings/process "Writes example 'an output of step 6.3 is missing'".
func TestContractFindingsProcessOutputMissing(t *testing.T) {
	given := kit.Load(t, "item/step-6.3-without-output.yaml")[0].(*msg.Item)
	items := map[string]string{given.Path: NameOf(given.Template), "ch6/goals.md": "none",
		"ch6/contracts.json": "", "ch6/designs/a.md": "none"}
	states := map[string]string{"kickoff": "green", "6.1": "green", "6.2": "green", "6.3": "green"}
	h := fakehub.New(t, "process")
	r := NewProcessReporter(h.Port())
	if err := r.Set("outputs", Outputs(installed(t), states, items)); err != nil {
		t.Fatal(err)
	}
	fs, ok := processValue(t, h)
	if !ok {
		t.Fatal("findings/process is not provided after a report")
	}
	var f *msg.Finding
	for _, x := range fs {
		if x.ID == "step.output-missing@6.3" {
			f = x
		}
	}
	if f == nil {
		t.Fatalf("findings/process: no step.output-missing@6.3 in %v", fs)
	}
	if f.Rule != "step.output-missing" || f.Severity != "warning" || f.Step != "6.3" ||
		!strings.Contains(f.Cause, "ch6/chapter6.md") {
		t.Errorf("the finding: %+v", f)
	}
	kit.Sends(t, f, missingFixture)
}

// K-12: contract findings/process "Writes the default": nothing before the first report.
func TestContractFindingsProcessDefault(t *testing.T) {
	h := fakehub.New(t, "process")
	_ = NewProcessReporter(h.Port())
	if v := h.Read(ProcessFindings); v.Provided || !v.Unknown {
		t.Errorf("before a report: provided %v, unknown %v; want the default #Unknown", v.Provided, v.Unknown)
	}
	r := NewProcessReporter(h.Port())
	if err := r.Set("outputs", nil); err != nil {
		t.Fatal(err)
	}
	if fs, ok := processValue(t, h); !ok || len(fs) != 0 {
		t.Errorf("after a clean report: provided %v, %v; want the empty set", ok, fs)
	}
}

// K-13: contract findings/process "Writes within the invariant".
func TestContractFindingsProcessInvariant(t *testing.T) {
	uses := []process.Use{
		{ID: "a", Kind: "step", Owns: []string{"docs/a.md", "docs/b/"}},
		{ID: "r", Kind: "step", Owns: []string{"docs/req/"}, Template: "Requirement"},
	}
	items := map[string]string{"docs/req/F1.md": "risk", "docs/req/F2.md": "risk@1234abcd"}
	h := fakehub.New(t, "process")
	r := NewProcessReporter(h.Port())
	if err := r.Set("outputs", Outputs(uses, map[string]string{"a": "green", "r": "green"}, items)); err != nil {
		t.Fatal(err)
	}
	fs, _ := processValue(t, h)
	if len(fs) != 3 {
		t.Fatalf("findings/process: %d findings; want 3", len(fs))
	}
	seen := map[string]bool{}
	check := kit.Checker(t)
	for _, f := range fs {
		if err := check(f); err != nil {
			t.Errorf("%s: %v", f.ID, err)
		}
		if seen[f.ID] {
			t.Errorf("two findings with the id %s", f.ID)
		}
		seen[f.ID] = true
		if f.Step == "" || f.Cause == "" || f.Expectation == "" || f.Remedy == "" || f.Link == "" {
			t.Errorf("%s: %+v; want the step and Q5's four parts", f.ID, f)
		}
		kit.Sends(t, f, missingFixture)
	}
}

// K-14
func TestOutputWrongTemplate(t *testing.T) {
	uses := []process.Use{{ID: "r", Kind: "step", Owns: []string{"docs/req/"}, Template: "Requirement"}}
	items := map[string]string{"docs/req/F1.md": "requirement@708ee71f", "docs/req/R1.md": "risk"}
	got := outputIDs(Outputs(uses, map[string]string{"r": "green"}, items))
	if want := []string{"step.output-template@r#docs/req/R1.md"}; !slices.Equal(got, want) {
		t.Errorf("findings %v; want %v", got, want)
	}
}

// K-15
func TestStepInWorkNotChecked(t *testing.T) {
	uses := []process.Use{
		{ID: "w", Kind: "step", Owns: []string{"docs/w.md"}},
		{ID: "f", Kind: "step", Owns: []string{"docs/f/"}},
		{ID: "n", Kind: "step", Owns: []string{"docs/n.md"}},
	}
	states := map[string]string{"w": "in work", "f": "green"}
	items := map[string]string{"docs/f/one.md": "none", "docs/fx.md": "none"}
	if got := outputIDs(Outputs(uses, states, items)); len(got) != 0 {
		t.Errorf("findings %v; want none", got)
	}
	// A folder with no item in it is missing; a file next to it with the same prefix does not count.
	delete(items, "docs/f/one.md")
	if got := outputIDs(Outputs(uses, states, items)); !slices.Equal(got, []string{"step.output-missing@f"}) {
		t.Errorf("findings %v; want step.output-missing@f", got)
	}
}
