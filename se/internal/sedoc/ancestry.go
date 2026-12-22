package sedoc

// A template's ancestry (SET1.4, W1; SET1.3): a child template names its ancestors in template.ancestry and embeds
// their definitions (#Item in #Card). The loader compiles the files of the ancestors and of the child as one, so a
// child holds every field of its ancestors. A child may only narrow: a field it sets again must be one that the
// ancestor's field subsumes. CUE's unification already refuses a value outside the ancestor's; the check on top
// names the alternatives that unification would drop without a word (a widening such as a longer list of values).

import (
	"fmt"
	"io/fs"
	"path"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/parser"
)

// The rule of a template that breaks the ancestry's law.
const RuleConflict = "doc.template.conflict"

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
		RuleConflict, Module, e.Template, e.Field, e.Ancestor, e.Detail)
}

// defName gives the name of the definition of the template name: item/card gives Card, step/prior-art gives PriorArt.
func defName(name string) string {
	var b strings.Builder
	for _, w := range strings.Split(path.Base(name), "-") {
		if w != "" {
			b.WriteString(strings.ToUpper(w[:1]) + w[1:])
		}
	}
	return b.String()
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
	var meta *ast.Field
	var rest []ast.Decl
	for _, d := range f.Decls {
		if fl, ok := d.(*ast.Field); ok {
			if n, _, err := ast.LabelName(fl.Label); err == nil && n == "template" {
				meta = fl
				continue
			}
		}
		rest = append(rest, d)
	}
	return meta, rest
}

// compile builds the content of the template name from its own file and the files of its ancestors, fills in the
// template's header (name, version, ancestry, home) and checks that the child only narrows.
func compile(ctx *cue.Context, std fs.FS, t *Template, name string, content []byte) (cue.Value, error) {
	file, err := parser.ParseFile(name+"/content.cue", content, parser.ParseComments)
	if err != nil {
		return cue.Value{}, fmt.Errorf("%s/%s: %w", Module, name, err)
	}
	meta, own := metaOf(file)
	if meta == nil {
		return cue.Value{}, fmt.Errorf("%s/%s: content.cue names no template version", Module, name)
	}
	hdr := ctx.BuildExpr(meta.Value)
	var head struct {
		Name     *string   `json:"name"`
		Version  *string   `json:"version"`
		Ancestry *[]string `json:"ancestry"`
		Home     string    `json:"home"`
	}
	head.Name, head.Version, head.Ancestry = &t.Name, &t.Version, &t.Ancestry
	if err := hdr.Decode(&head); err != nil || t.Version == "" {
		return cue.Value{}, fmt.Errorf("%s/%s: content.cue names no template version", Module, name)
	}
	t.HomeForm = head.Home
	if t.HomeForm == "" {
		t.HomeForm = HomeFenced
	}
	if t.HomeForm != HomeFenced && t.HomeForm != HomeFrontMatter {
		return cue.Value{}, fmt.Errorf("%s/%s: the home form %q is neither %s nor %s", Module, name, t.HomeForm, HomeFenced, HomeFrontMatter)
	}
	var anc []ast.Decl
	var ancNames []string
	for _, id := range t.Ancestry {
		dir, ok := strings.CutPrefix(id, Module+"/")
		if !ok {
			return cue.Value{}, fmt.Errorf("%s/%s: the ancestor %s is no template of %s", Module, name, id, Module)
		}
		af, err := parsed(std, dir+"/content.cue")
		if err != nil {
			return cue.Value{}, fmt.Errorf("%s/%s: the ancestor %s: %w", Module, name, id, err)
		}
		_, decls := metaOf(af)
		anc = append(anc, decls...)
		ancNames = append(ancNames, dir)
	}
	if len(anc) > 0 {
		if err := narrows(ctx, name, ancNames, anc, own); err != nil {
			return cue.Value{}, err
		}
	}
	all := &ast.File{Decls: importsFirst(append(append(anc, meta), own...))}
	c := ctx.BuildFile(all)
	if c.Err() != nil {
		return cue.Value{}, fmt.Errorf("%s/%s: %w", Module, name, c.Err())
	}
	if err := c.Validate(); err != nil && len(anc) > 0 {
		return cue.Value{}, &ConflictError{Template: name, Ancestor: strings.Join(ancNames, ", "), Field: "?", Detail: firstLine(err)}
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
	var imports, rest []ast.Decl
	for _, d := range ds {
		if _, ok := d.(*ast.ImportDecl); ok {
			imports = append(imports, d)
		} else {
			rest = append(rest, d)
		}
	}
	return append(imports, rest...)
}

// narrows checks each field that the definition of the child sets again: the ancestor's field must subsume the
// child's value on its own.
func narrows(ctx *cue.Context, name string, ancNames []string, anc, own []ast.Decl) error {
	parent := ctx.BuildFile(&ast.File{Decls: anc})
	if parent.Err() != nil {
		return nil // reported when the whole is built
	}
	for _, d := range own {
		fl, ok := d.(*ast.Field)
		if !ok {
			continue
		}
		if n, _, err := ast.LabelName(fl.Label); err != nil || n != defName(name) {
			continue
		}
		lit, ok := fl.Value.(*ast.StructLit) // the open shape: Card: {Item, ...}
		if !ok {
			continue
		}
		for _, e := range lit.Elts {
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
				pv := constraint(parent.LookupPath(cue.MakePath(cue.Def(defName(a)))), cue.MakePath(cue.Str(fname)))
				if !pv.Exists() {
					continue
				}
				if err := pv.Subsume(mine); err != nil {
					return &ConflictError{Template: name, Ancestor: Module + "/" + a, Field: fname, Detail: firstLine(err)}
				}
			}
		}
	}
	return nil
}
