package sedoc

import (
	"encoding/json"
	"io/fs"
	"path"
	"slices"
	"strings"
	"testing"

	"cuelang.org/go/cue"

	"se/internal/docpath"
	"se/internal/io/files"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/work/output"
	"se/internal/work/state"
	processfiles "se/process"
	"se/std"
)

// broken is the example of a form with one fault: the patch that makes it, and the errors that the gate must give.
type broken struct {
	Fault  string `json:"fault"`
	Patch  []Op   `json:"patch"`
	Errors []struct {
		Path string `json:"path"`
		Rule string `json:"rule"`
		Says string `json:"says"` // a part of what is allowed there
	} `json:"errors"`
}

// forms gives each form by the name of its folder, with its example.
func forms(t *testing.T) (map[string]*Template, map[string]any) {
	t.Helper()
	es, err := fs.ReadDir(std.FS, "form")
	if err != nil {
		t.Fatal(err)
	}
	tps, examples := map[string]*Template{}, map[string]any{}
	for _, e := range es {
		if !e.IsDir() {
			continue
		}
		tp, err := Load(std.FS, "form/"+e.Name())
		if err != nil {
			t.Fatal(err)
		}
		if len(tp.Valid) != 1 || !slices.Equal(tp.Ancestry, []string{"se-std/form"}) || tp.Name != "form/"+e.Name() {
			t.Fatalf("%s: %d examples, the name %s and the ancestry %v", e.Name(), len(tp.Valid), tp.Name, tp.Ancestry)
		}
		tps[e.Name()] = tp
		for _, v := range tp.Valid {
			examples[e.Name()] = v
		}
	}
	return tps, examples
}

// F8.f, F44.d, Q5: the example of each form is clean. Each broken copy of it gives the errors that it names and no other,
// each with a remedy, and there is one for each rule of the form.
func TestForms(t *testing.T) {
	tps, examples := forms(t)
	for name, tp := range tps {
		t.Run(name, func(t *testing.T) {
			good := examples[name]
			if errs := tp.Check(good, Complete); len(errs) > 0 {
				t.Fatalf("the example: %+v", errs)
			}
			b, err := fs.ReadFile(std.FS, path.Join(tp.Name, "examples/broken.json"))
			if err != nil {
				t.Fatal(err)
			}
			var faults []broken
			if err := json.Unmarshal(b, &faults); err != nil || len(faults) == 0 {
				t.Fatalf("%d broken examples: %v", len(faults), err)
			}
			said := map[string]bool{}
			for _, f := range faults {
				bad, err := Apply(good, f.Patch, "")
				if err != nil {
					t.Errorf("%s: %v", f.Fault, err)
					continue
				}
				got := tp.Check(bad, Complete)
				ok := len(got) == len(f.Errors)
				for i := range got {
					said[got[i].Allowed] = true
					ok = ok && got[i].Path == f.Errors[i].Path && got[i].Rule == f.Errors[i].Rule &&
						strings.Contains(got[i].Allowed, f.Errors[i].Says) && got[i].Remedy != ""
				}
				if !ok {
					t.Errorf("%s:\ngot  %+v\nwant %+v", f.Fault, got, f.Errors)
				}
			}
			if it, err := tp.unify(good).LookupPath(rulesPath()).Fields(); err == nil {
				for it.Next() {
					if r := it.Selector().Unquoted(); !said[r] {
						t.Errorf("no broken example breaks the rule: %s", r)
					}
				}
			}
		})
	}
}

// An empty form lacks fields, and none of its rules hides that. A draft may lack them.
func TestAnEmptyFormIsNotComplete(t *testing.T) {
	tps, _ := forms(t)
	for name, tp := range tps {
		if errs := tp.Check(map[string]any{}, Complete); len(errs) < 2 || slices.ContainsFunc(errs, func(e Error) bool { return e.Rule != RuleMissing }) {
			t.Errorf("%s, empty: %+v", name, errs)
		}
		if errs := tp.Check(map[string]any{"title": "T"}, Draft); len(errs) > 0 {
			t.Errorf("%s, a draft: %+v", name, errs)
		}
	}
}

