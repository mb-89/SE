package templates

import (
	"encoding/json"
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/format"
	sjs "github.com/santhosh-tekuri/jsonschema/v6"

	"se/internal/msg"
)

// base is a parent and two children, in two files, as an author writes them.
const base = `package templates

// #Code is a helper value, not a template.
#Code: string & =~"^[A-Z]+[0-9]+$"

// #Item is the base template.
#Item: {
	// The ID of the item.
	id!: #Code
	// A short title.
	title!: string & !=""
	// Where the item is in its life.
	status: "draft" | "review" | "done" | *"draft"
	// Free tags.
	tags?: [...string]
}
`

const children = `package templates

// #Requirement narrows status and adds a field.
#Requirement: {
	@extends(Item)
	status: "review" | "done"
	// How the requirement is verified.
	verification!: "test" | "inspection"
}

// #Archive widens status and replaces the type of title.
#Archive: {
	@extends(Item)
	status: "draft" | "review" | "done" | "archived"
	title: int
}

// #Failure fixes a required field without a mark, and makes another optional.
#Failure: {
	@extends(Requirement)
	verification: "test"
	title?: string
}
`

func load(t *testing.T, files map[string]string) (*Set, []msg.Finding) {
	t.Helper()
	fsys := fstest.MapFS{}
	for n, s := range files {
		fsys[n] = &fstest.MapFile{Data: []byte(s)}
	}
	return Load(fsys)
}

func mustLoad(t *testing.T, files map[string]string) *Set {
	t.Helper()
	set, fs := load(t, files)
	if len(fs) > 0 {
		t.Fatalf("findings: %+v", fs)
	}
	if set == nil {
		t.Fatal("no set")
	}
	return set
}

func get(t *testing.T, set *Set, name string) *Template {
	t.Helper()
	tm := set.Get(name)
	if tm == nil {
		t.Fatalf("template %s not in the set %v", name, set.Names())
	}
	return tm
}

// accepts unifies the template with a JSON item and says whether CUE accepts it as concrete.
func accepts(tm *Template, item string) error {
	d := tm.Value.Context().CompileString(item)
	return tm.Value.Unify(d).Validate(cue.Concrete(true))
}

func fieldText(t *testing.T, tm *Template, field string) string {
	t.Helper()
	v := tm.Value.LookupPath(cue.MakePath(cue.Str(field).Optional()))
	if !v.Exists() {
		v = tm.Value.LookupPath(cue.MakePath(cue.Str(field)))
	}
	if !v.Exists() {
		t.Fatalf("%s has no field %s", tm.Name, field)
	}
	return strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(fmtValue(v), "\n", " "), "\t", ""))
}

func constraint(t *testing.T, tm *Template, field string) cue.SelectorType {
	t.Helper()
	it, err := tm.Value.Fields(cue.Optional(true))
	if err != nil {
		t.Fatal(err)
	}
	for it.Next() {
		if it.Selector().Unquoted() == field {
			return it.Selector().ConstraintType()
		}
	}
	t.Fatalf("%s has no field %s", tm.Name, field)
	return 0
}

// T-1, the card: a child that changes one field resolves to the parent with that change.
func TestChildChangesOneField(t *testing.T) {
	set := mustLoad(t, map[string]string{"item.cue": base, "children.cue": children})
	item, req := get(t, set, "Item"), get(t, set, "#Requirement")
	if got := fieldText(t, req, "status"); got != `"review" | "done"` {
		t.Errorf("status of the child: %s", got)
	}
	for _, f := range []string{"id", "title", "tags"} {
		if a, b := fieldText(t, item, f), fieldText(t, req, f); a != b {
			t.Errorf("%s: parent %s, child %s", f, a, b)
		}
	}
	if err := accepts(req, `{id: "F1", title: "x", status: "done", verification: "test"}`); err != nil {
		t.Errorf("a good requirement is refused: %v", err)
	}
	if err := accepts(req, `{id: "F1", title: "x", status: "draft", verification: "test"}`); err == nil {
		t.Error("the narrowed status still accepts draft")
	}
}

