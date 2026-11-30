// se:template se/go-package 1.0.0

package overhaul

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"reflect"
	"strings"
)

// Go code, read with go/ast: its functions, types and methods with the names each refers to, the
// lines its import declarations hold (no helper could share them), and its functions' lines and
// parameters. A Go type reaches every method of its own, as an interface may call any of them.

// goFile is one parsed Go file.
type goFile struct {
	file    *ast.File
	fset    *token.FileSet
	imports map[int]bool // the lines of its import declarations
	ok      bool
}

func parseGo(name, source string) goFile {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, name, source, parser.SkipObjectResolution)
	if err != nil {
		return goFile{}
	}
	imports := map[int]bool{}
	for _, declaration := range file.Decls {
		if general, ok := declaration.(*ast.GenDecl); ok && general.Tok == token.IMPORT {
			for line := fset.Position(general.Pos()).Line; line <= fset.Position(general.End()).Line; line++ {
				imports[line] = true
			}
		}
	}
	return goFile{file: file, fset: fset, imports: imports, ok: true}
}

func (g goFile) line(pos token.Pos) int { return g.fset.Position(pos).Line }

// goNames adds the identifiers in node to found, the names of fields, parameters and results left
// out, as a parameter named like a function reaches nothing.
func goNames(node ast.Node, found map[string]bool) {
	if node == nil || reflect.ValueOf(node).IsNil() {
		return
	}
	skip := map[*ast.Ident]bool{}
	ast.Inspect(node, func(n ast.Node) bool {
		switch value := n.(type) {
		case *ast.Field:
			for _, name := range value.Names {
				skip[name] = true
			}
		case *ast.Ident:
			if !skip[value] {
				found[value.Name] = true
			}
		}
		return true
	})
}

// receiver is the type a method's receiver names, its pointer and type parameters aside.
func receiver(list *ast.FieldList) string {
	if list == nil || len(list.List) == 0 {
		return ""
	}
	expression := list.List[0].Type
	for {
		switch value := expression.(type) {
		case *ast.StarExpr:
			expression = value.X
		case *ast.IndexExpr:
			expression = value.X
		case *ast.IndexListExpr:
			expression = value.X
		case *ast.ParenExpr:
			expression = value.X
		case *ast.Ident:
			return value.Name
		default:
			return ""
		}
	}
}

// goDefinitions are a file's functions, types and methods with the names each refers to, and the
// names its package-level variables and constants refer to; `main` and `init` are roots, as the
// runtime calls them.
func goDefinitions(file string, g goFile) ([]*definition, map[string]bool) {
	var found []*definition
	roots := map[string]bool{}
	for _, declaration := range g.file.Decls {
		switch value := declaration.(type) {
		case *ast.FuncDecl:
			refs := map[string]bool{}
			goNames(value.Type, refs)
			goNames(value.Body, refs)
			owner := receiver(value.Recv)
			kind := "function"
			if value.Recv != nil {
				kind = "method"
				goNames(value.Recv, refs)
			} else if value.Name.Name == "main" || value.Name.Name == "init" {
				roots[value.Name.Name] = true
			}
			found = append(found, &definition{path: file, scope: path.Dir(file), name: value.Name.Name, kind: kind, owner: owner,
				line: g.line(value.Pos()), end: g.line(value.End()), refs: refs})
		case *ast.GenDecl:
			switch value.Tok {
			case token.TYPE:
				for _, spec := range value.Specs {
					typed := spec.(*ast.TypeSpec)
					refs := map[string]bool{}
					goNames(typed.Type, refs)
					goNames(typed.TypeParams, refs)
					start := typed.Pos()
					if len(value.Specs) == 1 {
						start = value.Pos()
					}
					found = append(found, &definition{path: file, scope: path.Dir(file), name: typed.Name.Name, kind: "type",
						line: g.line(start), end: g.line(typed.End()), refs: refs, externalBase: true})
				}
			case token.VAR, token.CONST:
				for _, spec := range value.Specs {
					values := spec.(*ast.ValueSpec)
					goNames(values.Type, roots)
					for _, expression := range values.Values {
						goNames(expression, roots)
					}
				}
			}
		}
	}
	return found, roots
}

// goFunctions are a file's functions and methods with their qualified names.
func goFunctions(g goFile) []function {
	var found []function
	for _, declaration := range g.file.Decls {
		value, ok := declaration.(*ast.FuncDecl)
		if !ok {
			continue
		}
		name := value.Name.Name
		if owner := receiver(value.Recv); owner != "" {
			name = owner + "." + name
		}
		parameters := 0
		for _, field := range value.Type.Params.List {
			if len(field.Names) == 0 {
				parameters++
			}
			parameters += len(field.Names)
		}
		found = append(found, function{name: name, line: g.line(value.Pos()), end: g.line(value.End()),
			parameters: parameters})
	}
	return found
}

// isGoTest says whether a Go file is a test file.
func isGoTest(file string) bool { return strings.HasSuffix(file, "_test.go") }
