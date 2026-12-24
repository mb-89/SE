// Package sedoc is SE's document component (SET1.1, D1): the only write path of an SE document. The write gate
// checks each instance against its template in CUE; a document lives as a Markdown home in the project, with a
// history of snapshots and a standalone HTML page. The four requests doc/create, doc/patch, doc/get and doc/render
// reach it through the hub.
package sedoc

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/parser"

	"se/internal/sedoc/value"

	"se/std"
)

// Module is the name of the data module that holds the templates (SET1.1, D2; the name is a proposal, SE#2744).
const Module = "se-std"

// Template is one template of se-std: its content schema, its layout and its examples.
type Template struct {
	Name, Version string
	Mod           string    // the module that holds it: se-std, or a company module (SET1.3)
	schema        cue.Value // the content definition, #<Name>
	ctx           *cue.Context
	Layout        Node                // the layout tree
	Tokens        json.RawMessage     // the style tokens (DTCG)
	Valid         map[string]any      // the valid examples by file name, decoded as JSON
	Ancestry      []string            // the templates this one specializes, nearest first (SET1.2, A3)
	Steps         []string            // the steps of the process whose output it holds (TPL1)
	HomeForm      string              // the form of its home: HomeFenced or HomeFrontMatter (SET1.4, W2)
	std           fs.FS               // the data module, for the ancestry of a widget's template
	content       []byte              // the source of content.cue with its ancestors, for a template that extends this one
	file          string              // its name in errors
	Parents       []string            // the names of the definitions of its ancestors, nearest first
	fields        []string            // the names of the fields at its top as the files write them, those of a base first
	def           string              // the name of its definition: StepItem
	doc           []*ast.CommentGroup // the comment of its open shape, or of its definition
	sources       map[string]string   // each field at the top, and the definition that wrote it
	files         map[string][]byte   // the files that make it, as <module>/<path>, for the archive (PS2.3)
}

// Ref gives the template reference of a home: se-std/<name>@<version>.
func (t *Template) Ref() string { return t.Mod + "/" + t.Name + "@" + t.Version }

// Def gives the name of the definition of t, such as StepItem.
func (t *Template) Def() string { return t.def }

// Source gives the definition that wrote the field at the top of t: its own, or that of the nearest ancestor; "" for a
// field that it does not have.
func (t *Template) Source(field string) string { return t.sources[field] }

