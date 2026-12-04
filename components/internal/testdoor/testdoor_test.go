// se:template se/go-package 1.0.0
package testdoor_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	_ "kern/v4/offline"
	"se/components/internal/testdoor"
)

func TestOpenRequiresTheSameCheckoutOrCI(t *testing.T) {
	root, other := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "se.toml"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "components")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name, named, ci string
		open            bool
	}{
		{"closed", "", "", false}, {"wrong checkout", other, "", false},
		{"missing checkout", filepath.Join(other, "missing"), "", false},
		{"open", root, "", true}, {"same directory", filepath.Join(root, "components", ".."), "", true},
		{"ci", "", "true", true}, {"not ci", "", "false", false},
		{"list holding it", other + string(os.PathListSeparator) + root, "", true},
		{"list without it", other + string(os.PathListSeparator) + filepath.Join(other, "missing"), "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			env := map[string]string{testdoor.Variable: c.named, "GITHUB_ACTIONS": c.ci}
			if got := testdoor.Open(dir, func(k string) string { return env[k] }); got != c.open {
				t.Fatalf("Open = %v, want %v", got, c.open)
			}
		})
	}
	if testdoor.Open(other, func(string) string { return root }) {
		t.Fatal("a directory outside a checkout passed")
	}
}

func unguarded(fsys fs.FS) ([]string, error) {
	tests, guarded := map[string]bool{}, map[string]bool{}
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".se" || d.Name() == ".git" || d.Name() == "testdata" {
				return fs.SkipDir
			}
			if _, err := fs.Stat(fsys, path.Join(p, "go.mod")); err == nil && p != "." {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, "_test.go") {
			return nil
		}
		tests[path.Dir(p)] = true
		src, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, src, 0)
		if err != nil {
			return err
		}
		if path.Base(p) != "door_test.go" {
			return nil
		}
		alias := ""
		for _, imp := range f.Imports {
			if v, _ := strconv.Unquote(imp.Path.Value); v == "se/components/internal/testdoor" {
				alias = "testdoor"
				if imp.Name != nil {
					alias = imp.Name.Name
				}
			}
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Name.Name != "init" || fn.Body == nil || len(fn.Body.List) != 1 {
				continue
			}
			stmt, ok := fn.Body.List[0].(*ast.ExprStmt)
			if !ok {
				continue
			}
			call, ok := stmt.X.(*ast.CallExpr)
			if !ok || len(call.Args) != 0 {
				continue
			}
			selector, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || selector.Sel.Name != "Require" {
				continue
			}
			if id, ok := selector.X.(*ast.Ident); ok && alias != "" && id.Name == alias {
				guarded[path.Dir(p)] = true
			}
		}
		return nil
	})
	var missing []string
	for dir := range tests {
		if !guarded[dir] {
			missing = append(missing, dir)
		}
	}
	sort.Strings(missing)
	return missing, err
}

func TestEveryTestPackageRequiresTheDoor(t *testing.T) {
	missing, err := unguarded(os.DirFS(filepath.Join("..", "..")))
	if err != nil {
		t.Fatal(err)
	}
	if len(missing) != 0 {
		t.Fatalf("test packages without the dead-man switch: %v; add door_test.go with func init() { testdoor.Require() }", missing)
	}
}

func TestRegistrationRefusesMissingOrInertGuards(t *testing.T) {
	fsys := fstest.MapFS{
		"open/a_test.go":       {Data: []byte("package open\n")},
		"inert/door_test.go":   {Data: []byte("package inert\nimport \"se/components/internal/testdoor\"\nfunc unused() { testdoor.Require() }\n")},
		"cut/door_test.go":     {Data: []byte("package cut\nimport \"se/components/internal/testdoor\"\nfunc init() { testdoor.Require() }\n")},
		"testdata/x/a_test.go": {Data: []byte("package x\n")},
		"other/go.mod":         {Data: []byte("module other\n")},
		"other/a_test.go":      {Data: []byte("package other\n")},
	}
	missing, err := unguarded(fsys)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(missing, ",") != "inert,open" {
		t.Fatalf("unguarded = %v, want [inert open]", missing)
	}
}
