// Package errshape finds the errors of SE's own Go code that are out of the one error shape (ER1.0): an ID that a module
// registers, and a remedy. The compiler holds most of it: only the package errid makes an ID, and msg.Refuse, cli.Refuse and
// cli.Fail take one (ER1.6). Here is what it cannot see. It is a pure function of one file.
package errshape

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
)

// The packages whose errors have the shape, and the one of their IDs.
const (
	msgPath = "se/internal/msg"
	cliPath = "se/internal/cli"
	idPath  = "se/internal/errid"
)

// Register is how a new error gets its ID.
const Register = "add it to the errors: of its module's module.yaml, run se test --update se/internal/errid, and use the constant"

// Place is one place of a file that makes an error out of the shape: its line, what is wrong, and what to do.
type Place struct {
	Line          int
	Cause, Remedy string
}

// Project is what the places of a file rest on beside its own code.
type Project struct {
	Registered func(name string) bool // whether a manifest registers the error with the constant errid.<name>
	Doors      map[string]Door        // the doors of the file's package, by name
}

// Door is a function that takes the ID of an error: each call of it makes one. ID and Remedy are the places of the parameters;
// Remedy is -1 where it has none.
type Door struct{ ID, Remedy int }

// source is the parsed file and what tells its error places.
type source struct {
	fset    *token.FileSet
	imports map[string]string // the local name of an import -> its path
	in      string            // the package of the file, when it is one of SE's error packages
	Project
	out []Place
}

// parse reads the Go file p; nil where it does not parse, or where it names no package of the errors.
func parse(p string, src []byte, of Project) (*source, *ast.File) {
	s := &source{fset: token.NewFileSet(), imports: map[string]string{}, Project: of}
	named := len(of.Doors) > 0
	for _, own := range []string{msgPath, cliPath, idPath} {
		if "/"+path.Dir(p) == strings.TrimPrefix(own, "se") || strings.HasSuffix("/"+path.Dir(p), "/"+own) {
			s.in = own
		}
		named = named || s.in != "" || bytes.Contains(src, []byte(`"`+own+`"`))
	}
	if !named {
		return nil, nil // most files: no parse
	}
	f, err := parser.ParseFile(s.fset, p, src, 0)
	if err != nil {
		return nil, nil
	}
	for _, im := range f.Imports {
		ip, _ := strconv.Unquote(im.Path.Value)
		local := path.Base(ip)
		if im.Name != nil {
			local = im.Name.Name
		}
		s.imports[local] = ip
	}
	return s, f
}

// Doors gives the doors that the Go file p declares: the functions and the methods, by name.
func Doors(p string, src []byte) map[string]Door {
	s, f := parse(p, src, Project{})
	if s == nil {
		return nil
	}
	out := map[string]Door{}
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok {
			if at := s.door(fn.Type); at.ID >= 0 {
				out[fn.Name.Name] = at
			}
		}
	}
	return out
}

// door gives the places of the parameters of a function; its ID is -1 where it takes none.
func (s *source) door(t *ast.FuncType) Door {
	at, i := Door{ID: -1, Remedy: -1}, 0
	for _, f := range t.Params.List {
		for _, n := range f.Names {
			if s.is(f.Type, idPath, "ID") && at.ID < 0 {
				at.ID = i
			}
			if n.Name == "remedy" {
				at.Remedy = i
			}
			i++
		}
	}
	return at
}

// doorOf gives the door that the call goes through: one of the packages msg and cli, a closure, or one of the file's package.
func (s *source) doorOf(c *ast.CallExpr) (Door, bool) {
	at, ok := Door{}, false
	switch fn := c.Fun.(type) {
	case *ast.Ident:
		at, ok = s.Doors[fn.Name]
		if fn.Obj != nil {
			as, _ := fn.Obj.Decl.(*ast.AssignStmt)
			if as != nil && len(as.Rhs) == 1 {
				if l, is := as.Rhs[0].(*ast.FuncLit); is {
					at = s.door(l.Type)
					ok = at.ID >= 0
				}
			}
		}
	case *ast.SelectorExpr:
		if x, is := fn.X.(*ast.Ident); !is || x.Obj != nil || s.imports[x.Name] == "" { // a method, and no function of another package
			at, ok = s.Doors[fn.Sel.Name]
		}
	}
	switch {
	case ok:
	case s.is(c.Fun, msgPath, "Refuse"):
		at, ok = Door{ID: 0, Remedy: 3}, true
	case s.is(c.Fun, cliPath, "Refuse"), s.is(c.Fun, cliPath, "RefuseAll"), s.is(c.Fun, cliPath, "Fail"):
		at, ok = Door{ID: 0, Remedy: 2}, true
	}
	return at, ok && at.ID < len(c.Args) && at.Remedy < len(c.Args)
}

