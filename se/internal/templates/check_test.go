package templates

import (
	"slices"
	"sort"
	"strings"
	"testing"
	"testing/fstest"
)

// checkSrc holds the templates of the check tests (PS2.2). They are in memory, so no other package's files change
// the result.
const checkSrc = `package templates

#Item: {
	// The ID.
	id!: string & =~"^[A-Z]+[0-9]+$"
	// The title.
	title!: string & !=""
	// The status.
	status: "draft" | "review" | "done" | *"draft"
	template?: string
}

#Requirement: {
	@extends(Item)
	verification!: "test" | "inspection"
	// A regular field with no default: an item must write it (C2).
	level: int
	rationale?: string
}

#Wide: {
	@extends(Item)
	status: string
}
`

func checkSet(t *testing.T) *Set {
	t.Helper()
	set, found := Load(fstest.MapFS{"check.cue": {Data: []byte(checkSrc)}})
	if len(found) > 0 {
		t.Fatalf("the test templates give findings: %v", found)
	}
	return set
}

func problemsOf(t *testing.T, set *Set, name string, item map[string]any) []Problem {
	t.Helper()
	tm := set.Get(name)
	if tm == nil {
		t.Fatalf("template %s not in the set %v", name, set.Names())
	}
	return Check(tm, item)
}

func kinds(ps []Problem) []string {
	var out []string
	for _, p := range ps {
		out = append(out, p.Field+":"+p.Kind)
	}
	sort.Strings(out)
	return out
}

// K-1 (the card, F44.d)
func TestThreeErrors(t *testing.T) {
	ps := problemsOf(t, checkSet(t), "Item", map[string]any{"title": 7, "color": "red", "status": "draft"})
	want := []string{"color:unknown", "id:missing", "title:value"}
	if got := kinds(ps); !slices.Equal(got, want) {
		t.Fatalf("problems %v; want %v", got, want)
	}
	for _, p := range ps {
		if p.Field == "title" && (p.Got != "7" || !strings.Contains(p.Allowed, "string")) {
			t.Errorf("the value problem: %+v; want what the item has and what the template allows", p)
		}
	}
}

// K-2
func TestValidItemClean(t *testing.T) {
	set := checkSet(t)
	// level comes as float64, as from JSON: it must stay an int (PS2.6 finding).
	ok := map[string]any{"id": "F1", "title": "Cold start", "verification": "test", "level": float64(2)}
	if ps := problemsOf(t, set, "Requirement", ok); len(ps) > 0 {
		t.Errorf("a valid requirement: %v", kinds(ps))
	}
	parked := map[string]any{"id": "F1", "title": "Cold start", "status": "parked"}
	if ps := problemsOf(t, set, "Wide", parked); len(ps) > 0 {
		t.Errorf("an item valid under the child's wider field: %v", kinds(ps))
	}
	if got := kinds(problemsOf(t, set, "Item", parked)); !slices.Equal(got, []string{"status:value"}) {
		t.Errorf("the same item under the parent: %v; want status:value", got)
	}
}

// K-3 (C2: the check agrees with the schema's required fields)
func TestRegularFieldAgreesWithSchema(t *testing.T) {
	for _, set := range []*Set{checkSet(t), workItems(t)} {
		for _, n := range set.Names() {
			tm := set.Get(n)
			if tm.Schema == nil {
				continue
			}
			var want []string
			if r, ok := tm.Schema["required"].([]string); ok {
				want = append(want, r...)
			} else if r, ok := tm.Schema["required"].([]any); ok {
				for _, x := range r {
					want = append(want, x.(string))
				}
			}
			sort.Strings(want)
			var got []string
			for _, p := range Check(tm, map[string]any{}) {
				// A struct with a missing field of its own is missing as a whole for the schema.
				if top, _, _ := strings.Cut(p.Field, "."); p.Kind == KindMissing && !slices.Contains(got, top) {
					got = append(got, top)
				}
			}
			sort.Strings(got)
			if !slices.Equal(got, want) {
				t.Errorf("%s: missing fields of an empty item %v; the schema requires %v", n, got, want)
			}
		}
	}
}

// K-4
func TestNestedFieldPath(t *testing.T) {
	item := map[string]any{"id": "S1", "title": "Build", "role": "builder", "sipoc": map[string]any{
		"suppliers": []any{"designer"}, "inputs": []any{}, "process": "build it", "outputs": []any{},
		"customers": []any{}}}
	got := kinds(problemsOf(t, workItems(t), "StepItem", item))
	if !slices.Equal(got, []string{"sipoc.outputs:value"}) {
		t.Errorf("problems %v; want sipoc.outputs:value", got)
	}
}

// The name of a front matter reference: a name, or name@version (C6).
func TestNameOf(t *testing.T) {
	for in, want := range map[string]string{"requirement": "requirement", "requirement@708ee71f": "requirement",
		" Requirement ": "Requirement"} {
		if got := NameOf(in); got != want {
			t.Errorf("NameOf(%q) = %q; want %q", in, got, want)
		}
	}
}

// The body of an item counts only for a template with a body (C7, PS2.6).
func TestItemOfBody(t *testing.T) {
	set := workItems(t)
	in := ItemOf(set.Get("DesignInput"), map[string]any{"id": "X1"}, "Outcome: x.\n\n## For the person\n\n- a\n")
	if _, ok := in["body"].(map[string]any); !ok {
		t.Errorf("a design input's value has no body parts: %v", in)
	}
	item := ItemOf(checkSet(t).Get("Item"), map[string]any{"id": "X1"}, "Some text.\n")
	if _, ok := item["body"]; ok {
		t.Errorf("an item of a template without a body got one: %v", item)
	}
}

// A wrong element in a list is a finding of the list's field. A list in conflict has no kind, and was read as a struct.
func TestAWrongElementOfAListIsAFinding(t *testing.T) {
	set, found := Load(fstest.MapFS{"t.cue": {Data: []byte("package templates\n\n#T: {\n\tuses?: [...\"a\" | \"b\"]\n}\n")}})
	if len(found) > 0 {
		t.Fatal(found)
	}
	got := Check(set.Get("t"), map[string]any{"uses": []any{"a", "c"}})
	if len(got) != 1 || !strings.HasPrefix(got[0].Field, "uses") {
		t.Fatalf("got %+v", got)
	}
}
