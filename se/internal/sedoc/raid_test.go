package sedoc

import (
	"encoding/json"
	"io/fs"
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
	if len(types) != 6 {
		t.Errorf("the right examples have the types %v; want all six", types)
	}
	es, err := fs.ReadDir(std.FS, "item/raid/examples/invalid")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range es {
		name, ok := strings.CutSuffix(e.Name(), ".expect.json")
		if !ok {
			continue
		}
		n++
		var want []Error
		b, _ := json.Marshal(readJSON(t, "item/raid/examples/invalid/"+e.Name()))
		_ = json.Unmarshal(b, &want)
		got := tp.Check(readJSON(t, "item/raid/examples/invalid/"+name+".json"), Complete)
		if len(got) != 1 || len(want) != 1 || got[0].Path != want[0].Path || got[0].Rule != want[0].Rule ||
			got[0].Observed != want[0].Observed || got[0].Allowed != want[0].Allowed || got[0].Remedy == "" {
			t.Errorf("%s: %+v; want %+v", name, got, want)
		}
	}
	if n < 9 {
		t.Errorf("%d wrong examples; want 9 or more", n)
	}
}