// Find gives the places of the Go file p that break the shape:
//   - a msg.Refusal made by hand, where msg.Refuse makes it
//   - a constant of errid that no manifest registers
//   - a call of a door with no ID (nil), no remedy, or the remedy none without its why
//   - an answer to a request of the hub that is a bare Go error
//
// A remedy of any other form than a text is not followed. A file that does not parse has no place.
func Find(p string, src []byte, of Project) []Place {
	own := maps.Clone(of.Doors)
	if own == nil {
		own = map[string]Door{}
	}
	maps.Copy(own, Doors(p, src))
	of.Doors = own
	s, f := parse(p, src, of)
	if s == nil || s.in == idPath {
		return nil
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CompositeLit:
			s.byHand(n)
		case *ast.SelectorExpr:
			if x, ok := n.X.(*ast.Ident); ok && x.Obj == nil && s.imports[x.Name] == idPath && !slices.Contains([]string{"ID", "Name", "Text", "Entry", "Entries", "Rules", "Errors"}, n.Sel.Name) && s.in != msgPath && !(n.Sel.Name == "Read" && strings.HasSuffix(path.Dir(p), "internal/settings/effective")) &&
				!s.Registered(n.Sel.Name) {
				s.place(n, "no module registers the error "+x.Name+"."+n.Sel.Name, Register)
			}
		case *ast.CallExpr:
			if d, ok := s.doorOf(n); ok {
				s.call(n, d)
			}
		case *ast.FuncDecl:
			if n.Body != nil {
				s.answers(n.Type, n.Body)
			}
		case *ast.FuncLit:
			s.answers(n.Type, n.Body)
		}
		return true
	})
	return s.out
}

// is says whether e names name of the package pkg.
func (s *source) is(e ast.Expr, pkg, name string) bool {
	switch e := e.(type) {
	case *ast.Ident:
		return s.in == pkg && e.Name == name
	case *ast.SelectorExpr:
		x, ok := e.X.(*ast.Ident)
		return ok && s.imports[x.Name] == pkg && e.Sel.Name == name
	}
	return false
}

func (s *source) place(n ast.Node, cause, remedy string) {
	s.out = append(s.out, Place{Line: s.fset.Position(n.Pos()).Line, Cause: cause, Remedy: remedy})
}

// byHand finds a literal of msg.Refusal, also in a list, where it leaves its type out.
func (s *source) byHand(l *ast.CompositeLit) {
	const cause, remedy = "a refusal made by hand can lack its ID", "make it with msg.Refuse"
	if s.is(l.Type, msgPath, "Refusal") && s.in != msgPath {
		s.place(l, cause, remedy)
	}
	var of ast.Expr
	switch t := l.Type.(type) {
	case *ast.ArrayType:
		of = t.Elt
	case *ast.MapType:
		of = t.Value
	}
	if star, ok := of.(*ast.StarExpr); ok {
		of = star.X
	}
	if !s.is(of, msgPath, "Refusal") {
		return
	}
	for _, e := range l.Elts {
		if kv, ok := e.(*ast.KeyValueExpr); ok {
			e = kv.Value
		}
		if l, ok := e.(*ast.CompositeLit); ok && l.Type == nil {
			s.place(l, cause, remedy)
		}
	}
}

// call checks what the call n hands to the door d.
func (s *source) call(n *ast.CallExpr, d Door) {
	if i, ok := n.Args[d.ID].(*ast.Ident); ok && i.Name == "nil" {
		s.place(n, "the error has no ID", Register)
	}
	if d.Remedy < 0 {
		return
	}
	l, ok := n.Args[d.Remedy].(*ast.BasicLit)
	if !ok {
		return
	}
	const why = "say what the person does now, or none: <why> where nothing helps"
	switch v, _ := strconv.Unquote(l.Value); strings.TrimSpace(v) {
	case "":
		s.place(n, "the error has no remedy", why)
	case "none", "none:":
		s.place(n, "the error has the remedy none without its why", why)
	}
}

// answers finds the bare Go errors in a function that answers a request of the hub: ([]msg.Message, error).
func (s *source) answers(t *ast.FuncType, body *ast.BlockStmt) {
	if t.Results == nil || len(t.Results.List) != 2 {
		return
	}
	if l, ok := t.Results.List[0].Type.(*ast.ArrayType); !ok || !s.is(l.Elt, msgPath, "Message") {
		return
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			if len(n.Results) != 2 {
				break
			}
			c, ok := n.Results[1].(*ast.CallExpr)
			if !ok {
				break
			}
			fn, ok := c.Fun.(*ast.SelectorExpr)
			if !ok {
				break
			}
			if x, ok := fn.X.(*ast.Ident); ok && (s.imports[x.Name] == "errors" && fn.Sel.Name == "New" || s.imports[x.Name] == "fmt" && fn.Sel.Name == "Errorf") {
				s.place(n, "the answer is a Go error with no ID", "answer with msg.Refuse; for a new error, "+Register)
			}
		}
		return true
	})
}
