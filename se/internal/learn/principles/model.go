package principles

import (
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"path"
	"slices"
	"strings"
)

// typ names a type by its package folder and its name. The zero value is a type the syntax does not show.
type typ struct{ dir, name string }

// method is one method of a door interface.
type method struct {
	variadic bool
	slices   []string // the element types of its slice parameters, as text
	params   []string // its parameter types, as text
	result   typ      // its first result
}

// file is one parsed Go file.
type file struct {
	path, dir string
	fset      *token.FileSet
	ast       *ast.File
	imports   map[string]string // name in the file -> the package folder, for the packages of the repository
	comments  map[int]string    // line -> the comment text that ends on it
}

func (f *file) line(p token.Pos) int { return f.fset.Position(p).Line }

// fn is one function of the repository.
type fn struct {
	branches []ast.Node // the bodies that run only sometimes: of if, else, case, select and function values
	key      string     // <dir>.<Type>.<name>, or <dir>.<name>
	short    string     // Type.name or name
	file     *file
	decl     *ast.FuncDecl
	door     bool
	doors    []doorCall
	calls    []call
}

// doorCall is a call of a method of a door interface.
type doorCall struct {
	iface, method string
	args          string
	fixed         bool // every argument is a literal or a constant: the same text is the same read everywhere
	node          *ast.CallExpr
}

func (c doorCall) name() string { return c.iface + "." + c.method }

// call is a call of a function of the repository.
type call struct {
	key  string
	node *ast.CallExpr
	sure bool // the call stands in no branch and no function value: it runs each time
}

// model is the repository's Go code as the measures see it.
type model struct {
	files       []*file
	broken      []string
	ifaces      map[typ]map[string]method // the door interfaces
	fields      map[typ]map[string]typ    // the structs
	consts      map[typ]bool              // the package-level constants
	funcs       map[string]*fn
	results     map[string]typ
	order       []*fn
	doors       []string
	conditional map[string]bool // door interfaces whose door asks conditionally
	unresolved  int             // calls that may be door calls: the receiver's type does not show
}

func under(dir string, dirs []string) bool {
	return slices.ContainsFunc(dirs, func(d string) bool { return dir == d || strings.HasPrefix(dir, d+"/") })
}

// contracts gives the folders that hold the door interfaces: the parent folders of the door folders.
func contracts(doors []string) []string {
	var out []string
	for _, d := range doors {
		if p := path.Dir(d); !slices.Contains(out, p) && !slices.Contains(doors, p) {
			out = append(out, p)
		}
	}
	return out
}

func build(s Source) *model {
	m := &model{ifaces: map[typ]map[string]method{}, fields: map[typ]map[string]typ{}, consts: map[typ]bool{},
		funcs: map[string]*fn{}, results: map[string]typ{}, doors: s.Doors, conditional: map[string]bool{}}
	for _, src := range s.Files {
		fset := token.NewFileSet()
		a, err := parser.ParseFile(fset, src.Path, src.Text, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			m.broken = append(m.broken, src.Path)
			continue
		}
		f := &file{path: src.Path, dir: path.Dir(src.Path), fset: fset, ast: a, imports: map[string]string{}, comments: map[int]string{}}
		for _, im := range a.Imports {
			p := strings.Trim(im.Path.Value, `"`)
			dir, ok := folder(p, s.Modules)
			if !ok {
				continue
			}
			name := path.Base(p)
			if im.Name != nil {
				name = im.Name.Name
			}
			f.imports[name] = dir
		}
		for _, g := range a.Comments {
			for _, c := range g.List {
				f.comments[f.line(c.End())] = strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))
			}
		}
		m.files = append(m.files, f)
	}
	for _, f := range m.files {
		m.declare(f, contracts(s.Doors))
	}
	m.conditionals(s)
	for _, fn := range m.order {
		m.read(fn)
	}
	return m
}

// folder gives the folder of the import path p, when a Go module of the repository holds it.
func folder(p string, modules map[string]string) (string, bool) {
	for dir, mod := range modules {
		if p == mod {
			return dir, true
		}
		if rest, ok := strings.CutPrefix(p, mod+"/"); ok {
			return path.Join(dir, rest), true
		}
	}
	return "", false
}

// declare reads the package-level names of f: its types, constants and functions.
func (m *model) declare(f *file, doorTypes []string) {
	for _, d := range f.ast.Decls {
		switch d := d.(type) {
		case *ast.GenDecl:
			for _, s := range d.Specs {
				switch s := s.(type) {
				case *ast.ValueSpec:
					for _, n := range s.Names {
						if d.Tok == token.CONST {
							m.consts[typ{f.dir, n.Name}] = true
						}
					}
				case *ast.TypeSpec:
					m.declareType(f, s, slices.Contains(doorTypes, f.dir))
				}
			}
		case *ast.FuncDecl:
			g := &fn{file: f, decl: d, short: d.Name.Name, door: under(f.dir, m.doors)}
			if d.Recv != nil && len(d.Recv.List) > 0 {
				g.short = f.typeOf(d.Recv.List[0].Type).name + "." + g.short
			}
			g.key = f.dir + "." + g.short
			m.funcs[g.key] = g
			m.order = append(m.order, g)
			if r := d.Type.Results; r != nil && len(r.List) > 0 {
				m.results[g.key] = f.typeOf(r.List[0].Type)
			}
		}
	}
}

