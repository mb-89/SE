// Package templates is SE's template model (PS2.1, F44.a, DEC-8a). It loads item templates written in CUE,
// resolves each derived template against its parent chain, and gives each template its content version, the
// source of each field and its JSON Schema.
//
// A child names its parent with the declaration attribute @extends(Parent) and writes only what it changes. A
// field the child writes replaces the parent's field of the same name, as in normal inheritance. Plain CUE
// unification can only narrow, so SE merges child and parent by field name first, and CUE then evaluates the
// merged definition. A field the parent requires stays required unless the child marks it optional with "?".
package templates

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
	"sync"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/errors"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/parser"
	"cuelang.org/go/cue/token"

	"se/internal/msg"
	tfiles "se/process/templates"
)

// Package is the CUE package name every template file declares.
const Package = "templates"

const link = "ch7/i2/packages/PS2.1.md"

// Template is one resolved template.
type Template struct {
	// Name is the definition name without "#", for example Requirement.
	Name string
	// Parents is the chain of parents, nearest first.
	Parents []string
	// Version is <name in lower case>@<first 8 hex of SHA-256 of the merged, expanded definition>.
	Version string
	// Value is the evaluated, merged definition.
	Value cue.Value
	// Schema is the JSON Schema (draft 2020-12), or nil when the template uses a construct outside the walker.
	Schema map[string]any

	sources map[string]string
}

// Source gives the name of the template whose own definition set the top-level field, or "" for no such field.
func (t *Template) Source(field string) string { return t.sources[field] }

// Set is one loaded set of templates. It holds no state beyond what its files give.
type Set struct {
	// Hash is the SHA-256 of the files the set was loaded from.
	Hash  string
	byKey map[string]*Template
	names []string
	root  cue.Value
}

// Data gives a regular (not #) field of the template files as plain Go values, such as the work item template's
// workItem (PS2.10). It gives an error when the field is absent or not concrete.
func (s *Set) Data(field string) (any, error) {
	if s == nil || !s.root.Exists() {
		return nil, fmt.Errorf("no templates are loaded")
	}
	v := s.root.LookupPath(cue.ParsePath(field))
	if !v.Exists() {
		return nil, fmt.Errorf("the templates have no field %s", field)
	}
	var out any
	if err := v.Decode(&out); err != nil {
		return nil, fmt.Errorf("the field %s is not concrete: %s", field, oneLine(err))
	}
	return out, nil
}

// Get gives a template by name: "Requirement", "#Requirement" or "requirement". It gives nil for no such template.
func (s *Set) Get(name string) *Template {
	if s == nil {
		return nil
	}
	return s.byKey[key(name)]
}

// Names gives the names of the loaded templates, sorted.
func (s *Set) Names() []string {
	if s == nil {
		return nil
	}
	return append([]string(nil), s.names...)
}

func key(name string) string { return strings.ToLower(strings.TrimPrefix(name, "#")) }

// Default gives the template files embedded in SE (se/process/templates).
func Default() fs.FS { return tfiles.FS() }

// def is one template definition as written in a file.
type def struct {
	name   string
	file   string
	line   int
	field  *ast.Field
	body   *ast.StructLit // nil when the value is not a struct literal
	parent string
	bad    bool
	helper bool
}