// F61.i: the example of a form says what each of its steps must say, and names the first item that the step must trace.
// The process gives a form only to a step that the form names.
func TestAFormSaysWhatItsStepsAsk(t *testing.T) {
	m, fds := process.Load(processfiles.Full)
	if len(fds) > 0 {
		t.Fatal(fds)
	}
	uses := map[string]process.Use{}
	for _, u := range m.Uses() {
		uses[u.ID] = u
	}
	tps, examples := forms(t)
	for name, tp := range tps {
		home, err := tp.Home(Doc{Template: tp.Ref(), ID: "D1", State: Complete, Instance: examples[name]})
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range tp.Steps {
			if len(uses[id].Holds) == 0 {
				t.Errorf("%s: the process asks nothing of step %s", name, id)
				continue
			}
			f := files.NewFake(files.Rules{})
			h := uses[id].Holds[0]
			for _, n := range h.Names {
				_ = f.Seed(n.From+"items.md", []byte("- "+n.Prefix+"1: one thing\n"))
			}
			_ = f.Seed(h.In+"form.md", home)
			lacks, err := state.Missing(uses[id].Holds[:1], f)
			if err != nil {
				t.Fatal(err)
			}
			if len(lacks) > 0 {
				t.Errorf("%s, step %s: %q", name, id, lacks)
			}
		}
	}
	for id, u := range uses {
		name, ok := strings.CutPrefix(u.Form, "form/")
		if ok && (tps[name] == nil || !slices.Contains(tps[name].Steps, id)) {
			t.Errorf("step %s has the form %s, which does not name it", id, u.Form)
		}
	}
}

// F8.f: a risk has the register's words, tripwire and fallback. An output with the words from before them stays done.
func TestARiskHasTheWordsOfTheRegister(t *testing.T) {
	m, _ := process.Load(processfiles.Full)
	var holds []msg.Hold
	for _, u := range m.Uses() {
		if u.ID == "1.6" {
			holds = u.Holds
		}
	}
	raid, err := Load(std.FS, "item/raid")
	if err != nil || len(holds) != 1 {
		t.Fatalf("%d holds, %v", len(holds), err)
	}
	for _, l := range holds[0].Items.Labels {
		if !slices.ContainsFunc(docpath.Names(raid.schema), func(n string) bool { return output.FieldName(n) == l.Name }) {
			t.Errorf("the register has no field for %q", l.Name)
		}
	}
	for text, want := range map[string]string{
		"- K1: Rain gets in. Tripwire: the case is wet inside. Fallback: we glue the plug.": "",
		"- K1: Rain gets in. Sign: the case is wet inside. Answer: we glue the plug.":       "",
		"- K1: Rain gets in. Sign: the case is wet inside.":                                 `no "Fallback: ..."`,
		"- K1: Rain gets in. Fallback: we glue the plug.":                                   `no "Tripwire: ..."`,
	} {
		f := files.NewFake(files.Rules{})
		_ = f.Seed("ch1/top-risks/risks.md", []byte(text))
		got, err := state.Missing(holds, f)
		if all := strings.Join(got, "\n"); err != nil || (all == "") != (want == "") || !strings.Contains(all, want) {
			t.Errorf("%s: %q, want %q (%v)", text, all, want, err)
		}
	}
}

