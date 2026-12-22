package errshape_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"se/internal/checks/errshape"
	"se/internal/resolve"
)

// moved are the folders whose errors all have their IDs, from se/. Each move card of ER1 adds its own.
func moved() []string {
	return []string{"internal/hub", "internal/agent", "internal/mcp", "internal/io", "internal/module", "internal/tools", "cmd/se-hook", "cmd/se-hub"}
}

// helpers are the functions that make a refusal of the ID in their first argument.
func helpers() map[string]bool { return map[string]bool{"refused": true, "refusal": true} }

// ER1.2, new 6.5 sentence: err.shape gives no finding for the hub and the doors, and each ID that one of their helpers
// takes is declared in a manifest. That se help shows each declared ID is TestHelpShowsAnError.
func TestHubAndDoorsHaveIDs(t *testing.T) {
	ms, err := resolve.Load(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, m := range ms {
		for _, e := range m.Errors {
			ids[e.ID] = true
		}
	}
	top := filepath.Join("..", "..", "..")
	constant := func(dir, name string) (string, bool) {
		files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
		for _, f := range files {
			if b, err := os.ReadFile(f); err == nil {
				if v, ok := errshape.Consts(b)[name]; ok {
					return v, true
				}
			}
		}
		return "", false
	}
	n := 0
	for _, root := range moved() {
		err := filepath.WalkDir(filepath.Join(top, filepath.FromSlash(root)), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return err
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			at := func(pkg string) string {
				if pkg == "" {
					return filepath.Dir(p)
				}
				return filepath.Join(top, filepath.FromSlash(strings.TrimPrefix(pkg, "se/")))
			}
			rel, _ := filepath.Rel(top, p)
			for _, x := range errshape.Find("se/"+filepath.ToSlash(rel), b, func(id string) bool { return ids[id] },
				func(pkg, name string) (string, bool) { return constant(at(pkg), name) }) {
				t.Errorf("%s:%d: the error has %s", rel, x.Line, strings.Join(x.Misses, ", "))
			}
			set := token.NewFileSet()
			f, err := parser.ParseFile(set, p, b, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			ast.Inspect(f, func(e ast.Node) bool {
				c, ok := e.(*ast.CallExpr)
				if !ok || len(c.Args) < 3 {
					return true
				}
				if fn, ok := c.Fun.(*ast.Ident); !ok || !helpers()[fn.Name] {
					return true
				}
				var id string
				switch a := c.Args[0].(type) {
				case *ast.BasicLit:
					id, _ = strconv.Unquote(a.Value)
				case *ast.Ident:
					id, _ = constant(filepath.Dir(p), a.Name)
				case *ast.SelectorExpr: // sio.Unanswered
					id, _ = constant(filepath.Join(top, "internal", "io"), a.Sel.Name)
				}
				if n++; !ids[id] {
					t.Errorf("%s: the ID %q is in no manifest", set.Position(c.Pos()), id)
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Error(err)
		}
	}
	if n < 40 {
		t.Errorf("%d calls of the helpers; want those of the hub, the local door and the programs", n)
	}
}
