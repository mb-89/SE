package sedoc

// A template's ancestry (SET1.4, W1; SET1.3): a child template names its ancestors in template.ancestry and embeds
// their definitions (#Item in #Card). The loader compiles the files of the ancestors and of the child as one, so a
// child holds every field of its ancestors. A child may only narrow: a field it sets again must be one that the
// ancestor's field subsumes. CUE's unification already refuses a value outside the ancestor's; the check on top
// names the alternatives that unification would drop without a word (a widening such as a longer list of values).

import (
	"cmp"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/parser"

	"se/internal/derived/place"
	"se/internal/errid"
)

// The forms of a home (W2).
const (
	HomeFenced      = "fenced"       // se: front matter and one fenced block with the instance (SET1.1)
	HomeFrontMatter = "front-matter" // the fields are the front matter; a field "body" is the body by its headings
)

// ConflictError is a template that sets a field of an ancestor to something the ancestor does not allow.
type ConflictError struct {
	Template, Ancestor, Field, Detail string
}

func (e *ConflictError) Error() string {
	return fmt.Sprintf("%s: %s/%s sets the field %s of %s to something wider than the ancestor allows (%s); a child template only narrows",
		errid.DocTemplateConflict, Module, e.Template, e.Field, e.Ancestor, e.Detail)
}

// labelled gives the first field of the declarations with a name that is right; nil for none.
func labelled(decls []ast.Decl, right func(name string) bool) *ast.Field {
	for _, d := range decls {
		if f, ok := d.(*ast.Field); ok {
			if n, _, err := ast.LabelName(f.Label); err == nil && right(n) {
				return f
			}
		}
	}
	return nil
}