// Load reads every *.cue file in fsys, resolves the templates and evaluates them. It reads no disk beyond fsys.
// A template with a finding is left out of the set; the others load.
func Load(fsys fs.FS) (*Set, []msg.Finding) {
	srcs, hash, err := read(fsys)
	if err != nil {
		return &Set{byKey: map[string]*Template{}}, []msg.Finding{finding("read", ".", 0, "", "the template files cannot be read: "+err.Error(), "readable *.cue files", "check the template folder")}
	}
	set := &Set{Hash: hash, byKey: map[string]*Template{}}
	var out []msg.Finding

	// Parse each file. A file that does not parse is a finding; the others go on.
	var files []*ast.File
	defs := map[string]*def{}
	var order []string
	for _, s := range srcs {
		f, err := parser.ParseFile(s.name, s.data, parser.ParseComments)
		if err != nil {
			for _, e := range errors.Errors(err) {
				p := e.Position()
				out = append(out, finding("syntax", s.name, p.Line(), "", "the file is not valid CUE: "+oneLine(e), "valid CUE syntax", "fix the syntax at this line"))
			}
			continue
		}
		if f.PackageName() != Package {
			out = append(out, finding("package", s.name, 1, "", fmt.Sprintf("the file declares package %q", f.PackageName()), "package "+Package, "write `package "+Package+"` at the top"))
			continue
		}
		files = append(files, f)
		for _, d := range f.Decls {
			fd, ok := d.(*ast.Field)
			if !ok {
				continue
			}
			name, _, err := ast.LabelName(fd.Label)
			if err != nil || !strings.HasPrefix(name, "#") {
				continue
			}
			t := &def{name: name[1:], file: s.name, line: fd.Pos().Line(), field: fd}
			switch v := fd.Value.(type) {
			case *ast.StructLit:
				t.body = v
			case *ast.BinaryExpr:
			default:
				continue // a helper definition, such as #ID: =~"...", not a template
			}
			defs[t.name] = t
			order = append(order, t.name)
		}
	}

	// Read the parent of each template and find the forms CUE would read as narrowing only.
	for _, n := range order {
		t := defs[n]
		if t.body == nil {
			if p := templateOperand(t.field.Value, defs); p != "" {
				out = append(out, wrongForm(t, p, "unifies with the template #"+p+" (#"+p+" & {...})"))
				t.bad = true
			} else {
				t.helper = true // such as #Code: string & =~"...": a helper, not a template
			}
			continue
		}
		for _, e := range t.body.Elts {
			switch x := e.(type) {
			case *ast.Attribute:
				k, body := x.Split()
				if k == "extends" {
					t.parent = strings.TrimPrefix(strings.TrimSpace(body), "#")
				}
			case *ast.EmbedDecl:
				if p := templateOperand(x.Expr, defs); p != "" {
					out = append(out, wrongForm(t, p, "embeds the template #"+p))
					t.bad = true
				}
			}
		}
	}

	// Resolve each chain. A template whose chain is broken is left out, with a finding naming the chain.
	chains := map[string][]string{}
	for _, n := range order {
		t := defs[n]
		if t.bad || t.helper {
			continue
		}
		chain, f := chainOf(t, defs)
		if f != nil {
			out = append(out, *f)
			continue
		}
		chains[n] = chain
	}

	// Write the merged definitions into one source and let CUE evaluate it.
	merged := map[string]*ast.Field{}
	sources := map[string]map[string]string{}
	for n, chain := range chains {
		fields, src := merge(defs, append([]string{n}, chain...))
		mf := *defs[n].field
		mf.Value = &ast.StructLit{Elts: fields}
		merged[n] = &mf
		sources[n] = src
	}
	// A template that is left out stays in the source as an open struct, so references to it still compile.
	for _, n := range order {
		if _, ok := chains[n]; !ok && !defs[n].helper {
			of := *defs[n].field
			of.Value = &ast.StructLit{Elts: []ast.Decl{&ast.Ellipsis{}}}
			merged[n] = &of
		}
	}
	gen, err := generate(files, merged)
	if err != nil {
		return set, append(out, finding("merge", ".", 0, "", "the merged templates cannot be written: "+err.Error(), "templates SE can merge", "report this to SE"))
	}
	root := cuecontext.New().CompileBytes(gen, cue.Filename("templates.merged.cue"))
	if err := root.Err(); err != nil {
		return set, append(out, finding("compile", ".", 0, "", "the merged templates do not compile: "+oneLine(err), "templates whose references resolve", "check the names the templates refer to"))
	}
	set.root = root

	for _, n := range order {
		chain, ok := chains[n]
		if !ok {
			continue
		}
		t := defs[n]
		v := root.LookupPath(cue.MakePath(cue.Def("#" + n)))
		if err := v.Validate(); err != nil {
			out = append(out, finding("conflict", t.file, t.line, n, "the merged template has a conflict: "+oneLine(err), "fields whose values agree", "change the field the message names"))
			continue
		}
		tm := &Template{Name: n, Parents: chain, Value: v, sources: sources[n]}
		tm.Version = version(n, v)
		schema, why := Schema(v)
		if why != "" {
			out = append(out, finding("unsupported", t.file, t.line, n, why, "the subset SE writes as JSON Schema: structs, required and optional fields, defaults, enums, patterns, bounds, lists", "write the field in the subset, or ask for the walker to grow"))
		} else {
			tm.Schema = schema
		}
		set.byKey[key(n)] = tm
		set.names = append(set.names, n)
	}
	sort.Strings(set.names)
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return set, out
}

