package sedoc

import (
	"encoding/json"
	"io/fs"
	"path"
	"slices"
	"strings"
	"testing"

	"se/internal/io/files"
	"se/internal/process"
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

// serves: F8.f, F61.i
// The example of a form says what each of its steps must say, and names the first item that the step must trace. So the form and the step
// cannot drift apart.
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
}

// serves: F8.f, F61.e
// The end of the step reads a point of an earlier gate on one line, and each part of the handover on a line of its own. The form is that of
// all seven gate preparations.
func TestTheGatePreparationReadsAsLines(t *testing.T) {
	tps, examples := forms(t)
	tp := tps["gate-preparation"]
	if want := []string{"1.10", "2.4", "3.5", "4.5", "5.7", "6.9", "7.5"}; !slices.Equal(tp.Steps, want) {
		t.Errorf("the steps of the form are %v; want %v", tp.Steps, want)
	}
	home, err := tp.Home(Doc{Template: tp.Ref(), ID: "GP-5", State: Complete, Instance: examples["gate-preparation"]})
	if err != nil {
		t.Fatal(err)
	}
	f := files.NewFake(files.Rules{})
	_ = f.Seed("ch5/gate-prep/p.md", home)
	text, err := state.Text(f, "ch5/gate-prep/")
	for _, w := range []string{"\n- Point: gate-4 OP2 State: done Seen: ch5/decision-record/DR-1.md\n", "\n- Start: DR-1, then AL1\n", "\n- Goals: It works with no network.", "\n- Asked: F12 of chapter 3",
		"\n- Last review: Point: OP1: the second budget has no source State: done\n", "\n- Stays open: n-12: "} {
		if err != nil || !strings.Contains(text, w) {
			t.Errorf("no line %q: %v\n%s", w, err, text)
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
		for _, c := range report {
			if c.Level != Native {
				t.Errorf("%s: %s", name, c)
			}
		}
		body, _, _ := strings.Cut(string(page), `<script type="application/json"`)
		for _, r := range Rows(examples[name], "") { // the way of a flow is its arrow and its column
			if !strings.HasSuffix(r.Pointer, "/way") && !strings.Contains(body, strings.NewReplacer("&", "&amp;", `"`, "&#34;", "'", "&#39;").Replace(r.Value)) {
				t.Errorf("%s: the page lacks %s: %s", name, r.Pointer, r.Value)
			}
		}
	}
}