// Fields gives the names of the fields at the top of t: those of its farthest ancestor first, each in the order in which
// its file writes them.
func (t *Template) Fields() []string {
	var out []string
	for _, n := range append(slices.Clone(t.fields), value.Names(t.schema)...) { // CUE names none where a rule waits for a value
		if t.Has(n) && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

// Doc gives what the comment of t says about it.
func (t *Template) Doc() string { return textOf(t.doc) }

// textOf gives the comments as one text.
func textOf(doc []*ast.CommentGroup) string {
	var out []string
	for _, d := range doc {
		out = append(out, strings.TrimSpace(d.Text()))
	}
	return strings.Join(out, " ")
}

// Node is a node of the layout vocabulary (se-std/structure, D12).
type Node struct {
	Node     string `json:"node"`
	Title    string `json:"title,omitempty"`
	Heading  string `json:"heading,omitempty"`
	Label    string `json:"label,omitempty"`
	At       string `json:"at,omitempty"`
	Each     string `json:"each,omitempty"`
	Rows     string `json:"rows,omitempty"`
	Columns  string `json:"columns,omitempty"`
	Datum    string `json:"datum,omitempty"`
	Template string `json:"template,omitempty"` // a widget's template (SET1.2)
	Children []Node `json:"children,omitempty"`
}

// Standard gives a template of se-std as SE has it now.
func Standard(name string) (*Template, error) { return Load(std.FS, name) }

// Load reads the template name from the data module std: its content (content.cue), its layout (layout.cue on the
// vocabulary structure/structure.cue), the style tokens and the valid examples.
func Load(std fs.FS, name string) (*Template, error) {
	return LoadFrom(std, std, Module, name, nil)
}

// recorder reads the files of a module and keeps the ones that make a template: all that load reads but the examples.
type recorder struct {
	fs.FS
	mod string
	got map[string][]byte // <module>/<path> -> its bytes
}

func (r recorder) ReadFile(p string) ([]byte, error) {
	b, err := fs.ReadFile(r.FS, p)
	if err == nil && !strings.Contains(p, "/examples/") {
		r.got[r.mod+"/"+p] = b
	}
	return b, err
}

// LoadFrom reads the template name of the module mod, whose files are in src. The vocabulary and the style tokens come
// from std. A company template that names a base in its template.extends is unified with it: the base is in the
// scope of the company's content.cue as `base` (SET1.3, M5).
func LoadFrom(std, src fs.FS, mod, name string, base *Template) (*Template, error) {
	whole, got := std, map[string][]byte{}
	if base != nil {
		maps.Copy(got, base.files)
	}
	std, src = recorder{std, Module, got}, recorder{src, mod, got}
	read := func(p string) ([]byte, error) {
		b, err := fs.ReadFile(src, p)
		if err != nil {
			return nil, fmt.Errorf("the template %s/%s has no %s: %w", mod, name, p, err)
		}
		return b, nil
	}
	content, err := read(name + "/content.cue")
	if err != nil {
		return nil, err
	}
	ctx := cuecontext.New()
	file := mod + "/" + name + "/content.cue"
	t := &Template{Name: name, Mod: mod, ctx: ctx, std: whole, content: content, file: file, files: got, HomeForm: HomeFenced, sources: map[string]string{}}
	var c cue.Value
	if mod == Module { // a template of se-std: its ancestry is in se-std too (SET1.4)
		c, err = compile(std, t)
	} else {
		c, err = compileCompany(t, base)
	}
	if err != nil {
		return nil, err
	}
	t.schema = c.LookupPath(cue.MakePath(cue.Def(t.def)))
	if !t.schema.Exists() {
		return nil, fmt.Errorf("%s/%s: content.cue has no definition #%s", mod, name, t.def)
	}
	if t.doc = c.LookupPath(cue.MakePath(cue.Str(t.def))).Doc(); len(t.doc) == 0 {
		t.doc = t.schema.Doc()
	}
	if base != nil {
		t.Ancestry = append([]string{base.Ref()}, base.Ancestry...)
		if err := contradiction(t.schema); err != nil {
			return nil, &ContradictionError{Base: base.file, Company: file, Err: err}
		}
	}
	lb, lerr := read(name + "/layout.cue")
	for _, a := range t.Ancestry { // a template of se-std with no layout has the one of its nearest ancestor
		if lerr == nil || mod != Module {
			break
		}
		if b, err := read(strings.TrimPrefix(a, Module+"/") + "/layout.cue"); err == nil {
			lb, lerr = b, nil
		}
	}
	if lerr == nil || base == nil {
		if lerr != nil {
			return nil, lerr
		}
		structure, err := fs.ReadFile(std, "structure/structure.cue")
		if err != nil {
			return nil, fmt.Errorf("%s/%s: %w", mod, name, err)
		}
		l := ctx.CompileString(string(structure)+"\n"+string(lb), cue.Filename(mod+"/"+name+"/layout.cue"))
		if err := l.Validate(cue.Concrete(true)); err != nil {
			return nil, fmt.Errorf("%s/%s: the layout: %w", mod, name, err)
		}
		if err := l.LookupPath(cue.ParsePath("layout")).Decode(&t.Layout); err != nil {
			return nil, fmt.Errorf("%s/%s: the layout: %w", mod, name, err)
		}
	} else { // a tightening keeps the layout of its base
		t.Layout = base.Layout
	}
	if t.Tokens, err = fs.ReadFile(std, "style/tokens.json"); err != nil {
		return nil, fmt.Errorf("%s/%s: %w", mod, name, err)
	}
	t.Valid = map[string]any{}
	dir := name + "/examples/valid"
	es, _ := fs.ReadDir(src, dir)
	for _, e := range es {
		b, err := read(dir + "/" + e.Name())
		if err != nil {
			return nil, err
		}
		v, err := decode(b)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path.Join(dir, e.Name()), err)
		}
		t.Valid[e.Name()] = v
	}
	return t, nil
}

