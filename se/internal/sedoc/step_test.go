package sedoc

import (
	"encoding/json"
	"io/fs"
	"path"
	"slices"
	"strings"
	"testing"

	"se/std"
)

// broken is a valid example with one fault: the patch that makes it, and the errors that the gate must give.
type broken struct {
	Fault  string `json:"fault"`
	Patch  []Op   `json:"patch"`
	Errors []struct {
		Path string `json:"path"`
		Rule string `json:"rule"`
		Says string `json:"says"` // a part of what is allowed there
	} `json:"errors"`
}

// steps gives the templates of the outputs of the steps, by the name of their folder.
func steps(t *testing.T) map[string]*Template {
	t.Helper()
	out := map[string]*Template{}
	es, err := fs.ReadDir(std.FS, "step")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range es {
		if !e.IsDir() {
			continue
		}
		tp, err := Load(std.FS, "step/"+e.Name())
		if err != nil {
			t.Fatal(err)
		}
		out[e.Name()] = tp
	}
	return out
}

// TPL1 (F8.f, F44.d, Q5): the example of each step template is clean. Each broken copy of it gives the errors that it
// names and no other, each with a remedy, and there is one for each rule of the template.
func TestStepTemplates(t *testing.T) {
	for name, tp := range steps(t) {
		t.Run(name, func(t *testing.T) {
			if len(tp.Valid) != 1 || !slices.Equal(tp.Ancestry, []string{"se-std/step"}) || tp.Name != "step/"+name {
				t.Fatalf("%d examples, the name %s and the ancestry %v", len(tp.Valid), tp.Name, tp.Ancestry)
			}
			var good any
			for _, v := range tp.Valid {
				good = v
			}
			if errs := tp.Check(good, Complete); len(errs) > 0 {
				t.Fatalf("the example: %+v", errs)
			}
			b, err := fs.ReadFile(std.FS, path.Join("step", name, "examples/broken.json"))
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
			for _, r := range rulesOf(tp, good) {
				if !said[r] {
					t.Errorf("no broken example breaks the rule: %s", r)
				}
			}
		})
	}
}

// rulesOf gives the texts of the rules of tp.
func rulesOf(tp *Template, inst any) []string {
	var out []string
	if it, err := tp.unify(inst).LookupPath(rulesPath()).Fields(); err == nil {
		for it.Next() {
			out = append(out, it.Selector().Unquoted())
		}
	}
	return out
}

// An empty document of any step template lacks fields: none of its rules hides that. A draft may lack them.
func TestAnEmptyStepIsNotComplete(t *testing.T) {
	for name, tp := range steps(t) {
		if errs := tp.Check(map[string]any{}, Complete); len(errs) < 4 || slices.ContainsFunc(errs, func(e Error) bool { return e.Rule != RuleMissing && e.Rule != RuleBroken }) {
			t.Errorf("%s, empty: %+v", name, errs)
		}
		if errs := tp.Check(map[string]any{"title": "T"}, Draft); len(errs) > 0 {
			t.Errorf("%s, a draft: %+v", name, errs)
		}
	}
}

// A question shows its text and not only its name.
func TestAQuestionShowsItsText(t *testing.T) {
	tp := steps(t)["pr-faq-pressure-test"]
	page, _, err := tp.Render(Doc{Template: tp.Ref(), ID: "D1", State: Complete, Instance: tp.Valid["example.json"]})
	if err != nil || !strings.Contains(string(page), "<td>P4: Why now?</td>") {
		t.Errorf("%v: the page has no question P4", err)
	}
}

// The page of a step shows each value of its document, and says of no part that it cannot draw it well.
func TestStepPages(t *testing.T) {
	for name, tp := range steps(t) {
		for _, v := range tp.Valid {
			page, report, err := tp.Render(Doc{Template: tp.Ref(), ID: "D1", State: Complete, Instance: v})
			if err != nil {
				t.Fatal(err)
			}
			for _, c := range report {
				if c.Level != Native {
					t.Errorf("%s: %s", name, c)
				}
			}
			if first, second := strings.Index(string(page), "<dt>Overview<"), strings.Index(string(page), "<h2>"); second >= 0 && second < first {
				t.Errorf("%s: a part stands before the overview", name)
			}
			keys := fieldNames(tp.schema)
			if want := []string{"id", "title", "bottom_line", "overview"}; !slices.Equal(keys[:4], want) {
				t.Errorf("%s: the first fields are %v; want %v", name, keys[:4], want)
			}
			body, _, _ := strings.Cut(string(page), `<script type="application/json"`)
			for _, r := range Rows(v, "") {
				if r.Value != "true" && r.Value != "false" && !strings.Contains(body, strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&#34;", "'", "&#39;").Replace(r.Value)) {
					t.Errorf("%s: the page lacks %s: %s", name, r.Pointer, r.Value)
				}
			}
		}
	}
}