// The page of a form shows each value of its document, and says of no part that it cannot draw it well.
func TestFormPages(t *testing.T) {
	tps, examples := forms(t)
	for name, tp := range tps {
		page, report, err := tp.Render(Doc{Template: tp.Ref(), ID: "D1", State: Complete, Instance: examples[name]})
		if err != nil {
			t.Fatal(err)
		}
		if len(report) != 0 {
			t.Errorf("%s: %v", name, report)
		}
		body, _, _ := strings.Cut(string(page), `<script type="application/json"`)
		for _, r := range Rows(examples[name], "") { // the way of a flow is its arrow and its column
			if !strings.HasSuffix(r.Pointer, "/way") && !strings.Contains(body, strings.NewReplacer("&", "&amp;", `"`, "&#34;", "'", "&#39;").Replace(r.Value)) {
				t.Errorf("%s: the page lacks %s: %s", name, r.Pointer, r.Value)
			}
		}
	}
}

// TPL1.20 (F8.f): the page of a Pugh matrix shows the reason of each mark, what a candidate combines and the choice of the
// person, as text and not only under the mouse.
func TestPughPageShowsItsReasons(t *testing.T) {
	tp := pugh(t)
	page, _, err := tp.Render(Doc{Template: tp.Ref(), ID: "D1", State: Complete, Instance: tp.Valid["bike-light.json"]})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"-1 Price: two sensors", "<li>Sensor light</li><li>Dynamo light</li>", ">Sensor and screw</div>",
		">cost of the parts</div>", ">Q4</div>", "falls from 3 to 1", "Suggestion: Sensor and screw</p>"} {
		if !strings.Contains(string(page), want) {
			t.Errorf("the page lacks %s", want)
		}
	}
}

// TPL1.14: the phases of the applicability matrix are those of the requirement template, which has its own list.
func TestPhasesAreThoseOfARequirement(t *testing.T) {
	src, err := fs.ReadFile(std.FS, "item/requirement/content.cue")
	if err != nil {
		t.Fatal(err)
	}
	var here []string
	tps, _ := forms(t)
	it, err := tps["applicability-matrix"].schema.LookupPath(cue.MakePath(cue.Hid("_names", "_"))).Fields()
	if err != nil {
		t.Fatal(err)
	}
	for it.Next() {
		here = append(here, `"`+it.Selector().Unquoted()+`"`)
	}
	if want := "#Phase: " + strings.Join(here, " | ") + "\n"; !strings.Contains(string(src), want) {
		t.Errorf("the requirement template lacks the line %s", want)
	}
}

// A draft may give the reason of a mark before the mark, and the template sets each mark of the datum, so its reason can stand alone in
// a complete document. The page shows the reason all the same, and no mark in the cell.
func TestAReasonWithoutAMarkIsShown(t *testing.T) {
	tp := pugh(t)
	for state, k := range map[string]int{Draft: 1, Complete: 0} { // the first candidate is the datum
		inst := clone(tp.Valid["bike-light.json"]).(map[string]any)
		inst["candidates"].([]any)[k].(map[string]any)["marks"].(map[string]any)["price"] = map[string]any{"because": "nobody asked yet"}
		if errs := tp.Check(inst, state); len(errs) > 0 {
			t.Fatalf("%s: %+v", state, errs)
		}
		page, _, err := tp.Render(Doc{Template: tp.Ref(), ID: "D1", State: state, Instance: inst})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(page), "0 Price: nobody asked yet") || strings.Count(string(page), "<td></td>") != 2 { // the cell, and the weight of the total
			t.Errorf("%s: the reason is not shown, or its cell has a mark:\n%s", state, page)
		}
	}
}

// A draft of a context may lack the stories of one that is outside: its place stays empty.
func TestAContextWithoutStories(t *testing.T) {
	tps, examples := forms(t)
	tp, inst := tps["context"], clone(examples["context"]).(map[string]any)
	for _, o := range inst["outside"].([]any) {
		delete(o.(map[string]any), "stories")
	}
	page, _, err := tp.Render(Doc{Template: tp.Ref(), ID: "D1", State: Draft, Instance: inst})
	if err != nil || strings.Contains(string(page), "nil") || !strings.Contains(string(page), `<td class="se-none"></td>`) {
		t.Errorf("%v\n%s", err, page)
	}
}
