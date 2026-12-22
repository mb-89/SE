// Package errshape finds the errors of SE's own Go code that lack the one error shape (ER1.0): an ID that a manifest
// declares, and a remedy. It is a pure function of one file.
package errshape

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"strconv"
	"strings"
)

// The packages whose errors have the shape.
const (
	msgPath = "se/internal/msg"
	cliPath = "se/internal/cli"
)

// Place is one place of a file that makes an error out of the shape: its line, its code in one line, and what it lacks.
type Place struct {
	Line   int
	Code   string
	Misses []string
}

// source is the parsed file and what tells its error places.
type source struct {
	src      []byte
	fset     *token.FileSet
	imports  map[string]string // the local name of an import -> its path
	in       string            // msgPath or cliPath in a file of that package, else ""
	declared func(id string) bool
	constant func(pkg, name string) (string, bool)
	out      []Place
}

// Find gives the places of the Go file p that break the shape: each literal of msg.Refusal, and each call of cli.Refuse
// or cli.Fail, with no ID, an ID that declared does not know, no remedy, or the remedy none without its why. constant
// gives the value of a string constant that another file declares: of the package with the import path pkg, "" for
// the file's own. An ID or a remedy of any other form is not followed. A file that does not parse has no place.
func Find(p string, src []byte, declared func(id string) bool, constant func(pkg, name string) (string, bool)) []Place {
	s := source{src: src, fset: token.NewFileSet(), imports: map[string]string{}, declared: declared, constant: constant}
	for _, own := range []string{msgPath, cliPath} {
		if strings.HasSuffix("/"+path.Dir(p), strings.TrimPrefix(own, "se")) {
			s.in = own
		}
	}
	if s.in == "" && !bytes.Contains(src, []byte(`"`+msgPath+`"`)) && !bytes.Contains(src, []byte(`"`+cliPath+`"`)) {
		return nil // most files: no parse
	}
	f, err := parser.ParseFile(s.fset, p, src, 0)
	if err != nil {
		return nil
	}
	for _, im := range f.Imports {
		ip, _ := strconv.Unquote(im.Path.Value)
		local := path.Base(ip)
		if im.Name != nil {
			local = im.Name.Name
		}
		s.imports[local] = ip
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CompositeLit:
			if s.is(n.Type, msgPath, "Refusal") {
				s.refusal(n)
				break
			}
			var of ast.Expr
			switch t := n.Type.(type) {
			case *ast.ArrayType:
				of = t.Elt
			case *ast.MapType:
				of = t.Value
			}
			if star, ok := of.(*ast.StarExpr); ok {
				of = star.X
			}
			for _, e := range n.Elts { // the elements of a list leave their type out
				if kv, ok := e.(*ast.KeyValueExpr); ok {
					e = kv.Value
				}
				if l, ok := e.(*ast.CompositeLit); ok && l.Type == nil && s.is(of, msgPath, "Refusal") {
					s.refusal(l)
				}
			}
		case *ast.CallExpr:
			if !s.is(n.Fun, cliPath, "Refuse") && !s.is(n.Fun, cliPath, "Fail") {
				break
			}
			switch len(n.Args) {
			case 3:
				s.place(n, n.Args[0], n.Args[2])
			case 2: // as the code was before the ID came first: the cause and the remedy
				s.place(n, nil, n.Args[1])
			}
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

// refusal checks one literal of msg.Refusal, keyed or by position.
func (s *source) refusal(l *ast.CompositeLit) {
	var id, remedy ast.Expr
	for i, e := range l.Elts {
		name := map[int]string{0: "ID", 3: "Remedy"}[i]
		if kv, ok := e.(*ast.KeyValueExpr); ok {
			k, _ := kv.Key.(*ast.Ident)
			name, e = k.String(), kv.Value
		}
		switch name {
		case "ID":
			id = e
		case "Remedy":
			remedy = e
		}
	}
	s.place(l, id, remedy)
}

// place checks the ID and the remedy of the error at n; nil: it gives none.
func (s *source) place(n ast.Node, id, remedy ast.Expr) {
	var misses []string
	switch v, known := s.value(id); {
	case known && strings.TrimSpace(v) == "":
		misses = append(misses, "no ID")
	case known && !s.declared(v):
		misses = append(misses, fmt.Sprintf("the ID %q, which no module.yaml declares", v))
	}
	if v, known := text(remedy); known {
		switch v = strings.TrimSpace(v); {
		case v == "":
			misses = append(misses, "no remedy")
		case v == "none" || v == "none:":
			misses = append(misses, "the remedy none without its why")
		}
	}
	if len(misses) > 0 {
		code := func(from, to token.Pos) string {
			return string(s.src[s.fset.Position(from).Offset:s.fset.Position(to).Offset])
		}
		text := code(n.Pos(), n.End())
		if c, ok := n.(*ast.CallExpr); ok && len(c.Args) == 3 && misses[0] == "no ID" { // an empty ID is as good as none
			text = code(n.Pos(), c.Args[0].Pos()) + code(c.Args[1].Pos(), n.End())
		}
		s.out = append(s.out, Place{Line: s.fset.Position(n.Pos()).Line, Code: strings.Join(strings.Fields(text), " "), Misses: misses})
	}
}

// value gives the text of an ID: a literal, or a constant with a literal.
func (s *source) value(e ast.Expr) (string, bool) {
	switch e := e.(type) {
	case *ast.Ident:
		if e.Obj == nil {
			return s.constant("", e.Name)
		}
		if spec, ok := e.Obj.Decl.(*ast.ValueSpec); ok && e.Obj.Kind == ast.Con {
			v, ok := consts(spec)[e.Name]
			return v, ok
		}
		return "", false
	case *ast.SelectorExpr:
		if x, ok := e.X.(*ast.Ident); ok && x.Obj == nil && s.imports[x.Name] != "" {
			return s.constant(s.imports[x.Name], e.Sel.Name)
		}
		return "", false
	}
	return text(e)
}

// text gives the value of a string literal; that of no expression is "".
func text(e ast.Expr) (string, bool) {
	if e == nil {
		return "", true
	}
	l, ok := e.(*ast.BasicLit)
	if !ok || l.Kind != token.STRING {
		return "", false
	}
	v, err := strconv.Unquote(l.Value)
	return v, err == nil
}

// consts gives the string constants of one declaration.
func consts(spec *ast.ValueSpec) map[string]string {
	out := map[string]string{}
	for i, n := range spec.Names {
		if i < len(spec.Values) {
			if v, ok := text(spec.Values[i]); ok {
				out[n.Name] = v
			}
		}
	}
	return out
}

// Consts gives the string constants that the Go file src declares with a literal at its top; none for a file that does not
// parse.
func Consts(src []byte) map[string]string {
	out := map[string]string{}
	f, err := parser.ParseFile(token.NewFileSet(), "", src, parser.SkipObjectResolution)
	if err != nil {
		return out
	}
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || g.Tok != token.CONST {
			continue
		}
		for _, sp := range g.Specs {
			for n, v := range consts(sp.(*ast.ValueSpec)) {
				out[n] = v
			}
		}
	}
	return out
}
