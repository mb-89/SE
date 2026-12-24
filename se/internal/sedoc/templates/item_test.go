package templates

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"runtime"
	. "se/internal/sedoc"
	"slices"
	"strings"
	"testing"

	"se/internal/io/files"
	"se/std"
)

// itemsOf gives the service of a project that has the files tree (path -> text).
func itemsOf(t *testing.T, tree map[string]string) (*Service, *files.Fake) {
	t.Helper()
	f := files.NewFake(files.Rules{})
	for p, text := range tree {
		if err := f.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	return &Service{Std: std.FS, Files: f}, f
}

// kinds gives the errors as "<kind> <field>", sorted.
func kinds(errs []Error) []string {
	var out []string
	name := map[string]string{RuleValue: "value", RuleUnknown: "unknown", RuleMissing: "missing"}
	for _, e := range errs {
		out = append(out, name[e.Rule]+" "+e.Field())
	}
	slices.Sort(out)
	return out
}

func copyOf(t *testing.T, v any) map[string]any {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var x map[string]any
	if err := json.Unmarshal(b, &x); err != nil {
		t.Fatal(err)
	}
	return x
}

// TestItemTemplatesOfSeStd (SET1.5, F44.d): each item template of se-std takes its own examples; a wrong type, an unknown
// field and a missing field give three errors.
func TestItemTemplatesOfSeStd(t *testing.T) {
	s, _ := itemsOf(t, nil)
	for name, c := range map[string]struct{ wrong, missing string }{
		"requirement": {"kind", "why"}, "stepitem": {"role", "sipoc"}, "sipoc": {"process", "outputs"}, "part": {"lead", "outline"},
		"designinput": {"estimate_min", "serves"}, "designoutput": {"lead", "outline"}, "card": {"kind", "do"},
	} {
		tp, err := s.ItemTemplate(name)
		if err != nil {
			t.Fatal(err)
		}
		if len(tp.Valid) == 0 {
			t.Errorf("%s has no example", tp.Ref())
		}
		for _, n := range slices.Sorted(maps.Keys(tp.Valid)) {
			if errs := tp.Check(tp.Valid[n], Complete); len(errs) > 0 {
				t.Errorf("%s refuses its example %s: %v", tp.Ref(), n, kinds(errs))
			}
			bad := copyOf(t, tp.Valid[n])
			bad[c.wrong], bad["colour"] = []any{true}, "red"
			delete(bad, c.missing)
			want := []string{"missing " + c.missing, "unknown colour", "value " + c.wrong}
			if errs := tp.Check(bad, Complete); !slices.Equal(kinds(errs), want) {
				t.Errorf("%s, %s with three faults: %v; want %v", tp.Ref(), n, kinds(errs), want)
			}
		}
	}
	for _, ref := range []string{"nosuch", "", "acme/risk@1.0.0", "a/b"} {
		if _, err := s.ItemTemplate(ref); err != ErrNoTemplate {
			t.Errorf("%q: %v; want that there is no such template", ref, err)
		}
	}
}

// The preliminary design inputs have another shape, and the check names what each lacks (PS2.6 T-3).
func TestPreliminaryInputsNameWhatIsMissing(t *testing.T) {
	s, _ := itemsOf(t, nil)
	tp, err := s.ItemTemplate("DesignInput")
	if err != nil {
		t.Fatal(err)
	}
	fs, _ := filepath.Glob("../../../../prelim/design-input/*.md")
	if len(fs) == 0 {
		t.Fatal("no preliminary design inputs found")
	}
	for _, f := range fs {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		got := kinds(s.CheckItem(tp, nil, strings.ReplaceAll(string(b), "\r\n", "\n")))
		for _, want := range []string{"missing estimate_min", "value body.lead", "missing body.sections.For the person"} {
			if !slices.Contains(got, want) {
				t.Errorf("%s: no %q in %v", filepath.Base(f), want, got)
			}
		}
	}
}

// TestOldTemplatePlaceIsEmpty (SET1.5): se/process/templates holds no template; se-std is the one place.
func TestOldTemplatePlaceIsEmpty(t *testing.T) {
	err := fs.WalkDir(os.DirFS("../../../process"), ".", func(p string, _ fs.DirEntry, err error) error {
		if strings.HasPrefix(p, "templates/") && path.Ext(p) == ".cue" {
			t.Errorf("se/process/%s is a template outside se/std", p)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Checks of items keep no item: a CUE context keeps all that was compiled in it, and the daemon lives long.
func TestCheckKeepsNoItem(t *testing.T) {
	s, _ := itemsOf(t, nil)
	r, err := s.ItemTemplate("requirement")
	if err != nil {
		t.Fatal(err)
	}
	heap := func() uint64 {
		var m runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&m)
		return m.HeapAlloc
	}
	run := func(from, n int) {
		for i := range n {
			it := copyOf(t, r.Valid["one-sentence.json"])
			it["title"] = fmt.Sprintf("Title %d", from+i)
			if i%10 == 0 {
				it["strange"] = "x"
			}
			s.CheckItem(r, it, "")
		}
	}
	run(0, 300)
	before := heap()
	run(300, 900)
	after := heap()
	runtime.KeepAlive(r) // it lives on, as in the daemon
	if after > before+2<<20 {
		t.Errorf("the heap grew from %d MB to %d MB in 900 checks", before>>20, after>>20)
	}
}

// own are the files of a project whose requirement starts from the one of SE: it has one more field, and a narrower kind.
func own() map[string]string {
	return map[string]string{
		"templates/module.yaml": "templates:\n  data: [requirement, rig]\n",
		"templates/requirement/content.cue": "template: {name: \"requirement\", version: \"2.1.0\", extends: \"se-std/item/requirement\"}\n\n" +
			"// Requirement is a requirement of the pump.\n#Requirement: open & {\n\tkind: \"functional\" | \"quality\"\n\t// Who answers for it.\n\towner!: string & !=\"\"\n}\n",
		"templates/rig/content.cue": "template: {name: \"rig\", version: \"0.1.0\", home: \"front-matter\"}\n\n#Rig: {id!: string, template?: string, load!: int}\n",
		"templates/rig/layout.cue":  "layout: #Document & {node: \"document\", title: \"/id\", children: []}\n",
		"templates/note.md":         "# A template of a note\n", // the Markdown templates of the project stand there too
	}
}

// TestProjectTemplateComesLast (SET1.5, Q17.a, F44.d): the project's requirement adds one field and narrows another. An
// item that names requirement is checked against it, and so is a new kind of item.
func TestProjectTemplateComesLast(t *testing.T) {
	s, f := itemsOf(t, own())
	tp, err := s.ItemTemplate("requirement@708ee71f")
	if err != nil {
		t.Fatal(err)
	}
	if tp.Ref() != "project/requirement@2.1.0" || !slices.Equal(tp.Parents, []string{"Requirement", "Item"}) {
		t.Errorf("the template %s with the parents %v", tp.Ref(), tp.Parents)
	}
	base, err := s.ItemTemplate("se-std/item/requirement@1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	it := copyOf(t, base.Valid["one-sentence.json"])
	if got := kinds(s.CheckItem(tp, it, "")); !slices.Equal(got, []string{"missing owner"}) {
		t.Errorf("an item with no owner: %v", got)
	}
	it["owner"], it["kind"], it["colour"] = "the pump team", "constraint", "red"
	if got := kinds(s.CheckItem(tp, it, "")); !slices.Equal(got, []string{"unknown colour", "value kind"}) {
		t.Errorf("a kind that the project left out: %v", got)
	}
	if got := kinds(s.CheckItem(base, it, "")); !slices.Equal(got, []string{"unknown colour", "unknown owner"}) {
		t.Errorf("the template of SE changed: %v", got)
	}
	rig, err := s.ItemTemplate("rig")
	if err != nil {
		t.Fatal(err)
	}
	if got := kinds(s.CheckItem(rig, map[string]any{"id": "R1", "load": "x"}, "Text.\n")); !slices.Equal(got, []string{"value load"}) {
		t.Errorf("a new kind of item: %v", got)
	}
	// A changed file counts from the next reading of the set on.
	_ = f.Seed("templates/rig/content.cue", []byte(strings.Replace(own()["templates/rig/content.cue"], "load!: int", "load!: string", 1)))
	was := s.Own()
	if rig, err = s.ItemTemplate("rig"); err != nil || len(s.CheckItem(rig, map[string]any{"id": "R1", "load": "x"}, "")) != 0 || was == "" {
		t.Errorf("the changed template is not in use: %v", err)
	}
}

// TestProjectSetRemoved (SET1.5, Q17.a): with the folder gone, or with Markdown files alone in it, the template of SE holds
// again, and the kind of item that the project had is unknown.
func TestProjectSetRemoved(t *testing.T) {
	s, f := itemsOf(t, own())
	if tp, err := s.ItemTemplate("requirement"); err != nil || tp.Mod != ProjectSet {
		t.Fatalf("the project's template: %v", err)
	}
	f.Delete("templates/module.yaml")
	if h := s.Own(); h != "" {
		t.Errorf("a folder with no module.yaml is a set: %s", h)
	}
	if tp, err := s.ItemTemplate("requirement"); err != nil || tp.Ref() != "se-std/item/requirement@1.0.0" {
		t.Errorf("after the set went: %v", err)
	}
	if _, err := s.ItemTemplate("rig"); err != ErrNoTemplate {
		t.Errorf("rig: %v; want that there is none", err)
	}
}

// A template of the project that contradicts the one of SE, one that has its name and does not start from it, a set that
// does not read, and a component with the name of the set are refused, each with what to do.
func TestWrongProjectSet(t *testing.T) {
	head := "template: {name: \"requirement\", version: \"1.0.0\", extends: \"se-std/item/requirement\"}\n\n"
	for what, c := range map[string]struct{ file, text, item, id, says string }{
		"a contradiction":    {"templates/requirement/content.cue", head + "#Requirement: open & {why: int}\n", "requirement", "doc-107", "contradicts"},
		"no start":           {"templates/requirement/content.cue", strings.Replace(head, ", extends: \"se-std/item/requirement\"", "", 1) + "#Requirement: {id!: string}\n", "requirement", "doc-107", "does not start from it"},
		"no CUE":             {"templates/requirement/content.cue", head + "#Requirement: {\n", "requirement", "doc-106", "requirement"},
		"no YAML":            {"templates/module.yaml", "templates: [\n", "rig", "doc-106", "templates/module.yaml"},
		"a taken name":       {"se.yaml", "components:\n  project: {dev: true, path: x}\n", "requirement", "doc-106", "component with the name project"},
		"not in the list":    {"se.yaml", "{}\n", "project/pump", "doc-106", "no template pump"},
		"a version not here": {"se.yaml", "{}\n", "project/rig@9.0.0", "doc-106", "project/rig@9.0.0"},
	} {
		tree := own()
		tree[c.file] = c.text
		s, _ := itemsOf(t, tree)
		_, err := s.ItemTemplate(c.item)
		if err == nil {
			t.Errorf("%s: no refusal", what)
			continue
		}
		if r := refusal(t, err, c.id); !strings.Contains(r.Cause, c.says) {
			t.Errorf("%s: %q; want %q in it", what, r.Cause, c.says)
		}
		if _, err := s.ItemTemplate("designinput"); err != nil {
			t.Errorf("%s takes the other templates away: %v", what, err)
		}
	}
}

// SET1.6: the gate says whether a file is made from a template: by its bare name, its full name or with the old version
// mark; a template that there is not says nothing.
func TestMadeFrom(t *testing.T) {
	s := &Service{Std: std.FS}
	for _, c := range []struct {
		name, text, want, got string
		ok                    bool
	}{
		{"the bare name", "---\ntemplate: requirement\n---\n", "requirement", "requirement", true},
		{"the old mark", "---\ntemplate: Requirement@708ee71f\n---\n", "Requirement", "Requirement@708ee71f", true},
		{"the full name", "---\ntemplate: se-std/item/requirement\n---\n", "requirement", "se-std/item/requirement", true},
		{"one that starts from it", "---\ntemplate: requirement\n---\n", "item", "requirement", true},
		{"another template", "---\ntemplate: raid\n---\n", "requirement", "raid", false},
		{"a template that there is not", "---\ntemplate: nothing\n---\n", "requirement", "nothing", false},
		{"no front matter", "# A\n", "requirement", "", false},
		{"the step's template is not here", "# A\n", "note", "", true},
	} {
		if got, ok := s.MadeFrom([]byte(c.text), c.want); got != c.got || ok != c.ok {
			t.Errorf("%s: %q, %v; want %q, %v", c.name, got, ok, c.got, c.ok)
		}
	}
}

// SET1.6: SE has one template system: the loader with its own way to derive a template does not come back.
func TestNoSecondTemplateSystem(t *testing.T) {
	if _, err := os.Stat("../../templates"); err == nil {
		t.Error("se/internal/templates is back; the templates are in se/std, and sedoc reads them")
	}
	for _, root := range []string{"../../../std", "../../../internal", "../../../process"} {
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || filepath.Ext(p) != ".cue" {
				return err
			}
			b, err := os.ReadFile(p)
			if strings.Contains(string(b), "@extends(") {
				t.Errorf("%s has @extends(...); a template starts from another one with extends: in its header", filepath.ToSlash(p))
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// T5 (SET1.4): CheckItem gives the gate's errors for a template and an instance without writing; a card of the
// kind a person wrote by hand is checked the same.
func TestCheckWithoutWriting(t *testing.T) {
	s, _ := itemsOf(t, nil)
	bad := okCard(t)
	bad["kind"] = "story"
	check := func(ref string, inst map[string]any) ([]Error, error) {
		t, err := s.ItemTemplate(ref)
		if err != nil {
			return nil, err
		}
		return s.CheckItem(t, inst, ""), nil
	}
	errs, err := check("se-std/item/card@2.0.0", bad)
	if err != nil || len(errs) != 1 || errs[0].Path != "/kind" || errs[0].Rule != RuleValue {
		t.Fatalf("a wrong kind: %+v %v", errs, err)
	}
	if errs, err := check("se-std/item/card@2.0.0", okCard(t)); err != nil || len(errs) != 0 {
		t.Errorf("a right card: %+v %v", errs, err)
	}
	if _, err := check("se-std/item/nothing@1.0.0", bad); err == nil {
		t.Error("an unknown template gave no error")
	}
	if _, err := check("se-std/item/card@9.0.0", bad); err == nil {
		t.Error("another version gave no error")
	}
}

func pugh(t *testing.T) *Template {
	t.Helper()
	tp, err := Load(std.FS, "pugh")
	if err != nil {
		t.Fatal(err)
	}
	return tp
}

func card(t *testing.T) *Template {
	t.Helper()
	tp, err := Load(std.FS, "item/card")
	if err != nil {
		t.Fatal(err)
	}
	return tp
}

func okCard(t *testing.T) map[string]any {
	t.Helper()
	m, ok := card(t).Valid["package-card.json"].(map[string]any)
	if !ok {
		t.Fatal("se-std/item/card has no valid example package-card.json")
	}
	return m
}
