package items

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/sedoc"
	"se/std"
)

// requirementSrc is the requirement template of the Items tests (PS2.2). item() writes items of it.
const requirementSrc = `template: {name: "item/requirement", version: "%s", ancestry: [], home: "front-matter"}

#Requirement: {
	id!: string & =~"^[A-Z]+[0-9]+$"
	title!: string & !=""
	template?: string
	// How the requirement is verified.
	verification%s: "test" | "inspection"
}
`

// withTemplate gives the reporter an se-std that has the one item template name, with the text content.
func withTemplate(t *testing.T, rep *Reporter, name, content string) {
	t.Helper()
	layout := "layout: #Document & {node: \"document\", title: \"/id\", children: []}\n"
	data := fstest.MapFS{"item/" + name + "/content.cue": {Data: []byte(content)}, "item/" + name + "/layout.cue": {Data: []byte(layout)}}
	for _, p := range []string{"structure/structure.cue", "style/tokens.json"} {
		b, err := fs.ReadFile(std.FS, p)
		if err != nil {
			t.Fatal(err)
		}
		data[p] = &fstest.MapFile{Data: b}
	}
	rep.docs = &sedoc.Service{Std: data}
	if _, err := rep.docs.ItemTemplate(name); err != nil {
		t.Fatal(err)
	}
}

// withRequirement gives the reporter the requirement template of the tests; mark says whether verification must be there.
func withRequirement(t *testing.T, rep *Reporter, mark string) {
	t.Helper()
	withTemplate(t, rep, "requirement", fmt.Sprintf(requirementSrc, map[string]string{"?": "1.0.0", "!": "1.1.0"}[mark], mark))
}

// templateRig gives a watcher whose reporter checks items against the requirement template.
func templateRig(t *testing.T, w *world) (*rig, *Reporter) {
	t.Helper()
	x, _ := w.start()
	rep := NewReporter(w.port)
	withRequirement(t, rep, "?")
	return watchWith(t, w, x, rep), rep
}

// K-5 (the card, F44.d): a wrong type, an unknown and a missing field give three errors.
// serves: F44.d
func TestItemFindingsPerField(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/F1.md", "---\nid: F1\ntitle: 7\ncolor: red\ntemplate: requirement\n---\nBody.\n")
	w.commit()
	x, _ := w.start()
	rep := NewReporter(w.port)
	withRequirement(t, rep, "!")
	r := watchWith(t, w, x, rep)
	fs, _ := r.findings()
	want := []string{"itm-005@docs/F1.md#title", "itm-006@docs/F1.md#color", "itm-007@docs/F1.md#verification"}
	if !slices.Equal(ids(fs), want) {
		t.Fatalf("findings/items: %v; want %v", ids(fs), want)
	}
	for id, line := range map[string]int{want[1]: 4, want[0]: 3} {
		if fs[id].Line != line {
			t.Errorf("%s: line %d; want %d", id, fs[id].Line, line)
		}
	}
	if f := fs[want[0]]; !strings.Contains(f.Cause, "7") || !strings.Contains(f.Cause, "string") {
		t.Errorf("the value finding: %q; want what the item has and what the template allows", f.Cause)
	}
	for _, f := range fs {
		q5(t, f)
	}
}

// K-6
func TestUnknownTemplate(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/A1.md", "---\nid: A1\ntemplate: nosuch\n---\n")
	w.seed("docs/plain.md", "---\nid: P1\ncolor: red\n---\nNo template: not checked.\n")
	w.commit()
	r, _ := templateRig(t, w)
	fs, _ := r.findings()
	id := "itm-004@docs/A1.md"
	if !slices.Equal(ids(fs), []string{id}) {
		t.Fatalf("findings/items: %v; want %s", ids(fs), id)
	}
	if f := fs[id]; f.Line != 3 || !strings.Contains(f.Cause, "nosuch") {
		t.Errorf("the finding: %+v", f)
	}
	q5(t, fs[id])
}

// A card names a template that se-flow checks, and a field report has none: neither is a finding.
func TestACardAndAFieldReportAreNotChecked(t *testing.T) {
	for _, name := range []string{"work-item", "finding"} {
		text := "---\ntemplate: " + name + "\ntitle: One\n---\nText.\n"
		if fs := CheckText("docs/a.md", []byte(text), &sedoc.Service{Std: std.FS}); len(fs) != 0 {
			t.Errorf("%s has the findings %v", name, fs)
		}
	}
}

