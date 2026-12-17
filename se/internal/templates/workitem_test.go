package templates

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/errors"
	"gopkg.in/yaml.v3"

	"se/internal/checks/designinput"
)

// The work item templates (PS2.6). The tests get them only through Load (W11), and the fixtures are copies in
// testdata, so no other package's files change the result.

func workItems(t *testing.T) *Set {
	t.Helper()
	set, found := Load(Default())
	if len(found) > 0 {
		t.Fatalf("the default templates give findings: %v", found)
	}
	return set
}

// errorsOf unifies an item value with a template and gives CUE's errors as "path: message", sorted. It stands in for
// PS2.2's check, which turns the same errors into findings.
func errorsOf(t *testing.T, set *Set, name string, item map[string]any) []string {
	t.Helper()
	tm := set.Get(name)
	if tm == nil {
		t.Fatalf("template %s not in the set %v", name, set.Names())
	}
	b, err := json.Marshal(item)
	if err != nil {
		t.Fatal(err)
	}
	v := tm.Value.Context().CompileBytes(b)
	if v.Err() != nil {
		t.Fatal(v.Err())
	}
	var out []string
	seen := map[string]bool{}
	add := func(p []string, m string) {
		if len(p) > 0 && strings.HasPrefix(p[0], "#") {
			p = p[1:]
		}
		e := strings.Join(p, ".") + ": " + strings.ReplaceAll(m, "\n", " ")
		if !seen[e] {
			seen[e] = true
			out = append(out, e)
		}
	}
	walk(tm.Value.Unify(v), tm.Value, nil, add)
	sort.Strings(out)
	return out
}

// walk lists every error in v, field by field. CUE's Validate stops at the first conflict, so a missing required
// field or a field that is not allowed would hide behind it.
func walk(v, tmpl cue.Value, at []string, add func([]string, string)) {
	if v.Validate(cue.Concrete(true)) == nil {
		return
	}
	if k := v.IncompleteKind(); k == cue.StructKind || k == cue.BottomKind {
		it, err := v.Fields(cue.Optional(true))
		if err == nil {
			for it.Next() {
				p := append(append([]string{}, at...), it.Selector().Unquoted())
				// The closedness of the template, asked of CUE: the unified value has lost it at a conflict.
				if !tmpl.Allows(it.Selector()) {
					add(p, "field not allowed")
					continue
				}
				switch it.Selector().ConstraintType() {
				case cue.OptionalConstraint:
					continue
				case cue.RequiredConstraint:
					add(p, "field is required but not present")
					continue
				}
				walk(it.Value(), field(tmpl, it.Selector()), p, add)
			}
			return
		}
	}
	for _, e := range errors.Errors(v.Validate(cue.Concrete(true))) {
		format, args := e.Msg()
		p := e.Path()
		if len(p) == 0 {
			p = at
		}
		for i := range p {
			p[i] = strings.Trim(p[i], `"`)
		}
		add(p, fmt.Sprintf(format, args...))
	}
}

// field gives the template's field for a selector, whether the template marks it required, optional or neither.
func field(tmpl cue.Value, sel cue.Selector) cue.Value {
	for _, s := range []cue.Selector{sel, sel.Required(), sel.Optional()} {
		if f := tmpl.LookupPath(cue.MakePath(s)); f.Exists() {
			return f
		}
	}
	return tmpl.LookupPath(cue.MakePath(sel))
}

// itemOf gives the item value of a Markdown file: its front matter fields and its body as parts.
func itemOf(name string, data []byte) map[string]any {
	it := designinput.Parse(name, data)
	v := map[string]any{}
	for k, x := range it.Fields {
		v[k] = x
	}
	v["body"] = Parts(it.Body)
	return v
}