// T-1: a child widens a field and replaces the type of another; its definition wins.
func TestChildWidensAndReplaces(t *testing.T) {
	set := mustLoad(t, map[string]string{"item.cue": base, "children.cue": children})
	arc := get(t, set, "Archive")
	if err := accepts(arc, `{id: "A1", title: 7, status: "archived"}`); err != nil {
		t.Errorf("the widened child refuses its own values: %v", err)
	}
	if err := accepts(get(t, set, "Item"), `{id: "A1", title: "x", status: "archived"}`); err == nil {
		t.Error("the parent accepts archived")
	}
}

// T-2: a SIPOC inside a step is in the step's value and schema.
func TestNestedTemplateChecksAsPart(t *testing.T) {
	set, fs := Load(sample())
	if len(fs) > 0 {
		t.Fatalf("findings: %+v", fs)
	}
	step := get(t, set, "StepItem")
	good := `{id: "S1", title: "Review", role: "reviewer", sipoc: {suppliers: ["a"], inputs: [], process: "p", outputs: ["o"], customers: []}}`
	if err := accepts(step, good); err != nil {
		t.Fatalf("a good step is refused: %v", err)
	}
	bad := `{id: "S1", title: "Review", role: "reviewer", sipoc: {suppliers: ["a"], inputs: [], process: "", outputs: ["o"], customers: []}}`
	if err := accepts(step, bad); err == nil {
		t.Error("an empty process in the nested SIPOC is accepted")
	}
	props, _ := step.Schema["properties"].(map[string]any)
	sipoc, _ := props["sipoc"].(map[string]any)
	sp, _ := sipoc["properties"].(map[string]any)
	if sp["process"] == nil || sipoc["additionalProperties"] != false {
		t.Errorf("the schema does not nest the SIPOC: %v", sipoc)
	}
}

// T-3: embedding or & with a template gives a finding with the remedy.
func TestEmbeddingGivesRemedy(t *testing.T) {
	src := base + `
#Embeds: {
	#Item
	due: string
}
#Ands: #Item & {due: string}
`
	set, fs := load(t, map[string]string{"item.cue": src})
	for _, name := range []string{"Embeds", "Ands"} {
		f := findingFor(fs, name)
		if f == nil {
			t.Errorf("no finding for %s: %+v", name, fs)
			continue
		}
		if !strings.Contains(f.Remedy, "@extends(Item)") || f.Line == 0 || f.Path != "item.cue" {
			t.Errorf("%s: %+v", name, *f)
		}
	}
	if set == nil || set.Get("Item") == nil {
		t.Error("the good parent is not loaded")
	}
}

// T-4: required stays required; an explicit ? makes the field optional.
func TestRequiredKeptInChild(t *testing.T) {
	set := mustLoad(t, map[string]string{"item.cue": base, "children.cue": children})
	f := get(t, set, "Failure")
	if c := constraint(t, f, "verification"); c != cue.RequiredConstraint {
		t.Errorf("verification fixed without a mark is %v, want required", c)
	}
	if c := constraint(t, f, "title"); c != cue.OptionalConstraint {
		t.Errorf("title marked ? is %v, want optional", c)
	}
	if c := constraint(t, f, "id"); c != cue.RequiredConstraint {
		t.Errorf("id from the grandparent is %v, want required", c)
	}
	req, _ := f.Schema["required"].([]any)
	if !hasAny(req, "verification") || hasAny(req, "title") {
		t.Errorf("schema required: %v", req)
	}
}

// T-5: a change in the parent changes the version of each child.
func TestVersionFollowsParent(t *testing.T) {
	a := mustLoad(t, map[string]string{"item.cue": base, "children.cue": children})
	b := mustLoad(t, map[string]string{"item.cue": strings.Replace(base, `"^[A-Z]+[0-9]+$"`, `"^[A-Z]+[0-9]*$"`, 1), "children.cue": children})
	for _, n := range []string{"Item", "Requirement", "Failure"} {
		va, vb := get(t, a, n).Version, get(t, b, n).Version
		if va == vb {
			t.Errorf("%s keeps version %s after a change in Item", n, va)
		}
		if !strings.HasPrefix(va, strings.ToLower(n)+"@") || len(va) != len(n)+1+8 {
			t.Errorf("version form: %s", va)
		}
	}
	if get(t, a, "Archive").Version == get(t, b, "Archive").Version {
		t.Error("Archive replaces only status and title; it still derives id from Item, so its version must change")
	}
}