type src struct {
	name string
	data []byte
}

func read(fsys fs.FS) ([]src, string, error) {
	var out []src
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || path.Ext(p) != ".cue" {
			return nil
		}
		b, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		out = append(out, src{p, b})
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	h := sha256.New()
	for _, s := range out {
		fmt.Fprintf(h, "%s\x00%d\x00", s.name, len(s.data))
		h.Write(s.data)
	}
	return out, hex.EncodeToString(h.Sum(nil)), err
}

// templateOperand gives the name of a template that e is, or that a side of an & in e is.
func templateOperand(e ast.Expr, defs map[string]*def) string {
	switch x := e.(type) {
	case *ast.Ident:
		if n := strings.TrimPrefix(x.Name, "#"); n != x.Name && defs[n] != nil {
			return n
		}
	case *ast.BinaryExpr:
		if x.Op == token.AND {
			if n := templateOperand(x.X, defs); n != "" {
				return n
			}
			return templateOperand(x.Y, defs)
		}
	case *ast.ParenExpr:
		return templateOperand(x.X, defs)
	}
	return ""
}

func wrongForm(t *def, parent, how string) msg.Finding {
	return finding("derive", t.file, t.line, t.name,
		fmt.Sprintf("#%s %s; CUE then only narrows its fields", t.name, how),
		"a child names its parent with @extends("+parent+")",
		fmt.Sprintf("write @extends(%s) as the first line of #%s, and keep only the fields it changes", parent, t.name))
}

// chainOf gives the parents of t, nearest first, or a finding for an unknown parent, a cycle or a bad parent.
func chainOf(t *def, defs map[string]*def) ([]string, *msg.Finding) {
	seen := map[string]bool{t.name: true}
	path := []string{t.name}
	var chain []string
	for cur := t; cur.parent != ""; {
		p := defs[cur.parent]
		path = append(path, cur.parent)
		switch {
		case p == nil:
			f := finding("parent", t.file, t.line, t.name, fmt.Sprintf("the chain %s names #%s, which is not a template", strings.Join(path, " -> "), cur.parent), "@extends names a template of the set", "name an existing template in @extends, or write the missing one")
			return nil, &f
		case seen[p.name]:
			f := finding("cycle", t.file, t.line, t.name, "the chain is a cycle: "+strings.Join(path, " -> "), "a chain that ends at a template without @extends", "remove @extends from one template of the cycle")
			return nil, &f
		case p.helper:
			f := finding("parent", t.file, t.line, t.name, fmt.Sprintf("the chain %s names #%s, which is a value, not a template", strings.Join(path, " -> "), p.name), "@extends names a template of the set", "name a template in @extends")
			return nil, &f
		case p.bad:
			f := finding("parent", t.file, t.line, t.name, fmt.Sprintf("the parent #%s in the chain %s has a finding of its own", p.name, strings.Join(path, " -> ")), "a parent that loads", "fix #"+p.name+" first")
			return nil, &f
		}
		seen[p.name] = true
		chain = append(chain, p.name)
		cur = p
	}
	return chain, nil
}

// merge builds the fields of the first template of chain (child first, root last). The root's fields come first,
// in its order; a descendant's field of the same name replaces the field in place; new fields follow. A replacing
// field with no mark takes the replaced field's mark, so required stays required; a field without a doc comment
// keeps the replaced field's help text. The second result maps each field to the template that set it.
func merge(defs map[string]*def, chain []string) ([]ast.Decl, map[string]string) {
	var elts []ast.Decl
	at := map[string]int{}
	sources := map[string]string{}
	for i := len(chain) - 1; i >= 0; i-- {
		t := defs[chain[i]]
		for _, e := range t.body.Elts {
			switch x := e.(type) {
			case *ast.Attribute:
				continue
			case *ast.Field:
				name, _, err := ast.LabelName(x.Label)
				if err != nil {
					elts = append(elts, x)
					continue
				}
				nf := *x
				sources[name] = t.name
				j, ok := at[name]
				if !ok {
					at[name] = len(elts)
					elts = append(elts, &nf)
					continue
				}
				old := elts[j].(*ast.Field)
				if nf.Constraint == token.ILLEGAL {
					nf.Constraint = old.Constraint
				}
				if docOfNode(&nf) == nil {
					ast.SetComments(&nf, append(docOfNode(old), ast.Comments(x)...))
				}
				elts[j] = &nf
			default:
				elts = append(elts, x)
			}
		}
	}
	return elts, sources
}

