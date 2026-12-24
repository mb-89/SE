package process_test

import (
	"slices"
	"strings"
	"testing"

	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/msg/kit"
	"se/internal/process"
)

const missingFixture = "finding/an-output-of-step-6.3-is-missing.yaml"

// project gives a project with these files, each with its text.
func project(t *testing.T, tree map[string]string) *fakefiles.Fake {
	t.Helper()
	f := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners{filerules.Root: "test"}})
	for p, text := range tree {
		if err := f.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

// outputs gives the ids of the findings of the uses in the states. The gate knows the template requirement, and the text of a
// file names its template.
func outputs(t *testing.T, uses []process.Use, states, tree map[string]string) []string {
	t.Helper()
	f := project(t, tree)
	check := kit.Checker(t)
	ids := []string{}
	for _, x := range process.Outputs(uses, states, f, func(p, want string) (string, bool) {
		b, _ := f.Read(p)
		return string(b), want != "requirement" || string(b) == want
	}) {
		if err := check(&x); err != nil {
			t.Errorf("%s: %v", x.ID, err)
		}
		if x.Step == "" || x.Severity != "warning" || x.Cause == "" || x.Expectation == "" || x.Remedy == "" || x.Link == "" {
			t.Errorf("%s: %+v; want a warning with the step and Q5's four parts", x.ID, x)
		}
		if x.Rule == process.RuleOutputMissing {
			kit.Sends(t, &x, missingFixture)
		}
		ids = append(ids, x.ID)
	}
	return ids
}

// Each finished step has an output at each path that it owns: a file, a file in a folder, or a file with the ending at the
// top. A folder with no file in it holds nothing, and what a build makes is no output.
func TestOutputMissing(t *testing.T) {
	uses := []process.Use{
		{ID: "6.1", Owns: []string{"ch6/goals.md"}}, {ID: "6.2", Owns: []string{"ch6/designs/"}},
		{ID: "6.3", Owns: []string{"ch6/chapter6.md", "ch6/contracts/"}}, {ID: "code", Owns: []string{"*.go"}},
		{ID: "gate", Kind: "gate", Owns: []string{"ch6/gate/"}},
	}
	states := map[string]string{"6.1": "green", "6.2": "green", "6.3": "green", "code": "green", "gate": "passed"}
	tree := map[string]string{"ch6/goals.md": "", "ch6/designs/a/b.md": "", "ch6/contracts/node_modules/x.md": "", "main.go": "",
		"ch6/designsx.md": "", "ch6/gate/review.md": ""}
	if got, want := outputs(t, uses, states, tree), []string{process.RuleOutputMissing + "@6.3"}; !slices.Equal(got, want) {
		t.Errorf("findings %v; want %v", got, want)
	}
	f := process.Outputs(uses, states, project(t, tree), nil)[0]
	if !strings.HasSuffix(f.Cause, ": ch6/chapter6.md, ch6/contracts/") {
		t.Errorf("the cause %q; want the two paths", f.Cause)
	}
	delete(tree, "ch6/designs/a/b.md")
	delete(tree, "main.go")
	delete(tree, "ch6/gate/review.md")
	if got, want := outputs(t, uses, states, tree), []string{process.RuleOutputMissing + "@6.2", process.RuleOutputMissing + "@6.3", process.RuleOutputMissing + "@code",
		process.RuleOutputMissing + "@gate"}; !slices.Equal(got, want) {
		t.Errorf("findings %v; want %v", got, want)
	}
}

// K-14: each Markdown output has the step's template, as the gate says it. A template that the gate does not have is not
// judged here.
func TestOutputWrongTemplate(t *testing.T) {
	uses := []process.Use{{ID: "r", Owns: []string{"docs/req/"}, Template: "requirement"}, {ID: "n", Owns: []string{"docs/notes/"}, Template: "note"}}
	tree := map[string]string{"docs/req/F1.md": "requirement", "docs/req/R1.md": "risk", "docs/req/none.md": "", "docs/req/data.json": "", "docs/notes/a.md": ""}
	got := outputs(t, uses, map[string]string{"r": "green", "n": "green"}, tree)
	if want := []string{process.RuleOutputTemplate + "@r#docs/req/R1.md", process.RuleOutputTemplate + "@r#docs/req/none.md"}; !slices.Equal(got, want) {
		t.Errorf("findings %v; want %v", got, want)
	}
}

// K-15: a step that is in work, out of date or in no state is not checked.
func TestStepInWorkNotChecked(t *testing.T) {
	uses := []process.Use{{ID: "w", Owns: []string{"docs/w.md"}}, {ID: "o", Owns: []string{"docs/o.md"}}, {ID: "n", Owns: []string{"docs/n.md"}}}
	if got := outputs(t, uses, map[string]string{"w": "in work", "o": "out of date"}, nil); len(got) != 0 {
		t.Errorf("findings %v; want none", got)
	}
}