func (m *model) declareType(f *file, s *ast.TypeSpec, doors bool) {
	t := typ{f.dir, s.Name.Name}
	switch x := s.Type.(type) {
	case *ast.StructType:
		m.fields[t] = map[string]typ{}
		for _, fd := range x.Fields.List {
			for _, n := range fd.Names {
				m.fields[t][n.Name] = f.typeOf(fd.Type)
			}
			if len(fd.Names) == 0 { // an embedded type is a field of its own name
				e := f.typeOf(fd.Type)
				m.fields[t][e.name] = e
			}
		}
	case *ast.InterfaceType:
		if !doors {
			return
		}
		m.ifaces[t] = map[string]method{}
		for _, fd := range x.Methods.List {
			ft, ok := fd.Type.(*ast.FuncType)
			if !ok || len(fd.Names) == 0 {
				continue
			}
			var g method
			for _, p := range ft.Params.List {
				for range max(1, len(p.Names)) {
					switch e := p.Type.(type) {
					case *ast.Ellipsis:
						g.variadic = true
						g.params = append(g.params, text(e.Elt))
					case *ast.ArrayType:
						g.slices = append(g.slices, text(e.Elt))
						g.params = append(g.params, text(e))
					default:
						g.params = append(g.params, text(e))
					}
				}
			}
			if ft.Results != nil && len(ft.Results.List) > 0 {
				g.result = f.typeOf(ft.Results.List[0].Type)
			}
			m.ifaces[t][fd.Names[0].Name] = g
		}
	}
}

// conditionals marks each door interface whose door sends a conditional request. The door of an interface is the door
// folder with a type that has every method of it.
func (m *model) conditionals(s Source) {
	asks := map[string]bool{}
	for _, f := range s.Files {
		dir := path.Dir(f.Path)
		if under(dir, s.Doors) && (strings.Contains(string(f.Text), "If-None-Match") || strings.Contains(string(f.Text), "If-Modified-Since")) {
			asks[dir] = true
		}
	}
	for t, ms := range m.ifaces {
		for _, g := range m.order {
			if !asks[g.file.dir] || g.decl.Recv == nil {
				continue
			}
			recv, _, _ := strings.Cut(g.short, ".")
			all := len(ms) > 0
			for name := range ms {
				all = all && m.funcs[g.file.dir+"."+recv+"."+name] != nil
			}
			if all {
				m.conditional[t.name] = true
			}
		}
	}
}

// typeOf gives the type that the expression e names in f.
func (f *file) typeOf(e ast.Expr) typ {
	switch e := e.(type) {
	case *ast.StarExpr:
		return f.typeOf(e.X)
	case *ast.ParenExpr:
		return f.typeOf(e.X)
	case *ast.Ident:
		return typ{f.dir, e.Name}
	case *ast.IndexExpr:
		return f.typeOf(e.X)
	case *ast.SelectorExpr:
		if p, ok := e.X.(*ast.Ident); ok {
			if dir, ok := f.imports[p.Name]; ok {
				return typ{dir, e.Sel.Name}
			}
			return typ{"?" + p.Name, e.Sel.Name} // a type of a package outside the repository
		}
	}
	return typ{}
}

// read resolves the calls of the function g.
func (m *model) read(g *fn) {
	if g.decl.Body == nil {
		return
	}
	f := g.file
	env := map[string]typ{}
	take := func(l *ast.FieldList) {
		if l == nil {
			return
		}
		for _, p := range l.List {
			t := f.typeOf(p.Type)
			for _, n := range p.Names {
				env[n.Name] = t
			}
		}
	}
	take(g.decl.Recv)
	take(g.decl.Type.Params)
	take(g.decl.Type.Results)
	ast.Inspect(g.decl.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.IfStmt:
			g.branches = append(g.branches, n.Body)
			if n.Else != nil {
				g.branches = append(g.branches, n.Else)
			}
		case *ast.CaseClause, *ast.CommClause:
			g.branches = append(g.branches, n)
		case *ast.FuncLit:
			g.branches = append(g.branches, n)
			take(n.Type.Params)
		case *ast.AssignStmt:
			if n.Tok == token.DEFINE && len(n.Rhs) > 0 {
				for i, l := range n.Lhs {
					id, ok := l.(*ast.Ident)
					switch {
					case !ok:
					case len(n.Rhs) == len(n.Lhs):
						env[id.Name] = m.valueOf(f, env, n.Rhs[i])
					case i == 0:
						env[id.Name] = m.valueOf(f, env, n.Rhs[0])
					default:
						env[id.Name] = typ{"?", "second"}
					}
				}
			}
		case *ast.ValueSpec:
			for i, id := range n.Names {
				switch {
				case n.Type != nil:
					env[id.Name] = f.typeOf(n.Type)
				case i < len(n.Values):
					env[id.Name] = m.valueOf(f, env, n.Values[i])
				}
			}
		case *ast.CallExpr:
			m.addCall(g, env, n)
		}
		return true
	})
}

