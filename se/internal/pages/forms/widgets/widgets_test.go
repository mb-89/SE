package widgets

import (
	"encoding/json"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"go.yaml.in/yaml/v3"

	"se/internal/sedoc"
	"se/std"
)

// example is a template with its valid examples, by name.
type example struct {
	schema cue.Value
	docs   map[string]any
}

// shipped gives each template that SE ships.
func shipped(t *testing.T) map[string]example {
	t.Helper()
	out := map[string]example{}
	err := fs.WalkDir(std.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || path.Base(p) != "content.cue" {
			return err
		}
		name := path.Dir(p)
		tp, err := sedoc.Load(std.FS, name)
		if err != nil {
			return err
		}
		e := example{schema: tp.Schema(), docs: map[string]any{}}
		files, _ := fs.Glob(std.FS, name+"/examples/valid/*.json")
		for _, f := range files {
			b, err := fs.ReadFile(std.FS, f)
			if err != nil {
				return err
			}
			e.docs[path.Base(f)] = decoded(t, b)
		}
		out["se-std/"+name] = e
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func decoded(t *testing.T, b []byte) any {
	t.Helper()
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// kinds gives the made-up template with each kind of field, and its document.
func kinds(t *testing.T) (cue.Value, map[string]any) {
	t.Helper()
	src, err := os.ReadFile(filepath.Join("testdata", "kinds.cue"))
	if err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(filepath.Join("testdata", "kinds.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var in map[string]any
	if err := yaml.Unmarshal(text, &in); err != nil {
		t.Fatal(err)
	}
	doc, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	return cuecontext.New().CompileBytes(src).LookupPath(cue.ParsePath("#Report")), decoded(t, doc).(map[string]any)
}

func form(t *testing.T, schema cue.Value, inst any, ps ...Problem) Drawn {
	t.Helper()
	d, err := Form(schema, inst, ps)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func fields(t *testing.T, schema cue.Value, inst any) []Field {
	t.Helper()
	fs, err := Fields(schema, inst)
	if err != nil {
		t.Fatal(err)
	}
	return fs
}

// find gives the field at the pointer p.
func find(t *testing.T, fs []Field, p string) Field {
	t.Helper()
	for _, f := range fs {
		if f.Pointer == p {
			return f
		}
		if strings.HasPrefix(p, f.Pointer+"/") && f.Name != "" {
			return find(t, f.Fields, p)
		}
	}
	t.Fatalf("no field %s in %v", p, fs)
	return Field{}
}

// part gives the HTML of the widget of the top field name, up to the next top field.
func part(t *testing.T, html, name string) string {
	t.Helper()
	_, rest, ok := strings.Cut(html, `data-n="`+name+`"`)
	if !ok {
		t.Fatalf("the form has no widget %s:\n%s", name, html)
	}
	before, _, _ := strings.Cut(rest, "\n<")
	return before
}

func holds(t *testing.T, what, html string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(html, w) {
			t.Errorf("%s lacks %s:\n%s", what, w, html)
		}
	}
}

// W-1 (IF4.c): each field of each template that SE ships has a widget. The open structs here have none.
func TestEveryTemplateHasWidgets(t *testing.T) {
	open := regexp.MustCompile(`^se-std/item/(part|raid/body|designinput/body|designoutput)(/sections/[^/]+)*/sections$`)
	all := shipped(t)
	if len(all) < 8 {
		t.Fatalf("only %d templates", len(all))
	}
	for name, e := range all {
		var walk func(fs []Field)
		walk = func(fs []Field) {
			for _, f := range fs {
				if f.Kind == Nothing && !open.MatchString(name+f.Pointer) {
					t.Errorf("%s: %s has no widget", name, f.Pointer)
				}
				walk(f.Fields)
			}
		}
		fs := fields(t, e.schema, map[string]any{})
		if len(fs) == 0 {
			t.Errorf("%s: no field", name)
		}
		walk(fs)
		for ex, doc := range e.docs {
			walk(fields(t, e.schema, doc))
			d := form(t, e.schema, doc)
			d.ReadOnly = slices.DeleteFunc(d.ReadOnly, func(p string) bool { return open.MatchString(name + p) })
			if len(d.ReadOnly) > 0 || strings.Contains(d.HTML, `data-k="gone"`) {
				t.Errorf("%s: %s: a value has no control: %v", name, ex, d.ReadOnly)
			}
		}
	}
}

// W-2: each kind has its control, options, bounds, default and help.
func TestKinds(t *testing.T) {
	schema, doc := kinds(t)
	fs := fields(t, schema, doc)
	for _, w := range []Field{
		{Pointer: "/title", Kind: Text, Label: "Title", Help: "What was tested, in one line.", Required: true},
		{Pointer: "/result", Kind: Choice, Label: "Result", Help: "How the test ended.", Required: true, Options: []any{"passed", "failed", "stopped"}},
		{Pointer: "/status", Kind: Choice, Label: "Status", Help: "Where the report is in its life.", Default: "draft", Options: []any{"draft", "review", "done"}},
		{Pointer: "/runs", Kind: Whole, Label: "Runs", Help: "How often the test ran.", Hint: "a whole number, at least 1", Required: true},
		{Pointer: "/distance", Kind: Number, Label: "Distance", Help: "The mean braking distance in metres.", Hint: "a number, at least 0 and less than 100"},
		{Pointer: "/repeat", Kind: YesNo, Label: "Repeat", Help: "Whether the test must run again.", Options: []any{true, false}},
		{Pointer: "/town", Kind: Text, Label: "Town", Hint: "The name of a place: a capital first."},
		{Pointer: "/plate", Kind: Text, Label: "Plate"},
		{Pointer: "/weather/temperature", Kind: Number, Label: "Temperature", Hint: "a number"},
		{Pointer: "/marks/-/note_text", Kind: Text, Label: "Note text"},
		{Pointer: "/readings", Kind: Nothing, Label: "Readings", Help: "Any reading, by the name of its sensor."},
		{Pointer: "/step", Kind: Choice, Label: "Step", Default: "1.3", Options: []any{"1.3"}},
	} {
		w.Name = path.Base(w.Pointer)
		if got := find(t, fs, w.Pointer); !reflect.DeepEqual(got, w) {
			t.Errorf("%s:\ngot  %+v\nwant %+v", w.Pointer, got, w)
		}
	}
	for p, k := range map[string]Kind{"/people": List, "/levels": List, "/weather": Group, "/marks": Items} {
		if got := find(t, fs, p).Kind; got != k {
			t.Errorf("%s is %s; want %s", p, got, k)
		}
	}
	var order []string
	for _, f := range fs {
		order = append(order, f.Name)
	}
	if want := strings.Fields("title result status site runs distance repeat people levels weather town plate marks readings step"); !slices.Equal(order, want) {
		t.Errorf("the order is %v; want %v", order, want)
	}

	d := form(t, schema, doc)
	for name, want := range map[string][]string{
		"title":    {"<textarea", "required", `<span class="help">What was tested, in one line.</span>`},
		"result":   {`type="radio"`, `value="&#34;passed&#34;" checked`},
		"status":   {"Not set (SE uses draft)", `value="" checked`},
		"site":     {"<select", `value="&#34;test track&#34;" selected`, `<option value="">Not set</option>`},
		"runs":     {`inputmode="numeric" value="3"`, `<p class="hint">a whole number, at least 1</p>`},
		"distance": {`inputmode="decimal" value="38.5"`},
		"repeat":   {">Yes<", `value="false" checked>No<`},
		"people":   {`value="Ana Lima"`, ">Add an entry<", "<template>"},
		"weather":  {"<fieldset", `value="-6"`},
		"marks":    {">Add a mark<", ">Remove this mark<", ">+1<", ">-1<", "<legend>Mark 2</legend>", "<legend>New mark</legend>"},
		"town":     {`<input type="text" autocomplete="off" value="Rome"`},
		"readings": {"read-only", "front-left"},
	} {
		html := d.HTML[max(0, strings.Index(d.HTML, `data-n="`+name+`"`)-60):]
		if i := slices.Index(order, name); i+1 < len(order) {
			html, _, _ = strings.Cut(html, `data-n="`+order[i+1]+`"`)
		}
		holds(t, name, html, want...)
	}
	if strings.Contains(part(t, d.HTML, "site"), "required") {
		t.Error("an optional field says that it is required")
	}
	if !slices.Equal(d.ReadOnly, []string{"/readings"}) {
		t.Errorf("read-only: %v", d.ReadOnly)
	}
}

// W-3: the fields and options that the document gives are there, each with all its choices.
func TestShapeFollowsInstance(t *testing.T) {
	pugh := shipped(t)["se-std/pugh"]
	fs := fields(t, pugh.schema, pugh.docs["transport.json"])
	if got := find(t, fs, "/datum").Options; !slices.Equal(got, []any{"car", "train", "bike"}) {
		t.Errorf("the datum offers %v", got)
	}
	var marks []string
	for _, f := range find(t, fs, "/candidates/-/marks").Fields {
		marks = append(marks, f.Name)
	}
	if !slices.Equal(marks, []string{"cost", "speed", "comfort"}) {
		t.Errorf("a new candidate has the marks %v", marks)
	}
	d := form(t, pugh.schema, pugh.docs["transport.json"])
	if n := strings.Count(d.HTML, `data-n="marks"`); n != 4 { // three candidates and the new one
		t.Errorf("%d groups of marks", n)
	}
	holds(t, "the datum", part(t, d.HTML, "datum"), ">car<", ">train<", ">bike<")
	empty := form(t, pugh.schema, map[string]any{})
	holds(t, "the empty form", empty.HTML, "No options yet", "No fields yet")
	if len(empty.ReadOnly) > 0 {
		t.Errorf("read-only in an empty form: %v", empty.ReadOnly)
	}
	draft := form(t, shipped(t)["se-std/form/function-structure"].schema, map[string]any{"title": "T", "stores": []any{map[string]any{"name": "Power"}}})
	_, reads, _ := strings.Cut(draft.HTML, `data-n="read_by"`)
	if holds(t, "a list of picks from an empty list", reads, "No options yet"); len(draft.ReadOnly) > 0 {
		t.Errorf("read-only in a draft: %v", draft.ReadOnly)
	}
	// One criterion without its key, as a person who starts a new one leaves it: the marks of the others stay.
	doc := copied(t, pugh.docs["transport.json"])
	doc["criteria"] = append(doc["criteria"].([]any), map[string]any{"label": "New"})
	d = form(t, pugh.schema, doc)
	if strings.Contains(d.HTML, `data-k="gone"`) || strings.Count(d.HTML, `data-n="speed"`) != 4 {
		t.Errorf("an unfinished criterion takes the marks away:\n%s", d.HTML)
	}
}

func copied(t *testing.T, v any) map[string]any {
	t.Helper()
	b, _ := json.Marshal(v)
	return decoded(t, b).(map[string]any)
}

// W-4: a problem shows at its widget, with the refused value in the control; one with no widget shows at the top. The
// fields that depend on a refused value stay.
func TestProblemsAtTheirWidget(t *testing.T) {
	pugh := shipped(t)["se-std/pugh"]
	doc := copied(t, pugh.docs["two-options.json"])
	first, second := doc["criteria"].([]any)[0].(map[string]any), doc["criteria"].([]any)[1].(map[string]any)
	first["weight"], second["key"], doc["datum"] = "ten", "Setup Time", "rig-c"
	d := form(t, pugh.schema, doc, Problem{"/criteria/0/weight", "ten is no number"}, Problem{"/criteria/1/key", "no capitals"},
		Problem{"/datum", "no such candidate"}, Problem{"/owner", "not here"}, Problem{"", "the whole"})
	holds(t, "the weight", part(t, d.HTML, "weight"), `value="ten"`, `aria-invalid="true"`, "<p>ten is no number</p>")
	holds(t, "the key", d.HTML, `value="Setup Time" aria-invalid="true"`, "<p>no capitals</p>")
	holds(t, "the datum", part(t, d.HTML, "datum"), ">rig-a<", ">rig-b<", " checked>rig-c<", "<p>no such candidate</p>")
	top, _, _ := strings.Cut(d.HTML, `data-n="title"`)
	holds(t, "the top", top, "/owner: not here", "<p>the whole</p>")
	if n := strings.Count(d.HTML, "<p>no capitals</p>"); n != 1 {
		t.Errorf("a problem shows %d times", n)
	}
	holds(t, "the marks", d.HTML, `data-n="precision"`, ">precision <", ">Mark <", "No field here yet")
	if strings.Contains(d.HTML, `data-k="gone"`) {
		t.Errorf("a wrong key takes the marks away:\n%s", d.HTML)
	}
}

// W-4 in a list: the problem of an entry and of an item shows there once, with the refused value, and an entry or item of
// another type than the template wants stays with its value.
func TestProblemsInLists(t *testing.T) {
	schema, doc := kinds(t)
	doc["levels"] = []any{2.0, "nine", map[string]any{"a": 1.0}}
	doc["marks"] = []any{map[string]any{"grade": 1.0}, "loose"}
	d := form(t, schema, doc, Problem{"/levels/1", "nine is no level"}, Problem{"/marks/0", "this mark is wrong"}, Problem{"/marks/1", "no mark"})
	levels := d.HTML[strings.Index(d.HTML, `data-n="levels"`):strings.Index(d.HTML, `data-n="weather"`)]
	holds(t, "the levels", levels, `value="2"`, `value="nine" aria-invalid="true"`, "<p>nine is no level</p>", `data-v="{&#34;a&#34;:1}"`, "The document holds: {&#34;a&#34;:1}")
	marks := d.HTML[strings.Index(d.HTML, `data-n="marks"`):strings.Index(d.HTML, `data-n="readings"`)]
	holds(t, "the marks", marks, "<p>this mark is wrong</p>", "<p>no mark</p>", `data-v="&#34;loose&#34;"`, "The document holds: &#34;loose&#34;")
	top, _, _ := strings.Cut(d.HTML, `data-n="title"`)
	if strings.Contains(top, `class="err"`) {
		t.Errorf("a problem of a list is at the top too:\n%s", top)
	}
}

// W-5: a value that the template has no place for is shown with its Remove button, and so is one that no control of its
// field can hold.
func TestRemovedFieldIsShown(t *testing.T) {
	pugh := shipped(t)["se-std/pugh"]
	doc := copied(t, pugh.docs["two-options.json"])
	doc["candidates"].([]any)[1].(map[string]any)["marks"].(map[string]any)["price"] = map[string]any{"mark": 1}
	doc["title"] = map[string]any{"a": 1}
	d := form(t, pugh.schema, doc)
	holds(t, "the mark", part(t, d.HTML, "price"), `data-k="gone"`, "The template has no field here", "{&#34;mark&#34;:1}", ">Remove this value<")
	holds(t, "the title", part(t, d.HTML, "title"), `data-k="gone"`, "{&#34;a&#34;:1}", ">Remove this value<")
	holds(t, "the other marks", d.HTML, `data-n="setup-time"`)
}

// W-6: no value, key or help text becomes markup.
func TestValuesAreEscaped(t *testing.T) {
	evil := `</script></textarea><b id="x">&amp;'`
	src := "#T: close({\n// " + evil + "\ntext?: string\nline?: =~\"<b>\"\npick?: \"<b>1\" | \"<b>2\"\nlist?: [...string]\nopen?: [string]: string\ngroup?: close({[string]: _})\n})"
	schema := cuecontext.New().CompileString(src).LookupPath(cue.ParsePath("#T"))
	d := form(t, schema, map[string]any{"text": evil, "line": evil, "pick": evil, "list": []any{evil}, "open": map[string]any{evil: evil}, evil: evil},
		Problem{"/text", evil}, Problem{"/no" + evil, evil})
	for _, bad := range []string{"<b>", "<b id", "</script></textarea>", "&amp;'"} {
		if strings.Contains(d.HTML, bad) {
			t.Errorf("the form holds %s:\n%s", bad, d.HTML)
		}
	}
	if n := strings.Count(d.HTML, "</script>"); n != 1 {
		t.Errorf("%d ends of a script", n)
	}
}

// W-7 (DEC-U81): both errors have an ID, a cause, an expectation and a remedy.
func TestErrorsHaveIDs(t *testing.T) {
	ctx := cuecontext.New()
	good := ctx.CompileString("{a?: string}")
	for name, c := range map[string]struct {
		schema cue.Value
		inst   any
		id     string
	}{
		"no template":  {cue.Value{}, map[string]any{}, BadTemplate},
		"an error":     {ctx.CompileString("{a: 1 & 2}"), map[string]any{}, BadTemplate},
		"no struct":    {ctx.CompileString("[...string]"), map[string]any{}, BadTemplate},
		"a list":       {good, []any{}, BadInstance},
		"nothing":      {good, nil, BadInstance},
		"no JSON form": {good, map[string]any{"a": func() {}}, BadInstance},
	} {
		_, err := Form(c.schema, c.inst, nil)
		_, err2 := Fields(c.schema, c.inst)
		e, ok := err.(*Error)
		if !ok || !reflect.DeepEqual(err, err2) {
			t.Errorf("%s: %v and %v", name, err, err2)
			continue
		}
		if e.ID != c.id || e.Cause == "" || e.Expectation == "" || e.Remedy == "" || !strings.HasPrefix(e.Error(), c.id+": ") {
			t.Errorf("%s: %+v", name, e)
		}
	}
}

// A wrong entry in a list takes no field from the entries beside it.
func TestAWrongEntryLeavesTheOthersTheirFields(t *testing.T) {
	e := shipped(t)["se-std/form/modules"]
	for _, doc := range e.docs {
		doc := doc.(map[string]any)
		doc["modules"] = append(doc["modules"].([]any), 0.0)
		d, err := Form(e.schema, doc, nil)
		if err != nil || strings.Contains(d.HTML, "The template has no field here") || !strings.Contains(d.HTML, `<p class="fall">The template does not allow this value here. The document holds: 0</p>`) {
			t.Errorf("%v\n%s", err, d.HTML)
		}
	}
}

// CUE puts quotes around a key with a hyphen. A wrong value there takes no option from the choices of the other fields.
func TestAWrongValueAtAKeyWithAHyphenKeepsTheOptions(t *testing.T) {
	e := shipped(t)["se-std/pugh"]
	doc := e.docs["bike-light.json"].(map[string]any)
	doc["candidates"].([]any)[0].(map[string]any)["marks"].(map[string]any)["no-work"] = "cost"
	fs, err := Fields(e.schema, doc)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range fs {
		if f.Name == "winner" && !reflect.DeepEqual(f.Fields[0].Options, []any{"today", "sensor", "dynamo", "sensor-screw"}) {
			t.Errorf("the choice of the winner has the options %v", f.Fields[0].Options)
		}
	}
}