// defName gives the name of the definition of the template name in the declarations of its file: item/card gives Card, and
// form/prior-art gives PriorArt. The file writes the name with its large letters: item/stepitem gives StepItem.
func defName(decls []ast.Decl, name string) string {
	words := strings.Split(path.Base(name), "-")
	def := ""
	if labelled(decls, func(n string) bool { def = n; return strings.EqualFold(n, "#"+strings.Join(words, "")) }) != nil {
		return def[1:]
	}
	for i, w := range words {
		if w != "" {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, "")
}

// parsed reads the CUE file p of the module.
func parsed(std fs.FS, p string) (*ast.File, error) {
	b, err := fs.ReadFile(std, p)
	if err != nil {
		return nil, err
	}
	return parser.ParseFile(p, b, parser.ParseComments)
}

// metaOf gives the template field of f and the other declarations.
func metaOf(f *ast.File) (*ast.Field, []ast.Decl) {
	meta := labelled(f.Decls, func(n string) bool { return n == "template" })
	return meta, slices.DeleteFunc(slices.Clone(f.Decls), func(d ast.Decl) bool { return meta != nil && d == ast.Decl(meta) })
}

// header reads the header of a template at where: its name, its version, its ancestry and the form of its home, with the
// templates that it uses.
func (t *Template) header(where string, v cue.Value) (uses []string, err error) {
	err = v.Decode(&struct {
		Name     *string   `json:"name"`
		Version  *string   `json:"version"`
		Ancestry *[]string `json:"ancestry"`
		Steps    *[]string `json:"steps"`
		Home     *string   `json:"home"`
		Uses     *[]string `json:"uses"`
	}{&t.Name, &t.Version, &t.Ancestry, &t.Steps, &t.HomeForm, &uses})
	if err != nil {
		return nil, fmt.Errorf("%s: content.cue names no template version", where)
	}
	if t.HomeForm != HomeFenced && t.HomeForm != HomeFrontMatter {
		return nil, fmt.Errorf("%s: the home form %q is neither %s nor %s", where, t.HomeForm, HomeFenced, HomeFrontMatter)
	}
	return uses, nil
}

// compile builds the content of the template name from its own file and the files of its ancestors, fills in the
// template's header (name, version, ancestry, home) and checks that the child only narrows.
func compile(ctx *cue.Context, std fs.FS, t *Template, name string, content []byte) (cue.Value, error) {
	file, err := parser.ParseFile(name+"/content.cue", content, parser.ParseComments)
	if err != nil {
		return cue.Value{}, fmt.Errorf("%s/%s: %w", Module, name, err)
	}
	where := Module + "/" + name
	meta, own := metaOf(file)
	if meta == nil {
		return cue.Value{}, fmt.Errorf("%s: content.cue names no template version", where)
	}
	uses, err := t.header(where, ctx.BuildExpr(meta.Value))
	if err != nil {
		return cue.Value{}, err
	}
	if t.Version == "" {
		return cue.Value{}, fmt.Errorf("%s: content.cue names no template version", where)
	}
	t.def = defName(own, name)
	t.sources = map[string]string{}
	if t.fields = fieldsBy(t.sources, openShape(own, t.def), t.def); t.fields == nil { // it has no open shape
		t.fields = fieldsOfDef(t.sources, own, t.def)
	}
	other := func(id, what string) (string, []ast.Decl, error) {
		dir, ok := strings.CutPrefix(id, Module+"/")
		if !ok {
			return "", nil, fmt.Errorf("%s/%s: the %s %s is no template of %s", Module, name, what, id, Module)
		}
		f, err := parsed(std, dir+"/content.cue")
		if err != nil {
			return "", nil, fmt.Errorf("%s/%s: the %s %s: %w", Module, name, what, id, err)
		}
		_, decls := metaOf(f)
		return dir, decls, nil
	}
	var anc []ast.Decl
	var ancNames []ancestor
	for _, id := range t.Ancestry {
		dir, decls, err := other(id, "ancestor")
		if err != nil {
			return cue.Value{}, err
		}
		a := ancestor{dir, defName(decls, dir)}
		anc, ancNames = append(anc, decls...), append(ancNames, a)
		t.Parents = append(t.Parents, a.def)
		t.fields = append(fieldsBy(t.sources, openShape(decls, a.def), a.def), t.fields...) // those of the farthest ancestor first
	}
	if len(anc) > 0 {
		if err := narrows(ctx, name, t.def, ancNames, anc, own); err != nil {
			return cue.Value{}, err
		}
	}
	for _, id := range uses { // a template that stands inside this one: no parent, only a name that this one uses
		_, decls, err := other(id, "used template")
		if err != nil {
			return cue.Value{}, err
		}
		anc = append(anc, decls...)
	}
	all := &ast.File{Decls: importsFirst(append(append(anc, meta), own...))}
	c := ctx.BuildFile(all)
	if c.Err() != nil {
		return cue.Value{}, fmt.Errorf("%s/%s: %w", Module, name, c.Err())
	}
	if err := c.Validate(); err != nil && len(anc) > 0 {
		return cue.Value{}, &ConflictError{Template: name, Ancestor: strings.Join(t.Parents, ", "), Field: "?", Detail: firstLine(err)}
	}
	if len(anc) > 0 { // a company template that extends this one needs the ancestors too (SET1.3)
		if t.content, err = format.Node(all); err != nil {
			return cue.Value{}, fmt.Errorf("%s/%s: %w", Module, name, err)
		}
	}
	return c, nil
}

// importsFirst gives the declarations ds with the imports in front, as CUE asks: those of a child come after the fields
// of its ancestors.
func importsFirst(ds []ast.Decl) []ast.Decl {
	isImport := func(d ast.Decl) bool { _, ok := d.(*ast.ImportDecl); return ok }
	imports := slices.DeleteFunc(slices.Clone(ds), func(d ast.Decl) bool { return !isImport(d) })
	return append(imports, slices.DeleteFunc(slices.Clone(ds), isImport)...)
}

// fieldsOfDef notes def as the source of each field that the definition #def of a template writes: in the struct that it closes,
// or that it unifies with its base, as in base & {...}.
func fieldsOfDef(sources map[string]string, decls []ast.Decl, def string) (names []string) {
	var in func(x ast.Expr)
	in = func(x ast.Expr) {
		switch v := x.(type) {
		case *ast.BinaryExpr:
			in(v.X)
			in(v.Y)
		case *ast.ParenExpr:
			in(v.X)
		case *ast.CallExpr: // close({...})
			for _, a := range v.Args {
				in(a)
			}
		case *ast.StructLit:
			names = append(names, fieldsBy(sources, v.Elts, def)...)
		}
	}
	if f := labelled(decls, func(n string) bool { return n == "#"+def }); f != nil {
		in(f.Value)
	}
	return names
}

// ancestor is a template that another one builds on: its name in se-std, and the name of its definition.
type ancestor struct{ name, def string }

// openShape gives the declarations of the open shape of the definition def, such as Card: {Item, ...}; none when the
// template has none.
func openShape(decls []ast.Decl, def string) []ast.Decl {
	if f := labelled(decls, func(n string) bool { return n == def }); f != nil {
		if lit, ok := f.Value.(*ast.StructLit); ok {
			return lit.Elts
		}
	}
	return nil
}

// fieldsBy notes def as the source of each field in the shape that no template before it wrote. It gives the fields of the
// shape in their order.
func fieldsBy(sources map[string]string, shape []ast.Decl, def string) (names []string) {
	for _, d := range shape {
		if f, ok := d.(*ast.Field); ok {
			if n, _, err := ast.LabelName(f.Label); err == nil {
				names = append(names, n)
				sources[n] = cmp.Or(sources[n], def)
			}
		}
	}
	return names
}

// narrows checks each field that the open shape def of the child sets again: the ancestor's field must subsume the
// child's value on its own.
func narrows(ctx *cue.Context, name, def string, ancNames []ancestor, anc, own []ast.Decl) error {
	parent := ctx.BuildFile(&ast.File{Decls: anc})
	if parent.Err() != nil {
		return nil // reported when the whole is built
	}
	for _, e := range openShape(own, def) {
		f, ok := e.(*ast.Field)
		if !ok {
			continue
		}
		fname, _, err := ast.LabelName(f.Label)
		if err != nil {
			continue
		}
		mine := ctx.BuildExpr(f.Value)
		if mine.Err() != nil {
			continue // it refers to a name of its own; unification judges it
		}
		for _, a := range ancNames {
			pv, _ := place.Field(parent.LookupPath(cue.MakePath(cue.Def(a.def))), fname)
			if !pv.Exists() {
				continue
			}
			if err := pv.Subsume(mine); err != nil {
				return &ConflictError{Template: name, Ancestor: Module + "/" + a.name, Field: fname, Detail: firstLine(err)}
			}
		}
	}
	return nil
}