func file(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "workitem", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// paths gives the paths of errors (the text before ": ").
func paths(errs []string) []string {
	var out []string
	for _, e := range errs {
		out = append(out, strings.SplitN(e, ": ", 2)[0])
	}
	return out
}

// wantOne asks for errors at one path only. A disjunction gives one message per choice, all at that path.
func wantOne(t *testing.T, errs []string, path string) {
	t.Helper()
	ps := paths(errs)
	for _, p := range ps {
		if p != path {
			ps = nil
			break
		}
	}
	if len(ps) == 0 {
		t.Errorf("want errors at %s only, got %d: %v", path, len(errs), errs)
	}
}

// edit replaces old by new in a fixture once, or fails.
func edit(t *testing.T, data []byte, old, new string) []byte {
	t.Helper()
	s := string(data)
	if !strings.Contains(s, old) {
		t.Fatalf("fixture has no %q", old)
	}
	return []byte(strings.Replace(s, old, new, 1))
}

// T-1
func TestWorkItemTemplatesLoad(t *testing.T) {
	set := workItems(t)
	for _, n := range []string{"Card", "DesignInput", "DesignOutput", "Part"} {
		tm := set.Get(n)
		if tm == nil {
			t.Errorf("template %s not in the set %v", n, set.Names())
			continue
		}
		if tm.Schema == nil {
			t.Errorf("template %s has no schema", n)
		}
	}
}

// T-2 (the card, as blessed in W1)
func TestTodaysInputChecksClean(t *testing.T) {
	set := workItems(t)
	for _, f := range []string{"input.md", "output.md"} {
		if errs := errorsOf(t, set, "DesignInput", itemOf(f, file(t, f))); len(errs) > 0 {
			t.Errorf("%s: want no error, got %v", f, errs)
		}
	}
}

// T-3 (the card, as blessed in W1)
func TestPreliminaryInputsNameWhatIsMissing(t *testing.T) {
	set := workItems(t)
	files, _ := filepath.Glob(filepath.Join("..", "..", "..", "prelim", "design-input", "*.md"))
	if len(files) == 0 {
		t.Fatal("no preliminary design inputs found")
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		got := strings.Join(paths(errorsOf(t, set, "DesignInput", itemOf(f, b))), " ")
		for _, want := range []string{"estimate_min", "body.lead", "body.sections.For the person"} {
			if !strings.Contains(got, want) {
				t.Errorf("%s: no error at %s: %s", filepath.Base(f), want, got)
			}
		}
	}
}

// T-4 (DEC-U68)
func TestMissingEstimateIsAnError(t *testing.T) {
	set := workItems(t)
	in := edit(t, file(t, "input.md"), "estimate_min: 120\n", "")
	wantOne(t, errorsOf(t, set, "DesignInput", itemOf("input.md", in)), "estimate_min")
	c := card(t)
	delete(c, "estimate_min")
	wantOne(t, errorsOf(t, set, "Card", c), "estimate_min")
}

// T-5 (DEC-U53)
func TestOutcomeFirst(t *testing.T) {
	set := workItems(t)
	in := edit(t, file(t, "input.md"), "\nOutcome: ", "\nThe outcome: ")
	wantOne(t, errorsOf(t, set, "DesignInput", itemOf("input.md", in)), "body.lead")
}

// T-6
func TestForThePersonFirst(t *testing.T) {
	set := workItems(t)
	src := file(t, "input.md")
	late := edit(t, src, "## For the person\n", "## Decisions first\n\nText.\n\n## For the person\n")
	wantOne(t, errorsOf(t, set, "DesignInput", itemOf("input.md", late)), "body.outline")
	if !strings.Contains(string(src), "## Versions\n") {
		t.Fatal("the fixture has no version list before For the person")
	}
}

// T-7 (DEC-U71)
func TestOutputShape(t *testing.T) {
	set := workItems(t)
	src := file(t, "output.md")
	for _, c := range []struct{ name, old, new, at string }{
		{"no For the person", "### For the person\n\n- The three templates", "### Summary\n\n- The three templates", "body.sections.Design output.sections.For the person"},
		{"no Time", "### Time\n", "### Times\n", "body.sections.Design output.sections.Time"},
		{"Time not last", "- **Lost:** 5 min.\n", "- **Lost:** 5 min.\n\n### After\n\nMore.\n", "body.sections.Design output.outline"},
		{"no Lost", "- **Lost:** 5 min.\n", "", "body.sections.Design output.sections.Time.lead"},
	} {
		errs := errorsOf(t, set, "DesignInput", itemOf("output.md", edit(t, src, c.old, c.new)))
		got := paths(errs)
		// A missing "For the person" also breaks the order of the outline; every error must be in the output part.
		ok := false
		for _, p := range got {
			if p == c.at {
				ok = true
			} else if !strings.HasPrefix(p, "body.sections.Design output") {
				ok = false
				break
			}
		}
		if !ok {
			t.Errorf("%s: want an error at %s, got %v", c.name, c.at, errs)
		}
	}
}

func card(t *testing.T) map[string]any {
	t.Helper()
	var c map[string]any
	if err := yaml.Unmarshal(file(t, "card.yaml"), &c); err != nil {
		t.Fatal(err)
	}
	return c
}

// T-8
func TestCardShape(t *testing.T) {
	set := workItems(t)
	if errs := errorsOf(t, set, "Card", card(t)); len(errs) > 0 {
		t.Errorf("the sample card: want no error, got %v", errs)
	}
	c := card(t)
	c["push and tag"] = nil
	wantOne(t, errorsOf(t, set, "Card", c), "push and tag")
	c = card(t)
	c["kind"] = "story"
	wantOne(t, errorsOf(t, set, "Card", c), "kind")
	c = card(t)
	c["serves"] = []any{}
	wantOne(t, errorsOf(t, set, "Card", c), "serves")
}

// T-9
func TestPartsSkipCodeFences(t *testing.T) {
	body := "# T\n\nOutcome: x.\n\n## A\n\nText a.\n\n```\n## Not a heading\n```\n\n### A1\n\nSub.\n\n## B\n"
	got := Parts(body)
	want := map[string]any{
		"lead":    "# T\n\nOutcome: x.",
		"outline": "A\nB",
		"sections": map[string]any{
			"A": map[string]any{
				"lead":    "Text a.\n\n```\n## Not a heading\n```",
				"outline": "A1",
				"sections": map[string]any{
					"A1": map[string]any{"lead": "Sub.", "outline": "", "sections": map[string]any{}},
				},
			},
			"B": map[string]any{"lead": "", "outline": "", "sections": map[string]any{}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		g, _ := json.MarshalIndent(got, "", " ")
		t.Errorf("parts:\n%s", g)
	}
}

// T-10 (W10)
func TestSchemaOfOpenSections(t *testing.T) {
	tm := workItems(t).Get("DesignInput")
	if tm == nil || tm.Schema == nil {
		t.Fatal("DesignInput has no schema")
	}
	body, _ := tm.Schema["properties"].(map[string]any)["body"].(map[string]any)
	secs, _ := body["properties"].(map[string]any)["sections"].(map[string]any)
	if secs == nil {
		t.Fatalf("no schema for body.sections: %v", body)
	}
	if _, closed := secs["additionalProperties"]; closed {
		t.Errorf("body.sections is closed in the schema: %v", secs)
	}
}
