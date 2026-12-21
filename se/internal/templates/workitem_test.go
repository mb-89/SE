package templates

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"gopkg.in/yaml.v3"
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
	walk(tm.Value.Unify(v), tm.Value, nil, func(p []string, m string, _ cue.Value) { add(p, m) })
	sort.Strings(out)
	return out
}

// itemOf gives the item value of a Markdown file: its front matter fields, through JSON as the index keeps them,
// and its body as parts.
func itemOf(name string, data []byte) map[string]any {
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	v := map[string]any{}
	body := text
	if rest, ok := strings.CutPrefix(text, "---\n"); ok {
		if end := strings.Index(rest, "\n---\n"); end >= 0 {
			var front map[string]any
			if yaml.Unmarshal([]byte(rest[:end]), &front) == nil {
				if b, err := json.Marshal(front); err == nil {
					_ = json.Unmarshal(b, &v)
				}
			}
			body = rest[end+5:]
		}
	}
	v["body"] = Parts(body)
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
	for _, n := range []string{"DesignInput", "DesignOutput", "Part"} {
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

// cockpitTemplate matches the line of tools/cockpit/cockpit.html that carries the export of workItem (PS2.10 D4).
var cockpitTemplate = regexp.MustCompile(`(?m)^\s*const TEMPLATE = (\{.*\}); // work-item-template\b`)

// PS2.10 T7 (D4): the cockpit carries the work item template as the CUE file defines it, enums included.
func TestWorkItemTemplateInCockpit(t *testing.T) {
	want, err := workItems(t).Data("workItem")
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "tools", "cockpit", "cockpit.html"))
	if err != nil {
		t.Fatal(err)
	}
	line, _ := json.Marshal(want)
	// Through JSON, as the page reads it: numbers are float64 on both sides.
	if err := json.Unmarshal(line, &want); err != nil {
		t.Fatal(err)
	}
	m := cockpitTemplate.FindSubmatch(b)
	if m == nil {
		t.Fatalf("cockpit.html has no line `const TEMPLATE = {...}; // work-item-template`; write it in <script id=\"item-checks\">:\n  const TEMPLATE = %s; // work-item-template (PS2.10): the export of workItem, se/process/templates/work-item/work-item.cue", line)
	}
	var got any
	if err := json.Unmarshal(m[1], &got); err != nil {
		t.Fatalf("the template line of cockpit.html is no JSON: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the cockpit's work item template differs from work-item.cue; write this JSON in its line:\n%s", line)
	}
}

// PS2.10 T8: each question ID is unique in the template, and has the letter of its chapter.
func TestWorkItemQuestionIDs(t *testing.T) {
	d, err := workItems(t).Data("workItem")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, c := range d.(map[string]any)["chapters"].([]any) {
		ch := c.(map[string]any)
		letter := map[string]string{"Overview": "O", "Design": "D", "Implementation": "M", "Field report": "F"}[ch["name"].(string)]
		for _, q := range ch["questions"].([]any) {
			id := q.(map[string]any)["id"].(string)
			if seen[id] || !strings.HasPrefix(id, letter) {
				t.Errorf("question %s in %s: a double ID or not of letter %q", id, ch["name"], letter)
			}
			seen[id] = true
		}
	}
}

// T3 (SET1.4, card): #Card is no longer in se/process/templates, and no code checks a card with templates.Check: the
// card is a template of se-std, checked by the write gate.
func TestCardOldPathGone(t *testing.T) {
	set := workItems(t)
	if set.Get("Card") != nil {
		t.Errorf("the template Card is still in the set %v", set.Names())
	}
	err := fs.WalkDir(Default(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(Default(), p)
		if err == nil && strings.Contains(string(b), "#Card") {
			t.Errorf("%s still has #Card", p)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat("testdata/workitem/card.yaml"); err == nil {
		t.Error("the old card fixture is still in testdata")
	}
}