// T-6: each schema is a valid draft 2020-12 schema; items give the same errors as CUE; help texts are kept.
func TestSchemaAcceptedWithDescriptions(t *testing.T) {
	set, fs := Load(sample())
	if len(fs) > 0 {
		t.Fatalf("findings: %+v", fs)
	}
	cases := []struct {
		tmpl, item string
		errs       int
	}{
		{"Requirement", `{"id": "F43", "title": "Steps", "status": "review", "statement": "s", "kind": "functional", "phases": ["5a"], "facets": [{"verification": {"methods": ["test"], "pass": "p"}}], "why": "w", "traces": ["UC1"]}`, 0},
		{"Requirement", `{"id": "F44", "title": "Templates", "status": 3, "statment": "s", "kind": "functional", "phases": ["5a"], "facets": [{"verification": {"methods": ["test"], "pass": "p"}}], "why": "w", "traces": ["UC1"]}`, 3},
		{"StepItem", `{"id": "S1", "title": "Design review", "role": "reviewer", "sipoc": {"suppliers": ["designer"], "inputs": ["design input"], "process": "", "outputs": [], "customers": ["builder"], "owner": "me"}}`, 3},
	}
	for _, c := range cases {
		tm := get(t, set, c.tmpl)
		b, _ := json.Marshal(tm.Schema)
		var doc any
		_ = json.Unmarshal(b, &doc)
		comp := sjs.NewCompiler()
		if err := comp.AddResource("s.json", doc); err != nil {
			t.Fatal(err)
		}
		sch, err := comp.Compile("s.json")
		if err != nil {
			t.Fatalf("%s: the validator refuses the schema: %v", c.tmpl, err)
		}
		var inst any
		_ = json.Unmarshal([]byte(c.item), &inst)
		n := 0
		if ve, ok := sch.Validate(inst).(*sjs.ValidationError); ok {
			n = leaves(ve)
		}
		if n != c.errs {
			t.Errorf("%s: %d schema errors, want %d (CUE's count): %s", c.tmpl, n, c.errs, c.item)
		}
		if cueErr := accepts(tm, c.item); (cueErr == nil) != (c.errs == 0) {
			t.Errorf("%s: CUE says %v, schema errors %d", c.tmpl, cueErr, n)
		}
	}
	for _, n := range set.Names() {
		tm := set.Get(n)
		props, _ := tm.Schema["properties"].(map[string]any)
		for f, p := range props {
			if d, _ := p.(map[string]any)["description"].(string); d == "" {
				t.Errorf("%s.%s has no description", n, f)
			}
		}
	}
	// The child's status has its own help text; its title inherits the parent's.
	if d := prop(get(t, set, "Requirement"), "title")["description"]; d != "A short title in sentence case." {
		t.Errorf("inherited help text: %v", d)
	}
}

// T-7: a construct outside the walker's subset is named, with no schema.
func TestUnsupportedConstructNamed(t *testing.T) {
	src := `package templates

#Choice: {
	// Either a person or a role.
	owner: {person: string} | {role: string}
}
`
	set, fs := load(t, map[string]string{"c.cue": src})
	f := findingFor(fs, "Choice")
	if f == nil || !strings.Contains(f.Cause, "owner") || !strings.Contains(f.Cause, "disjunction") {
		t.Fatalf("no finding that names the construct: %+v", fs)
	}
	if tm := set.Get("Choice"); tm == nil || tm.Schema != nil {
		t.Errorf("want the template with no schema, got %+v", tm)
	}
}