// K-7
func TestVersionedTemplateName(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/F1.md", "---\nid: F1\ntitle: One\ntemplate: requirement@708ee71f\n---\n")
	w.seed("docs/F2.md", "---\nid: F2\ntitle: \"\"\ntemplate: Requirement@708ee71f\n---\n")
	w.commit()
	r, _ := templateRig(t, w)
	fs, _ := r.findings()
	if want := []string{"itm-005@docs/F2.md#title"}; !slices.Equal(ids(fs), want) {
		t.Errorf("findings/items: %v; want %v", ids(fs), want)
	}
}

// K-8
func TestFixedItemLosesFinding(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/F1.md", "---\nid: F1\ntitle: One\nverification: maybe\ntemplate: requirement\n---\n")
	w.commit()
	r, _ := templateRig(t, w)
	if fs, _ := r.findings(); len(fs) != 1 {
		t.Fatalf("findings/items: %v; want the bad verification", ids(fs))
	}
	r.edit("docs/F1.md", "---\nid: F1\ntitle: One\nverification: test\ntemplate: requirement\n---\n")
	r.burst()
	if fs, ok := r.findings(); !ok || len(fs) != 0 {
		t.Errorf("findings/items after the fix: %v; want none", ids(fs))
	}
}

// K-9 (C8): only items whose file or template version changed are checked again.
func TestOnlyChangedChecked(t *testing.T) {
	w := newWorld(t)
	for i := range 1000 {
		w.seed(fmt.Sprintf("docs/F%d.md", i), item(fmt.Sprintf("F%d", i), "One", ""))
	}
	w.seed("docs/plain.md", "---\nid: P1\n---\n")
	w.commit()
	r, rep := templateRig(t, w)
	if n := rep.checks(); n != 1000 {
		t.Fatalf("the first report checked %d items; want 1000", n)
	}
	r.edit("docs/F7.md", item("F7", "Seven", ""))
	r.burst()
	if n := rep.checks(); n != 1001 {
		t.Errorf("after one edit: %d checks; want 1001", n)
	}
	if err := rep.Index(r.x); err != nil {
		t.Fatal(err)
	}
	if n := rep.checks(); n != 1001 {
		t.Errorf("a report with no change: %d checks; want 1001", n)
	}
	// A new version of the template checks every item of it again.
	withRequirement(t, rep, "!")
	if err := rep.Index(r.x); err != nil {
		t.Fatal(err)
	}
	if n := rep.checks(); n != 2001 {
		t.Errorf("after a new template version: %d checks; want 2001", n)
	}
	if fs, _ := r.findings(); len(fs) != 1000 {
		t.Errorf("findings/items: %d; want 1000 (verification is now required)", len(fs))
	}
}

// T5 (SET1.4, W4): an item that names a template of se-std is checked by the write gate's check mode, so a card
// edited by hand gets the gate's errors as findings of the same rules, with the lines of its fields.
func TestCardItemChecksThroughTheGate(t *testing.T) {
	w := newWorld(t)
	w.seed("docs/PS2.6.md", "---\nid: PS2.6\ntitle: Work item template\ntemplate: se-std/item/card@2.0.0\nkind: story\nserves: [F56.b]\n"+
		"in: []\ndo: Write the shapes.\nout: templates\nwhere: [se/x/]\ntest: it checks\ncolor: red\n---\n")
	w.seed("docs/PS2.7.md", "---\nid: PS2.7\ntitle: Right card\ntemplate: se-std/item/card@2.0.0\nkind: tool\nserves: [F56.b]\n"+
		"in: []\ndo: Write the shapes.\nout: templates\nwhere: [se/x/]\ntest: it checks\nestimate_min: 30\n---\n")
	w.commit()
	x, _ := w.start()
	rep := NewReporter(w.port)
	r := watchWith(t, w, x, rep)
	fs, _ := r.findings()
	want := []string{"itm-005@docs/PS2.6.md#kind", "itm-006@docs/PS2.6.md#color", "itm-007@docs/PS2.6.md#estimate_min"}
	if !slices.Equal(ids(fs), want) {
		t.Fatalf("findings/items: %v; want %v", ids(fs), want)
	}
	for id, line := range map[string]int{want[1]: 12, want[0]: 5} {
		if fs[id].Line != line {
			t.Errorf("%s: line %d; want %d", id, fs[id].Line, line)
		}
	}
	if f := fs[want[0]]; !strings.Contains(f.Cause, `"story"`) || !strings.Contains(f.Remedy, "kind") {
		t.Errorf("the value finding: %q / %q; want what the item has, and a remedy", f.Cause, f.Remedy)
	}
	for _, f := range fs {
		q5(t, f)
	}
}

