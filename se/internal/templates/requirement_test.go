package templates

import (
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

// The requirement template (PS2.7), as SE carries it: Load(Default()).

// requirement gives the item value of a sample requirement of testdata/requirement.
func requirement(t *testing.T, name string) map[string]any {
	t.Helper()
	b, err := os.ReadFile("../sedoc/testdata/items/" + name)
	if err != nil {
		t.Fatal(err)
	}
	r := itemOf(name, b)
	delete(r, "body") // it has none, and ItemOf gives one only to a template that asks for it
	return r
}

// problemOf gives the problem of the field, or fails the test.
func problemOf(t *testing.T, ps []Problem, field string) Problem {
	t.Helper()
	i := slices.IndexFunc(ps, func(p Problem) bool { return p.Field == field })
	if i < 0 {
		t.Fatalf("no problem at %s: %v", field, kinds(ps))
	}
	return ps[i]
}

// R-1 (F44.d): a requirement with five facets, and one with a single sentence, check clean.
func TestSampleRequirementClean(t *testing.T) {
	set := workItems(t)
	for _, name := range []string{"F44.md", "Q13.md"} {
		if ps := problemsOf(t, set, "requirement", ItemOf(set.Get("requirement"), requirement(t, name), "")); len(ps) > 0 {
			t.Errorf("%s: %+v; want no problem", name, ps)
		}
	}
}

// R-2 (F44.d): a wrong type, an unknown field and a missing required field give three errors.
func TestRequirementThreeErrors(t *testing.T) {
	r := requirement(t, "F44.md")
	r["kind"], r["colour"] = 7, "red"
	delete(r, "why")
	want := []string{"colour:unknown", "kind:value", "why:missing"}
	if got := kinds(problemsOf(t, workItems(t), "requirement", r)); !slices.Equal(got, want) {
		t.Errorf("%v; want %v", got, want)
	}
}

// R-3 (F44.d): a wrong value inside a facet is named with its place, and the check goes on past it.
func TestWrongFacetNamed(t *testing.T) {
	set, r := workItems(t), requirement(t, "F44.md")
	facets := r["facets"].([]any)
	delete(facets[0].(map[string]any), "verification")
	facets[1].(map[string]any)["verification"].(map[string]any)["methods"] = []any{"guess"}
	facets[2].(map[string]any)["note"] = "x"
	facets[3] = "d"
	ps := problemsOf(t, set, "requirement", r)
	want := []string{"facets.0.verification:missing", "facets.1.verification.methods.0:value", "facets.2.note:unknown", "facets.3:value"}
	if got := kinds(ps); !slices.Equal(got, want) {
		t.Fatalf("%v; want %v", got, want)
	}
	if p := problemOf(t, ps, "facets.1.verification.methods.0"); p.Got != `"guess"` || !strings.Contains(p.Allowed, `"inspection"`) {
		t.Errorf("the wrong method: %+v; want what the facet has and what is allowed", p)
	}
	for field, empty := range map[string]any{"facets": []any{}, "traces": []any{}, "phases": "5a"} {
		r := maps.Clone(requirement(t, "F44.md"))
		r[field] = empty
		if got := kinds(problemsOf(t, set, "requirement", r)); !slices.Equal(got, []string{field + ":value"}) {
			t.Errorf("%s: %v gives %v; want one problem of the list", field, empty, got)
		}
	}
}

// R-4: YAML reads 6 as a number, so a phase stands in quotes. The finding shows the quoted form.
func TestUnquotedPhase(t *testing.T) {
	r := requirement(t, "F44.md")
	r["phases"] = []any{"5a", 6}
	ps := problemsOf(t, workItems(t), "requirement", r)
	if got := kinds(ps); !slices.Equal(got, []string{"phases.1:value"}) {
		t.Fatalf("%v; want the second phase", got)
	}
	if p := ps[0]; p.Got != "6" || !strings.Contains(p.Allowed, `"6"`) {
		t.Errorf("%+v; want the quoted form among the allowed values", p)
	}
}