// T-8, DEC-U46: the same files give the same set after a restart; another workspace gets its own set.
func TestSameSetAfterRestart(t *testing.T) {
	ws1 := fstest.MapFS{"item.cue": {Data: []byte(base)}, "children.cue": {Data: []byte(children)}}
	ws2 := fstest.MapFS{"item.cue": {Data: []byte(strings.Replace(base, "*\"draft\"", "*\"review\"", 1))}}
	cache := NewCache()
	a, _ := cache.Load(ws1)
	if b, _ := cache.Load(ws1); b != a {
		t.Error("the cache does not give the same set for the same files")
	}
	cache = NewCache() // the restart
	b, _ := cache.Load(ws1)
	if a == b {
		t.Fatal("the cache survived the restart")
	}
	for _, n := range a.Names() {
		ja, _ := json.Marshal(a.Get(n).Schema)
		jb, _ := json.Marshal(b.Get(n).Schema)
		if a.Get(n).Version != b.Get(n).Version || string(ja) != string(jb) {
			t.Errorf("%s differs after a restart", n)
		}
	}
	c, _ := cache.Load(ws2)
	if c.Get("Requirement") != nil || c.Get("Item").Version == a.Get("Item").Version {
		t.Error("another workspace sees the first workspace's set")
	}
}

// T-9, for EX1.2: each field's source is the template that set it.
func TestSourceNamesTemplate(t *testing.T) {
	set := mustLoad(t, map[string]string{"item.cue": base, "children.cue": children})
	f := get(t, set, "Failure")
	want := map[string]string{"id": "Item", "status": "Requirement", "verification": "Failure", "title": "Failure", "tags": "Item"}
	for field, src := range want {
		if got := f.Source(field); got != src {
			t.Errorf("source of %s: %q, want %q", field, got, src)
		}
	}
	if got := f.Source("nope"); got != "" {
		t.Errorf("source of an unknown field: %q", got)
	}
	if p := strings.Join(f.Parents, ","); p != "Requirement,Item" {
		t.Errorf("parents: %s", p)
	}
}

// T-10: an unknown parent and a cycle are findings that name the chain.
func TestBadParentNamed(t *testing.T) {
	src := base + `
#Orphan: {
	@extends(Nothing)
	x: int
}
#A: {
	@extends(B)
}
#B: {
	@extends(A)
}
#Child: {
	@extends(Orphan)
}
`
	set, fs := load(t, map[string]string{"item.cue": src})
	if f := findingFor(fs, "Orphan"); f == nil || !strings.Contains(f.Cause, "Nothing") {
		t.Errorf("unknown parent: %+v", fs)
	}
	if f := findingFor(fs, "A"); f == nil || !strings.Contains(f.Cause, "A -> B -> A") {
		t.Errorf("cycle: %+v", fs)
	}
	if f := findingFor(fs, "Child"); f == nil || !strings.Contains(f.Cause, "Orphan") {
		t.Errorf("child of a bad parent: %+v", fs)
	}
	for _, n := range []string{"Orphan", "A", "B", "Child"} {
		if set.Get(n) != nil {
			t.Errorf("%s is in the set", n)
		}
	}
	if set.Get("Item") == nil || set.Get("Code") != nil {
		t.Error("the good template is not loaded, or the helper value is a template")
	}
}

// sample gives the templates of testdata/set: the item templates of SE as they were in this form, before they moved to
// se-std (SET1.5). SE reads them no more; the tests of the loader do, until #2769 takes it away.
func sample() fs.FS { return os.DirFS("testdata/set") }

// T-11: the templates of testdata/set load with no findings.
func TestSampleSetLoads(t *testing.T) {
	set, fs := Load(sample())
	if len(fs) > 0 {
		t.Fatalf("findings: %+v", fs)
	}
	for _, n := range []string{"Item", "Requirement", "SIPOC", "StepItem"} {
		if tm := get(t, set, n); tm.Schema == nil || tm.Version == "" {
			t.Errorf("%s: no schema or version", n)
		}
	}
}

func fmtValue(v cue.Value) string {
	b, _ := format.Node(v.Syntax())
	return string(b)
}

func findingFor(fs []msg.Finding, tmpl string) *msg.Finding {
	for i := range fs {
		if strings.Contains(fs[i].ID, "#"+tmpl+"@") || strings.HasSuffix(fs[i].ID, "#"+tmpl) {
			return &fs[i]
		}
	}
	return nil
}

func hasAny(xs []any, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

func prop(tm *Template, f string) map[string]any {
	props, _ := tm.Schema["properties"].(map[string]any)
	p, _ := props[f].(map[string]any)
	return p
}

func leaves(e *sjs.ValidationError) int {
	if len(e.Causes) == 0 {
		return 1
	}
	n := 0
	for _, c := range e.Causes {
		n += leaves(c)
	}
	return n
}