// L12 of CK6.1 (DEC-8b): what the editor checks of a text is what the Reporter finds of the file, for each kind of fault.
func TestCheckTextIsTheReportersCheck(t *testing.T) {
	texts := map[string]string{
		"docs/F1.md": "---\nid: F1\ntitle: 7\ncolor: red\ntemplate: requirement\n---\nBody.\n",
		"docs/F2.md": "---\nid: F2\ntitle: Pump\nverification: test\ntemplate: requirement\n---\n",
		"docs/F3.md": "---\nid: [\n---\n",
		"docs/F4.md": "---\nid: F4\ntemplate: pump\n---\n",
		"docs/F5.md": "# No front matter\n",
		"docs/F6.md": "---\nid: F6\ntemplate: se-std/none\n---\n",
	}
	w := newWorld(t)
	for p, s := range texts {
		w.seed(p, s)
	}
	w.commit()
	x, _ := w.start()
	rep := NewReporter(w.port)
	withRequirement(t, rep, "!")
	fs, _ := watchWith(t, w, x, rep).findings()
	n := 0
	for p, s := range texts {
		got := CheckText(p, []byte(s), rep.docs)
		n += len(got)
		for _, f := range got {
			o := fs[f.ID]
			if o != nil { // the stamps of the hub
				f.Type, f.V, f.At, f.Source = o.Type, o.V, o.At, o.Source
			}
			if o == nil || *o != f {
				t.Errorf("%s\n the text says %+v\n the reporter %+v", p, f, fs[f.ID])
			}
		}
	}
	if n != len(fs) || n < 5 {
		t.Errorf("the texts have %d findings, the reporter %d", n, len(fs))
	}
}

// OP1 of PS2.7: the rules between the facets of a requirement, with the template that SE carries.
func TestFacetsOfARequirement(t *testing.T) {
	facet := func(letter, name, text string) string {
		s := "  - verification: {methods: [test], pass: p}\n"
		for k, v := range map[string]string{"letter": letter, "name": name, "text": text} {
			if v != "" {
				s += "    " + k + ": " + v + "\n"
			}
		}
		return s
	}
	const one = "facets.1"
	for what, c := range map[string]struct {
		facets string
		at     string // the facet that the finding names; "" for none
	}{
		"right":                 {facet("a", "A", "x") + facet("c", "C", "y"), ""},
		"one sentence":          {facet("", "", ""), ""},
		"a letter twice":        {facet("a", "A", "x") + facet("a", "B", "y"), one},
		"letters out of order":  {facet("b", "A", "x") + facet("a", "B", "y"), one},
		"no text":               {facet("a", "A", "x") + facet("b", "B", ""), one},
		"no letter beside some": {facet("a", "A", "x") + facet("", "", ""), one},
	} {
		w := newWorld(t)
		w.seed("docs/F1.md", "---\nid: F1\ntitle: One\ntemplate: requirement\nstatus: review\nstatement: s\nkind: functional\nphases: [\"5a\"]\nfacets:\n"+
			c.facets+"why: w\ntraces: [UC1]\n---\n")
		w.commit()
		x, _ := w.start()
		rep := NewReporter(w.port)
		fs, _ := watchWith(t, w, x, rep).findings()
		var want []string
		if c.at != "" {
			want = []string{RuleFacet + "@docs/F1.md#" + c.at}
		}
		if !slices.Equal(ids(fs), want) {
			t.Errorf("%s: %v; want %v", what, ids(fs), want)
		}
		for _, f := range fs {
			q5(t, f)
			if f.Line != 9 {
				t.Errorf("%s: line %d; want that of the facets", what, f.Line)
			}
		}
	}
}

// The rules between the facets hold in each requirement of SE itself.
//
// serves: F44.d
func TestTheFacetsOfSEsRequirements(t *testing.T) {
	files, _ := filepath.Glob("../../../requirements/*.md")
	if len(files) == 0 {
		t.Fatal("no file in requirements/")
	}
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range facetFindings(parse(filepath.Base(p), b)) {
			t.Errorf("%s: %s", filepath.Base(p), f.Cause)
		}
	}
}