func docOfNode(n ast.Node) []*ast.CommentGroup {
	var out []*ast.CommentGroup
	for _, c := range ast.Comments(n) {
		if c.Doc {
			out = append(out, c)
		}
	}
	return out
}

// generate writes one CUE source of the package: every file's declarations, with each resolved template
// replaced by its merged definition.
func generate(files []*ast.File, merged map[string]*ast.Field) ([]byte, error) {
	out := &ast.File{Decls: []ast.Decl{&ast.Package{Name: ast.NewIdent(Package)}}}
	imports := map[string]bool{}
	var specs []*ast.ImportSpec
	var decls []ast.Decl
	for _, f := range files {
		for _, d := range f.Decls {
			switch x := d.(type) {
			case *ast.Package, *ast.Attribute:
				continue
			case *ast.ImportDecl:
				for _, s := range x.Specs {
					k := s.Path.Value
					if s.Name != nil {
						k = s.Name.Name + " " + k
					}
					if !imports[k] {
						imports[k] = true
						specs = append(specs, s)
					}
				}
				continue
			case *ast.Field:
				if name, _, err := ast.LabelName(x.Label); err == nil {
					if m := merged[strings.TrimPrefix(name, "#")]; m != nil && strings.HasPrefix(name, "#") {
						d = m
					}
				}
			}
			decls = append(decls, d)
		}
	}
	if len(specs) > 0 {
		out.Decls = append(out.Decls, &ast.ImportDecl{Specs: specs})
	}
	out.Decls = append(out.Decls, decls...)
	b, err := format.Node(out)
	if err != nil {
		return nil, err
	}
	// Parse the text again, so that every reference resolves in the merged source, not where it was written.
	if _, err := parser.ParseFile("templates.merged.cue", b); err != nil {
		return nil, err
	}
	return b, nil
}

// version hashes the merged, expanded definition, so a change in any parent changes the version.
func version(name string, v cue.Value) string {
	b, err := format.Node(v.Syntax(cue.Final(), cue.Optional(true), cue.Definitions(true), cue.Docs(true)))
	if err != nil {
		b = []byte(fmt.Sprint(v))
	}
	h := sha256.Sum256(b)
	return strings.ToLower(name) + "@" + hex.EncodeToString(h[:4])
}

func finding(what, file string, line int, tmpl, cause, expect, remedy string) msg.Finding {
	id := "PS2.1/" + what + "@" + file
	if tmpl != "" {
		id += "#" + tmpl
	}
	return msg.Finding{ID: id, Rule: "PS2.1/" + what, Severity: "error", Path: file, Line: line, Cause: cause, Expectation: expect, Remedy: remedy, Link: link}
}

func oneLine(err error) string {
	return strings.Join(strings.Fields(err.Error()), " ")
}

// Cache keeps loaded sets by the SHA-256 of their files (T10, DEC-U46). The module that loads templates holds
// one; a restart makes a new one and loses nothing but time. There is no package-level cache.
type Cache struct {
	mu sync.Mutex
	m  map[string]cached
}

type cached struct {
	set *Set
	fs  []msg.Finding
}

// NewCache gives an empty cache.
func NewCache() *Cache { return &Cache{m: map[string]cached{}} }

// Load is Load with the cache: the same files give the same set.
func (c *Cache) Load(fsys fs.FS) (*Set, []msg.Finding) {
	_, hash, err := read(fsys)
	if err != nil {
		return Load(fsys)
	}
	c.mu.Lock()
	hit, ok := c.m[hash]
	c.mu.Unlock()
	if ok {
		return hit.set, hit.fs
	}
	set, fs := Load(fsys)
	c.mu.Lock()
	c.m[hash] = cached{set, fs}
	c.mu.Unlock()
	return set, fs
}