// compileCompany builds the content of a template of a company module and fills in its header. With a base, the
// definition of the base is in the scope of the content as `base` (SET1.3, M5), and its open shape as `open`, for a
// template that adds fields (SET1.5). The home has the form of the base unless the template names another.
func compileCompany(t *Template, base *Template) (cue.Value, error) {
	opts := []cue.BuildOption{cue.Filename(t.file)}
	if base != nil {
		all := t.ctx.CompileBytes(base.content, cue.Filename(base.file))
		scope := t.ctx.CompileString("base: _, open: _").FillPath(cue.ParsePath("base"), all.LookupPath(cue.MakePath(cue.Def(base.def))))
		if o := all.LookupPath(cue.MakePath(cue.Str(base.def))); o.Exists() {
			scope = scope.FillPath(cue.ParsePath("open"), o)
		}
		opts = append(opts, cue.Scope(scope))
		t.HomeForm = base.HomeForm
	}
	f, err := parser.ParseFile(t.file, t.content, parser.ParseComments)
	if err != nil {
		return cue.Value{}, fmt.Errorf("%s/%s: %w", t.Mod, t.Name, err)
	}
	t.def = defName(f.Decls, t.Name)
	t.fields = fieldsOfDef(t.sources, f.Decls, t.def)
	if base != nil {
		t.fields = append(slices.Clone(base.fields), t.fields...)
		t.Parents = append([]string{base.def}, base.Parents...)
		for k, v := range base.sources {
			if t.sources[k] == "" {
				t.sources[k] = v
			}
		}
	}
	c := t.ctx.CompileBytes(t.content, opts...)
	if err := c.Err(); err != nil && base != nil && strings.Contains(err.Error(), "conflicting values") {
		return cue.Value{}, &ContradictionError{Base: base.file, Company: t.file, Err: err}
	}
	if c.Err() != nil {
		return cue.Value{}, fmt.Errorf("%s/%s: %w", t.Mod, t.Name, c.Err())
	}
	_, err = t.header(c.LookupPath(cue.ParsePath("template")))
	return c, err
}

// header reads the field template of a content.cue into t. The form of the home stays as it is where the file names none.
// uses are the templates that stand inside this one.
func (t *Template) header(v cue.Value) (uses []string, err error) {
	where := t.Mod + "/" + t.Name
	if err := v.Decode(&struct {
		Name     *string   `json:"name"`
		Version  *string   `json:"version"`
		Ancestry *[]string `json:"ancestry"`
		Steps    *[]string `json:"steps"`
		Home     *string   `json:"home"`
		Uses     *[]string `json:"uses"`
	}{&t.Name, &t.Version, &t.Ancestry, &t.Steps, &t.HomeForm, &uses}); err != nil || t.Mod == Module && t.Version == "" {
		return nil, fmt.Errorf("%s: content.cue names no template version", where)
	}
	if t.HomeForm != HomeFenced && t.HomeForm != HomeFrontMatter {
		return nil, fmt.Errorf("%s: the home form %q is neither %s nor %s", where, t.HomeForm, HomeFenced, HomeFrontMatter)
	}
	return uses, nil
}

// Files gives the files that make t, as <module>/<path>, for the archive (PS2.3).
func (t *Template) Files() map[string][]byte { return t.files }

// WidgetsOf says that a page of t looks up the templates of its widgets in std: those of now, for an older version.
func (t *Template) WidgetsOf(std fs.FS) { t.std = std }

// decode reads JSON as the gate holds an instance: maps, lists, strings, float64 numbers, bools and nil.
func decode(b []byte) (any, error) {
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, err
	}
	return v, nil
}

// example gives the value at the pointer p in the first valid example, as JSON, or "".
func (t *Template) example(p []any) string {
	for _, n := range slices.Sorted(maps.Keys(t.Valid)) {
		if v, err := get(t.Valid[n], value.Pointer(p)); err == nil {
			b, _ := json.Marshal(v)
			return string(b)
		}
	}
	return ""
}

// contradiction gives the first place of the schema v where its constraints cannot all hold, or nil. CUE's Validate
// does not look at the element type of a list that has no element yet, so the walk does.
func contradiction(v cue.Value) error {
	if k := v.IncompleteKind(); k != cue.StructKind && k != cue.ListKind {
		if err := v.Err(); err != nil && !incomplete(err) {
			return err
		}
	}
	it, err := v.Fields(cue.Optional(true))
	if err == nil {
		for it.Next() {
			if strings.HasPrefix(it.Selector().String(), "_") {
				continue // a hidden field is computed from the others, and incomplete while they are
			}
			if err := contradiction(it.Value()); err != nil {
				return err
			}
		}
	}
	if v.IncompleteKind() == cue.ListKind {
		if e := v.LookupPath(cue.MakePath(cue.AnyIndex)); e.Exists() {
			return contradiction(e)
		}
	}
	return nil
}

// incomplete says whether err only means that a value is not there yet: a required field that no instance has given.
func incomplete(err error) bool {
	m := err.Error()
	return strings.Contains(m, "required field missing") || strings.Contains(m, "incomplete")
}

// Schema gives the content definition of the template, for the pages that draw it as a form (PG2.2).
func (t *Template) Schema() cue.Value { return t.schema }

// Has says whether a document of the template can have the field at its top.
func (t *Template) Has(field string) bool { return value.At(t.schema, []any{field}).Exists() }
