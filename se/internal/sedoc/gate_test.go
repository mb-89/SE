package sedoc

import (
	"encoding/json"
	"io/fs"
	"maps"
	"strings"
	"testing"

	"se/std"
)

func pugh(t *testing.T) *Template {
	t.Helper()
	tp, err := Load(std.FS, "pugh")
	if err != nil {
		t.Fatal(err)
	}
	return tp
}

func readJSON(t *testing.T, p string) any {
	t.Helper()
	b, err := fs.ReadFile(std.FS, p)
	if err != nil {
		t.Fatal(err)
	}
	v, err := decode(b)
	if err != nil {
		t.Fatalf("%s: %v", p, err)
	}
	return v
}

// T1 (SET1.1): every valid example of se-std/pugh passes the gate as complete.
func TestPughExamplesPass(t *testing.T) {
	tp := pugh(t)
	if len(tp.Valid) < 2 {
		t.Fatalf("%d valid examples; want 2 or more", len(tp.Valid))
	}
	for name, v := range tp.Valid {
		if errs := tp.Check(v, Complete); len(errs) != 0 {
			t.Errorf("%s: %+v", name, errs)
		}
	}
}

// T2 (SET1.1): each invalid example gives its expected error, with the allowed values; nothing else.
func TestPughInvalidExamples(t *testing.T) { invalidExamples(t, pugh(t)) }

// invalidExamples checks each invalid example of the template tp against the errors beside it.
func invalidExamples(t *testing.T, tp *Template) {
	t.Helper()
	es, err := fs.ReadDir(std.FS, tp.Name+"/examples/invalid")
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
		b, _ := json.Marshal(readJSON(t, tp.Name+"/examples/invalid/"+e.Name()))
		_ = json.Unmarshal(b, &want)
		got := tp.Check(readJSON(t, tp.Name+"/examples/invalid/"+name+".json"), Complete)
		if len(got) != len(want) {
			t.Errorf("%s: %d errors %+v; want %+v", name, len(got), got, want)
			continue
		}
		for i := range want {
			g := got[i]
			if g.Path != want[i].Path || g.Rule != want[i].Rule || g.Observed != want[i].Observed || g.Allowed != want[i].Allowed {
				t.Errorf("%s: %+v; want %+v", name, g, want[i])
			}
			if g.Remedy == "" {
				t.Errorf("%s: no remedy", name)
			}
		}
	}
	if n < 3 {
		t.Errorf("%d invalid examples; want 3 or more", n)
	}
}

// T3 (SET1.1): a draft may miss values but never break one; complete names a missing field in its remedy.
func TestDraftMayMissNotBreak(t *testing.T) {
	tp := pugh(t)
	draft := map[string]any{"title": "T", "criteria": []any{map[string]any{"key": "cost", "label": "Cost", "weight": 3.0}}}
	if errs := tp.Check(draft, Draft); len(errs) != 0 {
		t.Errorf("a draft with no candidates: %+v", errs)
	}
	bad := map[string]any{"title": "T", "criteria": []any{map[string]any{"key": "cost", "label": "Cost", "weight": 3.0}},
		"candidates": []any{map[string]any{"key": "a", "label": "A", "marks": map[string]any{"cost": map[string]any{"mark": 7.0}}}}}
	errs := tp.Check(bad, Draft)
	if len(errs) != 1 || errs[0].Path != "/candidates/0/marks/cost/mark" {
		t.Errorf("a draft with a wrong mark: %+v", errs)
	}
	errs = tp.Check(draft, Complete)
	var named bool
	for _, e := range errs {
		if e.Rule == RuleMissing && e.Path == "/candidates" && strings.Contains(e.Remedy, "/candidates") {
			named = true
		}
	}
	if !named {
		t.Errorf("complete with no candidates: %+v; want a missing /candidates named in its remedy", errs)
	}
	if errs := tp.Check(draft, "done"); len(errs) != 1 || errs[0].Rule != RuleState {
		t.Errorf("state done: %+v", errs)
	}
}

// A wrong criterion key takes away the place of the marks that use it: the gate names the wrong key, and the mark
// of that key in a candidate that is not the datum as unknown (SET1.1 D6: every wrong place is named).
func TestWrongKeyNamesItsMarks(t *testing.T) {
	tp := pugh(t)
	var inst any
	err := json.Unmarshal([]byte(`{"title": "T",
		"criteria": [{"key": "Cost", "label": "C", "weight": 3}, {"key": "time", "label": "T", "weight": 2}],
		"candidates": [{"key": "a", "label": "A", "marks": {"Cost": {"mark": 0}, "time": {"mark": 0}}},
			{"key": "b", "label": "B", "marks": {"Cost": {"mark": 1}, "time": {"mark": 2}}}],
		"datum": "a"}`), &inst)
	if err != nil {
		t.Fatal(err)
	}
	for _, state := range []string{Draft, Complete} {
		got := map[string]string{}
		for _, e := range tp.Check(inst, state) {
			got[e.Path] = e.Rule
		}
		want := map[string]string{"/criteria/0/key": RuleValue, "/candidates/1/marks/Cost": RuleUnknown}
		if !maps.Equal(got, want) {
			t.Errorf("%s, a wrong criterion key: %v; want %v", state, got, want)
		}
	}
}

// A list where one word is wanted is one wrong value, whatever its entries hold: the error names the words.
func TestAListInPlaceOfAWordNamesTheWords(t *testing.T) {
	tps, examples := forms(t)
	row := map[string]any{"options": []any{"a", "b"}, "gives": "g", "verdict": "kept", "because": "b"}
	for _, wrong := range []any{[]any{row}, []any{[]any{row}}, []any{"kept"}} {
		bad, err := Apply(examples["combinations"], []Op{{Op: "replace", Path: "/combinations/0/verdict", Value: wrong}}, "")
		if err != nil {
			t.Fatal(err)
		}
		errs := tps["combinations"].Check(bad, Draft)
		if len(errs) != 1 || errs[0].Path != "/combinations/0/verdict" || errs[0].Rule != RuleValue || errs[0].Allowed != `"kept", "dropped", "for the person"` {
			t.Errorf("%v: %+v", wrong, errs)
		}
	}
}

// An entry of a wrong kind makes CUE lose its whole list: the error still names what an entry may hold.
func TestAWrongEntryNamesItsFields(t *testing.T) {
	tp, err := Load(std.FS, "form/usage")
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range tp.Valid {
		v.(map[string]any)["usage"].([]any)[1] = "x"
		if errs := tp.Check(v, Draft); len(errs) != 1 || errs[0].Path != "/usage/1" || errs[0].Allowed != "an object with story, try_this, see_this" {
			t.Errorf("%+v", errs)
		}
	}
}
