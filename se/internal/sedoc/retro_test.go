package sedoc

import (
	"encoding/json"
	"io/fs"
	"strings"
	"testing"

	"se/std"
)

// LN2.4 (F22.e): the documents of a retro in the examples are clean, and a wrong answer gives its error.
func TestRetroDocumentExamples(t *testing.T) {
	tp, err := Load(std.FS, "retro")
	if err != nil {
		t.Fatal(err)
	}
	if len(tp.Valid) != 2 {
		t.Errorf("%d valid examples", len(tp.Valid))
	}
	for name, v := range tp.Valid {
		if errs := tp.Check(v, Complete); len(errs) > 0 {
			t.Errorf("%s: %+v", name, errs)
		}
	}
	es, err := fs.ReadDir(std.FS, "retro/examples/invalid")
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
		b, _ := json.Marshal(readJSON(t, "retro/examples/invalid/"+e.Name()))
		_ = json.Unmarshal(b, &want)
		got := tp.Check(readJSON(t, "retro/examples/invalid/"+name+".json"), Complete)
		if len(got) != len(want) {
			t.Errorf("%s: %d errors %+v; want %+v", name, len(got), got, want)
			continue
		}
		for i, g := range got {
			if g.Path != want[i].Path || g.Rule != want[i].Rule || g.Observed != want[i].Observed || g.Allowed != want[i].Allowed || g.Remedy == "" {
				t.Errorf("%s: %+v; want %+v", name, g, want[i])
			}
		}
	}
	if n < 3 {
		t.Errorf("%d invalid examples; want 3 or more", n)
	}
}
