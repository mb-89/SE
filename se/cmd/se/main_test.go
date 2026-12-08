package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"se/internal/state"
)

// Finding 4 of the wave 2 review (C13): se in a subfolder of a project, and a hook event from one, work on the
// repository's top folder.
func TestSubfolder(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real modules: set SE_REAL=1")
	}
	top := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", top).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	sub := filepath.Join(top, "ch6", "designs")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(top, "se.toml"), []byte("format = \"settings/1\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	other := t.TempDir()
	for dir, want := range map[string]string{top: "SE", sub: "SE", other: "foreign"} {
		x := modules(other, nil).At(dir)
		if m := state.Mode(x.Files); m != want {
			t.Errorf("%s: %s", dir, m)
		}
		if want == "SE" {
			if p, err := x.Files.Rel(filepath.Join(top, "notes", "a.md")); err != nil || p != "notes/a.md" {
				t.Errorf("%s: %q %v", dir, p, err)
			}
		}
	}
}

// Finding 17 of the wave 2 review: no global mutable state. No package fills a table in init, and no package
// exports a map or a slice variable that another could change: main and app build them and pass them in.
func TestNoGlobalState(t *testing.T) {
	fset := token.NewFileSet()
	for _, dir := range []string{"../../internal", "."} {
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return err
			}
			f, err := parser.ParseFile(fset, p, nil, 0)
			if err != nil {
				return err
			}
			for _, decl := range f.Decls {
				switch d := decl.(type) {
				case *ast.FuncDecl:
					if d.Recv == nil && d.Name.Name == "init" {
						t.Errorf("%s: func init", p)
					}
				case *ast.GenDecl:
					if d.Tok != token.VAR {
						continue
					}
					for _, s := range d.Specs {
						v := s.(*ast.ValueSpec)
						for i, n := range v.Names {
							if n.IsExported() && i < len(v.Values) && table(v.Values[i]) || n.IsExported() && table(v.Type) {
								t.Errorf("%s: exported table %s", p, n.Name)
							}
						}
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// table says whether e is a map or a slice: its type, or a literal of one.
func table(e ast.Expr) bool {
	if c, ok := e.(*ast.CompositeLit); ok {
		e = c.Type
	}
	switch t := e.(type) {
	case *ast.MapType:
		return true
	case *ast.ArrayType:
		return t.Len == nil
	case *ast.Ident:
		if t.Obj == nil {
			return false
		}
		ts, ok := t.Obj.Decl.(*ast.TypeSpec)
		return ok && table(ts.Type)
	}
	return false
}
