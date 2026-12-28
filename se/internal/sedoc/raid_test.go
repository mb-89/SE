package sedoc

import (
	"encoding/json"
	"io/fs"
	"maps"
	"strings"
	"testing"

	"se/std"
)

// TestRaidTemplateExamples (PS2.8, F44.d): one right entry of each type passes; each wrong example gives exactly its one
// error, with what the template allows there.
func TestRaidTemplateExamples(t *testing.T) {
	tp, err := Load(std.FS, "item/raid")
	if err != nil {
		t.Fatal(err)
	}
	types := map[string]bool{}
	for name, v := range tp.Valid {
		if errs := tp.Check(v, Complete); len(errs) != 0 {
			t.Errorf("%s: %+v; want no error", name, errs)
		}
		kind, _ := v.(map[string]any)["type"].(string)
		types[kind] = true
	}
	v, _ := tp.Valid["risk.json"].(map[string]any) // a file of its own can have sections below its text
	v = maps.Clone(v)
	v["body"] = Parts("It breaks.\n\n## Proposed, not decided\n\nIt burns.\n")
	if errs := tp.Check(v, Complete); len(errs) != 0 {
		t.Errorf("an entry with a section: %+v", errs)
	}
	if len(types) != 6 {
		t.Errorf("the right examples have the types %v; want all six", types)
	}
	if n := wrongExamples(t, tp, "item/raid"); n < 9 {
		t.Errorf("%d wrong examples; want 9 or more", n)
	}
}

// TestRequirementTemplateExamples: a requirement with each field of its record passes, also with a change that nobody decided
// yet beside it; a requirement without one of the fields gives exactly that error (F44.d).
func TestRequirementTemplateExamples(t *testing.T) {
	tp, err := Load(std.FS, "item/requirement")
	if err != nil {
		t.Fatal(err)
	}
	for name, v := range tp.Valid {
		if errs := tp.Check(v, Complete); len(errs) != 0 {
			t.Errorf("%s: %+v; want no error", name, errs)
		}
	}
	if len(tp.Valid) < 3 {
		t.Errorf("%d right examples; want 3 or more", len(tp.Valid))
	}
	if n := wrongExamples(t, tp, "item/requirement"); n < 7 {
		t.Errorf("%d wrong examples; want 7 or more", n)
	}
}

// wrongExamples checks that each wrong example of the template in dir gives exactly its one error, and gives how many there are.
func wrongExamples(t *testing.T, tp *Template, dir string) (n int) {
	t.Helper()
	dir += "/examples/invalid/"
	es, err := fs.ReadDir(std.FS, strings.TrimSuffix(dir, "/"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range es {
		name, ok := strings.CutSuffix(e.Name(), ".expect.json")
		if !ok {
			continue
		}
		n++
		var want []Error
		b, _ := json.Marshal(readJSON(t, dir+e.Name()))
		_ = json.Unmarshal(b, &want)
		got := tp.Check(readJSON(t, dir+name+".json"), Complete)
		if len(got) != 1 || len(want) != 1 || got[0].Path != want[0].Path || got[0].Rule != want[0].Rule ||
			got[0].Observed != want[0].Observed || got[0].Allowed != want[0].Allowed || got[0].Remedy == "" {
			t.Errorf("%s: %+v; want %+v", name, got, want)
		}
	}
	return n
}