// branch gives the innermost body of g that runs only sometimes and holds n, or nil.
func (g *fn) branch(n ast.Node) (in ast.Node) {
	for _, b := range g.branches {
		if n.Pos() >= b.Pos() && n.End() <= b.End() && (in == nil || b.Pos() > in.Pos()) {
			in = b
		}
	}
	return in
}

// addCall adds the call n of g: a door call, a call of a function of the repository, or neither.
func (m *model) addCall(g *fn, env map[string]typ, n *ast.CallExpr) {
	f := g.file
	switch fun := n.Fun.(type) {
	case *ast.Ident:
		if key := f.dir + "." + fun.Name; m.funcs[key] != nil {
			g.calls = append(g.calls, call{key, n, g.branch(n) == nil})
		}
	case *ast.SelectorExpr:
		if p, ok := fun.X.(*ast.Ident); ok && env[p.Name] == (typ{}) {
			if dir, ok := f.imports[p.Name]; ok {
				if key := dir + "." + fun.Sel.Name; m.funcs[key] != nil {
					g.calls = append(g.calls, call{key, n, g.branch(n) == nil})
				}
				return
			}
			if f.outside(p.Name) {
				return
			}
		}
		t := m.valueOf(f, env, fun.X)
		if ms, ok := m.ifaces[t]; ok {
			if _, ok := ms[fun.Sel.Name]; ok {
				args, fixed := m.args(f, n)
				g.doors = append(g.doors, doorCall{t.name, fun.Sel.Name, args, fixed, n})
			}
			return
		}
		if key := t.dir + "." + t.name + "." + fun.Sel.Name; m.funcs[key] != nil {
			g.calls = append(g.calls, call{key, n, g.branch(n) == nil})
			return
		}
		if t == (typ{}) && !g.door && m.doorMethod(fun.Sel.Name) {
			m.unresolved++
		}
	}
}

// outside says whether name is a package of f from outside the repository.
func (f *file) outside(name string) bool {
	for _, im := range f.ast.Imports {
		p := strings.Trim(im.Path.Value, `"`)
		if im.Name != nil && im.Name.Name == name || im.Name == nil && path.Base(p) == name {
			return true
		}
	}
	return false
}

func (m *model) doorMethod(name string) bool {
	for _, ms := range m.ifaces {
		if _, ok := ms[name]; ok {
			return true
		}
	}
	return false
}

// args gives the arguments of n as text, and whether they are the same value everywhere.
func (m *model) args(f *file, n *ast.CallExpr) (string, bool) {
	var out []string
	fixed := true
	for _, a := range n.Args {
		out = append(out, text(a))
		switch a := a.(type) {
		case *ast.BasicLit:
		case *ast.Ident:
			fixed = fixed && m.consts[typ{f.dir, a.Name}]
		case *ast.SelectorExpr:
			fixed = fixed && m.consts[f.typeOf(a)]
		default:
			fixed = false
		}
	}
	return strings.Join(out, ", "), fixed
}

// valueOf gives the type of the value e, where the syntax shows it.
func (m *model) valueOf(f *file, env map[string]typ, e ast.Expr) typ {
	switch e := e.(type) {
	case *ast.ParenExpr:
		return m.valueOf(f, env, e.X)
	case *ast.UnaryExpr:
		if e.Op == token.AND {
			return m.valueOf(f, env, e.X)
		}
	case *ast.StarExpr:
		return m.valueOf(f, env, e.X)
	case *ast.CompositeLit:
		if e.Type != nil {
			return f.typeOf(e.Type)
		}
	case *ast.BasicLit, *ast.FuncLit, *ast.BinaryExpr:
		return typ{"?", "value"}
	case *ast.Ident:
		return env[e.Name]
	case *ast.SelectorExpr:
		return m.fields[m.valueOf(f, env, e.X)][e.Sel.Name]
	case *ast.CallExpr:
		switch fun := e.Fun.(type) {
		case *ast.Ident:
			if t, ok := m.results[f.dir+"."+fun.Name]; ok {
				return t
			}
			return typ{"?", fun.Name} // a builtin, a conversion or a function value
		case *ast.SelectorExpr:
			if p, ok := fun.X.(*ast.Ident); ok && env[p.Name] == (typ{}) {
				if dir, ok := f.imports[p.Name]; ok {
					return m.results[dir+"."+fun.Sel.Name]
				}
				if f.outside(p.Name) {
					return typ{"?" + p.Name, fun.Sel.Name}
				}
			}
			t := m.valueOf(f, env, fun.X)
			if ms, ok := m.ifaces[t]; ok {
				return ms[fun.Sel.Name].result
			}
			return m.results[t.dir+"."+t.name+"."+fun.Sel.Name]
		}
	}
	return typ{}
}

// text gives the source text of a node on one line.
func text(n ast.Node) string {
	var b strings.Builder
	_ = printer.Fprint(&b, token.NewFileSet(), n)
	return strings.Join(strings.Fields(b.String()), " ")
}
